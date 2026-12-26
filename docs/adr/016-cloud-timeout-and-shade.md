# ADR 016: Slow cloud answers, clear failures, and the meeting panel's shade

[中文](016-cloud-timeout-and-shade_zh.md)

Date: 2026-12-26. Status: accepted.

## Context

On 2026-12-26 the Index-Translate cloud's 35B model took 7 to 21 seconds to start a sentence
(measured with curl from this Mac). `translate.Cloud()` gave up after 8 seconds, so most lines
read "翻译服务没有响应。" Raising the timeout alone would hold a `live.Session` worker for as
long: the three workers would be full and the sentences after a slow one would wait. The note
also said no more than that: it did not tell a timeout from an HTTP error or an empty reply.
Separately, in meeting mode the panel's shade came from `meetingShade`, which never read
`BoxOpacity`, so the box opacity slider did nothing there.

## Decision

1. `translate.Cloud()` has a 30 s `Timeout` (was 8 s). `FirstWait` 1.5 s, `Gap` 2 s, `WarmIdle`
   30 s stay as they were.
2. A committed line starts its own translation goroutine, however many lines are in flight; the
   fixed worker count is gone (`Config.Parallel`, `Endpoint.Parallel`). A serial translator
   (`Endpoint.Llama`, the on-device llama-server) still takes one line at a time through the
   queue, as before.
3. `subtitle.Failure` names the reason: an HTTP status (`translationHTTPStatus`), a reply that
   stalled (`translationStalled`), an empty reply (`translationEmpty`), only thinking
   (`translationOnlyThinking`), a timeout (`translationTimedOut`) or a connection that could
   not be made (`translationUnreachable`); the 401/402/403/429 and skipped notes stay.
4. `meetingShade` returns `ui.RGBA(0, 0, 0, BoxOpacity/100)` when the style is a box, and a box
   style takes no glass (`meetingGlass`): at 0% the window behind shows as through the subtitles.
   An immersive style keeps its blurred glass and fixed shade.

## Consequences

A slow cloud answer arrives late for its own line and no longer delays the lines after it. A
line no longer drops because a queue filled. The list of subtitle failure notes is longer and
its wording is copied in five languages. The meeting panel follows the box opacity setting like
the subtitles do.

## Evidence

- `app/internal/live/live_test.go`: `TestSlowLineDoesNotHoldNext`.
- `app/internal/ui/subtitle/subtitle_test.go`: `TestFailure`.
- `app/internal/ui/overlay/meeting_test.go`: `TestMeetingBoxOpacity`.
- `app/internal/translate/translate.go`: `Cloud`; `app/internal/live/live.go`: `translateLoop`,
  `translateLine`.
