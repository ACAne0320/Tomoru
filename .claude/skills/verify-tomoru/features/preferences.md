# Preferences and subtitle style

Settings > Preferences sets the appearance, the app's language, startup, shortcuts and the proxy.
Settings > Subtitle style sets how the subtitles look, with a live preview of sample lines.

## Sub-features

- `pref-appearance` switches Auto, Light, Dark; the windows follow at once.
- `pref-language` switches the app's language.
- `pref-autostart` starts translating at launch.
- `pref-shortcuts` records the start/stop and picture shortcuts.
- `pref-proxy` turns the proxy on and sets its address.
- `style-look` background, text edge, alignment, font, sizes, order, colors.

## How to get to it (user POV)

- Settings > Preferences, Settings > Subtitle style (Settings from the panel's `Open Settings`).

## Driving it with tomoru-verify

Preconditions:

- `$V launch --onboarded`; `$V tray`; `$V press "Open Settings" Tomoru`.

- **Open Preferences.** Run `$V press Preferences Settings`. The tree shows the radio group
  `Appearance` with `Auto` (value 1), `Light`, `Dark`, the menu button `Language`, check boxes
  `Start translating when Tomoru opens`, `Open at login`, `Use a proxy`.
- **Dark.** Run `$V press Dark Settings AXRadioButton`. `Dark` has value 1 and `$V settings`
  shows `"Appearance": "dark"`; `$V shot prefs-dark Settings` shows the dark window.
- **Subtitle style.** Run `$V press "Subtitle style" Settings`. The tree shows the preview lines
  (`あ、ボスが出てきた！` / `Oh, here comes the boss!`), radio groups `Background` (`Box`,
  `Immersive`), `Text edge`, `Alignment`, `Order`, sliders `Original text size` (20) and
  `Translation size` (28), color buttons `Ice` … `Custom`.
- **Centered.** Run `$V press Center Settings AXRadioButton`. `$V settings` shows `"Align": 1`;
  `$V shot style-center Settings` shows the preview centered.

## Gotchas

- Never toggle `Open at login`: it registers this build as a login item of the user's account.
- `Start translating when Tomoru opens` only matters at the next launch, which a run does not do
  with the same home.
- The `Language` menu lists language names in their own script (日本語, 한국어); `pick` cannot
  type them. Launch with `--lang` instead to check another language.
- Recording a shortcut takes real key presses into the focused recorder and registers a global
  shortcut for this build while it runs.
