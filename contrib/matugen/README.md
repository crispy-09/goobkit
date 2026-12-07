# matugen template

[matugen](https://github.com/InioX/matugen) makes a Material palette from a wallpaper and writes it through templates. `external.json` here is a template that writes the suite theme's `external.json` (`contracts/theme.md`, "external.json"), so the Goob apps take matugen's colours.

## Enable it

Add to matugen's `config.toml` (on Linux `~/.config/matugen/config.toml`):

```toml
[templates.goob]
input_path = '~/projects/goobeco/GoobKit/contrib/matugen/external.json'
output_path = '~/.config/goob/external.json'
```

`output_path` is the suite's config folder plus `external.json`: on Linux `$XDG_CONFIG_HOME/goob/` (usually `~/.config/goob/`), on Windows `%APPDATA%\Goob\`, on macOS the `config` folder in the Goob App Group container (`goobtheme folder` prints it). Copy the template elsewhere first if GoobKit's folder may move.

Then, in any Goob app, **Settings → Appearance → Colour from: Another tool**. From then on every `matugen image <picture>` recolours all open Goob apps. Light or dark still follows the Appearance setting, not matugen's mode: the file carries both.

## What it maps

| GoobKit | matugen (Material) light | dark |
| --- | --- | --- |
| `seed` | `source_color` | |
| `accent` | `primary` | (made from the seed: Material's dark primary is too light for white text) |
| `accent-text` | `primary` | `primary` |
| `bg` | `surface` | `surface` |
| `surface` | `surface_container_low` | `surface_container` |
| `raised` | `surface_container_lowest` | `surface_container_high` |
| `separator` | `outline_variant` | `outline_variant` |
| `fill` | `surface_container_highest` | `surface_container_highest` |
| `field` | `surface_container_lowest` | `surface_container_high` |

The apps use these as given, except a role that would break GoobKit's contrast minimums, which is replaced by the one made from the seed.

## Checked

**Run with matugen 4.2 on Linux** (Arch, a scratch config folder): `matugen -c <config> color hex '#6d5e0f'` and `matugen -c <config> image <picture> --prefer saturation` both wrote a valid `external.json` from this template; a Goob app set to *Another tool* took the palette (dark background, surfaces and accent text as given, the accent fill made from the seed) and recoloured when matugen ran again while it was open. matugen 4 asks which colour to use when a picture has several, and fails when there is no terminal to ask; pass `--prefer` (`saturation`, `darkness`, …) when running it from a script or a key binding. Also checked: the template's role mapping, filled from Material Color Utilities 0.4.0's tonal-spot scheme (the scheme matugen uses by default) for 108 seeds around the hue wheel, passes GoobKit's contrast checks with every role used as given. matugen writes the file in place rather than atomically; an app that reads it half-written treats it as broken and reads it again on the next change.
