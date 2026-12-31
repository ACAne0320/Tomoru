# Speech recognition: local models and the cloud

[中文](local-asr_zh.md)

Goal: recognition can also use models downloaded to the computer, with one implementation shared
by all platforms, or a cloud recognizer. On macOS the default is the system's recognition (Apple's
SpeechTranscriber, in the engine); Windows has no system recognition, so it uses a local model or
the cloud.

## Decisions

| Item | Decision |
|---|---|
| Runtime | sherpa-onnx (C API + Go bindings, pinned at v1.13.8). It also supports Qwen3-ASR, Fun-ASR-Nano, Whisper and more; after evaluation only SenseVoice is used (see "Other models" below) |
| Process | Recognition runs in its own process, `tomoru-asr` (Go + cgo), started and stopped by the app like llama-server: a crash doesn't take the UI down, stopping gives the memory back to the system, and the app itself needs no cgo |
| Models | Only SenseVoice Small for now, downloaded when the user asks for it, not bundled with the app (230 MB, which every update would download again, and which users of cloud recognition never need) |

## Architecture

```
platform engine tomoru-engine        app: asr/batch (since 2026-10-31)          tomoru-asr (all platforms)
  listen --asr none: hearing only      stretches by the engine's voice  ── decode ──►  SenseVoice
  ── audio + voice ──────────────────► simulated streaming decoding   ◄─ decoded ──
                                       ── result / voice / clock ──► segmenter
```

- Platform engines take `--asr none`: no recognition, only `audio` events, with silence filled
  in when nothing plays, so audio time stays continuous, and `voice` events of their Silero VAD.
- The app's batch runner (`app/internal/asr/batch`) cuts speech into stretches by those `voice`
  events and has `tomoru-asr serve` decode them; it reports in the engine protocol's own events
  (`result`, `voice`, `clock`), so the segmenter, translation and replay tests need no change.
  Until 2026-10-31 tomoru-asr did all of it itself, with a VAD of its own; it moved to the app so
  that other models share it ([recognition](recognition.md)).
- The Windows and Linux engines (`engine/windows`, `engine/linux`) implement only hearing and
  `--asr none`, and reuse `tomoru-asr` for recognition.

## How a local model streams

SenseVoice is an offline model, so streaming is simulated with "VAD segments + periodic
re-decoding", in the app's batch runner:

- The engine's Silero VAD decides whether someone is speaking, in 32 ms windows. A stretch starts
  once voice has lasted 0.20 s (shorter is a click or a cough); an engine that sends no `voice`
  within its first second detects none, and all it hears is one stretch, made final every 12 s.
- While speech goes on, the current segment (with 0.4 s more before it, as VAD starts late) runs
  its first volatile decode ~0.04 s after opening and re-decodes every 0.2 s (SenseVoice) or 0.35 s
  (Qwen3-ASR, streaming SSE tokens). What two consecutive decodes agree on from the start is shown
  as confirmed text (and never shrinks), while the newest unconfirmed tail is shown as a softer
  speculative preview: with a little more audio, earlier words get read as something else and back
  again ("과학 소설 속", "과학 소 속"), so keeping sentence commits strictly on the agreed prefix
  avoids early-split errors while letting words appear much sooner. Earlier agreement-only benchmark
  (`bench/`, 29 cases): rewrites went from 24% to 2% (Apple: 5%), the error rate stayed the same,
  and words showed about 0.5 s later. Keeping the agreed part and showing the newest after it as
  usual only got to 19%; hiding the last word as well didn't help.
- When VAD ends the segment (0.25 s of silence; at 0.35 s the pauses between TTS sentences didn't
  split, and a sentence waited for the next to finish), it's decoded once more in full, as the
  final result, with each character's time. Since the batch runner took the engine's detector
  (2026-10-31) it is 0.5 s: on macOS the engine's Silero v6 (Core ML) hears pauses under music that
  tomoru-asr's `silero_vad.onnx` didn't, and at 0.25 s a variety show was cut into 28 stretches of
  2 s where it had been 5, losing words at the cuts (Korean 18.5 → 26.0 % errors on the quick
  set). 0.5 s gave back English and Chinese and most of Korean (22.4 %); 0.8 s did no better.
- A segment is at most 12 s; beyond that it's finalized, but the last character is left out and
  decoded again with the next segment, so a word isn't cut in half.
- The app's `finalize` is ignored: the segmenter takes volatile results that stop changing for a
  pause, but volatile results lag the sound. Finalizing then cut into the next sentence's first
  words and lost them (reproduced three times out of three with Korean TTS). VAD finalizes at each
  pause itself, more precisely.
- The period at the end of volatile results is removed: SenseVoice adds one to every decode, and
  the segmenter would commit each volatile result as a sentence. Since 2026-10-31 it is left out
  of final results too, where the stretch ends (a pause mid-sentence ended lines with it); the
  segmenter commits such an unfinished tail after 0.6 s without voice, or joins it to the next.
- A sentence that two volatile decodes agree SenseVoice ended, with speech after it, is made final
  at once, and the stretch goes on from between its full stop and the next word (2026-10-31): long
  stretches don't hold translation back ([recognition](recognition.md)).
- Extra spaces between characters are removed for Japanese and Chinese (SenseVoice inserts spaces
  in Japanese).

Measured (M5, 2 CPU threads): 8 s of audio decodes in about 120 ms; the CoreML execution provider
wasn't faster, so the CPU is used.

## Models

| ID | Model | Files | Size | Sources |
|---|---|---|---|---|
| `sensevoice-small` | SenseVoice Small int8 (`2024-07-17`) | `model.int8.onnx`, `tokens.txt` | 228 MB | Hugging Face `csukuangfj/sherpa-onnx-sense-voice-zh-en-ja-ko-yue-2024-07-17` (sherpa-onnx's own); ModelScope `pengzhendong/sherpa-onnx-sense-voice-zh-en-ja-ko-yue`, each pinned to a commit with the same SHA-256 for every file |

- ⚠️ The `int8-2025-09-09` version can't be used: with sherpa-onnx 1.13.8 every result is labeled
  Cantonese, and Japanese and Korean come out garbled.
- A model is a list of files, each checked against its SHA-256 and resumable. Recognition models
  go in their own `models/<id>/` directory.
- Silero VAD (`silero_vad.onnx`, MIT, 630 KB) isn't downloaded by users: it ships with the app in
  `vad/`, beside the Mac engine's Core ML version.

## Packaging

- `scripts/build-asr.sh` puts `tomoru-asr` and sherpa-onnx's two dynamic libraries
  (`libsherpa-onnx-c-api`, `libonnxruntime`) in `app/resources/<platform>/bin/`, with the rpath set
  to `@executable_path`.
- A self-signed certificate has no Team ID, so `tomoru-asr`, like llama-server, needs
  `disable-library-validation` (`app/entitlements/bundled-libraries.plist`).
- The Windows build is cross-compiled by `scripts/build-engine-windows.sh`, with the DLLs beside
  `tomoru-asr.exe`.

## Cloud recognition

Ruled out when choosing: `qwen-audio-3.1-asr-flash` over HTTP (0.9–11.7 s of latency, and only
final results, unfit for live use); `paraformer-realtime-8k-v2` (usable for Chinese only).

- Qwen ASR's streaming models on Alibaba Cloud Model Studio: `qwen-audio-4-asr-streaming`
  (default), `qwen-audio-3.1-asr-flash-streaming` or `3.0`, over WebSocket (`/api-ws/v1/inference`:
  run-task → binary PCM → result-generated → finish-task). With the user's own API key, kept in the system keychain; the
  host can be a workspace's own domain.
- Implemented in Go in the app (`internal/asr/qwencloud`), with no tomoru-asr and no cgo. The engine
  only hears, with `--asr none`; the app sends the audio straight to the service, and the engine's
  `voice` events too. Intermediate results (`sentence_end: false`) map to volatile results, final
  ones (with word times) to final results, so the segmenter needs no change.
- `max_sentence_silence` is 300 ms (at the default 1300 ms, 12 s of TTS was finalized only once,
  at the end). 200 ms and `multi_threshold_mode_enabled` didn't split finer: TTS pauses between
  sentences are shorter. So sentences are mostly committed on periods in intermediate results;
  with TTS the first sentence commits about 2 s after it's spoken; real speech remains to be
  measured.
- English words from the service carry their space sometimes before (" chat"), sometimes after
  ("chat. "). A trailing space is moved to the front of the next word, or the segmenter would
  commit the last word twice.
- `finalize` is ignored, as by the batch runner.
- Silence is billed too: with 15 s of silence followed by 12 s of speech, `usage.duration`
  reported 25 and 27 s, the whole task's audio. So the engine runs Silero VAD and sends `voice`
  even with `--asr none`, and after 10 s of silence (no voice, and the audio itself nearly zero)
  the connection is closed; on voice or sound it reconnects, first sending the 0.5 s of audio
  before the voice (VAD starts late, and `voice` events arrive after the audio), keeping only the
  last 2 s while disconnected. Measured (Japanese TTS with a 12 s gap): disconnected after 10 s of
  silence, reconnected as the second part began, which showed about 0.4 s later than the first.
  Watching only for voice hurt music: on a Billie Eilish song in the benchmark, voice detection
  never found a voice from start to end, hung up after 10 s, and the error rate was 98.5%; with
  "don't hang up while there's sound", 57%.
- Volatile results are "stable text + a preview at the end", and the preview often guesses wildly,
  with periods of its own ("잘 놀다.다는 게." became "잘 놀다 간다는 게 회사" the next time). The
  segmenter commits on a period, so it committed the wild preview, and then the same speech again
  once the service corrected it. So a period in a volatile result is kept only if it and the
  character after it were already the same in the previous volatile result, and in English and
  Korean only if a space follows; Han characters in Korean and English previews are removed too
  (each sentence's preview often began with "不不" or "没差"). Benchmark (`bench/`, 29 cases): error
  rate 16.9% → 13.6%, Korean 20.9% → 13.0%, chrF 31.7 → 35.7; translations showed about 0.3–0.5 s
  later for English, Japanese and Korean. Chinese doesn't have this problem and keeps its periods.
- Each connection first sends 0.2 s of silence: otherwise, when speech starts right away, the
  service drops the first syllable (Japanese 「皆さん」 → 「なさん」; fine with 0.1 s of silence
  before).
- Known: 3.0 once got a whole Japanese passage wrong.
- `qwen-audio-4-asr-streaming` (measured 2026-12-31) takes the same protocol, at the default host
  too. Its volatile results are a rough first pass, with words, spaces and capitals wrong ("under
  mines"), and only its finals are good; in speech without pauses a final may take 40 s, so a
  sentence committed on a volatile period has the first pass's mistakes. English marks come on
  the wrong side of the space ("time .She"), which `marksBehindWords` puts right. Volatile results
  are off by default in its documentation, so they are asked for.
- So with 4 a sentence committed early takes its final's text when that comes, and is translated
  again if its words changed (`FinalsCorrect`, [ADR 002](adr/002-live-session-and-segmenting.md)).
  Same day, before and after: 13.7% → 12.0–12.7% on the quick set (Korean 19.9% → 13.8–14.0%), and
  20.3% → 16.7% on two songs, a trailer and a podcast; translations are first seen as soon as
  before. Just over half of the lines are corrected on the quick set, each up to a minute later, so
  4 asks for about half as many translations again. 3.1 made 11.8–12.1% on 2026-10-31, without
  corrections, and hasn't been run on the same day as 4.
- 4 is the default since 2026-12-31: as good as 3.1 on speech, and far better on songs. Whoever
  saved a model keeps it.
- 4 hears songs far better: 12% on the Billie Eilish song's first 2 minutes.
- Tried with 4 and left out: `vad_model: near_meeting_16k` with 500 ms of silence ends sentences
  sooner (14.6% on the quick set, translations seen about 0.9 s sooner) but doesn't hear singing (91% on
  that song); `speech_noise_threshold: 0.2` with 500 ms gave 15.4%, and 38% on the song;
  `multi_threshold_mode_enabled` changed nothing.

## Other models (evaluated 2026-10-23)

Qwen3-ASR 1.7B has been used since 2026-10-31, on llama-server with a GPU: on a game's dialogue it
punctuated and named far better than SenseVoice ([recognition](recognition.md)).

Only SenseVoice: Macs use the system's recognition by default, and SenseVoice is mainly for
Windows and Linux.

The evaluation used 8 benchmark cases (Chinese, English, Japanese, Korean; a talk and a podcast or
variety show each), the first 120 s of each. Offline: audio fed to the recognizer as fast as
possible, accuracy only, not speed. Live: `tomoru-bench -j 2`, on an M5. GPU: llama.cpp b9840 (Metal
on the Mac, Vulkan on Windows), on the segments SenseVoice's VAD cut (not widened: widening by
0.2–0.3 s made neighboring segments each recognize the words on the boundary).

| Model | Offline error rate zh / en / ja / ko | Mean | Live (CPU) | Per segment (GPU) | Download |
|---|---|---|---|---|---|
| SenseVoice Small int8 | 15.9 / 16.7 / 16.0 / 13.7 | 15.6% | Keeps up: shown in 1.15 s, 24 CPU s/min | — | 239 MB |
| Qwen3-ASR 1.7B Q8_0 (GGUF) | 13.9 / 13.0 / 16.8 / 13.3 | 14.2% | — | M5 median 450 ms; RTX 5060 300–390 ms per 10 s | 2.4 GB |
| Qwen3-ASR 0.6B Q8_0 (GGUF) | 14.5 / 12.5 / 19.8 / 24.5 | 17.8% | — | M5 median 180 ms; RTX 5060 150–220 ms | 970 MB |
| Qwen3-ASR 0.6B int8 (sherpa-onnx) | 15.6 / 13.9 / 20.6 / 15.7 | 16.4% | Falls behind: shown in 14 s, 130 CPU s/min | — | 983 MB |
| Fun-ASR-Nano-2512 int8 | 16.3 / 15.0 / 19.1 / unsupported | — | Falls behind: shown in 6.4 s | — | 994 MB |
| Whisper large-v3-turbo int8 | 30.4 / 14.6 / 20.0 / 32.0 | 24.2% | Falls behind: shown in 50 s | — | 1036 MB |
| Dolphin small int8 | 28.9 / unsupported / 31.9 / 49.3 | — | Keeps up: shown in 1.2 s | — | 250 MB |

- The references are human subtitles, not verbatim transcripts, so podcasts are 20–30% off to
  begin with; with only 8 cases, differences of 1–2 points aren't reliable.
- Models with an LLM decoder (Qwen3-ASR, Fun-ASR, Whisper) can't keep up live on the CPU; nearly
  all their errors in the live test are words missed.
- Only Qwen3-ASR 1.7B beats SenseVoice, by 1.4 points on average, mostly on Korean and Japanese
  talks; but it needs a GPU and 2.4 GB, gives only text, without times or volatile results, and
  would compete with local translation models for the GPU. Not enough gain, so not now.
- Fun-ASR-Nano makes things up for Korean (error rate 290–460%). Dolphin doesn't do English.

## Cohere Transcribe 2 (evaluated 2026-12-25)

Added beside Qwen3-ASR (#273, #276), not in place of it. Q8_0 GGUFs on llama.cpp b13683.
Full benchmark: the 29 cases with references, `-j 2`, recognition only, Cohere through the
OpenAI-compatible decoder given Qwen3-ASR's caps and `-n 256` (before its own decoder existed).

| Model | Error rate, Arch (GTX 1650) | Error rate, Windows (RTX 5060) | Shown p50, Arch / Windows | Download |
|---|---|---|---|---|
| Qwen3-ASR 0.6B | 14.4% | 15.0% | 1.15 / 0.65 s | 972 MB |
| Qwen3-ASR 1.7B | 13.2% | 13.4% | 2.02 / 0.51 s | 2.3 GB |
| Cohere Transcribe Nano | 12.8% | 18.9% (14.1% without one looping case) | 1.01 / 0.42 s | 451 MB |
| Cohere Transcribe 2B | 11.1% | 11.1% | 1.86 / 0.46 s | 2.1 GB |

- By language on Arch (0.6B / 1.7B / Nano / 2B): en 12.3 / 10.9 / 10.9 / 10.1, ja 22.5 / 20.3 /
  18.3 / 16.4, ko 14.3 / 13.4 / 10.7 / 9.0, zh 8.8 / 8.5 / 11.7 / 9.2. About half of the Korean gap
  is numbers: Qwen3-ASR spells them in Hangul, the references use digits. Nano is weaker on Chinese.
- Both sizes loop on some speech ("아, 막, 막, …"): without a token limit up to the context's 4,096
  tokens (24–40 s a request). The Windows Nano loop was committed and then swallowed later lines
  (#272, fixed in #274); the decoder now cuts loops off (ADR 003, item 7).
- Quick set through the shipped decoder (4 cases, 120 s, with translation): Mac M5 Qwen3-ASR 1.7B
  13.2% / 2B 12.2% / Nano 14.9%, shown in 1.77 / 0.83 / 0.54 s; Windows 11.6% / 12.9% / 15.8%,
  0.63 / 0.60 / 0.53 s (2B's Japanese includes a PV's theme-song lyrics the reference leaves out);
  Arch Qwen3-ASR 0.6B 14.3% / Nano 14.9%, 1.73 / 0.95 s. Cohere rewrites gray text more often.
- Qwen3-ASR 1.7B stays recommended: Cohere takes no prompt, so a scene's names can't reach it, and
  its lead isn't the same on every machine.

## Later

- With a second local recognition model, mark one "recommended" by memory, cores and GPU.
- Test hotwords (Qwen3-ASR and Fun-ASR have them, SenseVoice doesn't) on names.
