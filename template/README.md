# GoobKit app template

The starting point for every Goob desktop app: a [Wails v3](https://v3.wails.io) project (Go + Svelte 5) that opens an empty GoobKit window with a sidebar and a settings pane, a tray icon, and on macOS a menu bar panel drawn with the same web UI.

## What's in it

| File | What it does |
| --- | --- |
| `main.go` | The app, the main window (hidden title bar on macOS, the traffic lights over the sidebar), single instance (opening the app again brings its window forward), `--hidden` to start in the tray. |
| `tray.go` | The tray / menu bar icon and its menu. On macOS: the menu bar panel. |
| `dock_darwin.go`, `dock_other.go` | macOS: the Dock icon's switch (General › *Show in the Dock*, on by default). Off, the app lives in the menu bar and is in the Dock only while its window is open; without the menu bar icon the Dock icon stays. |
| `trayhost_*.go` | Whether the desktop shows tray icons at all (Linux: a StatusNotifierWatcher on the session bus). |
| `main.go` (suite theme) | `theme.NewService` from GoobKit's `go/theme`, bound to the frontend, emitting `goob:theme` to every window when the shared theme file changes (`../contracts/theme.md`). |
| `settings.go` | Settings as one JSON file in the user's config folder, owner-only, written atomically; every change is broadcast to all windows. Launch at login. |
| `frontend/src/main.js` | Loads the GoobKit CSS, follows the suite theme (`followSuiteTheme`, with the app's own accent), and mounts the window (`/`) or the panel (`/#panel`). |
| `frontend/src/App.svelte` | The main window, GoobKit's framed `AppWindow`: the sidebar of panes on the frame, the chosen pane in the card; Cmd/Ctrl+, opens the settings. GoobKit's `AppearancePane` is one of the settings panes. An app with a top bar, a side panel or a bottom bar adds AppWindow's `toolbar`, `panel` and `bottom` snippets (GoobKit's README, "The framed window"). |
| `frontend/src/panes/` | `Home` (empty: the app's content goes here) and `General` (tray icon, open at login). |
| `frontend/src/Panel.svelte` | The macOS menu bar panel. |
| `frontend/src/lib/settings.svelte.js` | The settings as a reactive object shared by both windows; the defaults live here. |
| `build/` | Wails' build and packaging scripts for the three systems (native builds only; see "Building"); `build/tray/` holds the placeholder tray icons. |

## The suite theme

Light or dark and the colour are not the app's own settings: they live in the shared theme file every Goob app reads (`../contracts/theme.md`; adoption lines in GoobKit's README, "Adopting the suite theme"). The template's Appearance pane changes it, and a change made in another Goob app, by `goobtheme set …`, or by matugen shows here at once, in both windows.

- **Go:** `theme.NewService(theme.Options{OnChange: …})` in `main.go`, bound as a Wails service (`Get`, `Set`), emitting `goob:theme`. It also finds the colour of the desktop picture or the system accent when that is the source, and writes it for the other apps.
- **Frontend:** `followSuiteTheme(...)` in `main.js` before mounting; `<AppearancePane />` as a settings pane.
- **Development:** in a build with the `goobdev` tag (`wails3 build DEV=true EXTRA_TAGS=goobdev`), `GOOB_CONFIG_DIR=/some/folder` in the environment points the app at a scratch theme folder instead of the shared one, so two copies can be tried against each other without touching the real file. Builds without the tag (every build you ship: never ship one with `goobdev`) ignore it. GoobKit's `go/theme/cmd/goobtheme` reads and changes a theme file from the terminal (`goobtheme get`, `goobtheme set source=custom custom=#c2185b`, `goobtheme watch`); build it with `go build -tags goobdev` for it to follow `GOOB_CONFIG_DIR` too.
- **Unsigned builds on macOS** (`wails3 build` signs ad hoc) can't use the App Group container; they share `~/Library/Application Support/Goob/config/` among themselves instead. Team-signed builds with the App Group entitlement use the container.

## The menu bar panel (macOS)

The panel is a frameless window of class **NSPanel**, non-activating, attached to the tray icon:

- **Opens at once:** the panel is created hidden when the app starts and stays loaded, so a click only moves the window and orders it front. Measured from the click to the first painted frame: 55 to 105 ms.
- **Closes on click-away** (`HideOnFocusLost`), on a second click on the icon, and on Escape.
- **Keyboard focus without stealing the app:** being non-activating, it becomes the key window while the app you were in stays frontmost (as Spotlight does). The page focuses its search field each time it opens (the `panel:shown` event).
- **Escape** is handled by the page, not by Wails' `HideOnEscape`, which would act before the page sees the key. GoobKit's layer stack (`onEscape` in `@goobkit/ui`) closes an open menu or dialog first, clears a search field that has text, and hides the panel only when nothing else is open.
- Rounded corners (12 pt) and the shadow are native; the page draws the content: the frame's colour (`--frame`) as its one surface, with the card's thin outline (`--card-border`) along the corners, and no card inside it.

Windows and Linux have no panel: a click on the tray icon shows the main window, and the menu has Open and Quit. On Linux the item is a StatusNotifierItem named after the app (`SetLabel(appName)`; Wails would call it "Wails").

## Starting a new app from it

1. Copy this folder to `<App>/` next to GoobKit (the same parent folder; without `bin/`, `frontend/node_modules`, `frontend/dist`, `frontend/bindings` and `build/darwin/Assets.car`).
2. In `main.go` set `appName`, `appID` (reverse-DNS) and `appSettings` (the settings folder name). In `build/config.yml` set the same names under `info`, and in `Taskfile.yml` set `APP_NAME`. Then run `wails3 task update:build-assets` (not `common:update:build-assets`): it regenerates the plists, Windows files and Linux package files from `config.yml`, then puts back what Wails' generator gets wrong for a Goob app: it would set the Linux package's maintainer from git, add Wails' homepage, and add iOS and Android projects.
3. To rename the Go module (`goobkit/template` in `go.mod`), also change the import in `frontend/src/lib/settings.svelte.js`: the bindings are generated under `frontend/bindings/<module path>/`, so `../../bindings/goobkit/template/index.js` stops resolving and the frontend build fails.
4. In `frontend/src/main.js` set the app's own accent in `followSuiteTheme({ accent: 'teal', … })`. It is used when the user picks "Each app's own" colour, and when no colour can be found. In `go.mod`, the `replace goobkit/theme => ../go/theme` line becomes `../GoobKit/go/theme` from an app folder next to GoobKit.
5. In `frontend/package.json` point `@goobkit/ui` at GoobKit: `"file:../../GoobKit/ui"` from an app folder next to GoobKit. Nothing has to be installed in GoobKit: `vite.config.js` resolves `@goobkit/ui`'s own imports (Svelte, Lucide) from the app's `node_modules` (`resolve.preserveSymlinks`), so keep `svelte` and `@lucide/svelte` in the app's dependencies. `wails3 build` runs `npm install` in `frontend/` itself.
6. Replace `build/tray/` and `build/appicon.png` (and `build/appicon.icon`) with the app's icons. The macOS tray icon is a template image: black on transparent, 36×36 px for 18 pt.
7. Check `build/linux/nfpm/nfpm.yaml`: `name` and `description` come from step 2; the package contents and `depends` are up to the app. The maintainer is `MAINTAINER` in `Taskfile.yml`, the project's noreply address.
8. Put the app's content in `panes/Home.svelte`, add panes to the list in `App.svelte`, and give every feature its own switch in the pane it belongs to.

## Building

Needs Go 1.26 or newer, Node 20 or newer and the Wails CLI: `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`.

```bash
npm install            # once, in the GoobKit root (npm workspaces)
cd template
wails3 build           # → bin/goobkit-template (macOS, Windows; Linux needs the packages below)
wails3 package         # → bin/goobkit-template.app on macOS; installer / AppImage on the others
wails3 dev             # live-reloading app
```

**What the build downloads.** Go modules and npm packages, pinned by `go.sum` and the lockfile. On Linux, `wails3 package` makes an AppImage with linuxdeploy: the task puts a pinned release (`LINUXDEPLOY_VERSION` in `build/linux/Taskfile.yml`) in Wails' build folder and checks its SHA-256 before Wails would fetch linuxdeploy's moving "continuous" build itself; a file that doesn't match stops the package. Nothing else is fetched: Wails' stock Docker cross-compiling image (which downloaded a macOS SDK from a third-party repository with no checksum), its server-mode Dockerfile, its AppImage script and its Puppertino CSS download were removed, so each system's app is built on that system (the Windows build, without cgo, also cross-compiles from any system with plain Go).

`build/darwin/Assets.car` (the macOS icon from `build/appicon.icon`) is made by every macOS build and not kept in git: Xcode's `actool` writes a slightly different file each time. It needs the Xcode command line tools; without them the app uses `icons.icns`.

Linux needs GTK 4 and WebKitGTK 6.0, which Wails v3.1 uses by default (`libgtk-4-dev libwebkitgtk-6.0-dev` on Debian 13 / Ubuntu 24.04 and newer, `gtk4 webkitgtk-6.0` on Arch); the Linux packages depend on the same. The older GTK 3 / WebKitGTK 4.1 stack (what GoobMessages uses today) needs `-tags gtk3` and the commented `depends` in `nfpm.yaml`. The Go bindings for the frontend (`frontend/bindings/`) are generated during the build and not kept in git.

On Arch with the GTK 3 stack (the one that was run): `pacman -S go nodejs npm gcc pkgconf gtk3 webkit2gtk-4.1`. The Wails CLI itself links WebKitGTK, so without `webkitgtk-6.0` it has to be installed with the tag too, then every build passes it:

```bash
go install -tags gtk3 github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
wails3 build EXTRA_TAGS=gtk3                   # → bin/goobkit-template
wails3 build DEV=true EXTRA_TAGS=gtk3          # development build: the web inspector is on
```

A development build can be driven from outside through WebKitGTK's remote inspector: start it with `WEBKIT_INSPECTOR_HTTP_SERVER=127.0.0.1:<port>`; the page is then at `ws://127.0.0.1:<port>/socket/1/1/WebPage` (WebKit's inspector protocol, `Target.sendMessageToTarget` around `Runtime.evaluate`).

## Checked so far

- **Framed window (macOS):** built with `go build -tags production` to a scratch folder and run with `GOOB_CONFIG_DIR` pointing at a scratch theme folder (the same run today needs `goobdev` added to the tags, since only such builds read `GOOB_CONFIG_DIR`): Home and General drawn as frame and card, the traffic lights over the sidebar, General's groups reading as boxes in light and dark (a tinted palette from a custom colour), a click on a sidebar item. The menu bar panel's page was rendered in WebKit outside the app (dark); the panel was not opened from its icon this time.

- **Starting a new app:** a clean copy of GoobKit (tracked files only, no `npm install`) and a copy of this folder next to it, following the steps above, in a scratch folder: `wails3 build` succeeded and the app opened its window. After renaming the app in `config.yml` and `Taskfile.yml`, `wails3 task update:build-assets` (run with a made-up git identity in the environment) left `nfpm.yaml` with the new name and description, the Goob maintainer, no homepage and the GTK 4 / WebKitGTK 6.0 dependencies, and no `build/ios`; the plain `common:update:build-assets` put back the git identity, Wails' homepage and `build/ios`. Before the Vite setting in step 4 the build failed, unable to find `@lucide/svelte` from GoobKit's files.
- **macOS (27.2, Apple Silicon):** built, packaged as `.app` and run. Driven with real mouse clicks and key presses: the panel opens under the icon, takes typing while another app stays frontmost, filters, follows ↑/↓ and Enter, closes on click-away, on a second click and on Escape (after Escape has cleared the search text). The theme switch changes both windows. Turning the tray icon off hides it, after which closing the window quits. Turning it on makes closing the window hide it instead. A second launch brings the first copy's window back and exits. Open at login writes a LaunchAgent with `--hidden` and removes it again when switched off (bare binary). Clicking a settings row's title operates its control (a Segmented moves to the next option). The panel reopens with the first row selected, the search empty and the caret in it. The search field's clear button shows its tooltip. `go test` checks that quick settings changes leave the file in step with memory (it fails without the ordering fix). Skipping a window's own `settings:changed` echo is built but **not checked in the running app** (the screen locked before that test).
- **Suite theme (macOS):** built with `go/theme` and run against a scratch folder (`GOOB_CONFIG_DIR`, which now needs a `goobdev` build) next to `goobtheme watch`: the app found its wallpaper's colour and wrote it, colour changes made from the terminal showed in its window in 37 to 52 ms, and a click on a colour swatch reached the watcher. The Appearance pane was opened and used with real clicks. Figures in GoobKit's README.
- **Windows:** the Go code cross-compiles for windows/amd64. **Not run.**
- **Linux** (Arch, Hyprland 0.57 on Wayland, GTK 3.24 / WebKitGTK 4.1 2.54, `-tags gtk3`; on a headless output, on a private D-Bus bus with a stand-in tray host and desktop portal, the page driven through the remote inspector, results looked at in screenshots): production and development builds both built and ran. The window opened as a native Wayland window with the sidebar flush at the top; Home, General and Appearance looked right in light, dark and with a matugen palette. The tray item registered as "GoobKit Template" with a 32 px icon; its Activate showed the window, its menu's Open showed it and Quit quit. Closing the window (the compositor's close) hid it with the tray on and quit with the tray switched off, or with no tray host on the bus at all. `--hidden` started with no window. A second launch brought the first copy's window back and exited. Open at login wrote `$XDG_CONFIG_HOME/autostart/goobkit-template.desktop` (`Exec=… --hidden`) and removed it. Suite theme: see GoobKit's README. **Not checked on Linux:** the GTK 4 build, GNOME and KDE, a real panel's tray, real clicks and keys, window dragging by the sidebar's top strip, scaling above 1.

## Known limits

- **Open at login, bundled app on macOS 13+:** Wails registers it with SMAppService, which can't pass arguments, so at login the app opens with its window instead of only in the menu bar. The bare binary uses a LaunchAgent, which does pass `--hidden`. Not fixed yet.
- **GNOME** shows tray icons only with the AppIndicator extension (as with GoobMessages today). Without any tray host (a desktop with no tray, a bar without one) Wails logs `systray error: failed to register` and the app has no icon; `trayhost_linux.go` notices this, so closing the window quits rather than leaving the app running out of reach. A tray host started later isn't followed by that check until the next close.
- **Linux, the tray switch:** Wails 3.1.0's `Show` and `Hide` do nothing on Linux, so turning *Show in the tray* off while the app runs leaves the icon there until the app quits, and the icon is shown at start even when the switch is off. Closing the window still follows the switch (quits when it is off). Fixing it needs either a Wails version that implements them or creating the tray only while the switch is on (Wails can't remove an item once it is on the bus: its `Destroy` keeps the D-Bus name).
- **Linux, window frame:** Wails draws no title bar of its own. Hyprland (and other tiling compositors) draw none either, so there are no window buttons; the compositor's own keys close and move the window. On GNOME, GTK 3 draws its own title bar above the page (not checked).
- **Linux, open at login** writes an XDG autostart entry. Desktops that start those (GNOME, KDE, systemd sessions with `xdg-autostart-generator`) open it at login; plain Hyprland doesn't run autostart entries unless the user's setup does (`exec-once` with `dex`, uwsm).
- **Linux focus-follows-mouse:** Wails skips hide-on-focus-lost there. It doesn't matter today, since Linux has no panel.
