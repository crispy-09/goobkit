<!--
  A one-line text field. `label` is shown above it when given (forms in dialogs); inside a SettingsRow leave it out
  and pass `aria-label`. `error` turns the border red and says why under the field.
-->
<script>
  let {
    value = $bindable(''),
    label = undefined,
    placeholder = '',
    error = '',
    type = 'text',
    disabled = false,
    id = `gk-field-${Math.random().toString(36).slice(2, 8)}`,
    ...rest
  } = $props()
</script>

<div class="gk-text-field">
  {#if label}<label for={id}>{label}</label>{/if}
  <input
    {id}
    {type}
    {placeholder}
    {disabled}
    bind:value
    class:invalid={!!error}
    aria-invalid={!!error}
    aria-describedby={error ? `${id}-error` : undefined}
    spellcheck="false"
    autocomplete="off"
    {...rest}
  />
  {#if error}<p class="error" id="{id}-error">{error}</p>{/if}
</div>

<style>
  .gk-text-field { display: flex; flex-direction: column; gap: var(--space-2); min-width: 0; }
  label { font-size: var(--text-md); color: var(--text-2); }
  input {
    height: var(--control-height); padding: 0 var(--space-4); width: 100%;
    border: 1px solid var(--field-border); border-radius: var(--radius-md); background: var(--field);
    font-size: var(--text-base); outline: none;
    transition: box-shadow var(--duration-fast);
  }
  input::placeholder { color: var(--placeholder); }
  input:focus { box-shadow: var(--focus-ring); }
  input.invalid { border-color: var(--danger); }
  input:disabled { opacity: 0.5; }
  .error { margin: 0; font-size: var(--text-sm); color: var(--danger-text); }
</style>
