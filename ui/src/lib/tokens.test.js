// Keeps the token files honest: the two copies of the dark colours in tokens.css must match, and the Android sheet
// (android/GoobTokens.kt) must have the same colours as tokens.css.
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'

const css = readFileSync(new URL('../tokens.css', import.meta.url), 'utf8')
const kt = readFileSync(new URL('../../../android/GoobTokens.kt', import.meta.url), 'utf8')

function block(selectorStart) {
  const i = css.indexOf(selectorStart)
  assert.ok(i >= 0, `missing block ${selectorStart}`)
  const open = css.indexOf('{', i)
  const close = css.indexOf('}', open)
  const vars = {}
  for (const m of css.slice(open + 1, close).matchAll(/--([a-z0-9-]+):\s*([^;]+);/g)) vars[m[1]] = m[2].trim()
  return vars
}

const light = block(':root, .gk-theme-light {')
const dark = block(':root[data-theme="dark"], .gk-theme-dark {')
const systemDark = block(':root:not([data-theme="light"]) {')

/** "#0a7cff" → "FF0A7CFF", "rgba(0, 0, 0, 0.045)" → "0B000000" (Compose ARGB). */
function argb(v) {
  let m = v.match(/^#([0-9a-f]{6})$/i)
  if (m) return ('FF' + m[1]).toUpperCase()
  m = v.match(/^rgba\((\d+),\s*(\d+),\s*(\d+),\s*([\d.]+)\)$/)
  if (m) {
    const hex = (n) => Number(n).toString(16).padStart(2, '0')
    return (hex(Math.round(Number(m[4]) * 255)) + hex(m[1]) + hex(m[2]) + hex(m[3])).toUpperCase()
  }
  return null
}

const camel = (name) => name.replace(/-([a-z0-9])/g, (_, c) => c.toUpperCase())

test('the forced-dark and system-dark colour lists are identical', () => {
  assert.deepEqual(systemDark, dark)
})

test('light and dark define the same tokens', () => {
  assert.deepEqual(Object.keys(dark).sort(), Object.keys(light).sort())
})

for (const [theme, vars, Suffix] of [['light', light, 'Light'], ['dark', dark, 'Dark']]) {
  test(`Android ${theme} colours match tokens.css`, () => {
    const section = kt.slice(kt.indexOf(`// tokens: ${theme}\n`), kt.indexOf('// end tokens', kt.indexOf(`// tokens: ${theme}\n`)))
    let checked = 0
    for (const [name, value] of Object.entries(vars)) {
      const want = argb(value)
      if (!want) continue // shadows: not colours on Android
      if (name.startsWith('palette-')) {
        const kname = name.slice(8).split('-').map((w) => w[0].toUpperCase() + w.slice(1)).join('') + Suffix
        const m = kt.match(new RegExp(`val ${kname} = Color\\(0x([0-9A-F]{8})\\)`))
        assert.ok(m, `GoobPalette.${kname} missing`)
        assert.equal(m[1], want, `GoobPalette.${kname}`)
      } else {
        const m = section.match(new RegExp(`\\b${camel(name)} = Color\\(0x([0-9A-F]{8})\\)`))
        assert.ok(m, `${theme}.${camel(name)} missing in GoobTokens.kt`)
        assert.equal(m[1], want, `${theme}.${camel(name)}`)
      }
      checked++
    }
    assert.ok(checked > 20)
  })
}

// Contrast (WCAG 2): text 4.5:1 at the sizes the components use, controls' shapes 3:1.
const rgb = (h) => [1, 3, 5].map((i) => parseInt(h.slice(i, i + 2), 16) / 255)
const lum = (h) => {
  const [r, g, b] = rgb(h).map((v) => (v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4))
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}
const ratio = (a, b) => {
  const [x, y] = [lum(a), lum(b)].sort((p, q) => q - p)
  return (x + 0.05) / (y + 0.05)
}
const hues = ['blue', 'teal', 'green', 'indigo', 'purple', 'pink', 'orange', 'red']

// Overlays and mixes as the browser draws them: rgba() over a colour, and color-mix(in srgb, x p%, #000).
const hex = (c) => '#' + c.map((x) => Math.round(Math.max(0, Math.min(255, x))).toString(16).padStart(2, '0')).join('')
const over = (rgba, ground) => {
  const [r, g, b, a] = rgba.match(/[\d.]+/g).map(Number)
  return hex(rgb(ground).map((x, i) => x * 255 * (1 - a) + [r, g, b][i] * a))
}
const mixPercent = (name) => Number(css.match(new RegExp(`--${name}: color-mix\\(in srgb, var\\(--[a-z]+\\) (\\d+)%, #000\\)`))[1])
const darken = (h, p) => hex(rgb(h).map((x) => x * 255 * p / 100))

for (const [theme, v] of [['light', light], ['dark', dark]]) {
  const grounds = ['bg', 'surface', 'raised']
  const check = (fg, bgs, min) => {
    for (const b of bgs) assert.ok(ratio(v[fg] ?? fg, v[b] ?? b) >= min, `${theme}: ${fg} on ${b} is ${ratio(v[fg] ?? fg, v[b] ?? b).toFixed(2)}, needs ${min}`)
  }
  test(`${theme}: contrast in hover, press and highlight states`, () => {
    const hovered = grounds.map((g) => over(v.hover, v[g]))
    for (const h of hues) {
      // Hovered and pressed buttons (primary, danger, round-accent): white stays at least 4.5:1.
      for (const state of ['hover', 'active']) {
        const fill = darken(v[`palette-${h}`], mixPercent(`accent-${state}`))
        check('#ffffff', [fill], 4.5)
      }
      // Accent-coloured text on a hover background (toast action, plain button).
      check(`palette-${h}-text`, hovered, 4.5)
      // A switch that is on, a slider's fill: the accent shape against every background, 3:1.
      check(`palette-${h}`, grounds, 3)
    }
    // Placeholders and the search field's icons sit on --hover over the background (the search field).
    check('placeholder', hovered, 4.5)
    check('text-2', hovered, 4.5)
  })
}

for (const [theme, v] of [['light', light], ['dark', dark]]) {
  const grounds = ['bg', 'surface', 'raised']
  const check = (fg, bgs, min) => {
    for (const b of bgs) assert.ok(ratio(v[fg] ?? fg, v[b] ?? b) >= min, `${theme}: ${fg} on ${b} is ${ratio(v[fg] ?? fg, v[b] ?? b).toFixed(2)}, needs ${min}`)
  }
  test(`${theme}: contrast`, () => {
    for (const h of hues) {
      check('#ffffff', [`palette-${h}`], 4.5)             // white text on accent fills: buttons, selected rows, badges
      check(`palette-${h}-text`, grounds, 4.5)            // accent-coloured text
    }
    check('text', [...grounds, 'fill', 'field'], 4.5)
    check('text-2', [...grounds, 'fill', 'field'], 4.5)
    check('placeholder', ['field', ...grounds], 4.5)
    check('switch-off', grounds, 3)
    check('on-notice', ['notice'], 4.5)
    check('on-error', ['error-bg'], 4.5)
  })
}

// The framed window's colours are made from the checked grounds (bg, surface, raised), so every contrast rule above
// and every suite palette (which sets those grounds) holds on the frame, in the card and in a settings group inside it.
for (const [theme, v] of [['light', light], ['dark', dark]]) {
  test(`${theme}: the frame, the card and its groups are checked grounds, and tell apart`, () => {
    const ground = (name) => {
      const m = v[name]?.match(/^var\(--(bg|surface|raised)\)$/)
      assert.ok(m, `${theme}: --${name} is ${v[name]}, not one of --bg, --surface, --raised`)
      return m[1]
    }
    const frame = ground('frame'), card = ground('card'), group = ground('card-group')
    assert.notEqual(v[card], v[frame], `${theme}: the card must differ from the frame`)
    assert.notEqual(v[card], v[group], `${theme}: settings groups must differ from the card`)
  })
}
