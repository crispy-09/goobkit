// Escape handling for everything that floats: menus, pickers, dialogs. Each open one pushes a layer; Escape closes
// the topmost layer only. When no layer is open, Escape goes to the fallback the app sets with onEscape() (the
// menu bar panel hides itself there). One listener for the whole page, so the order is always right.

const stack = []
let fallback = null
let installed = false

function install() {
  if (installed || typeof window === 'undefined') return
  installed = true
  window.addEventListener('keydown', (e) => {
    if (e.key !== 'Escape' || e.defaultPrevented || e.isComposing) return
    const top = stack.at(-1)
    if (top) {
      e.preventDefault()
      top()
    } else if (fallback) {
      e.preventDefault()
      fallback()
    }
  })
}

/** Register an open layer; `close` runs when Escape is pressed while it is on top. Returns the remover. */
export function pushLayer(close) {
  install()
  stack.push(close)
  return () => {
    const i = stack.lastIndexOf(close)
    if (i >= 0) stack.splice(i, 1)
  }
}

/** What Escape does when nothing is open (for example: hide the menu bar panel). */
export function onEscape(fn) {
  install()
  fallback = fn
  return () => { if (fallback === fn) fallback = null }
}

export function openLayers() {
  return stack.length
}
