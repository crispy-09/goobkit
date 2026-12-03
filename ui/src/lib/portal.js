// Moves an element to the end of <body> so floating things (menus, toasts) are never clipped or transformed by
// the component that opened them. If the opener sits in a scoped theme (.gk-theme-light / .gk-theme-dark), the
// moved element keeps that theme.
export function themeScopeOf(el) {
  const scope = el?.closest?.('.gk-theme-light, .gk-theme-dark')
  return scope ? (scope.classList.contains('gk-theme-dark') ? 'gk-theme-dark' : 'gk-theme-light') : null
}

export function portal(node, target = document.body) {
  const scope = themeScopeOf(node.parentElement)
  if (scope) node.classList.add(scope)
  target.appendChild(node)
  return {
    destroy() {
      node.remove()
    },
  }
}
