<script>
  import { Segmented, Toaster, setAccent, accents } from '@goobkit/ui'
  import Showcase from './Showcase.svelte'

  const params = new URLSearchParams(location.search)
  let accent = $state(params.get('accent') ?? 'blue')
  $effect(() => setAccent(accent))

  const accentOptions = accents.map((a) => ({ value: a, label: a[0].toUpperCase() + a.slice(1) }))
</script>

<div class="page gk-scroll">
  <header>
    <h1>GoobKit</h1>
    <span class="sub">Every component, light and dark</span>
    <div class="spacer"></div>
    <Segmented bind:value={accent} options={accentOptions} label="Accent" />
  </header>
  <div class="columns">
    <section class="gk-theme-light col" aria-label="Light"><Showcase theme="Light" /></section>
    <section class="gk-theme-dark col" aria-label="Dark"><Showcase theme="Dark" /></section>
  </div>
</div>
<Toaster />

<style>
  .page { height: 100%; background: var(--surface); }
  header {
    display: flex; align-items: baseline; gap: var(--space-5); padding: var(--space-6) var(--space-7);
    position: sticky; top: 0; z-index: 5; background: var(--surface); border-bottom: 0.5px solid var(--separator);
  }
  h1 { margin: 0; font-size: var(--text-2xl); }
  .sub { color: var(--text-2); }
  .spacer { flex: 1; }
  .columns { display: grid; grid-template-columns: 1fr 1fr; min-width: 1180px; }
  .col { background: var(--bg); color: var(--text); padding: var(--space-7); }
</style>
