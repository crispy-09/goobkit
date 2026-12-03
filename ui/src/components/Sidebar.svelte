<!--
  Sidebar contents: an optional header (e.g. a search field), the scrolling list of SidebarItems or sections, and
  an optional footer (icon buttons). Group items under headings with <p class="gk-sidebar-heading">.
-->
<script>
  let { header = undefined, footer = undefined, label = 'Sidebar', children } = $props()
</script>

{#if header}<div class="header">{@render header()}</div>{/if}
<nav class="list gk-scroll" aria-label={label}>{@render children?.()}</nav>
{#if footer}<div class="footer">{@render footer()}</div>{/if}

<style>
  .header { padding: 0 var(--space-4) var(--space-4); flex: none; }
  .list { flex: 1; min-height: 0; padding: 0 var(--space-4) var(--space-4); display: flex; flex-direction: column; gap: 1px; }
  .list :global(.gk-sidebar-heading) {
    margin: var(--space-5) var(--space-3) var(--space-2); font-size: var(--text-xs); font-weight: var(--weight-semibold);
    color: var(--text-2);
  }
  .list :global(.gk-sidebar-heading:first-child) { margin-top: 0; }
  .footer {
    display: flex; align-items: center; gap: var(--space-1); flex: none;
    padding: var(--space-3) var(--space-4); border-top: 0.5px solid var(--separator);
  }
</style>
