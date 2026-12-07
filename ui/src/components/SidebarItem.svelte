<!--
  One entry in the sidebar: a plain line icon, a label and an optional count. Icons are one colour (the secondary
  text colour; the accent when selected), never a colour each: the user finds multicoloured icons inconsistent.
  `tint` is still accepted so older callers keep working, and is ignored.
  size: 'md' | 'lg' (default: the Sidebar's). `subtitle` adds a second, smaller line (a playlist's song count);
  `leading` replaces the icon (a small cover: 34 px fits a two-line row), `trailing` goes at the end (a playing
  mark). Inside, `.label`, `.subtitle` and `.text` are the names to hide for an icons-only sidebar.
-->
<script>
  import { getContext } from 'svelte'

  let {
    icon: Icon = null,
    label,
    subtitle = '',
    tint = 'gray',
    badge = 0,
    size = undefined,
    selected = false,
    leading = undefined,
    trailing = undefined,
    onclick = undefined,
    ...rest
  } = $props()

  const fromSidebar = getContext('gk-sidebar-size')
  const sz = $derived(size ?? fromSidebar?.() ?? 'md')
</script>

<button
  type="button"
  class="gk-sidebar-item {sz}"
  class:selected
  class:two={!!subtitle}
  aria-current={selected ? 'page' : undefined}
  {onclick}
  {...rest}
>
  {#if leading}
    <span class="lead">{@render leading()}</span>
  {:else if Icon}
    <span class="icon"><Icon size={16} strokeWidth={2} aria-hidden="true" /></span>
  {/if}
  {#if subtitle}
    <span class="text"><span class="label">{label}</span><span class="subtitle">{subtitle}</span></span>
  {:else}
    <span class="label">{label}</span>
  {/if}
  {#if badge}<span class="badge" aria-label="{badge} new">{badge > 99 ? '99+' : badge}</span>{/if}
  {#if trailing}<span class="trail">{@render trailing()}</span>{/if}
</button>

<style>
  .gk-sidebar-item {
    position: relative; display: flex; align-items: center; gap: var(--space-4); width: 100%; height: 30px; flex: none;
    padding: 0 var(--space-4) 0 var(--space-3); border: none; border-radius: var(--radius-md);
    background: transparent; text-align: left; font-size: var(--text-base); color: var(--text);
  }
  .lg { height: 36px; gap: var(--space-5); padding: 0 var(--space-4); font-size: var(--text-lg); border-radius: var(--radius-lg); }
  .two { height: auto; min-height: 40px; padding-top: var(--space-2); padding-bottom: var(--space-2); }
  .lg.two { min-height: 46px; padding-left: var(--space-3); }
  .gk-sidebar-item:hover { background: var(--hover); }
  .gk-sidebar-item.selected { background: color-mix(in srgb, var(--text) 10%, transparent); }
  .icon { display: grid; place-items: center; width: 20px; height: 20px; color: var(--text-2); flex: none; }
  .gk-sidebar-item.selected .icon { color: var(--accent-text); }
  .lead { display: grid; place-items: center; flex: none; }
  .text { flex: 1; min-width: 0; display: flex; flex-direction: column; line-height: var(--leading-tight); }
  .label { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .text .label { flex: none; }
  .subtitle { font-size: var(--text-sm); color: var(--text-2); margin-top: 2px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .trail { flex: none; display: grid; place-items: center; color: var(--text-2); }
  .badge {
    min-width: 18px; height: 18px; padding: 0 5px; border-radius: var(--radius-full); display: grid; place-items: center;
    background: var(--accent); color: var(--on-accent); font-size: var(--text-xs); font-weight: var(--weight-semibold);
    font-variant-numeric: tabular-nums;
  }
</style>
