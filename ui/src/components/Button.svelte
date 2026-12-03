<!--
  A text button. Use sparingly: actions in toolbars and rows are IconButtons with tooltips. Text buttons are for
  dialog actions and the one main action of a pane.
  variant: primary (accent, the default action) | secondary (bordered) | plain (text only) | danger (destructive)
-->
<script>
  let {
    variant = 'secondary',
    size = 'md',
    icon: Icon = null,
    type = 'button',
    disabled = false,
    children,
    ...rest
  } = $props()
</script>

<button class="gk-button {variant} {size}" {type} {disabled} {...rest}>
  {#if Icon}<Icon size={size === 'sm' ? 14 : 16} strokeWidth={2} aria-hidden="true" />{/if}
  {@render children?.()}
</button>

<style>
  .gk-button {
    display: inline-flex; align-items: center; justify-content: center; gap: var(--space-3);
    height: var(--control-height); padding: 0 var(--space-6); border-radius: var(--radius-lg);
    border: 1px solid transparent; font-size: var(--text-base); font-weight: var(--weight-medium); white-space: nowrap;
    transition: background var(--duration-fast), filter var(--duration-fast), opacity var(--duration-fast);
  }
  .sm { height: var(--control-height-sm); padding: 0 var(--space-4); font-size: var(--text-md); border-radius: var(--radius-md); }

  .primary { background: var(--accent); color: var(--on-accent); font-weight: var(--weight-semibold); }
  .primary:hover:not(:disabled) { background: var(--accent-hover); }
  .primary:active:not(:disabled) { background: var(--accent-active); }

  .secondary { background: var(--field); border-color: var(--field-border); color: var(--text); }
  .secondary:hover:not(:disabled) { background: color-mix(in srgb, var(--field) 100%, var(--text) 5%); }
  .secondary:active:not(:disabled) { background: color-mix(in srgb, var(--field) 100%, var(--text) 10%); }

  .plain { background: transparent; color: var(--accent-text); padding: 0 var(--space-4); }
  .plain:hover:not(:disabled) { background: var(--hover); }
  .plain:active:not(:disabled) { background: var(--pressed); }

  .danger { background: var(--danger); color: var(--on-danger); font-weight: var(--weight-semibold); }
  .danger:hover:not(:disabled) { background: var(--danger-hover); }
  .danger:active:not(:disabled) { background: var(--danger-active); }

  .gk-button:disabled { opacity: 0.45; }
</style>
