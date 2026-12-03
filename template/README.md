# GoobKit app template

The starting point for every Goob desktop app: a [Wails v3](https://v3.wails.io) project (Go + Svelte 5) that opens an empty GoobKit window with a sidebar and a settings pane, a tray icon, and on macOS a menu bar panel drawn with the same web UI.

## What's in it

| File | What it does |
| --- | --- |
| `main.go` | The app, the main window (hidden title bar on macOS, the traffic lights over the sidebar), single instance (opening the app again brings its window forward), `--hidden` to start in the tray. |
| `tray.go` | The tray / menu bar icon and its menu. On macOS: the menu bar panel. |
| `settings.go` | Settings as one JSON file in the user's config folder, owner-only, written atomically; every change is broadcast to all windows. Launch at login. |
| `frontend/src/main.js` | Loads the GoobKit CSS, sets the app's accent, and mounts the window (`/`) or the panel (`/#panel`). |
| `frontend/src/App.svelte` | The main window: sidebar of panes, Cmd/Ctrl+, opens the settings. |
| `frontend/src/panes/` | `Home` (empty: the app's content goes here) and `General` (theme, tray icon, open at login). |
| `frontend/src/Panel.svelte` | The macOS menu bar panel. |
| `frontend/src/lib/settings.svelte.js` | The settings as a reactive object shared by both windows; the defaults live here. |
| `build/` | Wails' build and packaging scripts for the three systems; `build/tray/` holds the placeholder tray icons. |

## The menu bar panel (macOS)

The panel is a frameless window of class **NSPanel**, non-activating, attached to the tray icon:

- **Opens at once:** the panel is created hidden when the app starts and stays loaded, so a click only moves the window and orders it front. Measured from the click to the first painted frame: 55 to 105 ms.
- **Closes on click-away** (`HideOnFocusLost`), on a second click on the icon, and on Escape.
- **Keyboard focus without stealing the app:** being non-activating, it becomes the key window while the app you were in stays frontmost (as Spotlight does). The page focuses its search field each time it opens (the `panel:shown` event).
- **Escape** is handled by the page, not by Wails' `HideOnEscape`, which would act before the page sees the key. GoobKit's layer stack (`onEscape` in `@goobkit/ui`) closes an open menu or dialog first, clears a search field that has text, and hides the panel only when nothing else is open.
- Rounded corners (12 pt) and the shadow are native; the page draws the content.

Windows and Linux have no panel: a click on the tray icon shows the main window, and the menu has Open and Quit.

## Starting a new app from it

1. Copy this folder to `~/projects/goobeco/<App>/` (without `bin/`, `frontend/node_modules`, `frontend/dist` and `frontend/bindings`).
2. In `main.go` set `appName`, `appID` (reverse-DNS) and `appSettings` (the settings folder name). In `build/config.yml` set the same names under `info`, then run `wails3 task common:update:build-assets`. In `Taskfile.yml` set `APP_NAME`.
3. In `frontend/src/main.js` set the accent (`setAccent('teal')`, …).
4. In `frontend/package.json` point `@goobkit/ui` at GoobKit: `"file:../../GoobKit/ui"` from an app folder next to GoobKit.
5. Replace `build/tray/` and `build/appicon.png` with the app's icons. The macOS tray icon is a template image: black on transparent, 36×36 px for 18 pt.
6. Put the app's content in `panes/Home.svelte`, add panes to the list in `App.svelte`, and give every feature its own switch in the pane it belongs to.

## Building

Needs Go 1.26 or newer, Node 20 or newer and the Wails CLI: `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`.

```bash
npm install            # once, in the GoobKit root (npm workspaces)
cd template
wails3 build           # → bin/goobkit-template (macOS, Windows; Linux needs the packages below)
wails3 package         # → bin/goobkit-template.app on macOS; installer / AppImage on the others
wails3 dev             # live-reloading app
```

Linux needs GTK 3 and WebKitGTK 4.1 headers (`libgtk-3-dev libwebkit2gtk-4.1-dev` on Debian/Ubuntu, `webkit2gtk-4.1` on Arch). The Go bindings for the frontend (`frontend/bindings/`) are generated during the build and not kept in git.

## Checked so far

- **macOS (27.2, Apple Silicon):** built, packaged as `.app` and run. Driven with real mouse clicks and key presses: the panel opens under the icon, takes typing while another app stays frontmost, filters, follows ↑/↓ and Enter, closes on click-away, on a second click and on Escape (after Escape has cleared the search text). The theme switch changes both windows. Turning the tray icon off hides it, after which closing the window quits. Turning it on makes closing the window hide it instead. A second launch brings the first copy's window back and exits. Open at login writes a LaunchAgent with `--hidden` and removes it again when switched off (bare binary).
- **Windows:** the Go code cross-compiles for windows/amd64. **Not run.**
- **Linux:** the Go code type-checks for linux/amd64. **Not built** (needs the GTK headers) **and not run.**

## Known limits

- **Open at login, bundled app on macOS 13+:** Wails registers it with SMAppService, which can't pass arguments, so at login the app opens with its window instead of only in the menu bar. The bare binary uses a LaunchAgent, which does pass `--hidden`. Not fixed yet.
- **GNOME** shows tray icons only with the AppIndicator extension (as with GoobMessages today).
- **Linux focus-follows-mouse:** Wails skips hide-on-focus-lost there. It doesn't matter today, since Linux has no panel.
