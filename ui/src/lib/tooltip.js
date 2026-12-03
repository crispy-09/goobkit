// Tooltips: one shared floating label, drawn the same on every system (native title tooltips differ per web view
// and can't be styled). Use as an action: <button use:tooltip={'Archive'}>. The text is also set as aria-label if
// the element has no accessible name of its own, so icon buttons are always named for screen readers.
import { place } from './position.js'
import { themeScopeOf } from './portal.js'

const SHOW_DELAY = 550 // ms of hover before showing, like native tooltips
const WARM_MS = 400 // after one hides, the next shows at once if the pointer moves on quickly

let el = null
let current = null
let timer = 0
let lastHidden = 0

function box() {
  if (!el) {
    el = document.createElement('div')
    el.className = 'gk-tooltip'
    el.setAttribute('role', 'tooltip')
    el.id = 'gk-tooltip'
    document.body.appendChild(el)
  }
  return el
}

function show(node, text) {
  const t = box()
  t.textContent = text
  t.classList.remove('gk-theme-light', 'gk-theme-dark')
  const scope = themeScopeOf(node)
  if (scope) t.classList.add(scope)
  t.dataset.open = ''
  // Measure, then place centred under the element (above if there is no room).
  t.style.left = '0px'
  t.style.top = '0px'
  const { width, height } = t.getBoundingClientRect()
  const { x, y } = place(node.getBoundingClientRect(), width, height, { align: 'center', gap: 6 })
  t.style.left = `${x}px`
  t.style.top = `${y}px`
  node.setAttribute('aria-describedby', 'gk-tooltip')
  current = node
}

function hide() {
  clearTimeout(timer)
  if (current) {
    current.removeAttribute('aria-describedby')
    lastHidden = Date.now()
  }
  current = null
  if (el) delete el.dataset.open
}

export function tooltip(node, text) {
  let label = text
  const setName = () => {
    if (label && !node.hasAttribute('aria-label') && !node.textContent.trim()) node.setAttribute('aria-label', label)
  }
  setName()

  const schedule = (delay) => {
    clearTimeout(timer)
    if (!label) return
    timer = setTimeout(() => show(node, label), delay)
  }
  const enter = () => schedule(Date.now() - lastHidden < WARM_MS ? 0 : SHOW_DELAY)
  const focus = () => { if (node.matches(':focus-visible')) schedule(0) }
  const leave = () => { if (current === node || timer) hide() }

  node.addEventListener('pointerenter', enter)
  node.addEventListener('pointerleave', leave)
  node.addEventListener('pointerdown', leave)
  node.addEventListener('focus', focus)
  node.addEventListener('blur', leave)
  node.addEventListener('keydown', leave)

  return {
    update(next) {
      label = next
      setName()
      if (current === node) { if (label) box().textContent = label; else hide() }
    },
    destroy() {
      if (current === node) hide()
      clearTimeout(timer)
      node.removeEventListener('pointerenter', enter)
      node.removeEventListener('pointerleave', leave)
      node.removeEventListener('pointerdown', leave)
      node.removeEventListener('focus', focus)
      node.removeEventListener('blur', leave)
      node.removeEventListener('keydown', leave)
    },
  }
}
