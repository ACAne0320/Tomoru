# ADR 013: Selection translation

[中文](013-selection-translation_zh.md)

Date: 2026-11-29. Status: accepted.

## Context

[#6](https://github.com/ACAne0320/Tomoru/issues/6) asks to translate text the user selects in
another app. Tools that do this usually simulate Cmd+C or Ctrl+C and read the clipboard: that
sends a key to the other app (in a terminal it can stop a program), races the user's own copy, and
needs restoring the clipboard. They also send every selection to the translator before the user
asks.

Spikes measured what the system's accessibility API reads without copying. On macOS,
AX read the selection in browsers, Electron apps and Preview, but not in Telegram or terminals
that draw their own text; the first read after an app becomes active often failed and the second
worked, and the selection's bounds were often wrong. On Windows, UI Automation's `TextPattern` read
it in Notepad, Chrome, Word, Windows Terminal and Edge's PDF viewer in about 16 ms, and reports
password fields.

## Decision

1. The engine reads the selection once on each left-button release after a drag or a double
   click, with one retry 150 ms later, and sends it to the app with where the button went up
   (`watch-selection`, [engine protocol](../engine-protocol.md)). It never copies. Where the API
   reads nothing, no button shows; password fields and macOS's secure input are skipped. Keyboard
   selections aren't watched.
2. The text stays in the app until the user clicks the button; only then does it go to the
   translation engine of the current scene (`c.Active(MT)`), or the one chosen in the selection
   translation window (`Prefs.SelectionMT`, kept until set back to the default; when it can't
   translate, the window says why rather than using another), into the language pictures use (`ImageTgt`). The window changes that language
   for both. No source language is sent: the models detect it. Length is not capped: the engine's
   own error is shown.
3. The button and the window are placed at the release point, not at the selection's bounds, which
   AX often gets wrong. The button is a non-activating panel (`ShowInactive`), so the other app
   keeps its focus and its selection; it stays until the next selection, or until any press
   elsewhere, a right click or the wheel closes it. It has no time limit.
4. The selection translation window closes when it loses the focus to another app, but not to one of Tomoru's own
   windows or menus (`mygo.FocusedWindow`), so its language and engine menus work.
5. Selected text is written, not speech: `translate.Request.Written` drops the subtitle style from
   the prompts, asks to keep paragraphs and line breaks, and gives the request at least two
   minutes, since a cloud engine's 8 s for a subtitle line would cut off a page.
6. On macOS the permission is Accessibility, guided with System Settings' drag panel
   (`permissionflow`) like Screen Recording. Windows asks for none. Linux has no engine for it yet
   (`core.ReadsSelections`), so the setting doesn't show there.
7. The setting is off by default: reading every selection, even locally, should be the user's
   choice. The first-run guide offers it as a step after pictures that the user can skip. Its stage
   is a short wiki entry in the spoken language to select and translate with the chosen engine.
   The guide reads that selection itself, since Tomoru's own text exposes none to Accessibility,
   and shows the button once the selection stops changing, as MyGo tells no press while text is
   being selected.

## Consequences

- Apps that expose no accessibility text (Telegram on macOS, some games and terminals) get no
  button. Selecting by keyboard shows none either.
- Statistics show selections on a side of their own, as pictures have theirs, by engine: how
  many, the selected text's length, the tokens and the time to a translation. Never what was
  translated.
- Typing over a selection without a click leaves the button until the next press.
