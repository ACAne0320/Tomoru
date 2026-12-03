# Menu bar panel

Clicking Tomoru's menu bar icon opens a small panel: the state (Not translating, Listening…),
today's numbers, Start / Stop, the scene, the languages, the sound source, Screenshot, moving and
locking the subtitles, Settings and Quit.

## Sub-features

- `panel-open` opens the panel from the menu bar icon.
- `panel-languages` chooses and swaps languages; they are saved at once.
- `panel-scene` switches the scene in use.
- `panel-source` chooses the app to listen to, or all sound.
- `panel-settings` opens Settings.
- `panel-move-lock` unlocks the subtitles to drag, or locks them click-through.

## How to get to it (user POV)

- Click the menu bar icon.

## Driving it with tomoru-verify

Preconditions:

- `$V launch --onboarded`.

- **Open.** Run `$V tray`. `$V tree Tomoru` shows `Not translating`, `Listened today 0:00 · 0
  lines`, buttons `Start`, `Swap languages`, `Screenshot`, `Move subtitles`, `Lock subtitles`,
  `Open Settings`, `Quit Tomoru` and menu buttons `Scene`, `Spoken language`, `Translate into`,
  `Sound from`.
- **Swap.** Run `$V press "Swap languages" Tomoru`. `$V settings` shows `"Src": "en"`,
  `"Tgt": "ja"` (from the defaults Japanese → English).
- **Target language.** Run `$V press "Translate into" Tomoru AXMenuButton` and `$V pick Korean`.
  `$V settings` shows `"Tgt": "ko"`.
- **Settings.** Run `$V press "Open Settings" Tomoru`. `$V tree` lists a window `Tomoru Settings`
  with `Home` chosen (value 1).
- **Proof.** `$V shot panel Tomoru` while it is open, plus the `settings` lines.

## Gotchas

- The panel closes when Settings opens or another app is activated: `$V tray` again before the
  next press in it.
- `Start` starts translating: see live-subtitles before pressing it.
- `Screenshot` starts a screen selection that waits for the user's drag; press Escape on the
  keyboard to cancel if it was pressed.
- `Quit Tomoru` ends the instance; `$V stop` still cleans up after it.
