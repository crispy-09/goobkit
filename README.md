# GoobKit

The shared design system for the Goob apps: one set of colours, type and components, and an app template, so every desktop app looks and behaves the same on macOS, Windows and Linux.

**Status: not started.** This is the plan.

## What it is

- **Tokens:** colours (light and dark), type scale, spacing, radii, shadows, motion. One CSS file of custom properties, plus the same values as a short sheet for the Android apps (Jetpack Compose) so the phone apps match.
- **Components (Svelte):** window frame with sidebar and content, list rows, buttons (text, icon, round action), switches, pickers, steppers, text fields, search field, progress bar, toast/notice line, settings panes with groups and footers, dialogs, context menus, media transport controls.
- **App template:** a Wails project that opens an empty GoobKit window on all three systems, with the build scripts, tray/menu bar icon, single-instance handling, settings storage and autostart already wired, so a new app starts by copying it.
- **Shared contracts:** what the apps agree on besides looks. The first is the **media source** contract (described in the root README): its written definition, and small helper libraries for speaking it, in Go for the apps and in Swift for GoobBar. GoobKit is therefore the ecosystem's shared kit, not only its stylesheet; the contract part has no UI and can be used without the rest.
- **Guidelines:** short written rules the apps have settled on (below).

## Starting material

Goob Messages for Linux/Windows already has most of the pieces, in `the legacy Goob Message checkout/desktop`:

- `frontend/` is Svelte 5 with Vite; `frontend/src/style.css` holds the colour variables (`--blue`, `--bg`, `--sidebar`, `--text`, …); `frontend/src/components/` the views; `frontend/src/lib/theme.js` the theme switch.
- Wails v2 (Go 1.26) for the window, tray, notifications and file dialogs. Linux needs WebKitGTK 4.1 (`wails build -tags webkit2_41`); Windows uses WebView2.
- Its `README.md` and `../AGENTS.md` describe the conventions (no `{@html}`, untrusted URLs through one checker, notifications through one planner).

The Mac apps' SwiftUI settings (GoobLink's `mac/Sources/GoobLink/SettingsView.swift`) show the layout the user likes: a sidebar of panes with coloured icons, grouped rows, a line or two of explanation under a group.

## Design rules already settled with the user

- One look on every platform. No Liquid Glass, no per-platform theme.
- Actions are **icon buttons with tooltips**, not rows of text; round buttons for quick actions.
- **Every feature has its own switch**, in the pane it belongs to. A value that goes with a stepper is shown beside the arrows.
- Explanations are short: a line or two under a group, never a wall of text.
- Nothing that wouldn't ship: no debug wording, no developer terms in the UI.
- Progress is a bar in one place, not a stream of notifications.

## First milestone

1. Pull the tokens out of the GoobMessages desktop stylesheet into `tokens.css`, light and dark, and write the Android sheet from the same values.
2. Build the component set as a Svelte package with a gallery page showing every component in both themes.
3. The app template: an empty window with sidebar, a settings pane and a tray icon, building and running on macOS, Windows and Linux.
   It includes a **menu bar panel on the Mac drawn with the web UI**: GoobLink's main surface is one, and the user wants it on the shared UI if it can be done well. This is the thing to prove early; if a web view in a popover can't be made to feel right (opening instantly, closing on click-away, keyboard focus), the fallback is a thin native shell that holds the web view.
4. Check the gallery and the template on all three systems (the user has a Mac; Windows and Linux need a machine or VM).
5. Write the media source contract down (messages, fields, how a source is found and trusted). The helper libraries can wait until GoobBar or GoobMusic needs them, but the definition should exist before either starts.

## Open questions

- **Packaging:** an npm package the apps depend on, a git submodule, or files copied from the template? A package is cleanest once there are several apps.
- **Wails v2 or v3?** GoobMessages desktop is on v2. v3 brings multiple windows and better tray support, which the menu bar panel probably needs; check its state before choosing.
- **Icons:** which icon set replaces SF Symbols off the Mac?
- **Accent colour:** GoobMessages is blue, GoobLink teal. One accent for all, or one per app within a shared palette?
- **Accessibility and keyboard:** minimums to hold every component to.
