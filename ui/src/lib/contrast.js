// WCAG 2 contrast, and colours mixed the way the browser draws them. Used by the palette generator and the tests.

/** "#rrggbb" → [r, g, b] in 0–1. */
export const rgb = (h) => [1, 3, 5].map((i) => parseInt(h.slice(i, i + 2), 16) / 255)

/** [r, g, b] in 0–255 → "#rrggbb". */
export const hex = (c) => '#' + c.map((x) => Math.round(Math.max(0, Math.min(255, x))).toString(16).padStart(2, '0')).join('')

/** Relative luminance of "#rrggbb". */
export function luminance(h) {
  const [r, g, b] = rgb(h).map((v) => (v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4))
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

/** Contrast ratio between two "#rrggbb" colours, 1–21. */
export function contrast(a, b) {
  const [x, y] = [luminance(a), luminance(b)].sort((p, q) => q - p)
  return (x + 0.05) / (y + 0.05)
}

/** An rgba() overlay ("rgba(0, 0, 0, 0.045)") drawn over a colour. */
export function over(rgba, ground) {
  const [r, g, b, a] = rgba.match(/[\d.]+/g).map(Number)
  return hex(rgb(ground).map((x, i) => x * 255 * (1 - a) + [r, g, b][i] * a))
}

/** color-mix(in srgb, c p%, #000). */
export const darken = (h, p) => hex(rgb(h).map((x) => (x * 255 * p) / 100))

/** color-mix(in srgb, a p%, b). */
export const mix = (a, b, p) => hex(rgb(a).map((x, i) => (x * p + rgb(b)[i] * (100 - p)) * 2.55))

/** "#RGB" / "#rrggbb" in any case → "#rrggbb", or null. */
export function normalizeHex(v) {
  if (typeof v !== 'string') return null
  let m = v.trim().match(/^#([0-9a-f]{6})$/i)
  if (m) return '#' + m[1].toLowerCase()
  m = v.trim().match(/^#([0-9a-f])([0-9a-f])([0-9a-f])$/i)
  if (m) return ('#' + m[1] + m[1] + m[2] + m[2] + m[3] + m[3]).toLowerCase()
  return null
}
