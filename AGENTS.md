# AGENTS.md: GoobKit

Briefing for coding agents (and humans who like a short version). `README.md` is the full account: what exists, what was checked, the decisions and the open questions. `template/README.md` covers the app template and the macOS menu bar panel. Read both before changing anything.

## What this repository is

GoobKit is the shared base of the Goob apps, a small set of desktop apps (a Touch Bar host, a music player, a phone link, a messages client) that share one look on macOS, Windows and Linux. **It is a library and a starting point, not an app**; nothing here is installed on its own.

- **Every desktop app builds on it.** The apps sit next to it in one parent folder, in a folder named exactly `GoobKit`, and use `"file:../GoobKit/ui"` (npm) and `replace goobkit/theme => ../GoobKit/go/theme` (Go). A change here reaches every app on its next build, so treat the public surface (component props, token names, exported helpers, Go APIs) as an interface.
- **The contracts live here.** `contracts/media-source.md` (how players publish what is playing, and how consumers find and trust them) and `contracts/theme.md` (one shared theme file for the whole suite) are the authority; the Go helpers in `go/` follow them. Change the contract document first, then the code, and keep them in step.

## Layout

| Path | What it is |
| --- | --- |
| `ui/` | `@goobkit/ui`: `tokens.css`, `base.css`, the Svelte 5 components, helpers, the suite palette generator and the Appearance pane. |
| `ui/src/lib/mcu/` | A vendored subset of Material Color Utilities (Apache-2.0, headers kept). One deliberate change, noted in its README. |
| `gallery/` | Every component in a light and a dark column (`npm run gallery`). |
| `template/` | The Wails v3 app template (Go + Svelte): sidebar, settings, tray icon, macOS menu bar panel. |
| `contracts/` | The media source and suite theme contracts. |
| `go/theme/`, `go/mediasource/` | Go helpers for the two contracts, each its own module. `go/theme/cmd/goobtheme` is a small CLI. |
| `contrib/matugen/` | A matugen template that writes the suite theme's `external.json`. |
| `android/` | Compose tokens (`GoobTokens.kt`); not compiled in this repository's checks. |
| `tools/icons/make.py` | Draws the apps' icons and tray marks (needs `rsvg-convert`). |
| `scripts/check.sh` | Every check in one command. |
| `scripts/setup.sh` | The suite's installer (`curl … \| sh`): asks which apps, installs build tools, runs each app's own `scripts/install.sh` in a temporary folder, cleans up. README, "Install the apps". |

## Build and test

Needs Node 20+, Go 1.26+, and for the template the Wails CLI (`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`).

```bash
npm install              # once, at the root: npm workspaces ui, gallery, template/frontend
scripts/check.sh         # npm test, go test in go/theme (plain and -tags goobdev), go/mediasource (-tags goobdev),
                         # go vet and go test in template/; --race adds the race detector
npm run gallery          # http://127.0.0.1:5180
cd template && wails3 build
```

- `go/mediasource` tests need `-tags goobdev` (they run unsigned with the same-user check only). A build without `goobdev` has no way to skip signature checks or to read `GOOB_CONFIG_DIR`; never ship a `goobdev` build.
- `npm test` also checks contrast for both themes, every accent and roughly 100,000 generated palette pairs, that the two dark-mode copies in `tokens.css` are identical, and that the Android colours match. If you change a token, run it.
- `go/theme/testdata/derived_vectors.json` is regenerated with `node go/theme/testdata/derived_js.mjs`; a test fails when it is out of date.

## Where things have been verified

Most work is checked on **macOS (Apple Silicon)**. The template and `go/theme` have also run on one Linux setup (Arch, Hyprland on Wayland, WebKitGTK 4.1, `-tags gtk3`). **Windows builds compile but have never been run**, and the Android file has not been compiled. If you can only check something on one system, say which, and don't describe the others as working. `README.md` ("What has been checked") and `template/README.md` ("Checked so far") list exactly what ran where.

## Settled design rules

These are decided; don't reopen them in a change, raise them in an issue instead.

- **One look on every platform.** No Liquid Glass, no per-platform theme, no `backdrop-filter`. The framed window (`AppWindow`) is the look every app uses.
- **Tokens only.** Colours, sizes, radii, spacing, type and motion come from `tokens.css`. No hard-coded colours or one-off sizes in components; if a value is missing, add a token and make `npm test` cover it.
- **One accent per app, read as `--accent`.** Icons are one colour (the text colour, the accent when selected), never a colour each. Lucide icons, 18 px in toolbars and rows, 14 to 15 px in fields and menus, stroke 2.
- **Actions are icon buttons with tooltips**, not rows of text; every icon-only control has a name (also its tooltip).
- **Every feature gets its own switch**, in the pane it belongs to. A stepper shows its value and unit beside the arrows.
- **Short explanations**: a line or two under a group, never a wall of text.
- **Nothing that wouldn't ship**: no debug wording, developer terms or test hooks in the UI.
- **Progress is a bar in one place**, not a stream of notifications.
- **Contrast is a test, not a guideline.** White on accent and danger fills at least 4.5:1, also hovered and pressed; switch tracks and slider fills at least 3:1. Hover and press make fills darker, never lighter.
- **Keyboard and accessibility**: every control reachable and usable from the keyboard, proper ARIA roles, Escape closes only the topmost layer (`onEscape` / `pushLayer`), reduced motion respected.
- **The suite theme is shared.** Apps read `theme.json` through `go/theme`; only `Service.Set` writes it, and the JavaScript has no `derived` code of its own. An app may tint itself locally (`setLocalSeed`) but never writes that to the file.

## Working rules

- **Keep changes inside this repository.** The apps that depend on GoobKit are separate repositories; a change that needs them to follow should say so in its description.
- **Edit documents in place.** A README says how things are now, not a history of changes. New quirks and limits go into "Quirks and limits".
- **Report honestly.** Say what you ran and on which system, and what you did not run. "Builds" is not "works". Don't claim screenshots, screen-reader checks or keyboard checks you didn't do.
- **No personal data in the repository**: no names, addresses, tokens, device or network names, message content or song lists, also not in screenshots, test data or commit messages.
- **Dependencies:** keep them few and pinned (`package-lock.json`, `go.sum`). Anything added must have a licence that allows redistribution; list it in `THIRD_PARTY.md`. Vendored code keeps its licence headers.
- **Template build assets:** the stock Wails icons in `template/build/` are placeholders an app replaces (see `THIRD_PARTY.md`).
