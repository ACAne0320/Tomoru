# ADR 015: The microphone as a sound source

[中文](015-microphone-source_zh.md)

Date: 2026-12-26. Status: accepted.

## Context

Tomoru heard only what the computer played. Meetings, voice chats and a speaker in the room
had no subtitles: their sound never reaches the output Tomoru taps, and copying it into a virtual
output device is a setup most people never finish. The README promised the microphone was never
touched, which was a privacy claim as much as a limit.

The sources already share one shape: the engine's `listen` picks a source and the app knows
nothing about it beyond `--app` or `--file`. Adding the microphone as another choice of the same
menu keeps recognition, segmenting, translation, history and statistics as they are.

## Decision

1. The microphone is a source beside all system sound and one app (`prefs.MicSource`, the ID
   `mic`; app IDs have a dot or an extension, so no app can take it). `Prefs.HearsMic`, `HearsApp`
   and `HearsAll` keep the three apart; the app clears `SourceName` for everything but an app, so
   a name left from an app never shows for the microphone.
2. The engine takes `--mic` on `listen` (`engine/shared` `Platform.Mic`), and the microphone is
   heard **alone**: no system sound is mixed in, and no other source is opened beside it. `selectSource`
   (`engine/shared/engine.go`) refuses `--mic` with `--app` or `--file` with `capture-failed` rather
   than letting the switch's order pick one, so what a `--mic` run records is decided in one place
   and can be tested without a device. Each platform hears its default input: macOS an
   `AVAudioEngine` input tap (never the process tap `TapCapture` makes), Windows WASAPI's default
   capture endpoint (`tc_open_mic`), Linux PulseAudio's `@DEFAULT_SOURCE@` with
   `PA_STREAM_DONT_MOVE`, as the monitor uses it, so a source that goes away ends the stream and the
   engine opens the new default instead of being moved. Every platform follows the default input
   changing, as they follow the default output.
3. The permission is the microphone's own, apart from the System Audio Recording one: a new
   `microphone-access` and `request-microphone-access` pair answers it, and `no-mic-permission` is
   a code of its own, so the app can say which permission is missing and open its page. macOS asks
   with `AVCaptureDevice.requestAccess`, which needs `NSMicrophoneUsageDescription` in the
   Info.plist (both languages' `InfoPlist.strings` too); Windows only reads the system's privacy
   switch, since WASAPI refuses the endpoint when it is off; Linux's sound server decides.
4. Nothing is recorded unless the user picks the microphone, and then it goes only where the chosen
   recognition engine goes, like any other sound. The privacy copy says so, in the app, the README
   and the site.

## Consequences

- A session on the microphone is not a session on the system's sound: a meeting's own speaker is
  heard, but the app the meeting plays in is not, and both at once needs two Tomorus, which the
  settings file does not support.
- The microphone's own echo of what the speakers play can be recognized twice when both are
  selected, in the same way a loopback of one's own output is.
- The macOS permission is asked the first time an engine records; until then `microphone-access`
  answers `unknown`, and the app shows the notice with a button rather than failing the session
  silently.
- Linux answers `granted` for both commands: the sound server has no per-app microphone permission
  to ask, so a refusal shows up as a `capture-failed` from the stream instead.
- The macOS input tap converts the device's format in the existing `feed`, so its sample rate and
  channel count need no special case.

## Evidence

- `app/internal/prefs/prefs_test.go`: `TestSource`.
- `app/internal/engine/engine_test.go`: `TestListenArgs`.
- `app/internal/core/core_test.go`: `TestSourceReachesTheSession`.
- `app/internal/ui/panel/panel_test.go`: `TestPanelMicSource`.
