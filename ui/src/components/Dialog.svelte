<!--
  A modal dialog (native <dialog>, so focus stays inside and the page behind can't be clicked).
  Put the buttons in the `actions` snippet, the default action last. Escape closes it; so does a click outside
  unless `dismissable` is false (use that when closing would lose typed input).
-->
<script>
  import { pushLayer } from '../lib/layers.js'

  let { open = $bindable(false), title, width = 420, dismissable = true, onclose = undefined, children, actions } = $props()

  let el
  const titleId = `gk-dialog-${Math.random().toString(36).slice(2, 8)}`

  function close() {
    if (!open) return
    open = false
    onclose?.()
  }

  $effect(() => {
    if (!el) return
    if (open) {
      if (!el.open) el.showModal()
      const pop = pushLayer(close)
      // Focus the first field, else the default (last) action, else the dialog.
      const first = el.querySelector('input, textarea, select') ?? el.querySelector('.actions button:last-child')
      ;(first ?? el).focus()
      return pop
    } else if (el.open) {
      el.close()
    }
  })
</script>

<dialog
  bind:this={el}
  class="gk-dialog"
  aria-labelledby={title ? titleId : undefined}
  style="width: min({width}px, calc(100vw - 32px))"
  oncancel={(e) => e.preventDefault()}
  onclick={(e) => { if (dismissable && e.target === el) close() }}
>
  <div class="body">
    {#if title}<h2 id={titleId}>{title}</h2>{/if}
    {@render children?.()}
  </div>
  {#if actions}<div class="actions">{@render actions()}</div>{/if}
</dialog>

<style>
  .gk-dialog {
    padding: 0; border: 0.5px solid var(--separator); border-radius: var(--radius-xl);
    background: var(--raised); color: var(--text); box-shadow: var(--shadow-lg);
    max-height: calc(100vh - 48px); overflow: auto;
  }
  .gk-dialog[open] { animation: gk-dialog-in var(--duration) var(--ease); }
  .gk-dialog::backdrop { background: var(--scrim); animation: gk-fade var(--duration-fast) ease-out; }
  @keyframes gk-dialog-in { from { opacity: 0; transform: scale(0.97); } }
  @keyframes gk-fade { from { opacity: 0; } }
  .body { padding: var(--space-7) var(--space-7) var(--space-6); display: flex; flex-direction: column; gap: var(--space-5); }
  h2 { margin: 0; font-size: var(--text-xl); font-weight: var(--weight-semibold); }
  .body :global(p) { margin: 0; color: var(--text-2); line-height: var(--leading); }
  .actions { display: flex; justify-content: flex-end; gap: var(--space-4); padding: 0 var(--space-7) var(--space-7); }
</style>
