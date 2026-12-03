// Arrow-key navigation for a list of rows: put use:listNav on the element with role="listbox". ↑/↓ move between
// rows (and choose them, like the chat list in GoobMessages), Home/End jump to the ends. Tab reaches the list once:
// on the chosen row if there is one, else on the list itself, which passes focus to its first row.
export function listNav(node, { select = true } = {}) {
  const options = () => [...node.querySelectorAll('[role="option"]:not([aria-disabled="true"])')]

  function sync() {
    const want = options().some((o) => o.tabIndex === 0) ? -1 : 0
    // Only write when it changes: writing the attribute queues a mutation, which would call sync again.
    if (node.tabIndex !== want || !node.hasAttribute('tabindex')) node.tabIndex = want
  }

  function go(el) {
    if (!el) return
    el.focus()
    el.scrollIntoView({ block: 'nearest' })
    if (select) el.click()
  }

  function key(e) {
    const list = options()
    if (!list.length) return
    const i = list.indexOf(document.activeElement)
    let next
    if (e.key === 'ArrowDown') next = list[Math.min(list.length - 1, i + 1)]
    else if (e.key === 'ArrowUp') next = list[Math.max(0, i - 1)]
    else if (e.key === 'Home') next = list[0]
    else if (e.key === 'End') next = list.at(-1)
    else return
    e.preventDefault()
    go(next)
  }

  function focus(e) {
    if (e.target !== node) return
    const list = options()
    ;(list.find((o) => o.getAttribute('aria-selected') === 'true') ?? list[0])?.focus()
  }

  const observer = new MutationObserver((records) => { if (records.some((r) => r.target !== node)) sync() })
  observer.observe(node, { subtree: true, attributes: true, attributeFilter: ['tabindex'], childList: true })
  sync()
  node.addEventListener('keydown', key)
  node.addEventListener('focus', focus)
  return {
    update(next) { select = next?.select ?? true },
    destroy() {
      observer.disconnect()
      node.removeEventListener('keydown', key)
      node.removeEventListener('focus', focus)
    },
  }
}
