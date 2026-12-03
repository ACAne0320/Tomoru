---
name: verify-tomoru
description: Drive the real Tomoru desktop app on macOS the way a user does (menu bar panel, Settings, the first-run guide, scenes) through accessibility, with an isolated instance built from the working tree, and capture screenshots, accessibility trees and saved settings as proof. Use to confirm a UI or behavior change works in the app, not only in tests.
---

# Verify Tomoru

`tomoru-verify` (beside this file) builds a debug `Tomoru.app` from the working tree, launches it
with a throwaway home directory, drives it through macOS accessibility, and captures evidence. The
user's own Tomoru and `Tomoru Dev` keep running untouched: the instance has its own `HOME` (so its
own settings, scenes, history, logs and models) and its own single-instance socket.

All commands below run from the repository root:

```sh
V=.claude/skills/verify-tomoru/tomoru-verify
```

State lives in `$TMPDIR/tomoru-verify/` (override with `TOMORU_VERIFY_ROOT`): `build/` the app,
`runs/<id>/` the instance's home, `evidence/<id>/` the proof. Only one instance runs at a time.

## Requirements

- macOS 26 on Apple silicon, Go and Xcode tools as in `docs/development.md`.
- `scripts/setup.sh` has been run once: `build` rebuilds the engines it makes, but not the
  llama.cpp and VAD files it fetches.
- The terminal running the agent has Accessibility permission (System Settings > Privacy &
  Security > Accessibility). Without it `doctor` says so. Screenshots need Screen Recording for
  the terminal too.

## Launch

```sh
$V build                 # rebuilds the Mac engine and tomoru-asr, then the app; again after any change to app/ or engine/
$V launch --onboarded    # past the guide, not translating at launch; prints "launched pid …"
$V launch                # a first launch instead: the guide opens
```

`launch` returns once the app logged its version and accessibility sees a window with content. It
runs in English (`--lang zh-Hans` etc. for another UI language: `MYGO_LOCALE`). Arguments after
`--` go to the app (`-- --start`). With `--onboarded` the settings start as
`{"Onboarded":true,"AutoStart":false}`, so launching does not ask for audio permission.

The build is a production build with the native inspector kept (`-debug`), signed ad hoc, with
the release's name and bundle ID (`Tomoru`, `dev.acane.tomoru`).

## Doctor

Run first, and whenever anything looks off:

```sh
$V doctor
```

It fails unless the PID is alive and is our build's executable. It prints the version the app
logged, whether the build is current (`STALE` means app/ or engine/ changed since `build`:
stop, build, launch), and the windows accessibility sees.

## Drive

```sh
$V tray                                   # click the menu bar icon: opens the panel
$V tree [window]                          # every element: role, name=, desc=, value=
$V press <name> [window] [role]           # AXPress the first element so named
$V pick <item> [item...]                  # choose in the native menu press just opened
$V type <field> <text> [window]           # replace a text field's text (pasted)
```

- A window is matched by part of its title: `Settings` (Tomoru Settings), `Welcome` (the guide),
  `Tomoru` (the panel; the overlay is also titled Tomoru but is empty while idle). Without one, the
  first window with content is used.
- Names are matched exactly against the element's name, description or value, as `tree` prints
  them. Look at `tree` before writing a step; the names are the UI's English strings from
  `app/locales/`.
- Pass the role when a name is shared, e.g. `press "Spoken language" Settings AXMenuButton`
  (there is also a text and, on Home, a menu button of that name).
- Menus are native NSMenus, which accessibility does not show while open. `pick` types the item's
  name and presses Return (Right for a submenu), after checking that Tomoru is the frontmost app.
  Use English item names; typing non-ASCII does not work.
- `type` focuses the field through accessibility, brings Tomoru to the front, selects all and
  pastes the text, putting the clipboard back after: typed keys would go through an input method
  (pinyin, kana) and come out as its text.
- Keystrokes go to whatever app is in front. Both commands refuse to type when Tomoru is not
  frontmost; do not work around that.

The features, with their exact steps, are in [features/README.md](features/README.md).

## Evidence

```sh
$V shot <name> [window]   # evidence/<id>/<name>.png and <name>.ax.txt
$V settings               # the instance's settings.json
$V data                   # its data directory: settings.json, scenes.json, history/, stats.json
$V log                    # its tomoru.log
```

Proof standards:

- Go through the UI a user touches: the panel, Settings, the guide. Never edit `settings.json` to
  stand in for a step, and never call `core` from a test to prove a UI change.
- Capture the action and the state after it: a `shot` before and after, or the tree.
- Check what was saved alongside what shows: `settings` or the files in `data`. Settings persist
  when a control commits, not on quit.
- `shot` captures the window's rectangle on screen: anything in front of it is in the picture.
  Look at the PNG.
- Overlay looks (glass, focus, layering) are judged with another app in front, as in real use:
  open a picture in Preview, `osascript -e 'tell application "Preview" to activate'`, then
  capture the screen. Close what you opened afterwards.
- Say what you did not verify, such as live audio when the permission was not granted.

## Cleanup

```sh
$V stop
```

It quits the PID it started (TERM, then KILL after 10 s), kills leftover processes of our build
only (the engine, llama-server), and removes the instance's home and socket directory. Evidence in
`evidence/<id>/` stays. It never kills by process name, so the user's Tomoru survives. Run it after
every run, failed ones included. `rm -rf "$TMPDIR/tomoru-verify/evidence"` clears old evidence
when asked.

## Gotchas

- Do not toggle `Open at login` in Preferences: it registers this build as a real login item of
  the user's account.
- Starting to translate (`Start`, the guide's Try it, `-- --start`, or `AutoStart` true) asks
  macOS for System Audio Recording permission for this build, a system dialog the user must
  answer. An ad hoc signature changes with every build, so the dialog can come back after each
  rebuild. Ask the user before driving live audio. `build --sign "Tomoru Self-Signed"` signs with
  the release's self-signed identity (if it is in the login keychain); whether macOS then reuses an
  installed Tomoru's permission has not been checked.
- The instance's home is new, so it has no downloaded models, no API keys, and the Keychain the
  app sees may not be the user's: local models and custom endpoints start unconfigured.
- Production builds check for updates soon after launch; at the current release nothing is
  offered, but a window can appear when a newer release exists.
- The panel closes when Settings opens or another app is activated; `tray` again before
  pressing in it.
- Windows builds cannot be verified here; see `docs/development.md` and a real Windows 11 machine.
