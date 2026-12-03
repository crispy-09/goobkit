// Small formatters the components share.

/** 0 → "0:00", 75 → "1:15", 3725 → "1:02:05". Negative or missing values show as "0:00". */
export function formatTime(seconds) {
  const s = Number.isFinite(seconds) && seconds > 0 ? Math.floor(seconds) : 0
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  const sec = String(s % 60).padStart(2, '0')
  return h > 0 ? `${h}:${String(m).padStart(2, '0')}:${sec}` : `${m}:${sec}`
}

/** Clamp to [min, max] and snap to the step grid that starts at min. */
export function snap(value, min, max, step) {
  let v = Math.min(max, Math.max(min, value))
  if (step > 0) {
    v = min + Math.round((v - min) / step) * step
    // Avoid 0.30000000000000004 from float steps.
    const decimals = (String(step).split('.')[1] || '').length
    v = Number(v.toFixed(decimals))
    if (v > max) v -= step
  }
  return v
}

/** Platform for shortcut labels: "mac" shows ⌘, others show Ctrl. */
export function platform() {
  if (typeof navigator === 'undefined') return 'other'
  return /Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent) ? 'mac' : 'other'
}

/** "Mod+Shift+F" → "⇧⌘F" on the Mac, "Ctrl+Shift+F" elsewhere. */
export function formatShortcut(spec, os = platform()) {
  if (!spec) return ''
  const parts = spec.split('+')
  if (os === 'mac') {
    const sym = { Mod: '⌘', Cmd: '⌘', Ctrl: '⌃', Alt: '⌥', Option: '⌥', Shift: '⇧' }
    const order = ['⌃', '⌥', '⇧', '⌘']
    const mods = parts.slice(0, -1).map((p) => sym[p] ?? p).sort((a, b) => order.indexOf(a) - order.indexOf(b))
    return mods.join('') + parts.at(-1).toUpperCase()
  }
  return parts.map((p) => (p === 'Mod' || p === 'Cmd' ? 'Ctrl' : p === 'Option' ? 'Alt' : p)).join('+')
}
