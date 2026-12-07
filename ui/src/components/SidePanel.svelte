<!--
  A panel beside a framed window's card (AppWindow's `panel` snippet): a queue, lyrics, details. Its header has the
  title, an optional text action (`action`: { label, onclick, disabled }, e.g. Clear) and the close button
  (`onclose`). Docked, it sits on the frame with no background or line of its own, --panel-width wide. `floating`
  (narrow windows) lays it over the card's right edge as a raised sheet, and Escape closes it.
  `header` (a snippet) replaces the title row; the content goes in the body and scrolls itself.
-->
<script>
  import X from '@lucide/svelte/icons/x'
  import IconButton from './IconButton.svelte'
  import { pushLayer } from '../lib/layers.js'

  let {
    title = '',
    action = undefined,
    onclose = undefined,
    closeLabel = 'Close',
    floating = false,
    header = undefined,
    children,
    ...rest
  } = $props()

  $effect(() => { if (floating && onclose) return pushLayer(() => onclose()) })
</script>

<aside class="gk-side-panel" class:floating aria-label={title || undefined} {...rest}>
  {#if header}
    {@render header()}
  {:else}
    <header class="head">
      <h2>{title}</h2>
      <span class="grow"></span>
      {#if action}
        <button type="button" class="text-action" disabled={action.disabled} onclick={action.onclick}>{action.label}</button>
      {/if}
      {#if onclose}<IconButton icon={X} label={closeLabel} size="sm" onclick={onclose} />{/if}
    </header>
  {/if}
  <div class="body">{@render children?.()}</div>
</aside>

<style>
  .gk-side-panel { width: var(--panel-width); flex: none; min-height: 0; display: flex; flex-direction: column; }
  .floating {
    position: absolute; top: 0; right: var(--space-5); bottom: var(--space-2); z-index: 20;
    width: min(var(--panel-width), calc(100% - 64px));
    background: var(--raised); border: 1px solid var(--card-border); border-radius: var(--radius-card); box-shadow: var(--shadow-lg);
    overflow: hidden; animation: gk-panel-in var(--duration) var(--ease);
  }
  @keyframes gk-panel-in { from { transform: translateX(16px); opacity: 0; } }
  .head { flex: none; display: flex; align-items: center; gap: var(--space-3); height: 44px; padding: 0 var(--space-4) 0 var(--space-6); }
  h2 { margin: 0; font-size: var(--text-lg); font-weight: var(--weight-semibold); color: var(--text); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .grow { flex: 1; }
  .text-action {
    border: none; background: none; padding: var(--space-2) var(--space-4); border-radius: var(--radius-md); flex: none;
    font-size: var(--text-md); font-weight: var(--weight-medium); color: var(--text-2);
  }
  .text-action:hover:not(:disabled) { background: var(--hover); color: var(--text); }
  .text-action:active:not(:disabled) { background: var(--pressed); }
  .text-action:disabled { opacity: 0.45; }
  .body { flex: 1; min-height: 0; display: flex; flex-direction: column; position: relative; }
</style>
