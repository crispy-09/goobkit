# Third-party software and assets

GoobKit itself is under the MIT licence (`LICENSE`). This file lists what it depends on directly, what it carries inside the repository, and under which licence each comes. Licences are as declared by the packages themselves (their `package.json` `license` field and the licence file shipped in the package or module); transitive dependencies are not listed, `package-lock.json` and the `go.sum` files pin them.

## npm packages (direct dependencies of `ui/`, `gallery/`, `template/frontend/`)

| Package | Version | Licence | Used for | Ends up in a built app |
| --- | --- | --- | --- | --- |
| [`svelte`](https://github.com/sveltejs/svelte) | 5.60.0 | MIT (`LICENSE.md`) | Component framework | Yes (its runtime) |
| [`@lucide/svelte`](https://github.com/lucide-icons/lucide) | 1.86.0 | ISC (`LICENSE`) | Icons | Yes (only the icons imported) |
| [`@wailsio/runtime`](https://github.com/wailsapp/wails) | 3.1.0 | MIT (declared in `package.json`; the package ships no licence file, the Wails repository's `LICENSE` is MIT) | The template's bridge to Go | Yes (template) |
| [`vite`](https://github.com/vitejs/vite) | 8.4.1 | MIT (`LICENSE.md`) | Build tool | No |
| [`@sveltejs/vite-plugin-svelte`](https://github.com/sveltejs/vite-plugin-svelte) | 7.3.2 | MIT (`LICENSE`) | Build tool | No |

## Go modules

| Module | Version | Licence | Used by |
| --- | --- | --- | --- |
| [`github.com/wailsapp/wails/v3`](https://github.com/wailsapp/wails) | v3.1.0 | MIT | `template/` |
| [`github.com/godbus/dbus/v5`](https://github.com/godbus/dbus) | v5.2.2 | BSD-2-Clause | `template/` (Linux tray host), `go/theme` (Linux portal) |
| [`github.com/fsnotify/fsnotify`](https://github.com/fsnotify/fsnotify) | v1.10.1 | BSD-3-Clause | `go/theme`, `template/` |
| [`golang.org/x/sys`](https://cs.opensource.google/go/x/sys) | v0.48.0 | BSD-3-Clause | `go/theme`, `go/mediasource`, `template/` |
| [`golang.org/x/term`](https://cs.opensource.google/go/x/term) | v0.46.0 | BSD-3-Clause | `template/` (through Wails) |
| [`github.com/coder/websocket`](https://github.com/coder/websocket) | v1.8.14 | ISC | `template/` (through Wails) |
| [`github.com/ebitengine/purego`](https://github.com/ebitengine/purego) | v0.11.1 | Apache-2.0 | `template/` (through Wails) |
| [`github.com/go-ole/go-ole`](https://github.com/go-ole/go-ole) | v1.3.0 | MIT | `template/` (through Wails, Windows) |

The last four are listed as indirect in `template/go.mod`; they are compiled into the template app, so they are listed here. Licences were read from each module's licence file in the Go module cache.

## Vendored code

- **Material Color Utilities** (Google LLC), version 0.4.0, Apache-2.0: a subset copied into `ui/src/lib/mcu/` with `LICENSE` beside it and each file's licence header kept; one change (a fixed-seed generator in `quantize/quantizer_wsmeans.js`), described in `ui/src/lib/mcu/README.md`. `go/theme/mcu_*.go` are Go ports of the same files and say so in their headers. **An app that bundles `@goobkit/ui` ships part of this code**; minifiers usually drop the licence comments, so an app that is distributed should include the Apache-2.0 licence and the copyright line in its own notices.

## Fonts

None are bundled. `tokens.css` names system fonts only (`system-ui`, `-apple-system`, Segoe UI, Cantarell, Inter, Ubuntu, Roboto and monospace equivalents), which are used if the system has them.

## Images and other assets

| Path | Origin | Licence / note |
| --- | --- | --- |
| `template/build/appicon.png`, `template/build/appicon.icon/` (incl. `Assets/wails_icon_vector.svg`), `template/build/darwin/dmg-background.png`, `template/build/darwin/dmg-file-icon.png`, `template/build/darwin/dmg-file-icon.icns` | Byte-identical to Wails v3.1.0's stock build assets (`internal/commands/build_assets/` in the Wails module) | Distributed with Wails under its MIT licence. They show the **Wails logo and "W" mark**; the MIT licence covers the files, not the right to use Wails' name or logo as your own app's identity. They are placeholders: every app replaces them (`template/README.md`, step 6). |
| `template/build/darwin/icons.icns`, `template/build/windows/icon.ico` | Generated from the stock `appicon.png` (the same "W" mark) | As above: placeholders to replace. |
| `template/build/**/*.plist`, `*.nsi`, `*.nsh`, `*.yml`, `*.xml`, `nfpm` scripts, `wails.exe.manifest` | Wails v3's generated build files, edited for GoobKit | MIT (Wails). |
| `template/build/tray/` | GoobKit's own placeholder mark | MIT (this repository). |
| `docs/screenshots/` | Screenshots of GoobKit's own gallery and template with made-up content | MIT (this repository). |
| `tools/icons/make.py` output | Drawn by GoobKit's own script | MIT (this repository). |

## Not determined

Nothing above is unknown. If you add a dependency or an asset, add it here with the licence its package declares, or "unknown" until you have found it.
