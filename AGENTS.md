# Little Orange Island

A 3D cat adventure game written in Go with NSGo. Read [ARCHITECTURE.md](ARCHITECTURE.md) before changing code.

## Principles

- Keep the canvas fallback playable for every feature; never make the GPU renderer required.
- The game's player-facing text is Simplified Chinese; code, comments and documents other than the README translation are English.
- Do not edit generated assets by hand; change the tool in `tools/` and regenerate.
- Add a regression test next to the affected code for gameplay changes, and include before and after captures for visual changes.

## Working with the user

- Confirm before changing the save format or the save key, since players would lose progress.
- Do not push to `gh-pages`; ask before publishing a Web build.

## Verification

Run the checks listed in the README [Development](README.md#development) section; they match CI.

## Documentation

- Update a document only when a fact its reader needs changes, and repair documents you touch.
- Write only what code and comments cannot show: purpose, boundaries and reasons.
- Avoid secondary labels and descriptions that restate a heading or value.
- Keep `README.md` and `docs/readme/README.zh-CN.md` equivalent.
- Record user-visible changes as one-sentence bullets (≤120 characters) in a kebab-case fragment under `changelog.d/`, never directly in `CHANGELOG.md`. At release time, rewrite `CHANGELOG.md` from the fragments.
- Do not keep roadmap files; track planned work in GitHub Issues.
- Keep documentation on the code branch.
