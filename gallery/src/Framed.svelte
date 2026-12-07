<!--
  A framed AppWindow, filled with made-up content. kind 'library': top bar, a roomy sidebar with two-line rows, a
  page in the card with a sticky sortable list header, a docked side panel and a bottom bar. kind 'settings': a
  sidebar of panes and a settings pane as the card, no top bar.
-->
<script>
  import {
    AppWindow, Sidebar, SidebarItem, SidePanel, ListHeader, ArrowPair, Button, IconButton, SearchField, Slider,
    SettingsPane, SettingsGroup, SettingsRow, Switch, Segmented, Picker, Stepper, listNav,
  } from '@goobkit/ui'
  import House from '@lucide/svelte/icons/house'
  import Disc3 from '@lucide/svelte/icons/disc-3'
  import Music2 from '@lucide/svelte/icons/music-2'
  import Heart from '@lucide/svelte/icons/heart'
  import ChevronLeft from '@lucide/svelte/icons/chevron-left'
  import ChevronRight from '@lucide/svelte/icons/chevron-right'
  import Settings from '@lucide/svelte/icons/settings'
  import Play from '@lucide/svelte/icons/play'
  import Shuffle from '@lucide/svelte/icons/shuffle'
  import Download from '@lucide/svelte/icons/arrow-down-to-line'
  import Ellipsis from '@lucide/svelte/icons/ellipsis'
  import Clock from '@lucide/svelte/icons/clock-3'
  import AudioLines from '@lucide/svelte/icons/audio-lines'
  import SkipBack from '@lucide/svelte/icons/skip-back'
  import SkipForward from '@lucide/svelte/icons/skip-forward'
  import ListMusic from '@lucide/svelte/icons/list-music'
  import Volume2 from '@lucide/svelte/icons/volume-2'
  import Bell from '@lucide/svelte/icons/bell'
  import Smartphone from '@lucide/svelte/icons/smartphone'
  import Paintbrush from '@lucide/svelte/icons/paintbrush'

  import { untrack } from 'svelte'

  let { kind = 'library', sidebarWidth = 200, panelOpen = true } = $props()

  let search = $state('')
  let pane = $state('mix')
  let sort = $state({ key: '', dir: 1 })
  let chosen = $state(1)
  let queueOpen = $state(untrack(() => panelOpen))
  let position = $state(0.4)
  let volume = $state(0.7)
  let notify = $state(true)
  let previews = $state(false)
  let look = $state('system')
  let quality = $state('high')
  let delay = $state(1.5)
  let settingsPane = $state('general')

  const songs = [
    { title: 'Morning Static', artist: 'The Placeholders', time: 214 },
    { title: 'Paper Lanterns', artist: 'Quiet Example', time: 187 },
    { title: 'Long Division', artist: 'The Placeholders', time: 245 },
    { title: 'Second Draft', artist: 'Sample Unit', time: 162 },
    { title: 'Low Tide', artist: 'Quiet Example', time: 301 },
    { title: 'Fold Lines', artist: 'Sample Unit', time: 199 },
  ]
  const sorted = $derived.by(() => {
    if (!sort.key) return songs.map((s, i) => ({ ...s, n: i + 1 }))
    const f = sort.key === 'time' ? (s) => s.time : (s) => s.title
    return songs.map((s, i) => ({ ...s, n: i + 1 })).sort((a, b) => (f(a) > f(b) ? 1 : f(a) < f(b) ? -1 : 0) * sort.dir)
  })
  const fmt = (t) => `${Math.floor(t / 60)}:${String(t % 60).padStart(2, '0')}`
  const columns = [
    { key: '', label: '#', align: 'center' },
    { key: 'title', label: 'Title' },
    { key: 'time', label: 'Length', icon: Clock, align: 'end' },
    {},
  ]
  const lists = [
    { id: 'mix', name: 'Weekend Mix', count: '24 songs', a: '#6d6ad8', b: '#2c2a6e' },
    { id: 'focus', name: 'Focus', count: '58 songs', a: '#c7a54a', b: '#5d6b2c' },
    { id: 'night', name: 'Night Drive', count: '112 songs', a: '#3aa59a', b: '#1d4c63' },
  ]
</script>

{#snippet cover(l, size)}
  <span class="cover" style="width: {size}px; height: {size}px; --a: {l.a}; --b: {l.b}"></span>
{/snippet}

{#if kind === 'library'}
  {#snippet toolbar()}
    <span class="history">
      <IconButton icon={ChevronLeft} label="Back" />
      <IconButton icon={ChevronRight} label="Forward" disabled />
    </span>
    <span class="search"><SearchField bind:value={search} placeholder="Search" /></span>
    <span class="grow"></span>
    <IconButton icon={Settings} label="Settings" />
  {/snippet}
  {#snippet queue()}
    {#if queueOpen}
      <SidePanel title="Queue" action={{ label: 'Clear', onclick: () => {} }} onclose={() => (queueOpen = false)}>
        <div class="queue gk-scroll">
          {#each songs.slice(2) as s, i}
            <div class="qrow">
              {@render cover(lists[i % 3], 34)}
              <span class="words"><span class="t">{s.title}</span><span class="s">{s.artist}</span></span>
              <span class="s">{fmt(s.time)}</span>
            </div>
          {/each}
        </div>
      </SidePanel>
    {/if}
  {/snippet}
  {#snippet bottom()}
    <div class="bar">
      <div class="now">{@render cover(lists[0], 40)}<span class="words"><span class="t">Paper Lanterns</span><span class="s">Quiet Example</span></span></div>
      <div class="mid">
        <IconButton icon={SkipBack} label="Previous" size="sm" />
        <IconButton icon={Play} label="Play" variant="round-accent" size="sm" />
        <IconButton icon={SkipForward} label="Next" size="sm" />
        <span class="seek"><Slider bind:value={position} label="Position" thumb="always" /></span>
      </div>
      <div class="end">
        <IconButton icon={ListMusic} label={queueOpen ? 'Hide the queue' : 'Queue'} pressed={queueOpen} size="sm" onclick={() => (queueOpen = !queueOpen)} />
        <IconButton icon={Volume2} label="Mute" size="sm" />
        <span class="vol"><Slider bind:value={volume} label="Volume" thumb="always" /></span>
      </div>
    </div>
  {/snippet}
  <AppWindow {sidebarWidth} {toolbar} panel={queue} {bottom}>
    {#snippet sidebar()}
      <Sidebar size="lg" label="Library">
        <SidebarItem icon={House} label="Home" />
        <p class="gk-sidebar-heading">Library</p>
        <SidebarItem icon={Disc3} label="Albums" />
        <SidebarItem icon={Music2} label="Songs" />
        <SidebarItem icon={Heart} label="Liked" />
        <p class="gk-sidebar-heading">Playlists</p>
        {#each lists as l}
          <SidebarItem label={l.name} subtitle={l.count} selected={pane === l.id} onclick={() => (pane = l.id)}>
            {#snippet leading()}{@render cover(l, 34)}{/snippet}
            {#snippet trailing()}{#if l.id === 'mix'}<AudioLines size={13} strokeWidth={2.25} aria-label="Playing" />{/if}{/snippet}
          </SidebarItem>
        {/each}
      </Sidebar>
    {/snippet}
    <div class="page gk-scroll">
      <header class="head">
        {@render cover(lists.find((l) => l.id === pane) ?? lists[0], 120)}
        <div class="info">
          <span class="kind">Playlist</span>
          <h1>{(lists.find((l) => l.id === pane) ?? lists[0]).name}</h1>
          <p class="meta">6 songs · 21 min</p>
          <div class="actions">
            <Button variant="primary" size="lg" pill icon={Play} iconFilled>Play</Button>
            <IconButton icon={Shuffle} label="Shuffle" variant="outlined" />
            <IconButton icon={Download} label="Download" variant="outlined" />
            <IconButton icon={Ellipsis} label="More" variant="outlined" />
          </div>
        </div>
      </header>
      <div class="table">
        <ListHeader {columns} bind:sort sortable />
        <div role="listbox" aria-label="Songs" use:listNav>
          {#each sorted as s, i}
            <div class="row" class:sel={chosen === i} role="option" aria-selected={chosen === i} tabindex={chosen === i ? 0 : -1} onclick={() => (chosen = i)} onkeydown={() => {}}>
              <span class="n">{s.n}</span>
              <span class="words"><span class="t">{s.title}</span><span class="s">{s.artist}</span></span>
              <span class="s r">{fmt(s.time)}</span>
              <span></span>
            </div>
          {/each}
        </div>
      </div>
      <section class="shelf">
        <div class="shelf-head"><h2>More like this</h2><ArrowPair backLabel="Scroll back" forwardLabel="Scroll forward" canBack={false} /></div>
      </section>
    </div>
  </AppWindow>
{:else}
  <AppWindow {sidebarWidth}>
    {#snippet sidebar()}
      <Sidebar label="Settings">
        <SidebarItem icon={Settings} label="General" selected={settingsPane === 'general'} onclick={() => (settingsPane = 'general')} />
        <SidebarItem icon={Bell} label="Notifications" selected={settingsPane === 'notify'} onclick={() => (settingsPane = 'notify')} />
        <SidebarItem icon={Smartphone} label="Phone" selected={settingsPane === 'phone'} onclick={() => (settingsPane = 'phone')} />
        <SidebarItem icon={Paintbrush} label="Appearance" selected={settingsPane === 'look'} onclick={() => (settingsPane = 'look')} />
      </Sidebar>
    {/snippet}
    <SettingsPane title="General">
      <SettingsGroup title="Alerts" footer="Shown as a banner from the system. Turn previews off to show only who wrote.">
        <SettingsRow title="Show notifications"><Switch bind:checked={notify} /></SettingsRow>
        <SettingsRow title="Message previews" description="Show the first lines of each message"><Switch bind:checked={previews} /></SettingsRow>
        <SettingsRow title="Delay after reading"><Stepper bind:value={delay} min={0} max={5} step={0.5} unit="s" format={(v) => v.toFixed(1)} /></SettingsRow>
      </SettingsGroup>
      <SettingsGroup title="Window">
        <SettingsRow title="Theme"><Segmented bind:value={look} options={[
          { value: 'system', label: 'System' }, { value: 'light', label: 'Light' }, { value: 'dark', label: 'Dark' },
        ]} /></SettingsRow>
        <SettingsRow title="Quality"><Picker bind:value={quality} options={[
          { value: 'low', label: 'Low' }, { value: 'high', label: 'High' }, { value: 'lossless', label: 'Lossless' },
        ]} /></SettingsRow>
        <SettingsRow title="Reset the window"><Button size="sm">Reset</Button></SettingsRow>
      </SettingsGroup>
    </SettingsPane>
  </AppWindow>
{/if}

<style>
  .cover { display: block; flex: none; border-radius: var(--radius-sm); background: linear-gradient(135deg, var(--a), var(--b)); }
  .head .cover { border-radius: var(--radius-xl); box-shadow: var(--shadow-md); }
  .history { display: flex; gap: var(--space-2); flex: none; width: calc(var(--sidebar-width) - var(--gk-lights) - var(--space-4)); }
  .search { flex: 0 1 300px; min-width: 100px; }
  .grow { flex: 1; }
  .page { flex: 1; min-height: 0; overflow-y: auto; }
  .head { display: flex; gap: var(--space-7); align-items: flex-end; padding: var(--space-7); }
  .info { min-width: 0; display: flex; flex-direction: column; gap: var(--space-2); }
  .kind { font-size: var(--text-md); font-weight: var(--weight-semibold); }
  h1 { margin: 0; font-size: 30px; font-weight: 700; letter-spacing: -0.01em; line-height: 1.12; }
  .meta { margin: 0; color: var(--text-2); }
  .actions { display: flex; align-items: center; gap: var(--space-4); margin-top: var(--space-4); }
  .table { --cols: 32px minmax(0, 1fr) 56px 12px; --gk-list-pad: var(--space-6); }
  .row {
    display: grid; grid-template-columns: var(--cols); gap: var(--space-5); align-items: center; height: 48px;
    padding: 0 var(--space-6); border-bottom: 1px solid color-mix(in srgb, var(--separator) 70%, transparent); outline-offset: -2px;
  }
  .row:hover { background: var(--hover); }
  .row.sel { background: color-mix(in srgb, var(--accent) 16%, transparent); }
  .n { text-align: center; color: var(--text-2); font-variant-numeric: tabular-nums; }
  .words { min-width: 0; display: flex; flex-direction: column; gap: 1px; }
  .t { font-weight: var(--weight-medium); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .s { font-size: var(--text-md); color: var(--text-2); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .r { text-align: right; font-variant-numeric: tabular-nums; }
  .shelf { padding: var(--space-7); }
  .shelf-head { display: flex; align-items: center; gap: var(--space-4); }
  .shelf-head h2 { flex: 1; margin: 0; font-size: var(--text-2xl); font-weight: 700; }
  .queue { flex: 1; min-height: 0; overflow-y: auto; padding: 0 var(--space-4) var(--space-4); }
  .qrow { display: flex; align-items: center; gap: var(--space-5); padding: var(--space-3) var(--space-3); border-radius: var(--radius-md); }
  .qrow .words { flex: 1; }
  .bar { display: grid; grid-template-columns: minmax(0, 1fr) minmax(200px, 2fr) minmax(0, 1fr); align-items: center; gap: var(--space-6); height: 64px; padding: 0 var(--space-6) var(--space-2); }
  .now { display: flex; align-items: center; gap: var(--space-5); min-width: 0; }
  .mid { display: flex; align-items: center; gap: var(--space-3); min-width: 0; }
  .seek { flex: 1; min-width: 60px; margin-left: var(--space-4); }
  .end { display: flex; align-items: center; justify-content: flex-end; gap: var(--space-2); }
  .vol { width: 80px; margin-left: var(--space-2); }
</style>
