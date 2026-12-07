<!--
  An icon button with a tooltip: the usual way to offer an action. `label` is required: it is the tooltip and the
  name screen readers read.
  variant: plain (toolbar, rows) | round (quick action, filled neutral) | round-accent (the main quick action)
         | outlined (a square with a thin outline: actions beside a page's main button; 40 px, sm 32 px)
  pressed: for toggles (e.g. "shuffle on"); shown tinted with the accent and announced as pressed.
-->
<script>
  import { tooltip } from '../lib/tooltip.js'

  let {
    icon: Icon,
    label,
    variant = 'plain',
    size = 'md',
    pressed = undefined,
    disabled = false,
    type = 'button',
    ...rest
  } = $props()

  const iconSize = $derived(variant === 'plain' || variant === 'outlined' ? (size === 'sm' ? 15 : 18) : size === 'sm' ? 15 : size === 'lg' ? 22 : 18)
</script>

<button
  class="gk-icon-button {variant} {size}"
  class:on={pressed === true}
  {type}
  {disabled}
  aria-label={label}
  aria-pressed={pressed}
  use:tooltip={label}
  {...rest}
>
  <Icon size={iconSize} strokeWidth={variant === 'round-accent' ? 2.25 : 2} aria-hidden="true" />
</button>

<style>
  .gk-icon-button {
    display: inline-grid; place-items: center; flex: none; padding: 0; border: none;
    width: var(--control-height); height: var(--control-height); border-radius: var(--radius-md);
    background: transparent; color: var(--text-2);
    transition: background var(--duration-fast), color var(--duration-fast), filter var(--duration-fast), transform var(--duration-fast);
  }
  .sm { width: var(--control-height-sm); height: var(--control-height-sm); border-radius: var(--radius-sm); }
  .plain:hover:not(:disabled) { background: var(--hover); color: var(--text); }
  .plain:active:not(:disabled) { background: var(--pressed); }
  .plain.on { color: var(--accent-text); }

  .outlined {
    width: 40px; height: 40px; border-radius: var(--radius-lg); color: var(--text);
    box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--text) 16%, transparent);
  }
  .outlined.sm { width: 32px; height: 32px; border-radius: var(--radius-md); }
  .outlined:hover:not(:disabled) { background: var(--hover); }
  .outlined:active:not(:disabled) { background: var(--pressed); }
  .outlined.on { color: var(--accent-text); }
  .outlined:focus-visible { box-shadow: var(--focus-ring); }

  .round, .round-accent { border-radius: var(--radius-full); width: 34px; height: 34px; }
  .round.sm, .round-accent.sm { width: 26px; height: 26px; }
  .round.lg, .round-accent.lg { width: 44px; height: 44px; }
  .round { background: var(--fill); color: var(--text); }
  .round:hover:not(:disabled) { background: color-mix(in srgb, var(--fill) 100%, var(--text) 8%); }
  .round.on { background: color-mix(in srgb, var(--accent) 18%, var(--fill)); color: var(--accent-text); }
  .round-accent { background: var(--accent); color: var(--on-accent); }
  .round-accent:hover:not(:disabled) { background: var(--accent-hover); }
  .round-accent:active:not(:disabled) { background: var(--accent-active); }
  .round:active:not(:disabled), .round-accent:active:not(:disabled) { transform: scale(0.94); }

  .gk-icon-button:disabled { opacity: 0.4; }
</style>
