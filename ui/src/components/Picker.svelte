<!--
  Choose one of a few options from a pop-up list (drawn by GoobKit, so it looks the same everywhere).
  options: [{ value, label, icon? }]. For two to four short options shown side by side, use Segmented.
-->
<script>
  import ChevronsUpDown from '@lucide/svelte/icons/chevrons-up-down'
  import Menu from './Menu.svelte'
  import { fieldIds } from '../lib/field.js'
  const f = fieldIds()

  let { value = $bindable(), options = [], label = undefined, disabled = false, onchange = undefined, id = undefined } = $props()

  let btn = $state()
  let open = $state(false)
  let anchor = $state(null)
  const current = $derived(options.find((o) => o.value === value))

  function show() {
    if (disabled) return
    anchor = btn.getBoundingClientRect()
    open = true
  }
  function key(e) {
    if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(e.key)) { e.preventDefault(); show() }
  }
  const items = $derived(
    options.map((o) => ({
      label: o.label,
      icon: o.icon,
      checked: o.value === value,
      onSelect: () => { if (value !== o.value) { value = o.value; onchange?.(o.value) } },
    })),
  )
</script>

<button
  bind:this={btn}
  type="button"
  class="gk-picker"
  id={id ?? f?.control}
  {disabled}
  aria-labelledby={label || !f ? undefined : `${f.label} ${id ?? f.control}`}
  aria-describedby={f?.description}
  aria-haspopup="menu"
  aria-expanded={open}
  aria-label={label ? `${label}: ${current?.label ?? ''}` : undefined}
  onclick={show}
  onkeydown={key}
>
  {#if current?.icon}<current.icon size={14} strokeWidth={2} aria-hidden="true" />{/if}
  <span class="text">{current?.label ?? ''}</span>
  <ChevronsUpDown size={13} strokeWidth={2} aria-hidden="true" />
</button>
<Menu bind:open {anchor} {items} label={label ?? 'Options'} minWidth={btn?.offsetWidth ?? 120} />

<style>
  .gk-picker {
    display: inline-flex; align-items: center; gap: var(--space-3); height: 26px; padding: 0 var(--space-3) 0 var(--space-4);
    border: 1px solid var(--field-border); border-radius: var(--radius-sm); background: var(--field);
    font-size: var(--text-md); max-width: 100%;
  }
  .gk-picker:hover:not(:disabled) { background: color-mix(in srgb, var(--field) 100%, var(--text) 4%); }
  .gk-picker[aria-expanded='true'] { box-shadow: var(--focus-ring); }
  .gk-picker :global(svg:last-child) { color: var(--text-2); flex: none; }
  .text { flex: 1; text-align: left; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .gk-picker:disabled { opacity: 0.45; }
</style>
