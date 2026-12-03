<!--
  A number with up/down arrows. The value is always shown beside the arrows, with its unit, and can be typed.
  Arrow keys step, Page Up/Down step ×10, Home/End jump to the ends.
-->
<script>
  import ChevronUp from '@lucide/svelte/icons/chevron-up'
  import ChevronDown from '@lucide/svelte/icons/chevron-down'
  import { snap } from '../lib/format.js'
  import { fieldIds } from '../lib/field.js'
  const f = fieldIds()

  let {
    value = $bindable(0),
    min = 0,
    max = 100,
    step = 1,
    unit = '',
    format = (v) => String(v),
    label = undefined,
    disabled = false,
    onchange = undefined,
  } = $props()

  let editing = $state(false)
  let draft = $state('')

  function set(v) {
    const next = snap(v, min, max, step)
    if (next !== value) {
      value = next
      onchange?.(next)
    }
  }

  function key(e) {
    const k = { ArrowUp: step, ArrowDown: -step, PageUp: step * 10, PageDown: -step * 10 }[e.key]
    if (k) { e.preventDefault(); set(value + k) }
    else if (e.key === 'Home') { e.preventDefault(); set(min) }
    else if (e.key === 'End') { e.preventDefault(); set(max) }
    else if (e.key === 'Enter') e.currentTarget.blur()
  }

  function commit() {
    editing = false
    const n = parseFloat(draft.replace(',', '.'))
    if (Number.isFinite(n)) set(n)
  }
</script>

<div class="gk-stepper" class:disabled>
  <input
    class="value"
    inputmode="decimal"
    role="spinbutton"
    id={f?.control}
    aria-label={label}
    aria-labelledby={label ? undefined : f?.label}
    aria-describedby={f?.description}
    aria-valuenow={value}
    aria-valuemin={min}
    aria-valuemax={max}
    aria-valuetext={`${format(value)}${unit ? ' ' + unit : ''}`}
    {disabled}
    value={editing ? draft : format(value)}
    onfocus={(e) => { editing = true; draft = String(value); e.currentTarget.select() }}
    oninput={(e) => (draft = e.currentTarget.value)}
    onblur={commit}
    onkeydown={key}
    size={Math.max(2, format(max).length)}
  />
  {#if unit}<span class="unit">{unit}</span>{/if}
  <span class="arrows">
    <button type="button" tabindex="-1" aria-hidden="true" disabled={disabled || value >= max} onclick={() => set(value + step)}>
      <ChevronUp size={12} strokeWidth={2.5} />
    </button>
    <button type="button" tabindex="-1" aria-hidden="true" disabled={disabled || value <= min} onclick={() => set(value - step)}>
      <ChevronDown size={12} strokeWidth={2.5} />
    </button>
  </span>
</div>

<style>
  .gk-stepper {
    display: inline-flex; align-items: center; gap: var(--space-2); height: 26px;
    padding-left: var(--space-4); border: 1px solid var(--field-border); border-radius: var(--radius-sm);
    background: var(--field);
  }
  .gk-stepper:focus-within { box-shadow: var(--focus-ring); }
  .value {
    border: none; background: transparent; outline: none; padding: 0; text-align: right;
    font-variant-numeric: tabular-nums; font-size: var(--text-md); width: auto; field-sizing: content; min-width: 2ch;
  }
  .value:focus-visible { box-shadow: none; }
  .unit { color: var(--text-2); font-size: var(--text-md); }
  .arrows { display: flex; flex-direction: column; height: 100%; border-left: 1px solid var(--field-border); margin-left: var(--space-1); }
  .arrows button {
    flex: 1; display: grid; place-items: center; width: 18px; padding: 0; border: none; background: transparent; color: var(--text-2);
  }
  .arrows button:first-child { border-top-right-radius: var(--radius-sm); }
  .arrows button:last-child { border-bottom-right-radius: var(--radius-sm); border-top: 1px solid var(--field-border); }
  .arrows button:hover:not(:disabled) { background: var(--hover); color: var(--text); }
  .arrows button:active:not(:disabled) { background: var(--pressed); }
  .arrows button:disabled { opacity: 0.35; }
  .disabled { opacity: 0.45; }
</style>
