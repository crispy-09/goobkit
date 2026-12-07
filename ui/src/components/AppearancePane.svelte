<!--
  The shared Appearance settings (contracts/theme.md): light or dark, where the colour comes from, the custom colour,
  the background tint, and a preview in both themes. The same in every Goob app; a change here changes all of them.
  Needs followSuiteTheme(...) at start. Inside another pane, pass embedded to get the groups without the pane.
-->
<script>
  import Palette from '@lucide/svelte/icons/palette'
  import SettingsPane from './SettingsPane.svelte'
  import SettingsGroup from './SettingsGroup.svelte'
  import SettingsRow from './SettingsRow.svelte'
  import Segmented from './Segmented.svelte'
  import Picker from './Picker.svelte'
  import Switch from './Switch.svelte'
  import Notice from './Notice.svelte'
  import { tooltip } from '../lib/tooltip.js'
  import { suiteTheme, setSuiteTheme, presetColours } from '../lib/suitetheme.svelte.js'

  let { title = 'Appearance', embedded = false } = $props()

  const sourceOptions = [
    { value: 'wallpaper', label: 'Desktop picture' },
    { value: 'system', label: 'System accent colour' },
    { value: 'custom', label: 'One colour' },
    { value: 'external', label: 'Another tool' },
    { value: 'app', label: "Each app's own" },
  ]
  const presetNames = ['Blue', 'Teal', 'Green', 'Indigo', 'Purple', 'Pink', 'Orange', 'Gold', 'Graphite']

  const footer = $derived(
    {
      wallpaper: 'Every Goob app takes its colour from your desktop picture.',
      system: 'Every Goob app follows the accent colour in your system settings.',
      custom: 'Every Goob app uses this colour.',
      external: suiteTheme.external
        ? 'Set by a tool such as matugen.'
        : 'Waits for a tool such as matugen to write a palette. Until then each app keeps its own colour.',
      app: 'Each Goob app keeps its own colour.',
    }[suiteTheme.source] ?? ''
  )
  const locked = $derived(suiteTheme.locked)
  const current = $derived(suiteTheme.custom || suiteTheme.seed || presetColours[0])

  // "One colour" starts from the colour in use, so choosing it changes nothing until a colour is picked.
  function pickSource(v) {
    if (v === 'custom' && !suiteTheme.custom) setSuiteTheme({ source: v, custom: suiteTheme.seed || presetColours[0] })
    else setSuiteTheme({ source: v })
  }

  function pickCustom(hex, settle = false) {
    setSuiteTheme({ custom: hex.toLowerCase() }, { settle })
  }
</script>

{#snippet groups()}
  {#if locked}
    <Notice tone="warning">These settings were changed by a newer version of a Goob app.</Notice>
  {/if}
  {#if suiteTheme.error}
    <Notice tone="error" ondismiss={() => (suiteTheme.error = '')}>{suiteTheme.error}</Notice>
  {/if}

  <div class="preview" aria-hidden="true">
    {#each ['light', 'dark'] as t}
      <div class="mini gk-theme-{t}">
        <div class="side">
          <span class="dot"></span><span class="line short"></span>
          <span class="item"><span class="line"></span></span>
          <span class="line"></span>
        </div>
        <div class="main">
          <span class="row sel"><span class="line"></span></span>
          <span class="row"><span class="line dim"></span></span>
          <span class="bottom"><span class="link">Aa</span><span class="toggle"></span><span class="btn"></span></span>
        </div>
      </div>
    {/each}
  </div>

  <SettingsGroup>
    <SettingsRow title="Appearance">
      <Segmented
        value={suiteTheme.appearance}
        disabled={locked}
        onchange={(v) => setSuiteTheme({ appearance: v })}
        options={[{ value: 'system', label: 'System' }, { value: 'light', label: 'Light' }, { value: 'dark', label: 'Dark' }]}
      />
    </SettingsRow>
  </SettingsGroup>

  <SettingsGroup title="Colour" {footer}>
    <SettingsRow title="Colour from">
      <Picker value={suiteTheme.source} options={sourceOptions} disabled={locked} onchange={pickSource} />
    </SettingsRow>
    {#if suiteTheme.source === 'custom'}
      <SettingsRow title="Colour">
        <div class="swatches" role="radiogroup" aria-label="Colour">
          {#each presetColours as c, i}
            <button
              type="button"
              role="radio"
              class="swatch"
              class:on={current === c}
              aria-checked={current === c}
              style="--c: {c}"
              disabled={locked}
              use:tooltip={presetNames[i]}
              onclick={() => pickCustom(c)}
            ></button>
          {/each}
          <label class="swatch other" class:on={!presetColours.includes(current)} style="--c: {current}" use:tooltip={'Other colour'}>
            <Palette size={13} strokeWidth={2.25} aria-hidden="true" />
            <input type="color" value={current} disabled={locked} aria-label="Other colour" oninput={(e) => pickCustom(e.currentTarget.value, true)} />
          </label>
        </div>
      </SettingsRow>
    {/if}
    {#if suiteTheme.source !== 'app'}
      <SettingsRow title="Tint backgrounds" description="A faint touch of the colour in the window's backgrounds.">
        <Switch checked={suiteTheme.tint} disabled={locked} onchange={(on) => setSuiteTheme({ tint: on })} />
      </SettingsRow>
    {/if}
  </SettingsGroup>
{/snippet}

{#if embedded}
  {@render groups()}
{:else}
  <SettingsPane {title}>{@render groups()}</SettingsPane>
{/if}

<style>
  .preview { display: grid; grid-template-columns: 1fr 1fr; gap: var(--space-5); }
  .mini {
    display: flex; height: 92px; border-radius: var(--radius-lg); overflow: hidden; background: var(--frame);
    border: 0.5px solid var(--separator); box-shadow: var(--shadow-sm);
  }
  .side { width: 34%; padding: var(--space-4) var(--space-3); display: flex; flex-direction: column; gap: 7px; }
  /* the page in its card, as in a framed window */
  .main {
    flex: 1; margin: var(--space-3) var(--space-3) var(--space-3) 0; padding: var(--space-3); display: flex; flex-direction: column; gap: 6px;
    background: var(--card); border: 0.5px solid var(--card-border); border-radius: var(--radius-sm);
  }
  .line { display: block; height: 5px; border-radius: 3px; background: var(--text-3); opacity: 0.6; width: 80%; }
  .line.short { width: 45%; }
  .line.dim { opacity: 0.35; }
  .dot { width: 10px; height: 10px; border-radius: 50%; background: var(--accent); }
  .item { display: block; padding: 4px; border-radius: 4px; background: var(--fill); }
  .row { display: block; padding: 5px 6px; border-radius: 5px; }
  .row.sel { background: var(--accent); }
  .row.sel .line { background: var(--on-accent); opacity: 0.9; }
  .bottom { margin-top: auto; display: flex; align-items: center; gap: 8px; }
  .link { font-size: var(--text-sm); font-weight: var(--weight-semibold); color: var(--accent-text); flex: 1; }
  .toggle { width: 22px; height: 13px; border-radius: 7px; background: var(--accent); position: relative; }
  .toggle::after { content: ''; position: absolute; right: 1.5px; top: 1.5px; width: 10px; height: 10px; border-radius: 50%; background: #fff; }
  .btn { width: 30px; height: 13px; border-radius: 4px; background: var(--accent); }

  .swatches { display: flex; align-items: center; gap: 6px; }
  .swatch {
    position: relative; width: 20px; height: 20px; padding: 0; border-radius: 50%; border: none; background: var(--c);
    box-shadow: inset 0 0 0 0.5px rgba(0, 0, 0, 0.2); display: grid; place-items: center; color: #fff;
  }
  .swatch.on { box-shadow: 0 0 0 2px var(--group, var(--raised)), 0 0 0 3.5px var(--c); }
  .swatch:disabled { opacity: 0.5; }
  .other { background: conic-gradient(#e5484d, #f5a524, #e5e510, #30a46c, #0d8090, #3e63dd, #8e4ec6, #e5484d); }
  .other.on { background: var(--c); }
  .other input { position: absolute; inset: 0; opacity: 0; width: 100%; height: 100%; padding: 0; border: none; cursor: pointer; }
  .other :global(svg) { filter: drop-shadow(0 0 1px rgba(0, 0, 0, 0.6)); pointer-events: none; }
  .other:focus-within { box-shadow: var(--focus-ring); }
</style>
