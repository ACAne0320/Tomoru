# ADR 002: Live session and segmenting

[中文](002-live-session-and-segmenting_zh.md)

Date: 2026-11-21. Status: accepted.

## Context

These decisions lived in code comments until the code stopped carrying comments. They cover the
languages Tomoru knows (`lang`), how recognized text becomes sentences (`segment`) and how the live
session drafts them (`live`), where [recognition](../recognition.md) and [scenes](../scenes.md)
don't already say so.

## Decision

1. `lang.All` (`app/internal/lang/lang.go`) is the 30 languages Qwen ASR recognizes, which take in
   the system's and SenseVoice's, plus Traditional Chinese (`zh-Hant`), which is only written. One
   list serves as the languages to translate into and those recognition hears; `zh` is Mandarin,
   written in Simplified Chinese.
2. `clean` (`app/internal/segment/segment.go`) evens out the recognizer's spacing: Apple's
   SpeechAnalyzer writes " ，" in Chinese and Japanese and starts English words with a space.
3. `alignEnd` (`segment.go`) finds where committed text sits inside a revised hypothesis by edit
   distance over letters and digits, case ignored, never by string offsets: the recognizer rewrites
   earlier text, its punctuation and characters, in place.
4. `firstSentenceEnd` and `periodEnds` (`app/internal/segment/sentence.go`): "。！？" and the like
   always end a sentence; a period does not when it is a decimal point or inside a word ("3.5",
   "e.g."), ends an abbreviation or an initial ("Mr.", "J."), or is followed by a lowercase word
   ("etc. and"), as ICU's sentence breaks with English exceptions do. The rules lean toward no end:
   a missed end only delays a segment to the next pause, a false one splits a sentence, which
   translates worse.
5. `maybeDraft` (`app/internal/live/live.go`) leaves out the last word of the pending text in
   languages that space words (`lang.Spaced`), unless a space follows it: it may be half heard
   ("tips" as "ti"), and the model would guess the rest. Drafts stream in while suppressing shorter
   in-flight deltas so an incoming refresh doesn't shrink the line mid-stream, restore the last
   completed draft if a stream fails, and for a local `llama-server` translator (`Serial`) use a
   gentler cadence (`serialDraftEvery`, larger letter steps) and yield while a committed line is
   active so drafts don't starve on-device ASR or committed translations on the GPU.
6. A committed line shows its `Line.Draft` while its translation streaming in is still shorter
   (`app/internal/ui/subtitle/subtitle.go`, `utf8.RuneCountInString(l.Tgt) < utf8.RuneCountInString(l.Draft)`),
   handing over as soon as the stream catches up in length or finishes (`Done`): the line never
   shrinks, and the rest of the translation streams in without waiting for the whole sentence.
   Only the line being heard streams in from blank. A committed line that scrolls out and comes
   back, as when a heard fragment is dropped, shows its text at once and streams only what is new.
7. Pausing (`Session.Finish`, `app/internal/live/lifecycle.go`) stops the audio at once, commits the
   sentence still being heard (`Segmenter.Flush`), and lets every committed line finish translating
   before the session closes. Cancelling them lost the last thing said before a pause (#253). The
   sentence includes the words on screen the recognizer hasn't confirmed (`confirmPreview`), which
   were lost (#288). It doesn't wait for the recognizer's own last text: that could correct a word,
   but takes up to 5 s and never comes from a hung one. The translators' own timeouts bound the
   wait. Tomoru shows paused at once; the history, the run's usage and freeing local models wait
   until the session closes (`SessionController.ended`), and its models count as in use until then
   (`Core.heldEngines`). Starting again before that shows "Getting ready to listen…" and waits for
   it (`SessionController.wait`): closing it cancelled the line (#260), and two sessions at once
   would share one history, one run's usage and the models. After 3 s it closes the session, so the
   start doesn't miss more speech than the line is worth; the local models stay loaded for the new
   session. Quitting closes it at once, cancelling what is left (`SessionController.endNow`).
8. Closing (`Session.Close`), as when the language, engine, source or scene changes, a session ends
   on an error or the app quits, also aborts the recognizers (`Recognizer.Abort`), even while
   `Finish` waits. The session drops whatever they send by then, yet the UI thread waited for the
   last sentence's text: 0.6 s with Qwen3-ASR, up to 8 s on a dead connection (#282). It still waits
   for the recognizer and the engine to end, so two sessions never overlap. Pausing keeps `Stop`,
   which lets them end by themselves, off the UI thread.
9. `FinalsCorrect` (`segment.Config`, `live.Config`): for a recognizer whose finals are much better
   than its volatile text (Qwen-Audio-4), a sentence committed from volatile text is unsettled until
   the utterance's final comes. `Segmenter.correct` gives each its part of the final:
   `alignEnds` matches the whole passage at once, since a line matched by itself loses its place
   after words the volatile text missed, and `boundary` moves the cut to a sentence's end or a
   word's start within 8 letters. The
   session (`app/internal/live/correct.go`) shows the line and its translation at once, but
   completes it only when settled, since the history writes a line once, as it completes. A line
   whose words changed, or that became a question, is translated again, after new sentences (`nextQueued`), and shows the old
   translation until then; if that fails, it keeps it. Pausing, closing and a final with no words
   settle lines as they are. So does hanging up on silence (`engine.EventHungUp`), which first
   commits the words still pending, since no final will come for them.

## Consequences

Drafts in English and other spaced languages trail the speaker by a word. Period rules miss some
real sentence ends, which then wait for a pause or the two-line cut. A line's translation holds
its draft only until the live stream catches up in length, then takes over smoothly.

## Evidence

- `app/internal/segment/correct_test.go`: `TestFinalsCorrect`, `TestBoundary`.
- `app/internal/live/correct_test.go`: `TestCorrectionsCompleteEveryLineOnce`,
  `TestNewSentencesGoBeforeCorrections`.
- `app/internal/segment/segment_test.go`: `TestClean`, `TestAlignEnd`, `TestFirstSentenceEnd`,
  `TestFlush`.
- `app/internal/live/lifecycle_test.go`: `TestFinishKeepsSentenceInProgress`,
  `TestFinishKeepsUnconfirmedText`, `TestFinishWithNothingLeftStopsAtOnce`,
  `TestStopDuringFinishCancels`, `TestCloseAbortsTheRecognizer`, `TestFinishDrainsTheRecognizer`.
- `app/internal/core/pause_test.go`: `TestPauseLetsTheLastSentenceFinish`,
  `TestFinishingSessionKeepsItsModel`, `TestStartWhileFinishingWaitsForTheLastSentence`,
  `TestStartGivesUpOnASlowLastSentence`, `TestPauseWhileWaitingKeepsPaused`.
- `app/internal/live/live_test.go`: `TestDraftStreamAndPreview`, `TestSerialYieldsDrafts`.
- `app/internal/ui/subtitle/subtitle_test.go`: `TestVisible` (a shorter stream shows the draft),
  `TestStreamingTakesOverDraft`, `TestTextStreamRevealWave`, `TestCommittedLineKeepsTextWhenScrolledBack`.
