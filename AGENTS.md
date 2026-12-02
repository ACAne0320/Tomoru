# Development Rules

Read [architecture](docs/architecture.md) and [development](docs/development.md) first: they say where code goes and how it is checked.

## Style

- Keep answers and docs short, plain and direct; no filler, no emojis.
- Write code like the code around it: its naming and idioms.
- Code carries no comments: say it with names and types, record a decision in `docs/adr/`, and file an issue for a workaround; `app/comments.txt` only goes down.
- Do what was asked; mention a possible extension in one line instead of building it.

## Product

- It works out of the box: pick a default that works and measure it, rather than adding a setting.
- Every platform works the same way: when one can't, fix that at its cause instead of giving it another path.
- Data goes only to the engine the user chose; when it fails, say why instead of falling back to another service.

## Code

- The code is the truth: when behavior changes, update every doc, README line, UI string and site text that describes it.
- Remove what nothing uses (functions, fields, constants, UI strings); helpers only tests use go in `_test.go` files.
- Platform differences stay at the edges (engines, `capture`, `shell`); domain code may read a platform fact (what the system has, where files go) but never behaves differently by platform.
- A protocol change updates `protocol/fixtures.json`, all four implementations and `docs/engine-protocol.md` together.

## Text

- Documents come in pairs, `name.md` and `name_zh.md`; change both. `app/CHANGELOG.md` is English only.
- A change users notice adds its item under `## Unreleased` in `app/CHANGELOG.md`, in the same pull request, as [release](docs/release.md) step 2 describes.
- New UI text goes into all five catalogs in `app/locales/`, then run `go tool mygo generate` in `app/`.
- User-facing copy: plain and short, no over-explaining, real anime or game examples, no list of models.
- Keep `README.md` and `README_zh.md` short and user-facing; put platform quirks, privacy details and build steps in `docs/` instead of expanding the README.

## Checks

- After code changes (not docs), run `scripts/check.sh` and the tests of what you changed; `scripts/test.sh` runs them all. Releases build packages; checks and tests never do.
- Tests must pass in any time zone.
- Look at UI changes on screen as users see them: the subtitle overlay with another app in front.
- Test on the platform you develop on and say in the PR which platforms are left; before a release, test what changed since the last one on the others.
- A change to one platform's own code (engines, `capture`, `shell`) is tested on that platform before it merges.
- Benchmark routine changes on the quick set (one case per language, `-max 120`); run the full set only for a new model or a large performance change.
- When acting on review findings, fix what affects users and say which ones you left as over-defensive.

## Git

- Never commit or push unless asked.
- Commit messages follow [Conventional Commits](https://www.conventionalcommits.org): `type(scope): summary` in English, scope a package or directory (`asr`, `ui/settings`, `engine/windows`, `site`), body saying why.
- Organize a commit message by intention groups: one group per thing the change sets out to do, not one per file.
- Never commit secrets, API keys or recordings of copyrighted media.
- Issue titles start with `[Bug]` or `[Feature]`; issues we open are in English, users write in theirs.
- When opening an issue or pull request with AI assistance, append a short disclosure line at the end of the body naming the model and harness used (for example, `AI disclosure: <Model> via <Harness>`).
- Merge pull requests by squashing (`gh pr merge --squash`), with the PR's title, so `main` gets one commit for each.
