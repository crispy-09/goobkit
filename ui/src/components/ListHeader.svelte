<!--
  The column names above a list or table, sticky at the top of its scroll area, with hairlines above and below.
  It sits outside the list (role="listbox" rows stay a list) and shares one grid with the rows: the parent sets
  --cols (grid-template-columns), and optionally --gk-list-gap and --gk-list-pad (the rows' gap and side padding).
  Works with a virtual list, since it doesn't scroll with the rows.

  columns: [{ key, label, icon?, align?: 'start'|'center'|'end', sortable?: true, tooltip?, class? }]
    `label` is always the accessible name; with `icon` the icon is shown instead and the label is its tooltip.
    A column without a key and label is an empty cell (for a menu or status column).
  sort (bindable): { key, dir } — dir 1 ascending, -1 descending; key '' is the list's own order.
  sortable: click a column to sort by it, again for the other way, a third time back to the list's own order; a
    column whose key is '' (e.g. "#") puts the list's own order back. `onsort(sort)` is called after each change.
-->
<script>
  import ChevronUp from '@lucide/svelte/icons/chevron-up'
  import ChevronDown from '@lucide/svelte/icons/chevron-down'
  import { tooltip } from '../lib/tooltip.js'

  let { columns = [], sort = $bindable({ key: '', dir: 1 }), sortable = false, onsort = undefined } = $props()

  function by(key) {
    if (!key || (sort.key === key && sort.dir < 0)) sort = { key: '', dir: 1 }
    else sort = { key, dir: sort.key === key ? -1 : 1 }
    onsort?.(sort)
  }
  const nameOf = (c) =>
    !c.key ? c.tooltip ?? "The list's own order" : sort.key === c.key ? `${c.label}, sorted ${sort.dir > 0 ? 'ascending' : 'descending'}` : `Sort by ${c.label}`
</script>

<div class="gk-list-header" role="presentation">
  {#each columns as c}
    <span class="cell {c.align ?? 'start'} {c.class ?? ''}">
      {#if !c.label && !c.icon}
        <!-- empty -->
      {:else if sortable && c.sortable !== false}
        <button
          type="button"
          class="sort"
          class:on={sort.key === (c.key ?? '')}
          aria-label={nameOf(c)}
          use:tooltip={c.icon ? c.label : !c.key ? nameOf(c) : ''}
          onclick={() => by(c.key ?? '')}
        >
          {#if c.align === 'end' && c.key && sort.key === c.key}{@render arrow()}{/if}
          {#if c.icon}<c.icon size={15} strokeWidth={2} aria-hidden="true" />{:else}<span class="label">{c.label}</span>{/if}
          {#if c.align !== 'end' && c.key && sort.key === c.key}{@render arrow()}{/if}
        </button>
      {:else if c.icon}
        <span class="glyph" use:tooltip={c.label}><c.icon size={15} strokeWidth={2} aria-label={c.label} /></span>
      {:else}
        <span class="label">{c.label}</span>
      {/if}
    </span>
  {/each}
</div>

{#snippet arrow()}
  {#if sort.dir > 0}<ChevronUp size={13} strokeWidth={2.25} aria-hidden="true" />{:else}<ChevronDown size={13} strokeWidth={2.25} aria-hidden="true" />{/if}
{/snippet}

<style>
  .gk-list-header {
    position: sticky; top: 0; z-index: 2; display: grid; grid-template-columns: var(--cols); align-items: center;
    gap: var(--gk-list-gap, var(--space-5)); padding: 0 var(--gk-list-pad, var(--space-5)); height: 40px;
    background: var(--bg); box-shadow: inset 0 -1px 0 var(--separator), inset 0 1px 0 var(--separator);
    font-size: var(--text-md); color: var(--text-2);
  }
  .cell { min-width: 0; display: flex; }
  .center { justify-content: center; }
  .end { justify-content: flex-end; }
  .label { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .glyph { display: grid; }
  .sort {
    display: inline-flex; align-items: center; gap: var(--space-2); max-width: 100%; border: none; background: none;
    padding: var(--space-1) var(--space-3); margin: 0 calc(-1 * var(--space-3)); border-radius: var(--radius-sm);
    font: inherit; color: inherit; white-space: nowrap;
  }
  .center .sort { margin: 0; }
  .sort:hover { background: var(--hover); color: var(--text); }
  .sort.on { color: var(--text); }
</style>
