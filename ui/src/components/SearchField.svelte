<!--
  The search field: magnifier, clear button once there is text, Escape clears (and only then lets Escape through to
  close what holds it). Bind `ref` to focus it from a shortcut.
-->
<script>
  import Search from '@lucide/svelte/icons/search'
  import CircleX from '@lucide/svelte/icons/circle-x'
  import { tooltip } from '../lib/tooltip.js'

  let { value = $bindable(''), placeholder = 'Search', ref = $bindable(null), label = 'Search', onkeydown = undefined, ...rest } = $props()

  function key(e) {
    if (e.key === 'Escape' && value) {
      e.preventDefault()
      value = ''
      return
    }
    onkeydown?.(e)
  }
</script>

<div class="gk-search">
  <Search size={14} strokeWidth={2.25} aria-hidden="true" />
  <input bind:this={ref} bind:value type="search" {placeholder} aria-label={label} spellcheck="false" autocomplete="off" onkeydown={key} {...rest} />
  {#if value}
    <button type="button" class="clear" use:tooltip={'Clear search'} onclick={() => { value = ''; ref?.focus() }}>
      <CircleX size={14} strokeWidth={2} aria-hidden="true" />
    </button>
  {/if}
</div>

<style>
  .gk-search {
    display: flex; align-items: center; gap: var(--space-3); height: var(--control-height); padding: 0 var(--space-3) 0 var(--space-4);
    border-radius: var(--radius-md); background: var(--hover); color: var(--text-3); min-width: 0;
  }
  .gk-search:focus-within { box-shadow: var(--focus-ring); }
  .gk-search :global(svg) { flex: none; }
  input { flex: 1; min-width: 0; border: none; background: transparent; outline: none; padding: 0; color: var(--text); font-size: var(--text-base); }
  input:focus-visible { box-shadow: none; }
  input::placeholder { color: var(--placeholder); }
  input::-webkit-search-cancel-button { display: none; }
  .clear { display: grid; place-items: center; border: none; background: none; padding: 2px; color: var(--text-3); border-radius: var(--radius-full); }
  .clear:hover { color: var(--text-2); }
</style>
