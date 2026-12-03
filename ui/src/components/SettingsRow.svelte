<!--
  One setting: title (and an optional one-line description) on the left, its control on the right. The control
  (Switch, Stepper, Picker, Segmented) is named by the title automatically, and clicking the title operates it.
  Put rows inside a SettingsGroup.
-->
<script>
  import { provideField } from '../lib/field.js'

  let { title, description = '', icon: Icon = null, children } = $props()
  const ids = provideField()
</script>

<div class="gk-settings-row">
  {#if Icon}<span class="icon"><Icon size={16} strokeWidth={2} aria-hidden="true" /></span>{/if}
  <div class="text">
    <!-- svelte-ignore a11y_click_events_have_key_events (a label: the control itself takes the keys) -->
    <label id={ids.label} for={ids.control} onclick={(e) => { if (ids.activate) { e.preventDefault(); ids.activate() } }}>{title}</label>
    {#if description}<p id={ids.description}>{description}</p>{/if}
  </div>
  <div class="control">{@render children?.()}</div>
</div>

<style>
  .gk-settings-row {
    display: flex; align-items: center; gap: var(--space-5); min-height: var(--row-height);
    padding: var(--space-3) var(--space-5);
  }
  .icon { color: var(--text-2); display: grid; place-items: center; flex: none; }
  .text { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 1px; }
  label { font-size: var(--text-base); }
  p { margin: 0; font-size: var(--text-sm); color: var(--text-2); line-height: var(--leading-tight); }
  .control { flex: none; display: flex; align-items: center; gap: var(--space-4); }
</style>
