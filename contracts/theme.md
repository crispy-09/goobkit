# Suite theme contract

**Version 1.** One small settings file that every Goob desktop app reads and watches, so the look chosen in any one app (light or dark, and the colour) changes all of them at once, including the ones already open. GoobKit implements it: `go/theme` (Go: folder, load, save, watch, and finding the colour of the wallpaper or of the system) and `@goobkit/ui` (colour → palette, applied to the page, and the Appearance pane). An app that uses both follows this document without writing any of it itself; adoption is in the [README](../README.md#adopting-the-suite-theme).

## In one paragraph

The file holds the appearance (`system`, `light`, `dark`), where the colour comes from (`wallpaper`, `system`, `custom`, `external`, or `app`), and one **seed colour**. Every app turns the seed into its full set of colours with the same GoobKit function, so the file stays tiny and no two apps can disagree. When the colour comes from the wallpaper or from the system, whichever running app notices a change first finds the new seed and writes it; the others see the file change and just read it. Apps watch the folder and apply a change within a fraction of a second.

## Where it lives

A shared **config** folder (not the runtime folder of the media source contract, which is for things that only exist while apps run):

| System | Folder |
| --- | --- |
| macOS | `config/` inside the App Group container `<TeamID>.dev.goob`, beside `run/`: `~/Library/Group Containers/<TeamID>.dev.goob/config/` |
| Linux | `$XDG_CONFIG_HOME/goob/`, or `~/.config/goob/` when `XDG_CONFIG_HOME` is unset or not an absolute path |
| Windows | `%APPDATA%\Goob\` (the known folder `FOLDERID_RoamingAppData`, read with `SHGetKnownFolderPath`, not from the environment) |

- **macOS:** the container's path comes from `containerURLForSecurityApplicationGroupIdentifier:`, exactly as in the media source contract ("The runtime folder", macOS), which also covers signing and the entitlement. A build **without a Team ID** (ad hoc, as `wails3 build` makes by default, or signed with a certificate the user made, which has no Team ID) can't name the group; it uses `~/Library/Application Support/Goob/config/` instead. Builds without a Team ID then share a theme among themselves, but not with team-signed builds.
- **Who creates it:** whichever app writes first, with `mkdir` mode `0700` (a "file exists" error from a race is fine). Nobody deletes it. Unlike the runtime folder, nothing secret is kept here, so a folder with other permissions is still used.
- **Development setting:** `GOOB_CONFIG_DIR=<folder>` (an absolute path) in an app's environment replaces the folder above (tests, and running two copies against a scratch folder). Only development builds honour it (Go: built with `-tags goobdev`; GoobBar: its development build); a shipped app ignores it, so its environment can't point it at another theme file.

Files in the folder:

| File | Written by | What |
| --- | --- | --- |
| `theme.json` | Goob apps | The settings below. |
| `theme.lock` | Goob apps | Held while a Goob app changes `theme.json` (below). Empty. |
| `external.json` | another tool (matugen) | A full palette, used when the colour source is `external` (below). Goob apps never write it. |

## The file

`theme.json`, UTF-8 JSON, at most 64 KiB, mode `0600`:

```json
{
  "version": 1,
  "appearance": "system",
  "source": "wallpaper",
  "custom": "#3a6ea5",
  "tint": true,
  "seed": "#5b7a99",
  "seedFrom": "wallpaper:8c41d2e07a3f"
}
```

| Field | Values | Default | Meaning |
| --- | --- | --- | --- |
| `version` | whole number | `1` | This document's version. |
| `appearance` | `system`, `light`, `dark` | `system` | `system` follows the operating system's setting (on Linux the desktop portal's `color-scheme`, which the apps read themselves: WebKitGTK on GTK 3 doesn't follow it). |
| `source` | `wallpaper`, `system`, `custom`, `external`, `app` | `wallpaper` | Where the colour comes from (below). |
| `custom` | `#rrggbb` | none | The colour the user picked for `custom`. Kept when another source is chosen, so switching back finds it again. |
| `tint` | `true`, `false` | `true` | Whether the backgrounds take a faint tint of the colour. Ignored for `app`. |
| `seed` | `#rrggbb` | none | The colour found for `wallpaper` or `system`. Written by whichever app resolved it. |
| `seedFrom` | `<source>:<12 hex digits>` | none | What `seed` was found from: the source, and a fingerprint of the input (the wallpaper's path, size and modification time, or the accent colour), the first 12 hex digits of its SHA-256. A `seed` whose `seedFrom` names another source than `source` is stale and not used. |

Colour values are `#` and six hexadecimal digits, either case; readers lower-case them.

### Colour sources

| `source` | The seed is | When there is none |
| --- | --- | --- |
| `wallpaper` | the main colour of the desktop picture: the picture scaled down to at most 128 px, quantised, and scored the way Material's colour utilities do (`QuantizerCelebi` + `Score`, with Material's own fallback replaced by the next row) | the system accent colour, found and written the same way; and if that can't be read either, the app's own accent |
| `system` | the operating system's accent colour | the app's own accent |
| `custom` | `custom` | the app's own accent |
| `external` | the palette in `external.json` (below), and its `seed` for anything it doesn't set | the app's own accent |
| `app` | none: each app keeps its own accent and the backgrounds are not tinted (the look before this contract) | – |

**The default is `wallpaper`**: with no file at all, every app takes its colour from the desktop picture.

### Reading

A reader never fails because of this file. It uses the defaults when:

- **the file is missing** (and doesn't create it just to read);
- **it isn't valid JSON or isn't an object, or is larger than 64 KiB** (also what a reader sees during a non-atomic write by a foreign tool: it reads again on the next change);
- **`version` is higher than the reader's.** The reader can't know what changed, so it shows its own defaults and **never writes the file** (its Appearance pane says the theme was set by a newer version of a Goob app, and its controls are off).

Field by field, a missing field, a wrongly typed one or an unknown value (a source it doesn't know, a colour that isn't `#rrggbb`) is read as that field's default; the rest of the file still counts. Fields a reader doesn't know are ignored.

### Writing

1. **Lock:** open `theme.lock` (created mode `0600`) and take an exclusive lock on it (`flock` on macOS and Linux, `LockFileEx` on Windows), waiting at most 2 seconds. A writer that can't get the lock gives up on this change and says so (the pane shows a short error; a resolver tries again on its next check).
2. **Read** `theme.json` again under the lock and change only the fields being changed. Fields the writer doesn't know are kept as they were.
3. **Write atomically:** a temporary file in the same folder (mode `0600`), then rename it over `theme.json` (on Windows `MoveFileEx` with `MOVEFILE_REPLACE_EXISTING`). A reader therefore sees the old file or the new one, never half of one.
4. **Skip writes that change nothing:** if the result equals what is on disk, nothing is written (so two apps resolving the same wallpaper write once).
5. Unlock.

A writer **never writes a file whose `version` is higher than its own.** A file that isn't valid JSON is replaced only by a change the user makes (in the Appearance pane), never by a resolver.

### Resolving the seed

When `source` is `wallpaper` or `system`, every running Goob app that resolves (all of them by default; an app may opt out and only read) checks its input every 2 seconds and right after the file changes:

1. It computes the input's fingerprint cheaply: for `system`, the accent colour; for `wallpaper`, the picture's path, size and modification time (no decoding).
2. If `seedFrom` already equals `<source>:<fingerprint>`, it does nothing: another app (or itself) has done the work.
3. Otherwise it finds the seed (for the wallpaper: decoding and quantising a small thumbnail, a few tens of milliseconds) and writes `seed` and `seedFrom` as in "Writing", under the lock and only if `source` is still the same.

Two apps noticing the same change at the same moment both compute the same seed from the same input; the second one finds the same values on disk under the lock and writes nothing. Two apps disagreeing (a newer GoobKit scoring a picture differently) would rewrite each other only when the wallpaper changes, not in a loop, because each one stops at step 2 once the fingerprint matches.

Where the input comes from:

| System | Accent colour | Wallpaper |
| --- | --- | --- |
| macOS | `NSColor.controlAccentColor` in sRGB (Graphite gives grey; "Multicolour" gives the system blue) | `NSWorkspace desktopImageURLForScreen:` for the main screen; decoded with ImageIO (JPEG, PNG, HEIC and the rest), which also scales it down |
| Windows | `HKCU\Software\Microsoft\Windows\DWM\AccentColor` (DWORD, `0xAABBGGRR`) | `HKCU\Control Panel\Desktop\WallPaper`; when that file is missing, `%APPDATA%\Microsoft\Windows\Themes\TranscodedWallpaper` |
| Linux | the desktop portal: `org.freedesktop.portal.Settings.ReadOne("org.freedesktop.appearance", "accent-color")`, three doubles 0–1 (GNOME 47+, KDE 6) | GNOME: `gsettings get org.gnome.desktop.background picture-uri` (`picture-uri-dark` when the system is dark); KDE Plasma: `Image=` under `[Containments][…][Wallpaper][org.kde.image][General]` in `~/.config/plasma-org.kde.plasma.desktop-appletsrc`; other desktops (Hyprland, Sway, …): none, so the accent colour fallback applies, and matugen (`external`) is the way to follow the wallpaper |

A picture that can't be found or decoded (a dynamic or video wallpaper, a format Go doesn't read on Linux and Windows: JPEG, PNG and GIF are read) counts as "no wallpaper" and the fallback in "Colour sources" applies.

### `external.json`

Written by another tool, normally [matugen](https://github.com/InioX/matugen) from the template in `contrib/matugen/`. Goob apps only read it, and only when `source` is `external`:

```json
{
  "version": 1,
  "seed": "#6d5e0f",
  "light": { "accent": "#6d5e0f", "accent-text": "#6d5e0f", "bg": "#fff9ed", "surface": "#f7f0e2", "raised": "#fff9ed", "separator": "#e0d9cb", "fill": "#ece6d7", "field": "#fff9ed" },
  "dark":  { "accent": "#6d5e0f", "accent-text": "#dbc66e", "bg": "#15130b", "surface": "#1e1b13", "raised": "#26241a", "separator": "#36342a", "fill": "#38352b", "field": "#26241a" }
}
```

- `seed` is required; `light` and `dark` are optional. Their keys are GoobKit token names (without `--`), and only these are taken: `accent`, `accent-text`, `bg`, `surface`, `raised`, `separator`, `fill`, `field`. Unknown keys are ignored. A missing role comes from the seed, as for any other source.
- **Roles are used as given, with one guard:** a role that would break GoobKit's contrast minimums (README, "Contrast") against the colours it is drawn with is replaced by the one made from the seed. So a palette can restyle every Goob app but can't make text unreadable.
- The same reading rules apply: a missing, broken or newer `external.json`, or one without a `seed`, is ignored, and each app keeps its own accent until a usable one is written.
- It is a separate file, not fields in `theme.json`, so that a tool that knows nothing of the lock, the other fields or atomic writes (matugen writes in place) can't clobber the user's other choices.

## From seed to colours

Every app turns a seed into colours with `paletteFromSeed` from `@goobkit/ui`. It works in Material's HCT colour space (hue, chroma, tone), using the seed's hue and chroma at the tones that meet GoobKit's contrast minimums:

- **Changes:** `--accent` (fills) and `--accent-text` (text and thin icons) for light and dark, and so everything made from them: hover and press shades, the selection, the focus ring, the info notice. With `tint`, the neutral backgrounds (`--bg`, `--surface`, `--raised`, `--separator`, `--fill`, `--field`) take the seed's hue at a very low chroma, at the same lightness as the untinted ones. The framed window's colours (`--frame`, `--card`, `--card-group`, `--card-border`) are not roles of their own: `tokens.css` makes them from these backgrounds, so they follow the palette without anything in this file or in `derived`.
- **Stays:** the text colours, `--on-accent` (white), danger, success, the warning and error notices, the palette of named hues (sidebar tiles), shadows.
- **Guarantee:** every pair GoobKit tests meets the same minimum for every seed (tested across the hue wheel and for grey, black, white and pure yellow). A grey seed gives a grey accent (macOS Graphite).

Because the function is part of GoobKit, apps built on different GoobKit versions can draw a seed slightly differently; the file never holds derived colours, so updating GoobKit is enough to bring them back in line.

### Apps that can't run the palette code

`paletteFromSeed` exists in JavaScript (and the seed extraction also in Go). A native app that can't run it (GoobBar is Swift) must not approximate: whoever writes `seed` also writes what it derives, so every reader shows exactly the same colours.

- `theme.json` carries `"derived": {"for": "#rrggbb", "tint": true, "light": {"accent": "#…", "accentText": "#…", "onAccent": "#…"}, "dark": {…}}`. `for` and `tint` say which seed and tint setting the values were made from. `onAccent` is whatever the palette code uses for text on the accent (white today).
- A reader uses `derived` only when `for` equals the seed in force (and `tint` matches); otherwise it falls back to its own app accent until a writer catches up. A block is **stale** when `for` or `tint` differs from what is in force, or a colour is missing or not `#rrggbb`; values that merely differ from what the writer itself would compute are not stale, so two apps on different GoobKit versions don't rewrite each other's block for ever. With `source: external`, a native app takes the roles it needs straight from `external.json` (they are plain colours) and uses `derived`, made from that file's seed, only for roles the file leaves out. Apps that can run the palette code ignore `derived` when reading and derive for themselves, so a stale block can never spread.
- Every writer that can run the palette code (any Wails app; the Go module has the port) fills `derived` whenever it writes a seed, and repairs a missing or stale block when it notices one, under the same lock and "skip when nothing changed" rules as any other write. `source: app` has no shared seed and therefore no `derived`.

## Local overrides

An app may colour itself from something of its own for a while, such as GoobMusic following the artwork of the song that is playing. Such an override is **local to that app, never written to `theme.json`** and never seen by the other apps. The app applies its own seed with the same functions (`paletteFromSeed`, `applyPalette`, `seedFromImage`); the appearance still comes from the file, and when the override ends the app goes back to the suite's colour. An app that offers this has its own switch for it, in its own settings.

## What each app does

- reads `theme.json` at start, watches the folder (file system events, with a re-check every few seconds in case one is missed), and applies changes as they come, without a restart;
- follows the reading rules: defaults for a missing, broken or newer file, field-by-field defaults, never crashes;
- writes only under the lock, atomically, keeping fields it doesn't know, never over a newer `version`;
- resolves `wallpaper` and `system` as above (or opts out and only reads);
- derives its colours with GoobKit's `paletteFromSeed`, not its own;
- shows the shared Appearance pane (GoobKit's `AppearancePane`), so the setting looks and reads the same everywhere;
- never writes a local override to the file.

## Android

The phone apps follow the same idea with the system's own tools: see `android/README.md`.

## What has been tried

See the README ("What has been checked", Suite theme): on macOS the Go module and the template app, two copies running against one folder. Windows and Linux: built, not run.
