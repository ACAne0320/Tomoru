# Tomoru verification map

This directory is the maintained source for verifying what a user does in Tomoru on macOS. Read
this index before driving the app, then use the matching feature file as the recipe.

## Baseline preconditions

- `V=.claude/skills/verify-tomoru/tomoru-verify`, run from the repository root.
- `$V build` after the last change to `app/` or `engine/`; `$V doctor` says `build: current`.
- One instance, started by this run with `$V launch` (first launch, guide open) or
  `$V launch --onboarded` (guide done, `AutoStart` off), in English.
- `$V doctor` passes before the first step and after anything unexpected.
- Never drive an instance this run did not start: the user's Tomoru and Tomoru Dev are off limits.

## Driving conventions

- Every element is reached by the name `$V tree` prints; take names from `tree`, not from memory.
- Name the window (`Settings`, `Welcome`, `Tomoru`) and, for shared names, the role.
- Menus: `$V press <menu button> <window> AXMenuButton`, then `$V pick <item>` at once.
- Text: `$V type <field> <text> <window>`.
- Wait for the state, not a fixed time: after a step, check `tree` or `settings` for the change,
  retrying for a second or two; the commands above leave about 0.5 s for animations.

## Proof and skip reporting

- UI proof: `$V shot <feature>-<step> <window>` before and after the action (PNG and tree).
- Side effects: `$V settings`, or the files in `$V data` (`scenes.json`, `history/`,
  `stats.json`). Quote the changed fields in the report.
- Record the feature ID and entry point with each artifact.
- Steps that start translating need the user's go-ahead (audio permission, sound played aloud).
  Report them as skipped with that reason, never as verified through another path.

## Feature entry contract

Each feature file starts with an H1 title and one paragraph describing the user-visible behavior.
It then has four H2 sections in this order: `Sub-features` (short IDs, one line each), `How to get
to it (user POV)` (every entry point), `Driving it with tomoru-verify` (`Preconditions:` then
labeled bullets pairing an action with its exact command and observable result) and `Gotchas`.
Keep implementation details out: only user paths, names, required state, commands and proof.

## Features

- [First-run guide](./guide.md): languages, permission, recognition and translation choices, up
  to Try it.
- [Menu bar panel](./panel.md): languages, scene and source menus, opening Settings.
- [Scenes](./scenes.md): making a scene, naming it, using it.
- [Preferences](./preferences.md): appearance, and the subtitle style page.
- [Live subtitles](./live-subtitles.md): starting to translate and seeing the overlay; needs the
  user's go-ahead.
