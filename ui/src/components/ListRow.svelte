<!--
  A row in a list (chats, songs, devices). Leading slot (avatar, artwork, icon), a title, an optional subtitle
  (one or two lines), a `meta` text at the top right (time, length) and a trailing slot (icon buttons, a switch).
  Selected rows are filled with the accent. Right-click calls `oncontextmenu` with the event.
  Put clickable rows in an element with role="listbox" and use:listNav (arrow keys), others in role="list".
-->
<script>
  let {
    title,
    subtitle = '',
    meta = '',
    lines = 1,
    selected = false,
    unread = false,
    leading = undefined,
    trailing = undefined,
    onclick = undefined,
    oncontextmenu = undefined,
    ...rest
  } = $props()

  function context(e) {
    if (!oncontextmenu) return
    e.preventDefault()
    oncontextmenu(e)
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_tabindex (the role is "option" whenever the row is focusable) -->
<div
  class="gk-list-row"
  class:selected
  class:clickable={!!onclick}
  role={onclick ? 'option' : 'listitem'}
  aria-selected={onclick ? selected : undefined}
  tabindex={onclick ? (selected ? 0 : -1) : undefined}
  onclick={onclick}
  onkeydown={(e) => { if (onclick && (e.key === 'Enter' || e.key === ' ') && e.target === e.currentTarget) { e.preventDefault(); onclick(e) } }}
  oncontextmenu={context}
  {...rest}
>
  {#if unread}<span class="dot" aria-hidden="true"></span>{/if}
  {#if leading}<div class="leading">{@render leading()}</div>{/if}
  <div class="text">
    <div class="top">
      <span class="title">{title}{#if unread}<span class="gk-visually-hidden">, unread</span>{/if}</span>
      {#if meta}<span class="meta">{meta}</span>{/if}
    </div>
    {#if subtitle}<span class="subtitle" style="-webkit-line-clamp: {lines}; line-clamp: {lines}">{subtitle}</span>{/if}
  </div>
  {#if trailing}<div class="trailing">{@render trailing()}</div>{/if}
</div>

<style>
  .gk-list-row {
    position: relative; display: flex; align-items: center; gap: var(--space-4);
    min-height: var(--row-height); padding: var(--space-3) var(--space-4); border-radius: var(--radius-lg);
  }
  .clickable:hover { background: var(--hover); }
  .selected, .selected:hover { background: var(--accent); color: var(--on-accent); }
  .dot { position: absolute; left: -2px; width: 8px; height: 8px; border-radius: 50%; background: var(--accent); }
  .selected .dot { background: var(--on-accent); }
  .leading, .trailing { flex: none; display: flex; align-items: center; gap: var(--space-2); }
  .text { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 1px; }
  .top { display: flex; align-items: baseline; gap: var(--space-3); }
  .title { flex: 1; min-width: 0; font-weight: var(--weight-medium); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .meta { flex: none; font-size: var(--text-sm); color: var(--text-2); font-variant-numeric: tabular-nums; }
  .subtitle {
    font-size: var(--text-md); color: var(--text-2); line-height: var(--leading-tight);
    display: -webkit-box; -webkit-box-orient: vertical; overflow: hidden; overflow-wrap: anywhere;
  }
  .selected .meta, .selected .subtitle { color: var(--on-accent); }
  .selected :global(.gk-icon-button) { color: var(--on-accent); }
</style>
