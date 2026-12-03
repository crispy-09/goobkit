// Theme and accent for the whole page. Both are attributes on <html>, read by tokens.css.

export const themes = ['system', 'light', 'dark']
export const accents = ['blue', 'teal', 'green', 'indigo', 'purple', 'pink', 'orange']

/** 'system' follows the OS; 'light' and 'dark' force one. */
export function setTheme(theme) {
  const root = document.documentElement
  if (theme === 'light' || theme === 'dark') root.dataset.theme = theme
  else delete root.dataset.theme
}

/** One of `accents`. Each app sets its own once at start. */
export function setAccent(accent) {
  const root = document.documentElement
  if (accent && accent !== 'blue' && accents.includes(accent)) root.dataset.accent = accent
  else delete root.dataset.accent
}

/** Whether the page is drawn dark right now (resolves 'system'). */
export function isDark() {
  const t = document.documentElement.dataset.theme
  if (t) return t === 'dark'
  return window.matchMedia('(prefers-color-scheme: dark)').matches
}
