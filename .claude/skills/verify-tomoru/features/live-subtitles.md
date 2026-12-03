# Live subtitles

Start turns what the computer plays into subtitles: the engine hears the system's sound,
recognition writes the source line, translation adds the target line, and the overlay shows them
over whatever is in front. Stop ends it; the panel's numbers count what was heard.

## Sub-features

- `live-start` starts from the panel, Settings > Home, or the shortcut ⌥⇧T.
- `live-overlay` shows source and translation lines over other apps.
- `live-stop` stops and keeps today's numbers.
- `live-history` keeps lines in `history/` when History is on.

## How to get to it (user POV)

- Panel > `Start`; Settings > Home > `Start translating`; ⌥⇧T anywhere.

## Driving it with tomoru-verify

Preconditions:

- The user agreed: this records system audio (only what plays, nothing kept unless History is on),
  may show macOS's permission dialog, and plays speech aloud.
- `$V launch --onboarded`; cloud translation reachable (the default `Index-Translate 35B`).

- **Start.** Run `$V tray` and `$V press Start Tomoru`. The panel's first text changes from
  `Not translating` to a listening state.
- **Speak.** Play speech in the spoken language, e.g. `say -v Kyoko "皆さん、こんばんは。"` for
  Japanese (the default). The overlay window `Tomoru` gains text: check `$V tree Tomoru`.
- **Look.** Put another app in front (`osascript -e 'tell application "Preview" to activate'`
  with a picture open) and `screencapture -x` the screen into the evidence directory.
- **Stop.** Run `$V tray` and `$V press Stop Tomoru`. `Not translating` returns and `Listened
  today` is above 0:00.

## Gotchas

- Not yet run through this harness: the exact state texts after Start, and whether the overlay's
  lines are in the accessibility tree, are unconfirmed. Record what `tree` shows on the first run
  and fix this file.
- Without the permission, starting reports an error at the subtitle spot; that is a finding, not
  a reason to skip to another path.
- The overlay is click-through and not activated; judge its look with another app in front.
