<!--
  A notice line inside a page: one short sentence about a state that lasts (not connected, update ready, something
  failed). Optional action button and close button.
  tone: info | warning | error | success
-->
<script>
  import Info from '@lucide/svelte/icons/info'
  import TriangleAlert from '@lucide/svelte/icons/triangle-alert'
  import CircleAlert from '@lucide/svelte/icons/circle-alert'
  import CircleCheck from '@lucide/svelte/icons/circle-check'
  import X from '@lucide/svelte/icons/x'
  import { tooltip } from '../lib/tooltip.js'

  let { tone = 'info', action = undefined, onaction = undefined, ondismiss = undefined, children } = $props()
  const Icon = $derived({ info: Info, warning: TriangleAlert, error: CircleAlert, success: CircleCheck }[tone] ?? Info)
</script>

<div class="gk-notice {tone}" role={tone === 'error' ? 'alert' : 'status'}>
  <Icon size={15} strokeWidth={2} aria-hidden="true" />
  <span class="text">{@render children?.()}</span>
  {#if action}<button type="button" class="action" onclick={onaction}>{action}</button>{/if}
  {#if ondismiss}
    <button type="button" class="close" aria-label="Dismiss" use:tooltip={'Dismiss'} onclick={ondismiss}>
      <X size={14} strokeWidth={2} aria-hidden="true" />
    </button>
  {/if}
</div>

<style>
  .gk-notice {
    display: flex; align-items: center; gap: var(--space-4); min-height: 32px; padding: var(--space-2) var(--space-3) var(--space-2) var(--space-5);
    border-radius: var(--radius-md); font-size: var(--text-md); line-height: var(--leading-tight);
  }
  .gk-notice > :global(svg) { flex: none; }
  .info { background: color-mix(in srgb, var(--accent) 12%, var(--bg)); color: var(--text); }
  .info > :global(svg) { color: var(--accent-text); }
  .warning { background: var(--notice); color: var(--on-notice); }
  .error { background: var(--error-bg); color: var(--on-error); }
  .success { background: color-mix(in srgb, var(--success) 14%, var(--bg)); color: var(--text); }
  .success > :global(svg) { color: var(--success); }
  .text { flex: 1; min-width: 0; padding: var(--space-1) 0; }
  .action {
    border: none; background: transparent; color: inherit; font-weight: var(--weight-semibold); font-size: var(--text-md);
    padding: 3px var(--space-3); border-radius: var(--radius-sm);
  }
  .action:hover, .close:hover { background: color-mix(in srgb, currentColor 10%, transparent); }
  .close { display: grid; place-items: center; border: none; background: transparent; color: inherit; opacity: 0.7; padding: 4px; border-radius: var(--radius-sm); }
</style>
