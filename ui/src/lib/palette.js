// Seed colour → the GoobKit colours a theme changes, for light and dark (contracts/theme.md, "From seed to colours").
//
// Works in Material's HCT space (hue, chroma, tone; tone is CIE L*): the accent keeps the seed's hue and chroma at
// the tone where it meets GoobKit's contrast minimums, and with `tint` the neutral backgrounds take the seed's hue at
// a very low chroma at their usual lightness. Every candidate is checked against the same pairs `npm test` checks for
// the fixed tokens, as the browser will draw them (sRGB hex, rgba overlays, color-mix), so the result holds for any
// seed by construction; the tests sweep the hue wheel to show it.
import { Hct } from './mcu/hct/hct.js'
import { contrast, over, darken, mix, normalizeHex } from './contrast.js'

const hexOf = (argb) => '#' + (argb & 0xffffff).toString(16).padStart(6, '0')
const argbOf = (h) => (0xff000000 | parseInt(h.slice(1), 16)) >>> 0

/** The fixed colours of tokens.css that the checks need (a test keeps these equal to tokens.css). */
export const base = {
  light: {
    bg: '#ffffff', surface: '#f2f2f4', raised: '#ffffff', separator: '#dedee2', fill: '#e9e9eb', field: '#ffffff',
    hover: 'rgba(0, 0, 0, 0.045)', text: '#1c1c1e', 'text-2': '#646469', placeholder: '#67676c', 'switch-off': '#8a8a8e',
    accent: '#006ff0', 'accent-text': '#0062d5',
  },
  dark: {
    bg: '#1e1e1e', surface: '#262628', raised: '#2c2c2e', separator: '#38383a', fill: '#3b3b3d', field: '#2c2c2e',
    hover: 'rgba(255, 255, 255, 0.06)', text: '#f5f5f7', 'text-2': '#aaaaaf', placeholder: '#a3a3a7', 'switch-off': '#76767a',
    accent: '#006ff0', 'accent-text': '#58a6ff',
  },
}

/** The tokens a palette may set, the same names as in tokens.css without "--". */
export const roles = ['accent', 'accent-text', 'bg', 'surface', 'raised', 'separator', 'fill', 'field']
const grounds = ['bg', 'surface', 'raised']
const neutrals = ['bg', 'surface', 'raised', 'separator', 'fill', 'field']

// tokens.css: --accent-hover / --accent-active are color-mix(in srgb, var(--accent) 90% / 82%, #000).
const HOVER = 90
const ACTIVE = 82

/** Every contrast rule a theme must keep, for one theme's colours `v`. Returns the failures (empty when fine). */
export function check(v) {
  const fails = []
  const need = (fg, bg, min, what) => {
    const r = contrast(fg, bg)
    if (r < min) fails.push(`${what}: ${fg} on ${bg} is ${r.toFixed(2)}, needs ${min}`)
  }
  const hovered = grounds.map((g) => over(v.hover, v[g]))
  // White on the accent fill, also hovered and pressed (buttons, selected rows, badges, menu highlight).
  for (const f of [v.accent, darken(v.accent, HOVER), darken(v.accent, ACTIVE)]) need('#ffffff', f, 4.5, 'on-accent')
  // The accent as a shape (switch on, slider fill, progress) against every background.
  for (const g of grounds) need(v.accent, v[g], 3, 'accent shape')
  // Accent-coloured text, at rest and under --hover.
  for (const g of [...grounds.map((x) => v[x]), ...hovered]) need(v['accent-text'], g, 4.5, 'accent-text')
  // Text on every background and fill.
  for (const t of ['text', 'text-2']) for (const g of [...grounds, 'fill', 'field']) need(v[t], v[g], 4.5, t)
  for (const g of ['field', ...grounds]) need(v.placeholder, v[g], 4.5, 'placeholder')
  for (const g of hovered) { need(v.placeholder, g, 4.5, 'placeholder on hover'); need(v['text-2'], g, 4.5, 'text-2 on hover') }
  for (const g of grounds) need(v['switch-off'], v[g], 3, 'switch-off')
  // The info notice (accent 12% over the background) and a pressed round icon button (accent 18% over the fill).
  need(v.text, mix(v.accent, v.bg, 12), 4.5, 'text on info notice')
  need(v['accent-text'], mix(v.accent, v.fill, 18), 3, 'accent icon on pressed button')
  return fails
}

// The first colour along `tones` (at the given hue and chroma, lowering the chroma if none fits) for which `ok` holds.
function find(hue, chroma, tones, ok) {
  for (const c of [chroma, chroma * 0.75, chroma * 0.5, chroma * 0.25, 0]) {
    for (const t of tones) {
      const h = hexOf(Hct.from(hue, c, t).toInt())
      if (ok(h)) return h
    }
  }
  return null
}

const range = (from, to, step) => {
  const out = []
  if (from >= to) for (let t = from; t >= to; t -= step) out.push(t)
  else for (let t = from; t <= to; t += step) out.push(t)
  return out
}

// Each neutral keeps its lightness (tone) and takes the seed's hue. In light mode the window background moves just
// off white so the tint shows; so close to white HCT's hue is unstable, so it is the tinted surface mixed with white.
function tinted(theme, hue, chroma) {
  const b = base[theme]
  const out = {}
  for (const n of neutrals) out[n] = hexOf(Hct.from(hue, chroma, Hct.fromInt(argbOf(b[n])).tone).toInt())
  if (theme === 'light') out.bg = mix(out.surface, '#ffffff', 30)
  return out
}

function forTheme(theme, seed, tint) {
  const s = Hct.fromInt(argbOf(seed))
  const v = { ...base[theme] }
  if (tint && s.chroma >= 4) {
    // A faint tint: at most chroma 4, less for a dull seed. Kept only if text still reads.
    const nc = Math.min(s.chroma / 10, 4)
    for (const c of [nc, nc / 2]) {
      const t = { ...v, ...tinted(theme, s.hue, c) }
      if (check(t).length === 0) { Object.assign(v, tinted(theme, s.hue, c)); break }
    }
  }
  const fails = (fn) => (h) => fn(h).length === 0
  const accentOk = (h) => {
    const t = { ...v, accent: h }
    if (contrast('#ffffff', h) < 4.5) return false
    for (const f of [darken(h, HOVER), darken(h, ACTIVE)]) if (contrast('#ffffff', f) < 4.5) return false
    for (const g of grounds) if (contrast(h, t[g]) < 3) return false
    return contrast(t.text, mix(h, t.bg, 12)) >= 4.5
  }
  // Light: as close to the seed's own lightness as white text allows (tone 30–50). Dark: the narrow band where the
  // fill stands out from the dark backgrounds and still carries white text (about tone 49–50).
  const accentTones = theme === 'light' ? range(Math.min(50, Math.max(30, s.tone)), 15, 0.25) : range(51, 45, 0.05)
  v.accent = find(s.hue, s.chroma, accentTones, accentOk) ?? base[theme].accent
  const textTones = theme === 'light' ? range(Math.min(46, Math.max(25, s.tone)), 5, 0.25) : range(Math.max(72, Math.min(85, s.tone)), 99, 0.25)
  // Light text on dark backgrounds glares when fully saturated: its chroma is held to 48 (Material's primary is 36–48).
  const textChroma = theme === 'dark' ? Math.min(s.chroma, 48) : s.chroma
  v['accent-text'] = find(s.hue, textChroma, textTones, fails((h) => check({ ...v, 'accent-text': h }))) ?? base[theme]['accent-text']
  const out = {}
  for (const r of roles) out[r] = v[r]
  return out
}

/**
 * The colours for a seed, light and dark: { light: { accent, 'accent-text', bg, … }, dark: { … } }.
 * `tint: false` leaves the backgrounds as they are. Returns null for something that isn't a colour.
 */
export function paletteFromSeed(seed, { tint = true } = {}) {
  const s = normalizeHex(seed)
  if (!s) return null
  return { seed: s, light: forTheme('light', s, tint), dark: forTheme('dark', s, tint) }
}

/**
 * A palette written by another tool (external.json), laid over the one made from its seed. Roles are taken as given,
 * except one that would break a contrast rule, which keeps the seed's.
 */
export function mergeExternal(external, { tint = true } = {}) {
  if (!external || typeof external !== 'object') return null
  const own = paletteFromSeed(external.seed, { tint })
  if (!own) return null
  for (const theme of ['light', 'dark']) {
    const given = external[theme]
    if (!given || typeof given !== 'object') continue
    const v = { ...base[theme], ...own[theme] }
    for (const r of roles) {
      const h = normalizeHex(given[r])
      if (!h) continue
      const before = check(v).length
      const prev = v[r]
      v[r] = h
      if (check(v).length > before) v[r] = prev
    }
    for (const r of roles) own[theme][r] = v[r]
  }
  return own
}

/** The CSS that puts a palette on the page, over tokens.css, for both themes and the scoped theme classes. */
export function themeCSS(p) {
  const decl = (v) => roles.map((r) => `--${r}: ${v[r]};`).join(' ')
  const r = 'html[data-gk-palette]'
  return [
    `${r}:root, ${r} .gk-theme-light { ${decl(p.light)} }`,
    `${r}[data-theme="dark"]:root, ${r} .gk-theme-dark { ${decl(p.dark)} }`,
    `@media (prefers-color-scheme: dark) { ${r}:root:not([data-theme="light"]) { ${decl(p.dark)} } }`,
  ].join('\n')
}

// ---------- On the page ----------

let registered = false
let fadeTimer
const FADE_MS = 400
// Registered as colours, the palette's custom properties can be animated: a cross-fade is a CSS transition on them.
function register() {
  if (registered) return true
  if (typeof CSS === 'undefined' || !CSS.registerProperty) return false
  for (const r of roles) {
    try {
      CSS.registerProperty({ name: `--${r}`, syntax: '<color>', inherits: true, initialValue: 'transparent' })
    } catch {
      // already registered (another copy of this module, or hot reload)
    }
  }
  registered = true
  // The transition, on while a fade runs (class on <html>), in a style of its own so it outlives the palette's.
  const fade = document.createElement('style')
  fade.id = 'gk-palette-fade'
  fade.textContent = `html.gk-palette-fading, html.gk-palette-fading .gk-theme-light, html.gk-palette-fading .gk-theme-dark { transition: ${roles.map((r) => `--${r} ${FADE_MS}ms ease`).join(', ')}; }`
  document.head.appendChild(fade)
  return true
}


/**
 * Puts a palette (from paletteFromSeed or mergeExternal) on the page, or takes it off with null (back to the
 * accent set with setAccent and the untinted backgrounds). `fade: true` cross-fades over 0.4 s, unless the user
 * asked for reduced motion.
 */
export function applyPalette(p, { fade = false } = {}) {
  if (typeof document === 'undefined') return
  const root = document.documentElement
  const reduced = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
  if (fade && !reduced && register()) {
    // Applied while the transition is on; cleared once the fade is over, so later hover changes are not slowed.
    root.classList.add('gk-palette-fading')
    clearTimeout(fadeTimer)
    fadeTimer = setTimeout(() => root.classList.remove('gk-palette-fading'), FADE_MS + 50)
  }
  let style = document.getElementById('gk-palette')
  if (!p) {
    style?.remove()
    delete root.dataset.gkPalette
    return
  }
  if (!style) {
    style = document.createElement('style')
    style.id = 'gk-palette'
    document.head.appendChild(style)
  }
  style.textContent = themeCSS(p)
  root.dataset.gkPalette = p.seed
}
