<!--
  Sidebar contents: an optional header (e.g. a search field), the scrolling list of SidebarItems or sections, and
  an optional footer (icon buttons). Group items under headings with <p class="gk-sidebar-heading">.
  size: 'md' (30 px rows, settings-style apps) | 'lg' (36 px rows with larger type and more air around the
  headings, for a library on a framed window's frame). Items take the size from here unless they set their own.
-->
<script>
  import { setContext } from 'svelte'

  let { header = undefined, footer = undefined, label = 'Sidebar', size = 'md', children } = $props()
  setContext('gk-sidebar-size', () => size)
</script>

{#if header}<div class="header">{@render header()}</div>{/if}
<nav class="list gk-scroll {size}" aria-label={label}>{@render children?.()}</nav>
{#if footer}<div class="footer">{@render footer()}</div>{/if}

<style>
  .header { padding: 0 var(--space-4) var(--space-4); flex: none; }
  .list { flex: 1; min-height: 0; padding: 0 var(--space-4) var(--space-4); display: flex; flex-direction: column; gap: 1px; }
  .list > :global(*) { flex: none; }
  .list :global(.gk-sidebar-heading) {
    margin: var(--space-5) var(--space-3) var(--space-2); font-size: var(--text-xs); font-weight: var(--weight-semibold);
    color: var(--text-2);
  }
  .list :global(.gk-sidebar-heading:first-child) { margin-top: 0; }
  .lg { padding-top: var(--space-3); gap: var(--space-1); }
  .lg :global(.gk-sidebar-heading) { margin: var(--space-6) var(--space-4) var(--space-3); font-size: var(--text-sm); }
  .lg :global(.gk-sidebar-heading:first-child) { margin-top: var(--space-2); }
  .footer {
    display: flex; align-items: center; gap: var(--space-1); flex: none;
    padding: var(--space-3) var(--space-4); border-top: 0.5px solid var(--separator);
  }
  /* On a framed window's frame the footer needs no line: the frame has none anywhere. */
  :global(.gk-window.framed) .footer { border-top: none; }
</style>
