// The suite theme's palettes: every seed, across the hue wheel and the awkward corners, keeps GoobKit's contrast
// rules in both themes, with and without the background tint.
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { paletteFromSeed, mergeExternal, themeCSS, check, base, roles } from './palette.js'
import { seedFromPixels } from './seed.js'
import { Hct } from './mcu/hct/hct.js'
import { contrast } from './contrast.js'

const css = readFileSync(new URL('../tokens.css', import.meta.url), 'utf8')
function block(selectorStart) {
  const i = css.indexOf(selectorStart)
  const open = css.indexOf('{', i)
  const vars = {}
  for (const m of css.slice(open + 1, css.indexOf('}', open)).matchAll(/--([a-z0-9-]+):\s*([^;]+);/g)) vars[m[1]] = m[2].trim()
  return vars
}

test('the generator starts from the colours in tokens.css', () => {
  for (const [theme, sel] of [['light', ':root, .gk-theme-light {'], ['dark', ':root[data-theme="dark"], .gk-theme-dark {']]) {
    const v = block(sel)
    for (const [k, want] of Object.entries(base[theme])) {
      if (k === 'accent') assert.equal(want, v['palette-blue'], `${theme} accent`)
      else if (k === 'accent-text') assert.equal(want, v['palette-blue-text'], `${theme} accent-text`)
      else assert.equal(want, v[k], `${theme} ${k}`)
    }
    assert.deepEqual(check(base[theme]), [], `${theme}: the untouched tokens pass the same checks`)
  }
})

const hexOf = (argb) => '#' + (argb & 0xffffff).toString(16).padStart(6, '0')

// Seeds: every 5° of hue at four chromas and three tones, plus the corners that break naive generators.
const seeds = new Set()
for (let h = 0; h < 360; h += 5) for (const c of [6, 24, 48, 120]) for (const t of [15, 50, 85]) seeds.add(hexOf(Hct.from(h, c, t).toInt()))
const awkward = [
  '#ffff00', '#ffee00', '#d4ff00', '#00ffff', '#ff00ff', '#ff0000', '#00ff00', '#0000ff', // pure and near-pure
  '#808080', '#8c8c8c', '#7f8081', '#777b7f', // greys and near-greys (macOS Graphite is #8c8c8c)
  '#000000', '#050505', '#0a0a14', '#140a00', // black and near-black
  '#ffffff', '#fafafa', '#fffff0', '#f5f0ff', // white and near-white
  '#006ff0', '#3a6ea5', '#ff9500', '#a2845e', '#e5c07b', // ordinary picks, brown, muted gold
]
for (const a of awkward) seeds.add(a)

test(`${seeds.size} seeds keep every contrast rule, light and dark, tinted and not`, () => {
  let pairs = 0
  for (const seed of seeds) {
    for (const tint of [true, false]) {
      const p = paletteFromSeed(seed, { tint })
      for (const theme of ['light', 'dark']) {
        const v = { ...base[theme], ...p[theme] }
        assert.deepEqual(check(v), [], `${seed} ${theme} tint=${tint}`)
        // The main pairs again, written out here rather than through check(), so a mistake there can't hide one.
        const at = `${seed} ${theme} tint=${tint}`
        assert.ok(contrast('#ffffff', v.accent) >= 4.5, `${at}: white on accent`)
        for (const g of ['bg', 'surface', 'raised']) {
          assert.ok(contrast(v.accent, v[g]) >= 3, `${at}: accent on ${g}`)
          assert.ok(contrast(v['accent-text'], v[g]) >= 4.5, `${at}: accent-text on ${g}`)
          assert.ok(contrast(v['text-2'], v[g]) >= 4.5, `${at}: text-2 on ${g}`)
        }
        assert.ok(contrast(v['text-2'], v.fill) >= 4.5, `${at}: text-2 on fill`)
        pairs++
      }
    }
  }
  assert.ok(pairs >= 4 * seeds.size)
})

test('the accent keeps the seed\'s hue when it has one', () => {
  for (let h = 0; h < 360; h += 15) {
    const seed = hexOf(Hct.from(h, 60, 50).toInt())
    const p = paletteFromSeed(seed)
    for (const theme of ['light', 'dark']) {
      const got = Hct.fromInt(parseInt(p[theme].accent.slice(1), 16) | 0xff000000).hue
      const d = Math.abs(((got - Hct.fromInt(parseInt(seed.slice(1), 16) | 0xff000000).hue + 540) % 360) - 180)
      assert.ok(d < 8, `${seed} ${theme}: hue moved ${d.toFixed(1)}°`)
    }
  }
})

test('grey seeds give a grey accent and no tint', () => {
  const p = paletteFromSeed('#8c8c8c')
  assert.equal(p.light.surface, base.light.surface)
  const a = Hct.fromInt(parseInt(p.light.accent.slice(1), 16) | 0xff000000)
  assert.ok(a.chroma < 3)
})

test('the same seed always gives the same palette', () => {
  assert.deepEqual(paletteFromSeed('#3A6EA5'), paletteFromSeed('#3a6ea5'))
  assert.equal(paletteFromSeed('blue'), null)
  assert.equal(paletteFromSeed(''), null)
})

test('an external palette is used as given, except roles that would break a contrast rule', () => {
  const ext = {
    seed: '#6d5e0f',
    light: { accent: '#5a4c00', bg: '#fffbf0', 'accent-text': '#ffff00', bogus: '#000000', fill: 'nope' },
    dark: { 'accent-text': '#dbc66e' },
  }
  const p = mergeExternal(ext)
  assert.equal(p.light.accent, '#5a4c00')
  assert.equal(p.light.bg, '#fffbf0')
  assert.notEqual(p.light['accent-text'], '#ffff00') // 1.07:1 on white: replaced by the seed's
  assert.equal(p.dark['accent-text'], '#dbc66e')
  assert.ok(!('bogus' in p.light))
  for (const theme of ['light', 'dark']) assert.deepEqual(check({ ...base[theme], ...p[theme] }), [])
  assert.equal(mergeExternal({ light: {} }), null) // no seed
})

test('themeCSS sets every role for both themes and the scoped classes', () => {
  const text = themeCSS(paletteFromSeed('#3a6ea5'))
  for (const sel of ['.gk-theme-light', '.gk-theme-dark', '[data-theme="dark"]', 'prefers-color-scheme: dark']) assert.ok(text.includes(sel))
  for (const r of roles) assert.equal(text.split(`--${r}:`).length - 1, 3)
})

test('seedFromPixels finds the main colour and none in a grey picture', () => {
  const fill = (argb, n) => new Array(n).fill(argb)
  const red = seedFromPixels(fill(0xffd03030, 400))
  assert.ok(red && contrast(red, '#d03030') < 1.2, red)
  // 70 % muted blue, 30 % grey: the blue
  const mixed = seedFromPixels([...fill(0xff3a6ea5, 700), ...fill(0xff808080, 300)])
  assert.equal(mixed, '#3a6ea5')
  assert.equal(seedFromPixels(fill(0xff808080, 500)), null)
  assert.equal(seedFromPixels([...fill(0xff000000, 300), ...fill(0xffffffff, 300)]), null)
  assert.equal(seedFromPixels(fill(0x00ff0000, 100)), null) // transparent
})
