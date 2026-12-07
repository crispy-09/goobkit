// The suite theme on the page (contracts/theme.md): the state Go's goobkit/theme Service reports, applied with
// paletteFromSeed, and kept up to date as the file changes. One call at start: followSuiteTheme(...).
import { setTheme, setAccent } from './theme.js'
import { paletteFromSeed, mergeExternal, applyPalette } from './palette.js'

/** The colour sources, in the order the Appearance pane shows them. */
export const colourSources = ['wallpaper', 'system', 'custom', 'external', 'app']

/** A few starting colours for "custom". */
export const presetColours = ['#3a6ea5', '#0d8090', '#2e7d4f', '#5856d6', '#9b3fd0', '#c2185b', '#d0451b', '#b07d12', '#6b7280']

/**
 * What the shared file says (the goobkit/theme Service's State): appearance, source, custom, tint, seed (the colour
 * in effect, "" when there is none), external (external.json, or null), locked (set by a newer version: read only),
 * system (the system's "dark" or "light" where the web view doesn't follow it by itself: Linux; else ""),
 * error (a short line when the last change couldn't be saved). `ready` turns true once it has been loaded.
 */
export const suiteTheme = $state({
  appearance: 'system',
  source: 'wallpaper',
  custom: '',
  tint: true,
  seed: '',
  external: null,
  locked: false,
  system: '',
  error: '',
  ready: false,
})

let backend = null
let appAccent = 'blue'
let localSeed = null
let applied = false

/**
 * Applies a theme state to the page: the appearance, and the palette from its seed (or the app's own accent for the
 * "app" source, or when there is no seed yet). `fade` cross-fades the colours.
 */
export function applyTheme(state, { accent = appAccent, fade = false, seed = undefined } = {}) {
  // "system" is left to the web view's own dark mode, except where the backend reads the system's choice because
  // the web view doesn't follow it (WebKitGTK on GTK 3 follows only the GTK theme).
  const sys = state.system === 'dark' || state.system === 'light' ? state.system : null
  setTheme(state.appearance === 'system' && sys ? sys : state.appearance)
  setAccent(accent)
  const own = seed ?? (state.source === 'app' ? null : state.seed || null)
  let p = null
  if (seed == null && state.source === 'external' && state.external) p = mergeExternal(state.external, { tint: state.tint })
  if (!p && own) p = paletteFromSeed(own, { tint: state.tint })
  applyPalette(p, { fade })
}

function render() {
  applyTheme(suiteTheme, { fade: applied, seed: localSeed ?? undefined })
  applied = true
}

/**
 * Loads the suite theme, applies it, and follows every change to the file. Call once at start, before mounting.
 *   accent:    the app's own accent ('blue', 'teal', …): for the "app" source and when no colour is found
 *   get():     resolves to the Service's State            (SuiteTheme.Get)
 *   set(c):    saves a change ({ source: 'custom' }, …)    (SuiteTheme.Set)
 *   subscribe(fn): calls fn(state) on every change        (Events.On('goob:theme', (e) => fn(e.data)))
 */
export async function followSuiteTheme({ accent = 'blue', get, set, subscribe }) {
  backend = { get, set }
  appAccent = accent
  subscribe?.((s) => {
    // While this window's own changes are on their way, their echoes would briefly undo newer ones on screen;
    // the state is read again once they have all been saved.
    if (!s || pending || inflight) return
    Object.assign(suiteTheme, s, { ready: true })
    render()
  })
  try {
    Object.assign(suiteTheme, await get(), { ready: true })
  } catch {
    // no backend (a page outside the app): the defaults
  }
  render()
}

let queue = Promise.resolve()
let inflight = 0
let pending = null
let timer

/**
 * Changes the suite theme: shown at once in this window, written to the shared file (every Goob app follows).
 * `settle: true` (dragging in the colour picker) writes once the changes have stopped for 150 ms.
 */
export function setSuiteTheme(change, { settle = false } = {}) {
  if (suiteTheme.locked) return
  Object.assign(suiteTheme, change, { error: '' })
  if (change.source === 'custom' || ('custom' in change && suiteTheme.source === 'custom')) suiteTheme.seed = suiteTheme.custom
  render()
  if (!backend?.set) return
  pending = { ...pending, ...change }
  clearTimeout(timer)
  timer = setTimeout(flush, settle ? 150 : 0)
}

function flush() {
  const c = pending
  pending = null
  if (!c) return
  inflight++
  queue = queue
    .then(() => backend.set(c))
    .catch(() => {
      suiteTheme.error = "Couldn't save the appearance"
    })
    .then(() => {
      inflight--
      if (inflight || pending) return
      return backend.get().then((s) => { Object.assign(suiteTheme, s); render() }).catch(() => {})
    })
}

/**
 * Colours this app from a seed of its own (album artwork, …), cross-fading to it; null goes back to the suite's
 * colour. Local to this window: never written to the shared file.
 */
export function setLocalSeed(seed) {
  localSeed = seed || null
  render()
}
