// Where to put a floating box (menu, picker list, tooltip) so it stays inside the viewport.

/**
 * Place a box of size w×h at an anchor. `anchor` is either a point {x, y} (context menus) or a DOMRect (pickers,
 * tooltips). Prefers below the anchor, flips above when there is no room, and clamps to the viewport with `margin`.
 */
export function place(anchor, w, h, { vw, vh, margin = 6, gap = 4, align = 'start' } = {}) {
  vw ??= window.innerWidth
  vh ??= window.innerHeight
  let x, y
  if ('width' in anchor) {
    x = align === 'center' ? anchor.left + anchor.width / 2 - w / 2 : align === 'end' ? anchor.right - w : anchor.left
    y = anchor.bottom + gap
    if (y + h > vh - margin && anchor.top - gap - h >= margin) y = anchor.top - gap - h
  } else {
    x = anchor.x
    y = anchor.y
    if (x + w > vw - margin) x = anchor.x - w // open to the left of the pointer, like native menus
    if (y + h > vh - margin) y = Math.max(margin, vh - margin - h)
  }
  x = Math.min(Math.max(margin, x), Math.max(margin, vw - margin - w))
  y = Math.min(Math.max(margin, y), Math.max(margin, vh - margin - h))
  return { x: Math.round(x), y: Math.round(y) }
}
