# Android

`GoobTokens.kt` holds GoobKit's colours, spacing, radii, type scale and durations as Jetpack Compose values, and `GoobTheme(accent) { … }`, which also fills a Material 3 colour scheme. `npm test` checks that its colours match `ui/src/tokens.css`. It hasn't been compiled (no Android toolchain on the Mac this was written on).

## The framed window

The desktop apps draw their window as a frame (`--frame`) holding the sidebar and bars, with the page in a rounded card (`--card`, outlined with `--card-border`, radius `--radius-card` 14 px) and settings groups inside it on `--card-group`. These are not colours of their own: `--frame` and `--card-group` are `--surface`, `--card` is `--bg` in light and `--raised` in dark (`--card-border` is `--separator` in light and a mix of `--separator` and `--text` in dark). `GoobColors` has them as `frame`, `card` and `cardGroup`, made the same way. A phone screen has no frame, so the phone apps need nothing for it; a screen that wants the card look (a tablet layout, a sheet) uses these three and a 14 dp radius.

## Following the suite theme

The desktop apps share one theme file (`../contracts/theme.md`). The phone can't read that file, and doesn't need to for most of it: Android has its own equivalent. How the phone apps (GoobLink) follow, by colour source:

| Desktop source | On the phone |
| --- | --- |
| `wallpaper` (the default) | **Material You dynamic colour**: `dynamicLightColorScheme(context)` / `dynamicDarkColorScheme(context)` (Android 12+), which Android already derives from the phone's own wallpaper. The phone follows its wallpaper, the computer its own; the two match only if the pictures do. |
| `system` | The same dynamic colour: on Android the "system accent" and the wallpaper colours are one setting (Wallpaper & style). |
| `custom` | The seed has to travel: GoobLink sends the desktop's `custom` colour to the phone over its own link when it changes, and the phone builds its scheme from it with the same steps as `paletteFromSeed` (HCT tones; `com.google.android.material.color.utilities` or a Kotlin port of `ui/src/lib/palette.js`). Not built: it belongs to GoobLink's protocol. |
| `external` | As `custom`, sending `external.json`'s seed. |
| `app` | `GoobTheme(accent)` as today, with the app's own accent. |
| appearance | The phone follows its own light/dark setting (`isSystemInDarkTheme()`); the desktop's choice isn't sent. |

What `GoobTheme` would need for this: an optional seed (or a dynamic scheme) that replaces `accent` and `accentText` the way `paletteFromSeed` does, keeping the fixed text colours and the contrast rules. Not written yet; it comes with GoobLink.
