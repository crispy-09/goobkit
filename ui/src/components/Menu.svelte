<!--
  A menu: context menus (anchor = the pointer {x, y}) and pickers (anchor = the button's rect).
  items: [{ label, icon?, shortcut?, danger?, disabled?, checked?, onSelect? } | { separator: true }]
  Keyboard: ↑/↓, Home/End, letters jump, Enter/Space choose, Escape or a click outside closes. Focus goes into the
  menu when it opens and back where it was when it closes.
-->
<script>
  import Check from '@lucide/svelte/icons/check'
  import { tick } from 'svelte'
  import { place } from '../lib/position.js'
  import { pushLayer } from '../lib/layers.js'
  import { portal } from '../lib/portal.js'
  import { formatShortcut } from '../lib/format.js'

  let { open = $bindable(false), anchor = null, items = [], label = 'Menu', minWidth = 180, align = 'start', onclose = undefined } = $props()

  let el = $state()
  let pos = $state({ x: -9999, y: -9999 })
  let active = $state(-1)
  const hasChecks = $derived(items.some((i) => 'checked' in i))
  const selectable = $derived(items.map((it, i) => (!it.separator && !it.disabled ? i : -1)).filter((i) => i >= 0))

  function close() {
    if (!open) return
    open = false
    onclose?.()
  }

  $effect(() => {
    if (!open) return
    const returnTo = document.activeElement
    const pop = pushLayer(close)
    const outside = (e) => { if (el && !el.contains(e.target)) close() }
    const blur = () => close()
    // Next frame: the click that opened the menu must not close it.
    const t = setTimeout(() => {
      window.addEventListener('pointerdown', outside, true)
      window.addEventListener('blur', blur)
      window.addEventListener('resize', blur)
    })
    tick().then(() => {
      if (!el || !anchor) return
      const r = el.getBoundingClientRect()
      pos = place(anchor, r.width, r.height, { align })
      const checked = items.findIndex((i) => i.checked)
      active = checked >= 0 ? checked : -1
      el.focus({ preventScroll: true })
    })
    return () => {
      clearTimeout(t)
      pop()
      window.removeEventListener('pointerdown', outside, true)
      window.removeEventListener('blur', blur)
      window.removeEventListener('resize', blur)
      pos = { x: -9999, y: -9999 }
      if (returnTo instanceof HTMLElement && document.contains(returnTo)) returnTo.focus({ preventScroll: true })
    }
  })

  function choose(i) {
    const it = items[i]
    if (!it || it.separator || it.disabled) return
    close()
    it.onSelect?.()
  }

  function move(dir) {
    if (!selectable.length) return
    const at = selectable.indexOf(active)
    const next = at < 0 ? (dir > 0 ? 0 : selectable.length - 1) : (at + dir + selectable.length) % selectable.length
    active = selectable[next]
  }

  function key(e) {
    if (e.key === 'ArrowDown') { e.preventDefault(); move(1) }
    else if (e.key === 'ArrowUp') { e.preventDefault(); move(-1) }
    else if (e.key === 'Home') { e.preventDefault(); active = selectable[0] ?? -1 }
    else if (e.key === 'End') { e.preventDefault(); active = selectable.at(-1) ?? -1 }
    else if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); choose(active) }
    else if (e.key === 'Tab') { e.preventDefault(); close() }
    else if (e.key.length === 1 && /\S/.test(e.key)) {
      const k = e.key.toLowerCase()
      const after = selectable.filter((i) => i > active).concat(selectable.filter((i) => i <= active))
      const hit = after.find((i) => items[i].label?.toLowerCase().startsWith(k))
      if (hit !== undefined) active = hit
    }
  }
</script>

{#if open}
  <div
    use:portal
    bind:this={el}
    class="gk-menu"
    role="menu"
    aria-label={label}
    tabindex="-1"
    aria-activedescendant={active >= 0 ? `gk-menu-item-${active}` : undefined}
    style="left: {pos.x}px; top: {pos.y}px; min-width: {minWidth}px"
    onkeydown={key}
    oncontextmenu={(e) => e.preventDefault()}
  >
    {#each items as it, i}
      {#if it.separator}
        <div class="sep" role="separator"></div>
      {:else}
        <div
          id="gk-menu-item-{i}"
          class="item"
          class:active={i === active}
          class:danger={it.danger}
          class:disabled={it.disabled}
          role={'checked' in it ? 'menuitemradio' : 'menuitem'}
          aria-checked={'checked' in it ? !!it.checked : undefined}
          aria-disabled={it.disabled || undefined}
          tabindex="-1"
          onpointermove={() => { if (!it.disabled) active = i }}
          onpointerleave={() => { if (active === i) active = -1 }}
          onclick={() => choose(i)}
          onkeydown={() => {}}
        >
          {#if hasChecks}<span class="check">{#if it.checked}<Check size={14} strokeWidth={2.5} aria-hidden="true" />{/if}</span>{/if}
          {#if it.icon}<it.icon size={15} strokeWidth={2} aria-hidden="true" />{/if}
          <span class="label">{it.label}</span>
          {#if it.shortcut}<span class="shortcut">{formatShortcut(it.shortcut)}</span>{/if}
        </div>
      {/if}
    {/each}
  </div>
{/if}

<style>
  .gk-menu {
    position: fixed; z-index: 900; display: flex; flex-direction: column; padding: 5px; outline: none;
    max-height: calc(100vh - 12px); overflow-y: auto;
    background: var(--raised); color: var(--text); border: 0.5px solid var(--separator); border-radius: var(--radius-lg);
    box-shadow: var(--shadow-md); font-size: var(--text-base);
    animation: gk-menu-in var(--duration-fast) ease-out;
  }
  .gk-menu:focus-visible { box-shadow: var(--shadow-md); }
  @keyframes gk-menu-in { from { opacity: 0; transform: scale(0.98); } }
  .item {
    display: flex; align-items: center; gap: var(--space-4); padding: 4px var(--space-4); min-height: 26px;
    border-radius: var(--radius-sm); white-space: nowrap;
  }
  .item.active { background: var(--accent); color: var(--on-accent); }
  .item.danger { color: var(--danger-text); }
  .item.danger.active { background: var(--danger); color: var(--on-danger); }
  .item.disabled { opacity: 0.4; }
  .check { width: 14px; display: grid; place-items: center; flex: none; }
  .label { flex: 1; }
  .shortcut { color: var(--text-2); font-size: var(--text-md); margin-left: var(--space-6); }
  .item.active .shortcut { color: inherit; opacity: 0.85; }
  .sep { height: 1px; background: var(--separator); margin: 4px var(--space-2); }
</style>
