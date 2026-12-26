# ADR 003: Recognition

[中文](003-recognition_zh.md)

Date: 2026-11-21. Status: accepted.

## Context

These decisions lived in code comments until the code stopped carrying comments. They cover the
recognition adapters (`asr/apple`, `asr/batch`, `asr/llama`, `asr/openai`, `asr/qwencloud`), and
record only what [recognition](../recognition.md), [local ASR](../local-asr.md) and the
[engine protocol](../engine-protocol.md) leave out.

## Decision

1. `still` (`app/internal/asr/apple/apple.go`): a hypothesis unchanged for 1.3 s is a pause,
   because SpeechTranscriber's hypothesis changes only about once a second while speech goes on;
   a shorter wait would finalize mid-speech.
2. `clausePause` (`apple.go`): finalizing at 0.2 s voice pauses is for Chinese only. It kept
   Chinese words, but in English it dropped some ("Today we are …"), in Japanese it moved a
   greeting's halves apart, and in Korean it garbled words at the cuts (the benchmark, 2026-10-20,
   `bench/README.md`).
3. `behind` (`app/internal/asr/batch/batch.go`): when at least 1 input is still queued, volatile
   decodes wait without advancing `r.decoded` so the runner drains to the live edge and decodes
   immediately instead of sitting idle for another `Volatile` interval.
4. `Runner.put` (`batch.go`): when the input queue (800 inputs of 512-sample / 32 ms chunks, about
   25 s of audio) is full, it doesn't wait. It stops the decoder and the runner ends with
   `ErrBehind`: waiting would hold the engine's events, and the subtitles, as long as the decode,
   and forever for one that hangs.
5. `Runner.Abort` (`batch.go`) cancels the decode in progress and stops the decoder, for a session
   that closes. `Stop`, for one that pauses, still decodes what was heard last; after `finishing`
   (5 s) plus 1 s (`forced`) it aborts, so a llama-server that hangs can't hold the session forever.
   `Realtime.Abort` (`app/internal/asr/openai/realtime.go`) gives up connecting or waiting for the
   last text; Qwen cloud's `Stop` always did. All drop the WebSocket without its closing handshake,
   which waits up to 10 s for a peer that is gone. tomoru-asr is killed (`Process.Kill`), not asked
   to exit: it keeps nothing, and it took 0.07 s to exit, 0.3 s with a decode in progress. The
   engine that captures sound is still asked. llama-server stops a cancelled request between its
   steps, so the next decode may wait for the audio being encoded (about 0.4 s for 8 s of
   audio on a GTX 1650).
6. `Runner.early` (`batch.go`) cuts an early final halfway between the sentence's end mark and the
   next piece: a piece's time is about its middle, and cutting there lost the start of the next
   word. Volatile results also carry the unconfirmed tail in internal `Event.Preview` (`StreamDecoder`
   streams tokens with a monotonic `shownRunes` gate, retracts preview if a decode is rejected or
   empty, and `llama.Decoder.DecodeStream` aborts wrong-language replies right after `<asr_text>`).
   Local decoders (`!caps.Remote`) fire their first volatile decode `firstDecode` (0.04 s) after
   opening a stretch. Mid-speech early sentence commits (`Sentences(agreed)`) still require
   two-decode `agreed` text; once Silero VAD reports voice-off for untimed models without trailing
   full stops, a punctuated `r.last` of at least `minEndedLetters` (6) shortens the silence gap to
   `endedGap` (0.30 s), and `finalizeLast` reuses `r.last` when it already covered `settledTail`
   (0.15 s) past voice-off.
7. `tokensPerSecond` and `tokensMore` (`app/internal/asr/llama/llama.go`): Qwen3-ASR's limit of 12
   tokens a second of audio plus 16 is measured against speech, which took 3.6 tokens a second, 7
   at the 99th percentile, over 1,400 decodes of an interview in English and Chinese. An answer
   that long is the model going on by itself, as over cheering ("Congratulations!" 250 times for
   3 s). Cohere Transcribe (`cohere.go`) keeps the limit: the benchmark's 29 reference subtitles
   take it 5 tokens a second, 15 at most over 3 s. It also loops below the limit ("막, " over and
   over), so a stretch repeated 5 times and over 20 characters ends the decode and is kept once.
8. `Decoder.ask` (`llama.go`) always sends a system message, empty with no context: without one
   the model took noise for speech more often. It also asks for `reasoning_format: none`: the
   chat template of the Qwen3-ASR files uploaded on 2026-11-21 ends reasoning at `<asr_text>`, and
   llama-server then put `language Japanese` in `reasoning_content`, which left every answer
   without its language and so empty. With the flag, old and new files gave the same text on 20
   stretches in four languages, told the language and Auto-detect alike.
9. `TestErrors` (`app/internal/asr/openai/openai_test.go`) accepts a measured round trip of 0:
   Windows' clock is coarse enough for a local one to read as 0.
10. `Realtime.volatile` (`app/internal/asr/openai/realtime.go`) sends streamed text only up to the
    first committed turn whose text hasn't come. A short turn's text comes a second late, and the
    next turn's sentence, committed from its volatile text, went before it (Sekiro's 「狼よ、」
    after the line it starts).
11. `MaxVocabulary` and `weight` (`app/internal/asr/qwencloud/qwencloud.go`): at most 100 hot
    words, though the service takes 2000, at weight 4 on its scale of 1 to 5 (50 is for lists of
    50 words at most).
12. `loud` (`qwencloud.go`): sound that keeps the connection is a peak of 100 of 32768, about
    -50 dBFS. A paused video or nothing playing is digital silence, 0, and -50 dBFS is quieter than
    any music's quiet passage.
13. `Session.run` (`qwencloud.go`) makes the first call as the session starts, not at the first
    voice, so a refused key shows as translating starts.

## Consequences

A batch decoder that can't keep up ends the session with a reason instead of freezing it, and a
hung one ends with `Stop` or `Abort`. Chinese on Apple's recognition commits sooner than other languages.
Qwen cloud connects, and bills, from the start of each session until it first hangs up on silence.

## Evidence

- `app/internal/asr/apple/apple_test.go`: `TestStill`, `TestClausePause`.
- `app/internal/asr/batch/batch_test.go`: `TestBehind`, `TestStopStuck`, `TestAbort`, `TestEarly`,
  `TestStreamAndEndedGap`.
- `app/internal/asr/llama/llama_test.go`: `TestBound`, `TestDecode`, `TestDecodeStream`.
- `app/internal/asr/openai/realtime_test.go`: `TestRealtimeOrder`, `TestRealtimeAbort`.
- `app/internal/asr/sensevoice/sensevoice_test.go`: `TestStopWhileTheModelLoads`.
- `app/internal/asr/qwencloud/qwencloud_test.go`: `TestIdleSound`, `TestAuth`,
  `TestStopWaitsForNoAnswer`.
