# GoobKit

The shared design system for the Goob apps: one set of colours, type and components, and an app template, so every desktop app looks and behaves the same on macOS, Windows and Linux. It also holds the ecosystem's shared contracts.

**Status:** first milestone steps 1, 2, 3 and 5 are done and were run on macOS. Step 4 (checking on Windows and Linux) hasn't been done: the Windows build compiles but hasn't been run, and Linux hasn't been built. Details under "What has been checked".

![The gallery: every component, light and dark](docs/screenshots/gallery.png)

## What's here

| Folder | What it is |
| --- | --- |
| `ui/` | **`@goobkit/ui`**, the npm package: `tokens.css`, `base.css`, the Svelte 5 components, and small helpers (tooltips, Escape handling, list keys, theme). |
| `gallery/` | A page showing every component in a light and a dark column, with an accent switcher. |
| `template/` | The **app template**: a Wails v3 app with a sidebar, a settings pane, a tray icon and, on macOS, a menu bar panel drawn with the web UI. Its own [README](template/README.md) says how to start an app from it. |
| `android/GoobTokens.kt` | The same tokens for the Android apps (Jetpack Compose). |
| `contracts/media-source.md` | The **media source contract**: messages, fields, and how a source is found and trusted. |
| `docs/screenshots/` | Screenshots of the gallery and the template, taken on macOS. |

The root `package.json` makes `ui`, `gallery` and `template/frontend` one npm workspace: `npm install` once at the root.

```bash
npm install
npm run gallery        # the gallery at http://127.0.0.1:5180
npm test               # helper tests, and tokens.css vs. the Android sheet
cd template && wails3 build   # the template app (see template/README.md)
```

## Decisions

- **Wails v3** (v3.1.0). v3 is stable now (3.0.0, then 3.1.0). Its NSPanel window class, tray-attached windows and built-in single instance and autostart are what the menu bar panel and the template need; v2 has none of them.
- **An npm package**, `@goobkit/ui`. Each app depends on it with `"file:../GoobKit/ui"` (the apps sit next to GoobKit under `~/projects/goobeco/`), or later a git URL. It's the usual way to share Svelte components, and one version is fixed per app in its lockfile.
- **Lucide** for icons (`@lucide/svelte`, ISC licence): line icons close in spirit to SF Symbols, a full Svelte 5 package, and only the icons an app imports are bundled. Sizes: 18 px in toolbars and rows, 14 to 15 px in fields and menus, stroke 2. Apps depend on `@lucide/svelte` themselves, at GoobKit's version.
- **One palette, one accent per app.** Components read only `--accent`; an app picks its accent once with `setAccent('teal')`. GoobMessages stays blue and GoobLink teal; the others choose from the palette when they're built.

## Tokens

`ui/src/tokens.css` is one file of CSS custom properties: colours for light and dark, the type scale, spacing, radii, sizes, shadows and motion. The values come from GoobMessages' `desktop/frontend/src/style.css` and the sizes its components use.

- **Theme:** `<html data-theme="light|dark">`, or no attribute to follow the system. Part of a page can be themed with `class="gk-theme-light"` / `gk-theme-dark` (the gallery's columns). Floating things opened from inside such a part (menus, tooltips) keep its theme.
- **Accent:** `<html data-accent="blue|teal|green|indigo|purple|pink|orange">`, default blue.
- **Reduced motion:** all durations go to 0.

Renamed from GoobMessages' names (the apps adopt the new names when they move to GoobKit, including GoobMessages' matugen `theme.css` template):

| GoobMessages | GoobKit |
| --- | --- |
| `--blue`, `--on-blue` | `--accent`, `--on-accent` |
| `--sidebar`, `--sidebar-border` | `--surface`, `--separator` |
| `--received`, `--received-text` | `--fill`, `--text` |
| `--banner`, `--banner-text` | `--notice`, `--on-notice` |
| `--radius` (18px) | `--radius-bubble` |
| `--shadow` | `--shadow-lg` |

Added: `--raised` (menus, dialogs, groups), `--pressed`, `--error-bg` / `--on-error`, `--success`, the palette, and the scales. GoobMessages uses about a dozen text sizes; they are snapped to seven (11, 12, 13, 14, 15, 17, 21 px). The 11.5 and 12.5 px sizes became 12 and 13.

**Contrast:** white on the accent is at least 3:1 for every palette colour, which is enough for the semibold text and icons used on accents. Blue (GoobMessages' existing `#0a7cff`) is 3.9:1. `--text-3` is for placeholders and resting icons, not for text that must be read.

**Android:** `android/GoobTokens.kt` holds the same colours, spacing, radii, type scale and durations as Compose values, plus a `GoobTheme(accent) { … }` that also fills a Material 3 colour scheme. `npm test` checks that every colour in it matches `tokens.css`. **The Kotlin file hasn't been compiled**: there is no Android toolchain on this Mac.

## Components

All in `ui/src/components/`, exported from `@goobkit/ui`:

| Component | For |
| --- | --- |
| `AppWindow` | The window frame: sidebar, optional toolbar, content. Leaves room for the macOS traffic lights and makes the top strip drag the window. |
| `Sidebar`, `SidebarItem` | Sidebar with header and footer slots; items with a coloured icon tile, label and count. Headings: `<p class="gk-sidebar-heading">`. |
| `ListRow` | List rows: leading slot, title, one or two lines of subtitle, time/length, trailing slot, unread dot, selected state, right-click. |
| `Button` | Text buttons: primary, secondary, plain, danger. |
| `IconButton` | Icon buttons with a tooltip (`label` is required): plain, round, round-accent; `pressed` for toggles. |
| `Switch` | On/off. |
| `Picker` | One of several, from a pop-up list drawn by GoobKit. |
| `Segmented` | Two to four options side by side, text or icons. |
| `Stepper` | A number with arrows; the value and unit are always shown beside the arrows and can be typed. |
| `Slider` | Volume, seek. |
| `TextField`, `SearchField` | Text input with label and error line; search with clear button. |
| `ProgressBar` | Determinate or indeterminate, with label and detail. |
| `Notice` | A notice line in a page (info, warning, error, success), with optional action and close. |
| `Toaster` + `toast()` | A short confirmation at the bottom of the window, one at a time, optional action ("Undo"). |
| `SettingsPane`, `SettingsGroup`, `SettingsRow` | Settings: pane title, grouped rows in a rounded box, a group title and a short footer. A row's title names its control and clicking it operates the control. |
| `Dialog` | Modal dialog (native `<dialog>`), actions at the bottom right. |
| `Menu` | Context menus and pop-up lists: icons, shortcuts (shown as ⌘ on the Mac, Ctrl elsewhere), check marks, separators, danger items. |
| `Transport` | Media transport: artwork, title, artist, previous / play-pause / next, seek bar with times; compact one-row form. Buttons follow the media source contract's `can` flags. |

Helpers: `tooltip` (action), `listNav` (arrow keys in a list), `onEscape` / `pushLayer` (Escape order), `setTheme`, `setAccent`, `formatTime`, `formatShortcut`.

### Keyboard and accessibility minimums

Every component meets these:

- **Everything works from the keyboard.** Focus is always visible as an accent ring, and is drawn only for keyboard focus, not for clicks.
- **Every icon-only control has a name**, which is also its tooltip.
- **Switches, steppers, sliders, pickers and segmented controls use their proper ARIA roles** and announce their value: the stepper with its unit, the slider with its value text.
- **Menus:** ↑/↓, Home/End, first-letter jump, Enter/Space, Escape. Focus goes in when a menu opens and back where it was when it closes.
- **Lists:** ↑/↓, Home/End (`listNav`), with one Tab stop per list.
- **Escape closes only the topmost thing open:** a menu, then a dialog, then (in the menu bar panel) the panel. A search field with text clears first.
- **Dialogs keep focus inside them** and put it on the first field, else on the default action.
- **Reduced motion is respected.**

## The menu bar panel

The milestone asked to prove this early. It works. On macOS a frameless, **non-activating NSPanel** (Wails v3's `MacWindowClassPanel`) holds the same web UI. It is created hidden at start and kept loaded.

- **Opens instantly:** 55 to 105 ms from the click to the first painted frame (measured in the app, macOS 27.2, Apple Silicon).
- **Closes on click-away**, on a second click on the icon, and on Escape.
- **Takes keyboard focus properly:** typing goes straight into its search field while the app you were in stays frontmost.

So the thin native shell fallback isn't needed. Details and limits are in [template/README.md](template/README.md).

![The menu bar panel](docs/screenshots/menu-bar-panel.png)

## Media source contract

[`contracts/media-source.md`](contracts/media-source.md) defines it:

- **Discovery:** a per-user runtime folder holding descriptor files and Unix sockets.
- **Trust:** same-user checks, a code-signature check on macOS, and a switch per source in each consumer.
- **Messages:** JSON lines with handshake, state, queue, lyrics, artwork, commands and hand-over.

The Go and Swift helper libraries are not written yet; they come when GoobBar or GoobMusic needs them.

## Design rules settled with the user

- One look on every platform. No Liquid Glass, no per-platform theme.
- Actions are **icon buttons with tooltips**, not rows of text; round buttons for quick actions.
- **Every feature has its own switch**, in the pane it belongs to. A value that goes with a stepper is shown beside the arrows.
- Explanations are short: a line or two under a group, never a wall of text.
- Nothing that wouldn't ship: no debug wording, no developer terms in the UI.
- Progress is a bar in one place, not a stream of notifications.

## What has been checked

On **macOS 27.2 (Apple Silicon)**:

- `npm test` passes: helpers, plus the token checks (dark lists identical, Android colours match).
- The gallery was built and rendered in WebKit (the engine the apps use on the Mac). Checked in screenshots: both themes, the menu (in the dark column's theme), a toast with action, the dialog.
- The template was built, packaged as `.app` and run, and driven with real clicks and key presses. The full list is in [template/README.md](template/README.md#checked-so-far).

**Not checked:**

- **Windows:** the template's Go code cross-compiles; nothing has been run.
- **Linux:** the Go code type-checks; nothing has been built or run.
- **The gallery in WebView2 and WebKitGTK.**
- **The Android sheet:** not compiled.
- **The components with a screen reader.**
- **Keyboard behaviour of each component by hand.** The panel's keys were checked; the menus' and lists' keys in the gallery were not.

## Quirks and limits

- **Dark colours are written twice** in `tokens.css` (forced dark, and system dark), because CSS can't share one block between an attribute and a media query. A test keeps the two copies identical. `light-dark()` would avoid the copy, but WebKit resolves it inside custom properties against the root's theme, so it breaks scoped themes.
- **Colours built from other colours** (`--accent`, `--danger`, `--focus-ring`) are declared again in every theme scope. A custom property is computed where it is declared, so it has to be declared where the palette it reads is.
- **`color-mix()`** is used for hover and tint shades. That needs Safari 16.2, WebView2 111 or WebKitGTK 2.40, or newer.
- **Open at login on macOS** loses `--hidden` for a bundled app (SMAppService can't pass arguments), so the app opens with its window at login. See the template README.

## Open questions

- **Signing identity:** the media source contract's macOS signature check needs the Team ID the apps will be signed with.
- **Publishing `@goobkit/ui`:** `file:` paths work while every repo is local. Once they have remotes, use a git dependency or a private registry.
