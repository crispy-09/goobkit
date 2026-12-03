<!--
  Two to four options side by side (e.g. System / Light / Dark). Arrow keys move the choice.
  options: [{ value, label, icon?, iconOnly? }]; with iconOnly the label becomes the tooltip.
-->
<script>
  import { tooltip } from '../lib/tooltip.js'
  import { fieldIds } from '../lib/field.js'
  const f = fieldIds()

  let { value = $bindable(), options = [], label, onchange = undefined, disabled = false } = $props()
  let group = $state()
  // Clicking the row's title moves to the next option, as a click on a switch's title flips it.
  if (f) f.activate = () => {
    if (disabled || !options.length) return
    const i = options.findIndex((o) => o.value === value)
    const next = options[(i + 1) % options.length]
    pick(next.value)
    group?.querySelector(`[data-value="${CSS.escape(String(next.value))}"]`)?.focus({ focusVisible: false })
  }

  function pick(v) {
    if (disabled || v === value) return
    value = v
    onchange?.(v)
  }
  function key(e) {
    const i = options.findIndex((o) => o.value === value)
    const d = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key]
    if (!d) return
    e.preventDefault()
    const next = options[(i + d + options.length) % options.length]
    pick(next.value)
    e.currentTarget.querySelector(`[data-value="${CSS.escape(String(next.value))}"]`)?.focus()
  }
</script>

<div bind:this={group} class="gk-segmented" class:disabled role="radiogroup" aria-label={label} aria-labelledby={label ? undefined : f?.label} tabindex="-1" onkeydown={key}>
  {#each options as o}
    {@const on = o.value === value}
    {@const iconOnly = !!(o.icon && o.iconOnly)}
    <button
      type="button"
      role="radio"
      aria-checked={on}
      tabindex={on ? 0 : -1}
      class:on
      class:icon-only={iconOnly}
      data-value={o.value}
      aria-label={iconOnly ? o.label : undefined}
      use:tooltip={iconOnly ? o.label : ''}
      {disabled}
      onclick={() => pick(o.value)}
    >
      {#if o.icon}<o.icon size={14} strokeWidth={2} aria-hidden="true" />{/if}
      {#if !iconOnly}{o.label}{/if}
    </button>
  {/each}
</div>

<style>
  .gk-segmented {
    display: inline-flex; padding: 2px; gap: 2px; border-radius: var(--radius-md); background: var(--fill);
  }
  button {
    display: inline-flex; align-items: center; justify-content: center; gap: var(--space-2);
    height: 22px; padding: 0 var(--space-5); border: none; border-radius: var(--radius-sm);
    background: transparent; color: var(--text-2); font-size: var(--text-md); white-space: nowrap;
    transition: background var(--duration-fast), color var(--duration-fast);
  }
  button.icon-only { padding: 0 var(--space-4); }
  button:hover:not(.on):not(:disabled) { color: var(--text); }
  button.on { background: var(--raised); color: var(--text); box-shadow: var(--shadow-sm); font-weight: var(--weight-medium); }
  .disabled { opacity: 0.45; }
</style>
