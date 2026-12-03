<!--
  An on/off switch. Every feature gets one. On its own it needs `label` (read aloud, not shown); inside a
  SettingsRow the row's title names it.
-->
<script>
  import { fieldIds } from '../lib/field.js'
  let { checked = $bindable(false), disabled = false, label = undefined, onchange = undefined, id = undefined, ...rest } = $props()

  const f = fieldIds()

  function toggle() {
    if (disabled) return
    checked = !checked
    onchange?.(checked)
  }
</script>

<button
  type="button"
  role="switch"
  class="gk-switch"
  class:on={checked}
  aria-checked={checked}
  aria-label={label}
  aria-labelledby={label ? undefined : f?.label}
  aria-describedby={f?.description}
  id={id ?? f?.control}
  {disabled}
  onclick={toggle}
  {...rest}
>
  <span class="knob"></span>
</button>

<style>
  .gk-switch {
    position: relative; flex: none; width: 34px; height: 20px; padding: 0; border: none; border-radius: var(--radius-full);
    background: color-mix(in srgb, var(--fill) 100%, var(--text) 8%);
    transition: background var(--duration) var(--ease);
  }
  .gk-switch.on { background: var(--accent); }
  .knob {
    position: absolute; top: 2px; left: 2px; width: 16px; height: 16px; border-radius: 50%;
    background: #fff; box-shadow: var(--shadow-sm);
    transition: transform var(--duration) var(--ease);
  }
  .on .knob { transform: translateX(14px); }
  .gk-switch:disabled { opacity: 0.45; }
</style>
