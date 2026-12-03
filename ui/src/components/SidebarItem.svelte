<!--
  One entry in the sidebar: a coloured icon tile (like the Mac settings panes the user likes), a label and an
  optional count. `tint` is a palette name (blue, teal, green, indigo, purple, pink, orange, red, gray).
-->
<script>
  let { icon: Icon = null, label, tint = 'gray', badge = 0, selected = false, onclick = undefined, ...rest } = $props()
</script>

<button type="button" class="gk-sidebar-item" class:selected aria-current={selected ? 'page' : undefined} {onclick} {...rest}>
  {#if Icon}
    <span class="tile" style="background: var(--palette-{tint})"><Icon size={13} strokeWidth={2.25} aria-hidden="true" /></span>
  {/if}
  <span class="label">{label}</span>
  {#if badge}<span class="badge" aria-label="{badge} new">{badge > 99 ? '99+' : badge}</span>{/if}
</button>

<style>
  .gk-sidebar-item {
    display: flex; align-items: center; gap: var(--space-4); width: 100%; height: 30px;
    padding: 0 var(--space-4) 0 var(--space-3); border: none; border-radius: var(--radius-md);
    background: transparent; text-align: left; font-size: var(--text-base); color: var(--text);
  }
  .gk-sidebar-item:hover { background: var(--hover); }
  .gk-sidebar-item.selected { background: color-mix(in srgb, var(--text) 10%, transparent); }
  .tile { display: grid; place-items: center; width: 20px; height: 20px; border-radius: 6px; color: #fff; flex: none; }
  .label { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .badge {
    min-width: 18px; height: 18px; padding: 0 5px; border-radius: var(--radius-full); display: grid; place-items: center;
    background: var(--accent); color: var(--on-accent); font-size: var(--text-xs); font-weight: var(--weight-semibold);
    font-variant-numeric: tabular-nums;
  }
</style>
