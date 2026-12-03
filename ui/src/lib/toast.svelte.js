// Toasts: a short line at the bottom of the window confirming something that just happened ("Copied", "Saved").
// One at a time: a new one replaces the old. Put <Toaster /> once in the app, then call toast('Copied').
// For states that last, use a Notice in the page instead.

export const toasts = $state({ current: null })

let timer = 0
let seq = 0

/**
 * Show a toast. Options: tone ('info' | 'success' | 'error'), action (button text), onaction, duration (ms).
 * Toasts with an action stay a little longer.
 */
export function toast(text, { tone = 'info', action, onaction, duration } = {}) {
  clearTimeout(timer)
  const id = ++seq
  toasts.current = { id, text, tone, action, onaction }
  timer = setTimeout(() => dismissToast(id), duration ?? (action ? 6000 : 3000))
  return id
}

export function dismissToast(id) {
  if (!toasts.current || (id !== undefined && toasts.current.id !== id)) return
  clearTimeout(timer)
  toasts.current = null
}

/** Pause the timer while the pointer is over the toast, so it can be read and its action clicked. */
export function holdToast(hold) {
  clearTimeout(timer)
  const cur = toasts.current
  if (!hold && cur) timer = setTimeout(() => dismissToast(cur.id), 2000)
}
