# First-run guide

On a first launch Tomoru opens the guide: the user picks the spoken and target languages, grants
system audio recording, chooses recognition and translation, tries it on a sample, and finishes.
Where the user stopped is saved, so the guide resumes after System Settings quits the app.

## Sub-features

- `guide-languages` chooses and swaps the spoken and target languages on the welcome step.
- `guide-permission` shows Allow, Continue (granted) or Open System Settings (denied).
- `guide-recognition` chooses Apple Speech, a local model or a cloud service.
- `guide-translation` chooses the cloud or a local model family (Index-Translate, Hy-MT2).
- `guide-resume` keeps the step in `GuideStep` across launches.
- `guide-try` translates a spoken sample for real (see live-subtitles).

## How to get to it (user POV)

- The first launch of Tomoru.
- `--guide` on the command line runs it again.

## Driving it with tomoru-verify

Preconditions:

- `$V launch` (no `--onboarded`); `$V tree Welcome` shows `Welcome to Tomoru`.

- **Spoken language.** Run `$V press "Spoken language" Welcome AXMenuButton` and `$V pick Korean`.
  `$V settings` shows `"Src": "ko"`.
- **Target language.** Run `$V press "Translate into" Welcome AXMenuButton` and `$V pick Chinese`.
  `$V settings` shows `"Tgt": "zh"`.
- **Swap.** Run `$V press "Swap languages" Welcome`. `Src` and `Tgt` trade places in `$V settings`.
- **Permission step.** Run `$V press Continue Welcome`. The tree shows `Let Tomoru hear your
  computer` and a button: `Continue` if the build already has the permission, else `Allow`.
- **Recognition step.** Run `$V press Continue Welcome` (only when it is `Continue`). The tree
  shows `Speech recognition` with radio buttons `Apple Speech` (value 1), `SenseVoice`,
  `Qwen3-ASR`, a family a row, its size in the line under it; `$V settings` shows `"GuideStep": 2`, `"ASR": "apple"`.
- **Translation step.** Run `$V press Continue Welcome`. The tree shows `Translation` with
  `Index-Translate 35B` chosen (value 1); `GuideStep` is 3.
- **Resume.** `$V stop` loses the home, so resume is checked within one run: `$V press Back
  Welcome` and `$V press Continue Welcome` move `GuideStep` back and forth.
- **Proof.** `$V shot guide-translation Welcome`, plus the `settings` lines above.

## Gotchas

- `Allow` on the permission step triggers macOS's permission dialog; do not press it without the
  user.
- Continuing from the translation step enters Try it, which starts translating and speaks a sample
  aloud. Stop before it unless the user agreed.
- Choosing `SenseVoice`, `Qwen3-ASR`, `Index-Translate` or `Hy-MT2` starts a model
  download (hundreds of MB to GB) into the run's home, deleted on `stop`.
- Language codes in `settings.json` are BCP 47 (`zh`, `ja`, `ko`, `en`), not menu names.
