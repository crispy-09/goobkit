<!-- Where toasts appear. Put it once at the root of the app; show toasts with toast() from '@goobkit/ui'. -->
<script>
  import CircleCheck from '@lucide/svelte/icons/circle-check'
  import CircleAlert from '@lucide/svelte/icons/circle-alert'
  import { toasts, dismissToast, holdToast } from '../lib/toast.svelte.js'
  import { portal } from '../lib/portal.js'
</script>

<div class="gk-toaster" use:portal aria-live="polite">
  {#if toasts.current}
    {@const t = toasts.current}
    {#key t.id}
      <div class="toast {t.tone}" role={t.tone === 'error' ? 'alert' : 'status'} onpointerenter={() => holdToast(true)} onpointerleave={() => holdToast(false)}>
        {#if t.tone === 'success'}<CircleCheck size={15} strokeWidth={2} aria-hidden="true" />{/if}
        {#if t.tone === 'error'}<CircleAlert size={15} strokeWidth={2} aria-hidden="true" />{/if}
        <span>{t.text}</span>
        {#if t.action}
          <button type="button" onclick={() => { t.onaction?.(); dismissToast(t.id) }}>{t.action}</button>
        {/if}
      </div>
    {/key}
  {/if}
</div>

<style>
  .gk-toaster {
    position: fixed; left: 0; right: 0; bottom: var(--space-6); z-index: 950;
    display: flex; justify-content: center; pointer-events: none;
  }
  .toast {
    pointer-events: auto; display: flex; align-items: center; gap: var(--space-4);
    max-width: min(480px, calc(100vw - 32px)); padding: var(--space-3) var(--space-5); min-height: 34px;
    border-radius: var(--radius-full); background: var(--raised); color: var(--text);
    border: 0.5px solid var(--separator); box-shadow: var(--shadow-md); font-size: var(--text-md);
    animation: gk-toast-in var(--duration-slow) var(--ease);
  }
  .toast.success :global(svg) { color: var(--success); }
  .toast.error :global(svg) { color: var(--danger-text); }
  @keyframes gk-toast-in { from { opacity: 0; transform: translateY(8px); } }
  button {
    border: none; background: none; color: var(--accent-text); font-weight: var(--weight-semibold); font-size: var(--text-md);
    padding: 2px var(--space-3); margin-right: calc(-1 * var(--space-2)); border-radius: var(--radius-full);
  }
  button:hover { background: var(--hover); }
</style>
