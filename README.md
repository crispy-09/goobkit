# GoobKit

## Install the apps

One command sets up the Goob apps (GoobMusic, GoobLink, GoobMessages, and GoobBar on a Mac with a Touch Bar) on macOS or Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/crispy-09/goobkit/master/scripts/setup.sh | sh
```

It asks which apps you want (a numbered list: type a number to switch one on or off, Enter to go on), and on a Mac how to sign them. The apps only talk to each other (music on the Touch Bar, GoobLink's Touch Bar plugin) when they are signed by the same Apple developer team, so it lists your code-signing identities; without one ("ad hoc") it says exactly what won't work before going on. It then works out what building them still needs and builds and installs each app with that app's own `scripts/install.sh` (`~/Applications` on a Mac, `~/.local` on Linux):

- **Apple's command line tools** (Mac): needed for everything (git, the compilers, code signing). When they are missing the script says so first, before any question, and opens Apple's installer.
- **Go and Node.js**: yours are used when they are new enough. Otherwise the script downloads the official builds (Go 1.26.11 from go.dev, Node.js 22.23.5 from nodejs.org, for your system and processor: Intel or Apple silicon, x86-64 or ARM on Linux), checks each against the SHA-256 the project publishes, and keeps them in the temporary folder, so nothing stays behind and Homebrew isn't needed. `--system-tools` (or answering 2 when asked) installs them with Homebrew or your package manager instead. A Go or Node.js that is there but too old is never upgraded; the download is used instead.
- **The Wails command line**: built in the temporary folder.
- **mpv's library**, for GoobMusic only: on a Mac it comes from Homebrew (the script offers Homebrew's own installer when Homebrew is missing). GoobMusic's build looks for it only in Homebrew's folders, so MacPorts' mpv can't be used. Without it GoobMusic is left out and the other apps are still installed.
- **On Linux**, git, a C compiler, pkg-config and the GTK 3, WebKitGTK 4.1 (and for GoobMusic libmpv) development packages, through pacman, apt, dnf or zypper with `sudo`; the exact command is shown first and runs after one yes. It never upgrades or removes what you already have.
- **macOS versions:** the apps need macOS 12 or newer (as does the Go they are built with), GoobBar macOS 14; on an older Mac the script says so and offers only what can work.

Everything it makes along the way (the sources, the build output, and private Go, npm and compiler caches, so your own caches are not touched) is in one temporary folder that is deleted at the end, also after a failure or Ctrl-C; only the logs of a failed build are kept, and it says where. What it installed for the build is listed at the end with the command that removes it; it is not removed for you. It remembers what it installed in `~/.local/share/goob/setup-state` (no secrets), so running it again offers to update what changed; `--uninstall` removes apps (never their settings or data). It never replaces an app that is running: quit it and run the script again.

Options go after `sh -s --`: `--apps music,link,messages,bar,plugin`, `--sign-id "<identity>"` or `--adhoc`, `--system` (`/Applications`), `--prefix <folder>`, `--system-tools`, `--yes` (no questions), `--rebuild`, `--uninstall`, and `--dry-run`, which goes through the questions and shows what would be installed, cloned, built, written and deleted without doing any of it. `--help` lists them. On a Mac the script lists your code-signing identities to choose from, including certificates you made yourself (labelled "your own certificate, no Apple team"). **No Apple developer account?** Make your own code-signing certificate in Keychain Access and pick it (or pass `--sign-id "<its name>"`): see GoobBar's README, "No Apple developer account? Make your own signing certificate".

Limits:

- **The builds aren't notarised.** They run on the Mac that built them; don't copy them to another Mac.
- **Linux is untested**: the apps' Linux install paths haven't been run by their author yet, and neither has this script's Linux half. **Windows** has no script; each app's README ("Install") has the manual, untested steps.
- **GoobLink's phone app isn't installed by this script**: see [GoobLink's README](https://github.com/crispy-09/gooblink#installing-the-phone-app).
- **Nothing is opened for you.** The script says how to open each app; to start one with your computer, turn on *Open at login* in its settings (GoobLink: *Start at login*; GoobBar: menu bar "g" > Settings > General).
- **The plugin goes into GoobBar's own folder** (`~/Library/Application Support/GoobBar/Plugins`), also with `--prefix`, as GoobLink's plugin script does.
- **Go's own telemetry counters** (if you haven't turned Go's telemetry off) are still written to Go's settings folder; everything else the build writes stays in the temporary folder.

For development: `GOOB_REPO_BASE=file:///path/to/bare-clones` makes the script clone from local bare repositories (named `goobkit.git`, `goobmusic.git`, ...) instead of GitHub, to try changes before they are pushed; `GOOB_BREW_PREFIXES` sets where Homebrew and libmpv are looked for (to fake a Mac without them), `XDG_DATA_HOME` moves the state file, and with `--dry-run`, `GOOB_TEST_PLATFORM=darwin-amd64` (or `darwin-arm64`, `linux-amd64`, `linux-arm64`) shows the Go and Node.js downloads and their published checksums for another system, and `GOOB_TEST_MACOS=11.7` pretends to be an older macOS.

## In short

GoobKit is the shared design system of the Goob apps, one developer's small set of desktop apps (a Touch Bar host, a music player, a phone link, a messages client) that share one look on macOS, Windows and Linux. It holds CSS tokens and Svelte 5 components (`@goobkit/ui`, with a gallery page), a [Wails v3](https://v3.wails.io) app template (Go and Svelte, with a tray icon and a macOS menu bar panel), and the contracts the apps share (a media source protocol and a suite-wide theme file) with their Go helpers. It is a library and a starting point, not an app.

- **Tested where:** built, run and tested on macOS 27.2 (Apple Silicon); the template and the theme code also built and run on Linux (Arch, Hyprland on Wayland, WebKitGTK 4.1); the Windows build compiles but has never been run, and the Android tokens file has not been compiled. Details in "What has been checked".
- **Nothing to install:** GoobKit is not installed by itself. An app built on it finds it as a sibling folder; see "Using GoobKit".
- **Licence:** MIT (`LICENSE`); third-party software and assets in [`THIRD_PARTY.md`](THIRD_PARTY.md). Coding agents: [`AGENTS.md`](AGENTS.md). Contributing: [`CONTRIBUTING.md`](CONTRIBUTING.md). Security reports: [`SECURITY.md`](SECURITY.md).

## Using GoobKit

You need Node 20 or newer and Go 1.26 or newer; for the template (and any app built from it) also the Wails CLI: `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`.

**Next to the apps.** Every Goob app (GoobBar, GoobMusic, GoobLink, GoobMessages) expects GoobKit in the same parent folder, in a folder named exactly `GoobKit` (the name matters on case-sensitive file systems): the apps use `"file:../GoobKit/ui"` for npm and `replace goobkit/theme => ../GoobKit/go/theme` (and `goobkit/mediasource`) for Go.

```bash
mkdir goob && cd goob
git clone https://github.com/crispy-09/goobkit GoobKit
git clone https://github.com/crispy-09/goobmusic GoobMusic  # one of the apps; the others: goobbar GoobBar, gooblink GoobLink, goobmessages GoobMessages
(cd GoobKit && npm install)                               # once: ui, gallery and template/frontend (npm workspaces)
```

**Starting a new app from the template:** copy `template/` to `<App>/` next to `GoobKit` and follow [template/README.md](template/README.md), "Starting a new app from it" (names in `main.go`, `build/config.yml` and `Taskfile.yml`, the `file:` and `replace` paths, the app's accent and icons). Then `cd <App> && wails3 build`.

**Checks** (contributors: before every pull request):

```bash
cd GoobKit
scripts/check.sh            # npm test; go test in go/theme (plain and -tags goobdev) and go/mediasource (-tags goobdev);
                            # go vet and go test in template/. --race adds the race detector.
npm run gallery             # every component, light and dark, at http://127.0.0.1:5180
cd template && wails3 build # the template app
```

## Updating

`git pull` in `GoobKit`, then `npm install` at its root if `package-lock.json` changed. The apps link to GoobKit's folder rather than copying it, so each app picks the change up the next time it is built; rebuild the apps you use.

## Removing

Delete the `GoobKit` folder. Nothing else was installed. The apps next to it stop building until it is back (already-built apps keep working: GoobKit is compiled into them).

## Building for development

Everything above, plus `npm run build` (gallery and template frontend), `wails3 dev` in `template/` for a live-reloading app, and `go build -tags goobdev ./cmd/goobtheme` in `go/theme` for the theme CLI that follows `GOOB_CONFIG_DIR`. Details of the template's builds per system are in [template/README.md](template/README.md#building).

## About

The shared design system for the Goob apps: one set of colours, type and components, and an app template, so every desktop app looks and behaves the same on macOS, Windows and Linux. It also holds the ecosystem's shared contracts.

**Status:** first milestone steps 1, 2, 3 and 5 are done and were run on macOS, and the suite theme (`contracts/theme.md`) is built and was run on macOS. Step 4 (checking on Windows and Linux) is half done: the template and the suite theme were built and run on a Linux machine (Arch, Hyprland on Wayland, WebKitGTK 4.1); the Windows build compiles but hasn't been run. Details under "What has been checked".

![The gallery: every component, light and dark](docs/screenshots/gallery.png)

![The rest of the gallery](docs/screenshots/gallery-2.png)

![The framed window, dark (gallery, made-up content)](docs/screenshots/window-framed-dark.png)

## What's here

| Folder | What it is |
| --- | --- |
| `ui/` | **`@goobkit/ui`**, the npm package: `tokens.css`, `base.css`, the Svelte 5 components, small helpers (tooltips, Escape handling, list keys, theme), and the suite theme's palette generator and Appearance pane. |
| `gallery/` | A page showing every component in a light and a dark column, with an accent switcher. |
| `template/` | The **app template**: a Wails v3 app with a sidebar, a settings pane, a tray icon and, on macOS, a menu bar panel drawn with the web UI. Its own [README](template/README.md) says how to start an app from it. |
| `contracts/media-source.md` | The **media source contract**: messages, fields, and how a source is found and trusted. |
| `contracts/theme.md` | The **suite theme contract**: one shared settings file for light/dark and the colour of every Goob app. |
| `go/mediasource/`, `go/theme/` | The Go helpers for the two contracts, each its own module. |
| `contrib/matugen/` | A matugen template that writes the suite theme's `external.json`. |
| `android/` | `GoobTokens.kt`, and how the phone apps follow the suite theme (`README.md`). |
| `docs/screenshots/` | Screenshots of the gallery and the template, taken on macOS. |

The root `package.json` makes `ui`, `gallery` and `template/frontend` one npm workspace: `npm install` once at the root.

```bash
npm install
npm run gallery        # the gallery at http://127.0.0.1:5180
npm test               # helper tests, and tokens.css vs. the Android sheet
cd template && wails3 build   # the template app (see template/README.md)
```

## Decisions

- **Wails v3** (v3.1.0). v3 is stable now (3.0.0, then 3.1.0). The menu bar panel needs its NSPanel window class and tray-attached windows, which v2 doesn't have; v3 also has a tray API and launch at login built in. (v2 does have a single-instance lock, so that one isn't a reason.)
- **An npm package**, `@goobkit/ui`. Each app depends on it with `"file:../GoobKit/ui"` (the apps sit next to GoobKit in one parent folder), or later a git URL. It's the usual way to share Svelte components, and one version is fixed per app in its lockfile.
- **Lucide** for icons (`@lucide/svelte`, ISC licence): line icons close in spirit to SF Symbols, a full Svelte 5 package, and only the icons an app imports are bundled. Sizes: 18 px in toolbars and rows, 14 to 15 px in fields and menus, stroke 2. Apps depend on `@lucide/svelte` themselves, at GoobKit's version.
- **One palette, one accent per app.** Components read only `--accent`; each app has its own accent (GoobMessages blue, GoobLink teal; the others choose when they're built), which it passes to `followSuiteTheme`. It is what the app shows when the user picks "Each app's own" colour, and when no colour can be found.
- **One theme for the suite** (`contracts/theme.md`): a small shared file holds light/dark, the colour source and one seed colour; every app derives its colours from the seed with GoobKit's `paletteFromSeed`. The default source is the desktop picture.
- **Material's HCT, vendored.** The palette uses Material Color Utilities' HCT colour space and, for pictures, its quantise and score. The needed files are copied into `ui/src/lib/mcu/` (Apache-2.0) rather than depended on, so an app linking `@goobkit/ui` with `file:` needs nothing more, with one change: the k-means step uses a fixed-seed generator so a picture always gives the same seed. What it adds to an app's bundle (minified): about 25 KB (10 KB gzipped) for the palette, 40 KB (14 KB gzipped) with `seedFromImage`. The Go module has a port of the same quantise and score for wallpapers.
- **Picture → seed in both places.** Wallpapers in Go (`go/theme`), because a Go process resolves them for every app and macOS decodes HEIC there through ImageIO. Album artwork in the web view (`seedFromImage` in `@goobkit/ui`), because the artwork is already loaded there; `theme.SeedFromImage` is there for a Go backend that has the bytes anyway. Both run the same steps.

## Tokens

`ui/src/tokens.css` is one file of CSS custom properties: colours for light and dark, the type scale, spacing, radii, sizes, shadows and motion. The values come from GoobMessages' `desktop/frontend/src/style.css` and the sizes its components use.

- **Theme:** `<html data-theme="light|dark">`, or no attribute to follow the system. Part of a page can be themed with `class="gk-theme-light"` / `gk-theme-dark` (the gallery's columns). Floating things opened from inside such a part (menus, tooltips) keep its theme.
- **Accent:** `<html data-accent="blue|teal|green|indigo|purple|pink|orange">`, default blue.
- **Suite theme:** `applyPalette` puts a generated palette over these (a `<style id="gk-palette">` and `data-gk-palette` on `<html>`), for both themes and the scoped `gk-theme-*` parts; see "Suite theme".
- **Reduced motion:** all durations go to 0.

Changes from GoobMessages' stylesheet. The apps adopt the new names when they move to GoobKit, including GoobMessages' matugen `theme.css` template. Renamed:

| GoobMessages | GoobKit |
| --- | --- |
| `--blue`, `--on-blue` | `--accent`, `--on-accent` |
| `--sidebar`, `--sidebar-border` | `--surface`, `--separator` |
| `--received`, `--received-text` | `--fill`, `--text` |
| `--banner`, `--banner-text` | `--notice`, `--on-notice` |
| `--radius` (18px) | `--radius-bubble` |
| `--shadow` | `--shadow-lg` |

Values changed or dropped (all other colours keep GoobMessages' values):

| GoobMessages | GoobKit | Why |
| --- | --- | --- |
| `--blue` `#0a7cff` (both themes) | `--accent` `#006ff0` (fills); `--accent-text` `#0062d5` light, `#58a6ff` dark (text) | White on `#0a7cff` is 3.9:1, under 4.5:1 for 13–14 px text. |
| `--blue-top` `#3398ff` (sent-bubble gradient) | dropped | Used only by GoobMessages' bubbles; white on it is 3.0:1. GoobMessages can keep a gradient locally if its top still reaches 4.5:1. |
| `--danger` `#ff3b30` (both themes) | `--danger` `#e3231c` light, `#ea0d00` dark (fills); `--danger-text` `#ca1f19` light, `#ff7b74` dark | White on `#ff3b30` is 3.5:1; red text needs its own value per theme. |
| `--text-2` `#6e6e73` light, `#a1a1a6` dark | `#646469` light, `#aaaaaf` dark | The old values are 4.2:1 and 4.4:1 on `--fill` (segmented controls, chips). |
| `--text-3` as placeholder colour | `--placeholder` `#67676c` light, `#a3a3a7` dark | `--text-3` is 2.6:1 (light) and 2.8:1 (dark). It is kept for resting icons and disabled text only. |
| Font sizes 10, 11.5, 12.5, 18, 19, 20, 40, 84 px | 11, 12, 13 for text; none for the rest | GoobMessages uses 15 sizes; GoobKit has seven (11, 12, 13, 14, 15, 17, 21 px). 18–20 px are emoji glyphs in its reaction picker and 40 / 84 px big emoji: those stay local to GoobMessages, not tokens. 10 px (reaction counts) becomes 11. |
| Radii 2, 3, 7, 12, 15, 16, 32 px | 7 → 8 (`--radius-md`), 12 → 10 (`--radius-lg`, popovers); the rest local | 2 and 3 px (a quote bar, a favicon), 15 px (reaction chip), 16 px (media in bubbles) and 32 px (login artwork) belong to GoobMessages' own message components. |

**The framed window** (`AppWindow`): `--frame` (the window's own ground: top bar, sidebar, side panel, bottom bar), `--card` (the rounded card holding the page, a step lighter), `--card-border` (its outline), `--card-group` (settings groups inside the card), `--radius-card` (14 px), `--topbar-height` (48 px; 52 px with the macOS traffic lights) and `--panel-width` (320 px). The colours are made from the grounds, not values of their own: `--frame` and `--card-group` are `--surface`; `--card` is `--bg` in light and `--raised` in dark; `--card-border` is `--separator` in light and `--separator` mixed with a little `--text` in dark. So a suite palette (which sets the grounds) moves them too, and every contrast rule below holds on them: `npm test` checks that they stay on the checked grounds and that the card differs from the frame and from its groups. A lighter group surface in dark mode was tried on paper and rejected: a switch's off track and the accent shape drop under 3:1 on it.

Added: `--raised` (menus, dialogs, groups), `--pressed`, `--error-bg` / `--on-error`, `--success`, `--accent-text`, `--danger-text`, `--placeholder`, `--switch-off`, the palette with a text variant per hue, and the scales.

**Contrast** (WCAG 2), checked by `npm test` for both themes and every accent, at rest and in the hover, press and highlight states:

- White on every accent fill and the danger fill (buttons, selected rows, badges, the menu highlight with its shortcut text): at least **4.5:1**, also while hovered or pressed. Hover and press make these fills darker (`--accent-hover`, `--accent-active`, `--danger-hover`, `--danger-active`), never lighter.
- Accent-coloured text (`--accent-text`: plain buttons, toast actions) and `--danger-text` (error lines, destructive menu items): at least 4.5:1 on the window, surface and raised backgrounds, and on those under `--hover`.
- `--text` and `--text-2` on every background and fill, and `--placeholder` on fields and on the search field: at least 4.5:1. The search field's icon and clear button use `--text-2`.
- A switch's track, on (the accent) or off (`--switch-off`), and a slider's fill: at least **3:1** against every background.
- Not held for the pressed overlay on accent text (a press lasts a moment); not checked for disabled controls, which WCAG exempts.
- `--text-3` is only for resting icons and disabled text, never for text that must be read.
- **Generated palettes** (the suite theme) are held to the same rules, plus text on the info notice (4.5:1) and the accent icon of a pressed round button (3:1). `npm test` checks 686 seeds (every 5° of hue at four chromas and three tones, and 26 awkward ones: pure yellow, cyan, magenta, red, green, blue; greys including macOS Graphite; black and near-black; white and near-white; brown, muted gold), each in light and dark, tinted and not: about 37 pairs per palette, roughly 100,000 in all, every one passing, with no seed falling back to the fixed blue. The main pairs are also checked a second time by code written separately from the generator.

**Android:** `android/GoobTokens.kt` holds the same colours, spacing, radii, type scale and durations as Compose values, plus a `GoobTheme(accent) { … }` that also fills a Material 3 colour scheme. `npm test` checks that every colour in it matches `tokens.css`. **The Kotlin file hasn't been compiled**: there was no Android toolchain on the Mac it was built on.

## Components

All in `ui/src/components/`, exported from `@goobkit/ui`:

| Component | For |
| --- | --- |
| `AppWindow` | The window, **framed** by default: one `--frame` background holding the sidebar, an optional top bar (`toolbar`), an optional side panel (`panel`) and an optional bottom bar (`bottom`), with the page in a rounded, outlined card. Leaves room for the macOS traffic lights and makes the top strip drag the window. `framed={false}` keeps the plain look. See "The framed window". |
| `Sidebar`, `SidebarItem` | Sidebar with header and footer slots; items with a one-colour line icon (accent when selected), label and count. `size="lg"` on the Sidebar (or an item): 36 px rows, larger type, more air around headings. Items can have a `subtitle` (a second line), a `leading` snippet in place of the icon (a small cover) and a `trailing` one (a playing mark). Headings: `<p class="gk-sidebar-heading">`. |
| `SidePanel` | A panel beside the card (AppWindow's `panel`): title, an optional text action in the header (`action={{ label: 'Clear', onclick }}`), close; docked on the frame, or `floating` over the card in narrow windows (Escape closes it). |
| `ListHeader` | Column names above a list, sticky, with hairlines; shares a `--cols` grid with the rows and stays outside the listbox, so it works over a virtual list. `sortable` with `bind:sort`: a click sorts, again the other way, a third time back to the list's own order. |
| `ArrowPair` | ‹ › as one pair of outlined square buttons, ends disabled rather than hidden: paging a shelf or a section. |
| `ListRow` | List rows: leading slot, title, one or two lines of subtitle, time/length, trailing slot, unread dot, selected state, right-click. |
| `Button` | Text buttons: primary, secondary, plain, danger; `size` sm, md, lg (40 px); `pill` for fully round ends; `icon` before the label, `iconFilled` to fill it (Play as an accent pill: `variant="primary" size="lg" pill icon={Play} iconFilled`). |
| `IconButton` | Icon buttons with a tooltip (`label` is required): plain, round, round-accent, **outlined** (a 40 px square with a thin outline, 32 px with `size="sm"`: the actions beside a page's main button); `pressed` for toggles. |
| `Switch` | On/off. |
| `Picker` | One of several, from a pop-up list drawn by GoobKit. |
| `Segmented` | Two to four options side by side, text or icons. |
| `Stepper` | A number with arrows; the value and unit are always shown beside the arrows and can be typed. |
| `Slider` | Volume, seek. The thumb shows on hover, focus and drag; `thumb="always"` keeps it shown (seek and volume bars). |
| `TextField`, `SearchField` | Text input with label and error line; search with clear button. |
| `ProgressBar` | Determinate or indeterminate, with label and detail. |
| `Notice` | A notice line in a page (info, warning, error, success), with optional action and close. |
| `Toaster` + `toast()` | A short confirmation at the bottom of the window, one at a time, optional action ("Undo"). |
| `SettingsPane`, `SettingsGroup`, `SettingsRow` | Settings: pane title, grouped rows in a rounded box, a group title and a short footer. A row's title names its control and clicking it operates the control. |
| `Dialog` | Modal dialog (native `<dialog>`), actions at the bottom right. |
| `Menu` | Context menus and pop-up lists: icons, shortcuts (shown as ⌘ on the Mac, Ctrl elsewhere), check marks, separators, danger items. |
| `Transport` | Media transport: artwork, title, artist, previous / play-pause / next, seek bar with times; compact one-row form. Buttons follow the media source contract's `can` flags. |

Helpers: `tooltip` (action), `listNav` (arrow keys in a list), `onEscape` / `pushLayer` (Escape order), `setTheme`, `setAccent`, `formatTime`, `formatShortcut`, `contrast`. Suite theme: `followSuiteTheme`, `suiteTheme`, `setSuiteTheme`, `applyTheme`, `paletteFromSeed`, `mergeExternal`, `applyPalette`, `themeCSS`, `seedFromImage`, `seedFromPixels`, `setLocalSeed`, and the `AppearancePane` component.

### Keyboard and accessibility minimums

What the components are built to do:

- **Every control can be reached and used from the keyboard**, and focus is drawn as an accent ring only for keyboard focus, not for clicks. **On macOS, Tab only reaches buttons, switches and lists with Full Keyboard Access on** (System Settings → Keyboard → Keyboard navigation), or with Option-Tab; without it, WebKit's Tab moves only between text fields, as in other Mac apps. That is the system's setting and GoobKit doesn't override it.
- **Every icon-only control has a name**, which is also its tooltip. An unread dot is announced as part of its row ("Weekend plans, unread").
- **Switches, steppers, sliders, pickers and segmented controls use their proper ARIA roles** and announce their value: the stepper with its unit, the slider with its value text.
- **Menus:** ↑/↓, Home/End, first-letter jump, Enter/Space, Escape. Focus goes in when a menu opens and back where it was when it closes.
- **Lists:** ↑/↓, Home/End (`listNav`), with one Tab stop per list.
- **Escape closes only the topmost thing open:** a menu, then a dialog, then (in the menu bar panel) the panel. A search field with text clears first.
- **Dialogs keep focus inside them** and put it on the first field, else on the default action.
- **Reduced motion is respected.**

## The framed window

The look every Goob desktop app has (first built in GoobMusic and approved there): one frame background holds the top bar, the sidebar, a docked side panel and a bottom bar, with no lines between them; the page sits in a rounded card with a thin border, a step lighter than the frame, and scrolls inside it. On macOS the traffic lights sit at the top bar's left end (or over the sidebar when there is no top bar); on Windows and Linux nothing is left for them. No `backdrop-filter`, and the grid's tracks are fixed sizes (the sidebar width, the top bar height, `auto` for the bottom bar), so WebKitGTK and WebView2 lay it out the way it is drawn.

![Settings style: the pane is the card (template, light, tinted palette)](docs/screenshots/window-settings-light.png)

How an app adopts it:

1. **Window** (`App.svelte`): wrap the window in `AppWindow`. The page goes in as children and fills the card, which is a flex column: give the page's root `flex: 1; min-height: 0` (or `height: 100%`) and let it scroll itself (`gk-scroll`).

   ```svelte
   <AppWindow sidebarWidth={232} {toolbar} panel={panelOpen ? queue : undefined} bottom={signedIn ? transport : undefined}>
     {#snippet sidebar()}<Sidebar size="lg">…</Sidebar>{/snippet}
     <MyPage />
   </AppWindow>
   ```

   - `sidebar` (snippet): the left column, on the frame. `sidebarWidth` (px; 0 hides it).
   - `toolbar` (snippet, optional): a bar across the top of the whole window, `--topbar-height` tall. It starts after `--gk-lights` (84 px on macOS, 12 px elsewhere) and drags the window; its buttons and fields don't. To line something up with the card, use `calc(var(--sidebar-width) - var(--gk-lights) - var(--space-4))` for what sits over the sidebar.
   - `panel` (snippet, optional): right of the card, on the frame. Use `SidePanel` (docked) or `SidePanel floating` (narrow windows); a docked one takes `--panel-width`.
   - `bottom` (snippet, optional): a bar across the bottom (a transport bar). Draw it with no background or line of its own.
   - `framed={false}`: the plain look (sidebar with a hairline, toolbar over the content, no card).
   - The window is a size container named `gk-window` (`@container gk-window (max-width: …)`).
2. **Inside the card** `--bg` is the card's colour, so anything drawn "on the background" (sticky headers, fades, the focus ring's gap) meets the card. `SettingsPane` draws no background there and its `SettingsGroup`s take `--card-group` (the frame's colour), so settings read as boxes in light and dark; `--gk-titlebar` is 0, so nothing pads for the traffic lights.
3. **Settings-style apps** (sidebar of panes, no top bar): `<AppWindow>` with the `sidebar` and the pane; nothing else to do. The traffic lights sit over the sidebar, which leaves room for them.
4. **Local overrides to remove**: anything that paints the sidebar's background or a border between the sidebar and the content, toolbar hairlines, `:global(html[data-titlebar='inset'])` paddings for the content's top (the card isn't under the traffic lights), the page background (the card has it), and `body` backgrounds (the frame colours the body).
5. **Variants**: `Button variant="primary" size="lg" pill icon={Play} iconFilled` (a page's main action), `IconButton variant="outlined"` (the actions beside it), `ArrowPair` (shelf paging), `Slider thumb="always"` (seek, volume), `Sidebar size="lg"` with `SidebarItem subtitle leading trailing` (a library's sidebar), `ListHeader` (a table's column names), `SidePanel action` (Clear in a panel's header).

## The menu bar panel

The milestone asked to prove this early. It works. On macOS a frameless, **non-activating NSPanel** (Wails v3's `MacWindowClassPanel`) holds the same web UI. It is created hidden at start and kept loaded.

- **Opens instantly:** 55 to 105 ms from the click to the first painted frame (measured in the app, macOS 27.2, Apple Silicon).
- **Closes on click-away**, on a second click on the icon, and on Escape.
- **Takes keyboard focus properly:** typing goes straight into its search field while the app you were in stays frontmost.

So the thin native shell fallback isn't needed. Details and limits are in [template/README.md](template/README.md).

**Its look** is the framed window's at popover size: the frame's colour (`--frame`) as its one surface, and the card's thin outline (`--card-border`) along the native 12 pt corners, which keeps its edge visible over a dark desktop. There is no card inside it: a popover is small enough to be one surface, and a nested box would only crowd it.

![The menu bar panel's page, dark (rendered in WebKit outside the app)](docs/screenshots/menu-bar-panel.png)

## Media source contract

[`contracts/media-source.md`](contracts/media-source.md) defines it:

- **Discovery:** a per-user runtime folder (on macOS inside the Goob team's App Group container, which a Go app reaches through a small cgo call) holding descriptor files, lock files and Unix sockets named by a short hash of the source id, so socket paths stay within the system limits.
- **Trust:** same-user checks on every system; on macOS, an allowlist of Goob apps signed by the same team as the app checking (an ad hoc build connects to nothing), with each source id tied to the signing identifier of the app serving it; and a switch per source in each consumer, on by default for first-party sources. Third-party sources and release packaging are left to later phases, with what is already settled for them written down.
- **Messages:** JSON lines with a handshake that negotiates the protocol version from lists on both sides and names the consumer, state (with the position rules lyrics need), queue with paging, lyrics with word timings, artwork, commands, hand-over ("play these songs from here, at this position"), and what happens on broken input and timeouts.

GoobBar has its own Swift implementation of the consumer side and a test source (macOS only). The Go helper is `go/mediasource` (source side, a small consumer for tests and tools, and the optional capabilities `like`, `queueEdit`, `levels` and `show`; its README lists what it does and what was run); the Swift helper is not written.

## Suite theme

[`contracts/theme.md`](contracts/theme.md) defines one small file every Goob app reads and watches: appearance (system, light, dark), the colour source (wallpaper by default; system accent, one custom colour, an external tool such as matugen, or each app's own accent) and a seed colour. Changing it in one app changes every open app within a fraction of a second.

- **`go/theme`** (Go module `goobkit/theme`): the folder per system, load with the reading rules, locked atomic save, watching, and finding the seed from the wallpaper or the system accent. Its `Service` is bound to the frontend by Wails as it is. It also writes the `derived` block (accent, accent text and on-accent for light and dark, with and without the tint) for apps that can't run the palette code, using a Go port of the part of `paletteFromSeed` that makes them, which gives the same hex values as the JavaScript. All writes to `theme.json` go through this module (the web side only calls `Service.Set`), so the JavaScript has no `derived` code of its own.
- **`@goobkit/ui`**: `paletteFromSeed` (seed → accent, accent text and faint background tint for light and dark, in Material's HCT space, contrast-checked), `applyTheme` / `applyPalette` (with a short cross-fade), `seedFromImage` (album artwork → seed, in the web view), `followSuiteTheme` (one call: load, apply, follow changes) and the **`AppearancePane`** settings component.
- **`contrib/matugen/`**: a matugen template that writes `external.json`.

How a seed becomes colours: the accent keeps the seed's hue and chroma at the tone (HCT tone is CIE L*) where white text on it reaches 4.5:1 and it stands 3:1 off the backgrounds, as close to the seed's own lightness as that allows (in dark mode that band is narrow, about tone 49 to 50). Accent text is found the same way against every background and its hover shade, held to chroma 48 in dark mode so it doesn't glare. With the tint on, the neutral backgrounds keep their lightness and take the seed's hue at chroma 4 at most (less for a dull seed), and the light window background moves just off white; a tint that would cost any text pair its contrast is halved, then dropped. A grey seed gives a grey accent and no tint. Text colours, danger, success, notices and the named palette never change.

![The Appearance pane in the template, colour from one picked colour](docs/screenshots/appearance-pane.png)

### Adopting the suite theme

In an app built from the template (the template already does all of this):

1. **Go module** (`go.mod`), next to the other GoobKit modules:

   ```
   require goobkit/theme v0.0.0
   replace goobkit/theme => ../GoobKit/go/theme
   ```

2. **Go** (`main.go`): make the service, bind it, start it once the app exists.

   ```go
   import "goobkit/theme"

   var app *application.App
   suiteTheme := theme.NewService(theme.Options{OnChange: func(s theme.State) {
       if app != nil {
           app.Event.Emit("goob:theme", s)
       }
   }})
   defer theme.Shutdown(suiteTheme)
   app = application.New(application.Options{ /* … */ Services: []application.Service{application.NewService(suiteTheme)}})
   ```

3. **Frontend** (`main.js`), replacing `setAccent(...)` and any theme setting of the app's own:

   ```js
   import { Events } from '@wailsio/runtime'
   import { followSuiteTheme } from '@goobkit/ui'
   import { Service as SuiteTheme } from '../bindings/goobkit/theme/index.js'

   await followSuiteTheme({
     accent: 'blue', // the app's own accent, used for the "app" source and as the last fallback
     get: () => SuiteTheme.Get(),
     set: (change) => SuiteTheme.Set(change),
     subscribe: (fn) => Events.On('goob:theme', (e) => fn(e.data)),
   })
   ```

   The bindings path is the same in every app: it follows the Go package `goobkit/theme`, not the app's module.

4. **Settings:** put `<AppearancePane />` (from `@goobkit/ui`) in the settings, as its own pane or inside one, and remove the app's own theme control.

5. **Local colour (optional)**, such as following album artwork. Never written to the file:

   ```js
   import { seedFromImage, setLocalSeed } from '@goobkit/ui'
   setLocalSeed(await seedFromImage(artworkUrl)) // cross-fades to the artwork's colour
   setLocalSeed(null)                            // back to the suite's colour
   ```

   `seedFromImage` takes an image URL, an `<img>`, an `ImageBitmap` or a canvas, scales it to 128 px and runs Material's quantise and score. Artwork from another origin needs CORS (or a data/blob URL), or the canvas can't be read. The same is in Go (`theme.SeedFromImage(image.Image)`) for a backend that has the bytes anyway.

## Design rules settled with the user

- One look on every platform. No Liquid Glass, no per-platform theme.
- Actions are **icon buttons with tooltips**, not rows of text; round buttons for quick actions.
- **Every feature has its own switch**, in the pane it belongs to. A value that goes with a stepper is shown beside the arrows.
- Explanations are short: a line or two under a group, never a wall of text.
- Nothing that wouldn't ship: no debug wording, no developer terms in the UI.
- Progress is a bar in one place, not a stream of notifications.

## What has been checked

On **macOS 27.2 (Apple Silicon)**:

- **The framed window** (`AppWindow`, its tokens, `SidePanel`, `ListHeader`, `ArrowPair`, the Button, IconButton, Slider and Sidebar variants): the gallery built and rendered in WebKit (an off-screen `WKWebView`), looked at in screenshots: the library window (top bar, roomy sidebar with two-line rows, card with a page header, sticky sortable list header, docked side panel with Clear, bottom bar with always-shown slider thumbs) and the settings style, each in light and dark, and both inside the gallery's scoped light and dark columns. The template was built (to a scratch folder, against a scratch theme folder) and run: Home and General in dark and light with a tinted palette from a custom colour, the traffic lights over the sidebar, a real click on a sidebar item. GoobMusic was moved onto it and compared with its approved screenshots (see its README). The menu bar panel's page was rendered in WebKit outside the app, dark only; **the panel itself was not opened** (its icon couldn't be reached in the test Mac's menu bar). **Not checked:** WebKitGTK and WebView2 (the layout avoids grid tracks that size from their content and `backdrop-filter`, but it hasn't run there), window dragging by the top bar, sorting by click in the gallery, the floating side panel in the gallery.

- `npm test` passes: helpers, plus the token checks (dark lists identical, Android colours match).
- The gallery was built and rendered in WebKit (the engine the apps use on the Mac). Checked in screenshots: both themes, the menu (in the dark column's theme), a toast with action, the dialog.
- The contrast figures above are computed from the tokens by `npm test`; nobody has checked them with a contrast tool on screen.
- Starting a new app from the template was done from a clean copy in a scratch folder, built, and its window opened (see the template README).
- The template was built, packaged as `.app` and run, and driven with real clicks and key presses. The full list is in [template/README.md](template/README.md#checked-so-far).

**Suite theme** (macOS 27.2, Apple Silicon):

- `npm test`: the palette sweep above, the generator's starting colours equal to `tokens.css`, hue kept, grey seeds, `mergeExternal`'s guard, `themeCSS`, `seedFromPixels`.
- `go test -race ./...` and `go test -race -tags goobdev ./...` in `go/theme` (the first checks that `GOOB_CONFIG_DIR` is ignored, the second that a development build takes it): the reading rules (missing, broken, newer, field by field), unknown fields kept, no-change writes skipped, a resolver leaving a broken file alone, two processes each adding one to a counter in the file 100 times under the lock (200 at the end), two services in one folder following each other (custom, back to wallpaper without decoding again, a new wallpaper, accent fallback, no seed, system, external with a broken role), four resolvers at once writing once, and the Go quantise+score against the vendored JS on 44 generated pictures (identical seeds; the full quantiser output also identical, and on 300 random pictures in a one-off check).
- **`derived` block** (`go/theme`, macOS): `Derive` gives the same four hex values as `paletteFromSeed` for all 788 vectors in `go/theme/testdata/derived_vectors.json` (394 seeds, with and without tint: the edge cases, every 15° of hue at two chromas, random colours) and in a one-off run on 11,988 more, none different; `node testdata/derived_js.mjs` regenerates the file, and a test fails if the committed one is out of date (skipped without node). The store tests: written with the seed and tint, removed for `source: app`, no block and no new file when there is no seed yet, stale / missing / malformed blocks repaired once, a block that is right for its seed and tint left alone even if its numbers are from another version, unknown fields (top level and inside the block) kept, a newer-version file never rewritten (store and service), twelve writers repairing at once write once, six writers changing the seed at once leave one coherent file, the service repairs a stale block it notices (and not with `NoResolve`), and external.json's seed is followed. The numbers are only compared on the test Mac's Node (V8); the port copies V8's `pow`, `sin`, `cos` and `atan2` behaviour, which is the same code on every system for the last three and the C library's `pow` for the first, so another system's Node could differ in the last bit for a rare seed.
- **Media source `like`, `queueEdit`, `levels` and `show`** (`go/mediasource`, macOS, `-tags goobdev`, also `-race`): 38 tests in all, listed in that README; a slow consumer during 30,000 levels attempts was not disconnected and did not delay `state`. Nothing was run against GoobBar's Swift host or a real signed source; the Swift side has none of these capabilities yet. Linux and Windows builds only.
- **Two programs, one folder, live:** the template app (a scratch copy with timing lines added, not committed) and `goobtheme watch`, both with `GOOB_CONFIG_DIR` set to a scratch folder (only `goobdev` builds read it now; the same run needs that tag). At start the app found the seed of the test Mac's real wallpaper (read, not changed) and wrote it; the watcher saw the file 16 ms later. Ten colour changes made with `goobtheme set` showed in the app's window (second animation frame after the change, measured in the page) **37 to 52 ms** after the command started, median about 42 ms; the 0.4 s cross-fade then runs. A click on a colour swatch in the app reached the watcher about 330 ms after the click tool started, of which about 120 ms is the tool's own pauses and 150 ms the write delay swatches had then (now only colour-picker drags wait). Clicking Appearance in the sidebar, the pane, the swatches and the switch were checked in screenshots, in dark mode.
- **Inputs on the test Mac (read only):** accent Graphite (`#8c8c8c`, matching `NSColor.controlAccentColor`), wallpaper path from `NSWorkspace`, its seed through ImageIO in 35 ms. A copy of `goobtheme` signed with the team's Apple Development certificate and the App Group entitlement found `config/` in the container; an unsigned build uses `~/Library/Application Support/Goob/config/`.
- **Size:** the gallery's script went from 115 KB to 155 KB (minified, before gzip) with the palette, `seedFromImage` and the Appearance pane.
- **matugen:** not installed here, so not run; the template's mapping was checked with Material Color Utilities' tonal-spot scheme (`contrib/matugen/README.md`).
- **Not checked:** the Appearance pane in light mode in the app (only its preview, which draws both); the gallery's new section rendered on screen (built only); the menu bar panel following a change (it gets the event; it was hidden); two copies of the *app* (the template is single-instance, so the second program was the watcher); the Picker in the pane opened with a real click; the cross-fade by eye. **Windows: `go/theme` and the template's Go code build, nothing has been run. Linux: run, see below.**

On **Linux** (Arch, Hyprland 0.57 on Wayland, GTK 3.24 and WebKitGTK 4.1 2.54, Go 1.27, Node 26), the template built with `-tags gtk3` and run on a headless output of the desktop, on a private D-Bus session bus with a stand-in tray host and a stand-in desktop portal (so nothing showed in the real tray or touched the real portal settings); the page was driven through WebKitGTK's remote inspector and looked at in screenshots:

- `npm test` passes; `go test -race ./...` in `go/theme` passes, including `TestVectorsAreCurrent` (this machine's Node gives the same derived colours as the Mac's) and the lock across processes. `go test -tags goobdev ./...` in `go/mediasource` passes, so its Linux folder, lock and `SO_PEERCRED` check have run in tests.
- The window opens with the sidebar flush at the top (no room left for macOS's traffic lights), as a native Wayland window. Hyprland draws no title bar or window buttons (it asks GTK for server-side decorations and draws only its border); closing it with the compositor's close hides the window while there is a tray, and quits without one.
- **Suite theme:** with no file the app resolved the default source: Hyprland has no GNOME or KDE wallpaper setting, so it fell back to the portal's accent colour and wrote that seed and the `derived` block. Light and dark, the system's dark style from the portal (`color-scheme`, followed within 2 s, both ways), one colour picked by a click on a swatch in the Appearance pane (written to the file), a colour set from the terminal (`goobtheme set`) shown at once, and **matugen 4.2** writing `external.json` from the `contrib/matugen` template (`matugen color hex …`, then `matugen image … --prefer saturation` while the app was open: the app recoloured). Screenshots looked at: General and Appearance in light, dark and the matugen palette.
- **Tray:** the item registers with a StatusNotifierWatcher under the app's name, its menu (Open, Quit) works over D-Bus, a click (Activate) shows the window, `--hidden` starts in the tray, Open at login writes and removes `$XDG_CONFIG_HOME/autostart/<app>.desktop` with `--hidden`. With no tray host the item can't register and the app quits when the window is closed.

**Not checked:**

- **Windows:** the template's Go code cross-compiles; nothing has been run.
- **Linux:** the default GTK 4 / WebKitGTK 6.0 build (not installed there); GNOME and KDE Plasma (their wallpaper and accent paths, GNOME's title bar drawn by GTK); a real tray (a stand-in watcher was used, not a panel's); real mouse and keyboard input; scaling above 1; the colour picker's GTK dialog.
- **The gallery in WebView2 and WebKitGTK.**
- **The Android sheet:** not compiled.
- **The components with a screen reader.**
- **Keyboard behaviour of each component by hand.** Checked by hand with real key presses: the menu bar panel (typing, ↓ into the list, ↑/↓, Enter, Escape clearing the search and then closing). Not checked by hand: Tab order with Full Keyboard Access, the menus' keys, the dialog's focus trap, the stepper and slider keys.

## Quirks and limits

- **Dark colours are written twice** in `tokens.css` (forced dark, and system dark), because CSS can't share one block between an attribute and a media query. A test keeps the two copies identical. `light-dark()` would avoid the copy, but WebKit resolves it inside custom properties against the root's theme, so it breaks scoped themes.
- **Colours built from other colours** (`--accent`, `--danger`, `--focus-ring`) are declared again in every theme scope. A custom property is computed where it is declared, so it has to be declared where the palette it reads is.
- **WebKit on macOS skips buttons with Tab** unless the system's keyboard navigation is on (see "Keyboard and accessibility minimums"); a keyboard-only path through an app needs lists or fields to land on.
- **The framed window uses `:has()`** (a docked side panel takes away the card's right margin; the frame colours `body`): Safari 15.4, WebView2 105, WebKitGTK 2.36 or newer, all older than what `color-mix()` already needs.
- **`color-mix()`** is used for hover and tint shades. That needs Safari 16.2, WebView2 111 or WebKitGTK 2.40, or newer.
- **Open at login on macOS** loses `--hidden` for a bundled app (SMAppService can't pass arguments), so the app opens with its window at login. See the template README.

- **A window that is hidden or fully covered doesn't redraw** (WebKit pauses its frames), so a theme change reaches it at once but shows, with its fade, when the window is seen again. Nothing is lost.
- **External palettes are written in place by matugen**, not atomically; a reader that catches it half-written treats it as broken and reads it again on the next change event.
- **Unsigned macOS builds** use `~/Library/Application Support/Goob/config/` rather than the App Group container, so they don't share a theme with signed builds.
- **Linux, light or dark:** WebKitGTK on GTK 3 follows only a dark GTK theme, not the desktop's dark style, so `go/theme` reads the portal's `color-scheme` on Linux and passes it to the page (`State.system`); `applyTheme` uses it for `system`. It is looked at every 2 s, so a switch of the desktop's style shows within 2 s.
- **Linux, colour from the desktop picture:** only GNOME and KDE Plasma say where their wallpaper is. On Hyprland and other wlroots desktops the default source falls back to the portal's accent colour (none on most of them), then to each app's own accent; matugen ("Another tool") is the way to follow the wallpaper there.
- **JS and Go seeds can differ in the last bit of a float** between platforms (V8's maths differs per system). For a picture that would only change the seed when two colours tie to one bit; it never happened in 344 test pictures. Wallpapers are always resolved in Go, so apps never disagree on them.

## Open questions

- **Suite theme, to confirm:** (1) `external.json` is a file of its own rather than fields in `theme.json`, so matugen can't overwrite the user's other choices; (2) when `external.json` is missing, apps keep their own accents rather than falling back to the wallpaper; (3) the tint is on by default, with its own switch; (4) light/dark is also suite-wide (the template lost its own Theme setting); (5) unsigned macOS builds share a separate fallback folder; (6) the dark accent sits in a narrow lightness band (white text 4.5:1 and 3:1 off the dark backgrounds), so dark-mode accents all look similarly bright.

- **Signing:** the media source contract's macOS checks and its runtime folder need the apps signed by one team, or all with one certificate of the user's own (own-certificate mode: no App Group, the folder is `~/Library/Application Support/Goob/run/`). An Apple Development certificate of that team works on the developer's own Mac (GoobBar runs that way), and so does a self-signed certificate (tried with GoobBar's host, test source and probes, and this repository's Go helper); a Developer ID build hasn't been tried. Ad hoc builds don't connect to each other.
- **Publishing `@goobkit/ui`:** `file:` paths work while every repo is local. Once they have remotes, use a git dependency or a private registry.

## App icons

`tools/icons/make.py <out folder>` draws every app's icon (a flat dark tile, the app's mark in pale green with a ":3" face), the menu bar and tray marks, and GoobLink's menu bar phone at each battery level. It needs `rsvg-convert`. Its header says where each file goes in an app's `build/` folder.

## Licence

GoobKit is under the [MIT licence](LICENSE). It vendors part of Material Color Utilities (Apache-2.0, `ui/src/lib/mcu/LICENSE`), and the template's stock Wails build assets (MIT, including the Wails logo as a placeholder icon) are to be replaced by each app. The full list, with every direct dependency's licence, is in [THIRD_PARTY.md](THIRD_PARTY.md).
