// The app's settings as one reactive object, shared by the main window and the panel. Values live in Go
// (settings.go: a JSON file in the user's config folder); every change is broadcast, so both windows stay in step.
// Defaults live here: a key only reaches the file once the user changes it.
import { Events } from '@wailsio/runtime'
import { setTheme } from '@goobkit/ui'
import { Settings } from '../../bindings/goobkit/template/index.js'

export const defaults = {
  theme: 'system', // system | light | dark
  tray: true, // show the menu bar / tray icon
}

export const settings = $state({ ...defaults })

export async function loadSettings() {
  Object.assign(settings, defaults, await Settings.All())
  Events.On('settings:changed', (e) => {
    const { key, value } = e.data ?? {}
    if (key in defaults) settings[key] = value
  })
}

export function setSetting(key, value) {
  settings[key] = value
  return Settings.Set(key, value)
}

export const launchAtLogin = {
  get: () => Settings.LaunchAtLogin(),
  set: (on) => Settings.SetLaunchAtLogin(on),
}

/** Keep the page's theme in step with the "theme" setting (in every window). */
export function followThemeSetting() {
  $effect.root(() => {
    $effect(() => setTheme(settings.theme))
  })
}
