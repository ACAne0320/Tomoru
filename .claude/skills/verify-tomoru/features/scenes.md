# Scenes

A scene keeps the languages, background and names for one show, game or meeting. The user makes
one in Settings, names it, and uses it; the scene in use goes with every translated line.

## Sub-features

- `scene-new` makes a scene from the current languages.
- `scene-name` renames it in place.
- `scene-use` makes it the scene in use.
- `scene-languages` sets its own spoken and target languages.
- `scene-names` adds names by hand (learning them needs history).
- `scene-delete` deletes it from the More menu, with undo.

## How to get to it (user POV)

- Settings > Scenes.
- The panel's `Scene` menu switches between scenes made there.

## Driving it with tomoru-verify

Preconditions:

- `$V launch --onboarded`; `$V tray`; `$V press "Open Settings" Tomoru`.

- **Open Scenes.** Run `$V press Scenes Settings`. The tree shows `New scene`, a list with only
  `General` and the text `No scenes of your own yet. …`.
- **New scene.** Run `$V press "New scene" Settings`. The list gains a radio button `New scene`
  (value 1) and the editor shows a `Name` text field, `Use this scene` and `More`.
- **Name it.** Run `$V type Name Frieren Settings`. `$V data` holds `scenes.json` with an entry
  `"Name": "Frieren"`.
- **Use it.** Run `$V press "Use this scene" Settings`. `$V settings` shows `"Scene"` set to that
  entry's `ID`, and the editor shows `In use`.
- **Proof.** `$V shot scenes-in-use Settings` (the list shows `Frieren` with a check), and
  `cat "$($V data)/scenes.json"`.

## Gotchas

- The name commits as it is typed; there is no Save button. Read `scenes.json`, not only the
  screen.
- `scenes.json` always holds the General scene first, with an empty `ID` and `Name`.
- `type` is ASCII only: use a romanized name such as `Frieren`.
- The `Background` text area is sent to cloud translation with each line once translating; it is
  fine to fill in here, since nothing is translated without starting.
