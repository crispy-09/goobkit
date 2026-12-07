<script>
  import { Segmented, Toaster, accents, followSuiteTheme, suiteTheme, seedFromImage, setLocalSeed, IconButton } from '@goobkit/ui'
  import RotateCcw from '@lucide/svelte/icons/rotate-ccw'
  import Showcase from './Showcase.svelte'
  import Framed from './Framed.svelte'

  const params = new URLSearchParams(location.search)
  let accent = $state(params.get('accent') ?? 'blue')
  // No app behind the gallery: the Appearance pane changes this page only. It starts on "each app's own" colour,
  // so the accent switcher shows the fixed accents; the source can be changed in the pane.
  suiteTheme.source = params.get('source') ?? 'app'
  if (params.get('custom')) Object.assign(suiteTheme, { source: 'custom', custom: params.get('custom'), seed: params.get('custom') })
  if (params.get('window')) suiteTheme.appearance = params.get('window')
  $effect(() => { followSuiteTheme({ accent, get: async () => ({}) }) })

  // ?window=light|dark (and &kind=settings): one framed window filling the page, for screenshots of the window alone.
  const windowTheme = params.get('window')
  const windowKind = params.get('kind') ?? 'library'

  const accentOptions = accents.map((a) => ({ value: a, label: a[0].toUpperCase() + a.slice(1) }))

  // Three made-up "album covers", drawn here, to show a local colour taken from a picture (seedFromImage + setLocalSeed).
  const covers = [
    ['#1b2a4a', '#e0a53a', 'Night and amber'],
    ['#0f3d33', '#7fd1a8', 'Deep green'],
    ['#4a1030', '#f06a8a', 'Wine and rose'],
  ]
  function draw(canvas, [a, b]) {
    const c = canvas.getContext('2d')
    const g = c.createLinearGradient(0, 0, 64, 64)
    g.addColorStop(0, a)
    g.addColorStop(1, a)
    c.fillStyle = g
    c.fillRect(0, 0, 64, 64)
    c.fillStyle = b
    c.beginPath()
    c.arc(40, 26, 16, 0, Math.PI * 2)
    c.fill()
  }
  let local = $state(null)
  async function fromCover(canvas, i) {
    local = i
    setLocalSeed(await seedFromImage(canvas))
  }
</script>

{#if windowTheme}
  <Framed kind={windowKind} sidebarWidth={232} />
{:else}
<div class="page gk-scroll">
  <header>
    <h1>GoobKit</h1>
    <span class="sub">Every component, light and dark</span>
    <div class="spacer"></div>
    <div class="covers" aria-label="Colour from a picture">
      {#each covers as cover, i}
        <canvas
          width="64"
          height="64"
          class:on={local === i}
          title={cover[2]}
          use:draw={cover}
          onclick={(e) => fromCover(e.currentTarget, i)}
        ></canvas>
      {/each}
      <IconButton icon={RotateCcw} label="Back to the suite colour" size="sm" disabled={local === null} onclick={() => { local = null; setLocalSeed(null) }} />
    </div>
    <Segmented bind:value={accent} options={accentOptions} label="Accent" />
  </header>
  <div class="columns">
    <section class="gk-theme-light col" aria-label="Light"><Showcase theme="Light" /></section>
    <section class="gk-theme-dark col" aria-label="Dark"><Showcase theme="Dark" /></section>
  </div>
</div>
{/if}
<Toaster />

<style>
  .page { height: 100%; background: var(--surface); }
  header {
    display: flex; align-items: center; gap: var(--space-5); padding: var(--space-6) var(--space-7);
    position: sticky; top: 0; z-index: 5; background: var(--surface); border-bottom: 0.5px solid var(--separator);
  }
  h1 { margin: 0; font-size: var(--text-2xl); }
  .sub { color: var(--text-2); }
  .spacer { flex: 1; }
  .covers { display: flex; align-items: center; gap: var(--space-3); }
  canvas { width: 26px; height: 26px; border-radius: var(--radius-xs); cursor: pointer; box-shadow: inset 0 0 0 0.5px rgba(0, 0, 0, 0.2); }
  canvas.on { outline: 2px solid var(--accent); outline-offset: 2px; }
  .columns { display: grid; grid-template-columns: 1fr 1fr; min-width: 1180px; }
  .col { background: var(--bg); color: var(--text); padding: var(--space-7); }
</style>
