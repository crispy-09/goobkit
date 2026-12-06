<!--
  One entry in the sidebar: a plain line icon, a label and an optional count. Icons are one colour (the secondary
  text colour; the accent when selected), never a colour each: the user finds multicoloured icons inconsistent.
  `tint` is still accepted so older callers keep working, and is ignored.
-->
<script>
  let { icon: Icon = null, label, tint = 'gray', badge = 0, selected = false, onclick = undefined, ...rest } = $props()
</script>

<button type="button" class="gk-sidebar-item" class:selected aria-current={selected ? 'page' : undefined} {onclick} {...rest}>
  {#if Icon}
    <span class="icon"><Icon size={16} strokeWidth={2} aria-hidden="true" /></span>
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
  .icon { display: grid; place-items: center; width: 20px; height: 20px; color: var(--text-2); flex: none; }
  .gk-sidebar-item.selected .icon { color: var(--accent-text); }
  .label { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .badge {
    min-width: 18px; height: 18px; padding: 0 5px; border-radius: var(--radius-full); display: grid; place-items: center;
    background: var(--accent); color: var(--on-accent); font-size: var(--text-xs); font-weight: var(--weight-semibold);
    font-variant-numeric: tabular-nums;
  }
</style>
