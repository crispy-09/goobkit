// A SettingsRow names its control: the row's title becomes the control's label (and clicking the title operates
// it). Controls call fieldIds() to pick up the ids the row made.
import { getContext, setContext } from 'svelte'

const KEY = Symbol('gk-field')
let n = 0

export function provideField() {
  const ids = { control: `gk-ctl-${++n}`, label: `gk-lbl-${n}`, description: `gk-desc-${n}` }
  setContext(KEY, ids)
  return ids
}

export function fieldIds() {
  return getContext(KEY) ?? null
}
