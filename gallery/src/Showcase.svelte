<!-- Every GoobKit component once. Rendered twice by App.svelte: in a light and a dark column. -->
<script>
  import {
    AppWindow, Sidebar, SidebarItem, ListRow, Button, IconButton, Switch, Picker, Segmented, Stepper, Slider,
    TextField, SearchField, ProgressBar, Notice, SettingsPane, SettingsGroup, SettingsRow, Dialog, Menu, Transport, AppearancePane,
    toast, listNav,
  } from '@goobkit/ui'
  import Inbox from '@lucide/svelte/icons/inbox'
  import Archive from '@lucide/svelte/icons/archive'
  import Settings from '@lucide/svelte/icons/settings'
  import Bell from '@lucide/svelte/icons/bell'
  import Music from '@lucide/svelte/icons/music'
  import Smartphone from '@lucide/svelte/icons/smartphone'
  import Pencil from '@lucide/svelte/icons/square-pen'
  import Trash from '@lucide/svelte/icons/trash-2'
  import Pin from '@lucide/svelte/icons/pin'
  import Copy from '@lucide/svelte/icons/copy'
  import Shuffle from '@lucide/svelte/icons/shuffle'
  import Plus from '@lucide/svelte/icons/plus'
  import Phone from '@lucide/svelte/icons/phone'
  import Sun from '@lucide/svelte/icons/sun'
  import Moon from '@lucide/svelte/icons/moon'
  import Monitor from '@lucide/svelte/icons/monitor'
  import Ellipsis from '@lucide/svelte/icons/ellipsis'
  import Play from '@lucide/svelte/icons/play'
  import Download from '@lucide/svelte/icons/arrow-down-to-line'
  import { ArrowPair } from '@goobkit/ui'
  import Framed from './Framed.svelte'

  let { theme } = $props()

  let pane = $state('inbox')
  let selectedRow = $state(1)
  let search = $state('')
  let notify = $state(true)
  let previews = $state(false)
  let shuffle = $state(false)
  let size = $state(14)
  let delay = $state(1.5)
  let look = $state('system')
  let quality = $state('high')
  let volume = $state(0.6)
  let name = $state('Desk computer')
  let host = $state('music.local:4533x')
  let dialogOpen = $state(false)
  let menuOpen = $state(false)
  let menuAnchor = $state(null)
  let playing = $state(true)
  let position = $state(83)

  const rows = [
    { title: 'Weekend plans', subtitle: 'Sounds good, see you at ten then', meta: '09:41', unread: true },
    { title: 'Dentist', subtitle: 'Your appointment is confirmed for Tuesday', meta: 'Yesterday' },
    { title: 'Groceries', subtitle: 'Milk, eggs, the good bread', meta: 'Mon' },
  ]

  const menuItems = [
    { label: 'Pin', icon: Pin, shortcut: 'Mod+P' },
    { label: 'Copy', icon: Copy, shortcut: 'Mod+C' },
    { label: 'Archive', icon: Archive },
    { label: 'Hide alerts', checked: false },
    { separator: true },
    { label: 'Delete', icon: Trash, danger: true },
  ]

  function openMenu(e) {
    menuAnchor = { x: e.clientX, y: e.clientY }
    menuOpen = true
  }
  function openMenuFrom(e) {
    menuAnchor = e.currentTarget.getBoundingClientRect()
    menuOpen = true
  }
</script>

<h2 class="theme">{theme}</h2>

<!-- The framed window -->
<h3>Framed window: top bar, sidebar, card, side panel, bottom bar</h3>
<div class="frame big"><Framed kind="library" sidebarWidth={170} panelOpen={false} /></div>
<h3>Framed window, settings style: the pane is the card</h3>
<div class="frame mid"><Framed kind="settings" sidebarWidth={160} /></div>

<!-- Window frame, sidebar, list rows, search -->
<h3>Window with a toolbar, sidebar and list rows</h3>
<div class="frame">
  <AppWindow sidebarWidth={190}>
    {#snippet sidebar()}
      <Sidebar>
        {#snippet header()}<SearchField bind:value={search} />{/snippet}
        <SidebarItem icon={Inbox} label="Inbox" tint="blue" badge={3} selected={pane === 'inbox'} onclick={() => (pane = 'inbox')} />
        <SidebarItem icon={Archive} label="Archive" tint="gray" selected={pane === 'archive'} onclick={() => (pane = 'archive')} />
        <p class="gk-sidebar-heading">Settings</p>
        <SidebarItem icon={Bell} label="Notifications" tint="red" selected={pane === 'notify'} onclick={() => (pane = 'notify')} />
        <SidebarItem icon={Music} label="Music" tint="pink" selected={pane === 'music'} onclick={() => (pane = 'music')} />
        <SidebarItem icon={Smartphone} label="Phone" tint="green" selected={pane === 'phone'} onclick={() => (pane = 'phone')} />
        {#snippet footer()}
          <IconButton icon={Settings} label="Settings" size="sm" />
          <div style="flex:1"></div>
          <IconButton icon={Pencil} label="New conversation" size="sm" />
        {/snippet}
      </Sidebar>
    {/snippet}
    {#snippet toolbar()}
      <strong style="flex:1">Inbox</strong>
      <IconButton icon={Phone} label="Call" />
      <IconButton icon={Archive} label="Archive" />
      <IconButton icon={Ellipsis} label="More" onclick={openMenuFrom} />
    {/snippet}
    <div class="rows gk-scroll" role="listbox" aria-label="Conversations" use:listNav>
      {#each rows as r, i}
        <ListRow {...r} lines={2} selected={selectedRow === i} onclick={() => (selectedRow = i)} oncontextmenu={openMenu}>
          {#snippet leading()}<span class="avatar">{r.title[0]}</span>{/snippet}
        </ListRow>
      {/each}
      <p class="hint">Right-click a row for its context menu.</p>
    </div>
  </AppWindow>
</div>

<!-- Buttons -->
<h3>Buttons</h3>
<div class="line">
  <Button variant="primary">Connect</Button>
  <Button>Cancel</Button>
  <Button variant="plain">Learn more</Button>
  <Button variant="danger" icon={Trash}>Delete</Button>
  <Button disabled>Disabled</Button>
  <Button size="sm">Small</Button>
</div>
<div class="line">
  <Button variant="primary" size="lg" pill icon={Play} iconFilled>Play</Button>
  <IconButton icon={Shuffle} label="Shuffle" variant="outlined" />
  <IconButton icon={Download} label="Download" variant="outlined" pressed={shuffle} onclick={() => (shuffle = !shuffle)} />
  <IconButton icon={Ellipsis} label="More" variant="outlined" />
  <span class="gap"></span>
  <ArrowPair backLabel="Scroll back" forwardLabel="Scroll forward" canBack={false} />
  <IconButton icon={Ellipsis} label="More" variant="outlined" size="sm" />
</div>
<div class="line">
  <IconButton icon={Archive} label="Archive" />
  <IconButton icon={Pin} label="Pin" />
  <IconButton icon={Shuffle} label="Shuffle" pressed={shuffle} onclick={() => (shuffle = !shuffle)} />
  <IconButton icon={Trash} label="Delete" disabled />
  <span class="gap"></span>
  <IconButton icon={Plus} label="Add" variant="round" />
  <IconButton icon={Shuffle} label="Shuffle" variant="round" pressed={shuffle} onclick={() => (shuffle = !shuffle)} />
  <IconButton icon={Phone} label="Call" variant="round-accent" />
  <IconButton icon={Phone} label="Call" variant="round-accent" size="lg" />
</div>

<!-- Controls -->
<h3>Switches, pickers, steppers, sliders</h3>
<div class="line">
  <Switch bind:checked={notify} label="Notifications" />
  <Switch checked={false} label="Off" />
  <Switch checked disabled label="Disabled" />
  <span class="gap"></span>
  <Segmented bind:value={look} label="Appearance" options={[
    { value: 'system', label: 'System', icon: Monitor, iconOnly: true },
    { value: 'light', label: 'Light', icon: Sun, iconOnly: true },
    { value: 'dark', label: 'Dark', icon: Moon, iconOnly: true },
  ]} />
  <Segmented bind:value={quality} label="Quality" options={[
    { value: 'low', label: 'Low' }, { value: 'high', label: 'High' }, { value: 'lossless', label: 'Lossless' },
  ]} />
</div>
<div class="line">
  <Picker bind:value={quality} label="Quality" options={[
    { value: 'low', label: 'Low (96 kbps)' }, { value: 'high', label: 'High (320 kbps)' }, { value: 'lossless', label: 'Lossless' },
  ]} />
  <Stepper bind:value={size} min={10} max={24} unit="pt" label="Text size" />
  <Stepper bind:value={delay} min={0} max={5} step={0.5} unit="s" label="Delay" format={(v) => v.toFixed(1)} />
  <div style="width: 120px"><Slider bind:value={volume} label="Volume" valueText="{Math.round(volume * 100)}%" /></div>
  <div style="width: 120px"><Slider bind:value={volume} label="Volume, thumb always shown" thumb="always" /></div>
</div>

<!-- Fields -->
<h3>Text fields and search</h3>
<div class="grid2">
  <TextField label="Device name" bind:value={name} />
  <TextField label="Server" bind:value={host} error="Use host:port, for example music.local:4533" />
  <SearchField bind:value={search} placeholder="Search messages" />
  <TextField placeholder="Disabled" disabled aria-label="Disabled field" />
</div>

<!-- Progress, notices, toasts -->
<h3>Progress, notices and toasts</h3>
<div class="stack">
  <ProgressBar value={0.42} label="Sending photo.jpg" detail="4.2 of 10 MB" />
  <ProgressBar label="Syncing library" />
  <Notice tone="info">Your phone is connected over Wi-Fi.</Notice>
  <Notice tone="warning" action="Reconnect">Not connected to your phone.</Notice>
  <Notice tone="error" ondismiss={() => {}}>Couldn't reach the server.</Notice>
  <Notice tone="success">Library is up to date.</Notice>
  <div class="line">
    <Button size="sm" onclick={() => toast('Copied')}>Show a toast</Button>
    <Button size="sm" onclick={() => toast('Conversation archived', { action: 'Undo', onaction: () => toast('Restored', { tone: 'success' }) })}>Toast with action</Button>
  </div>
</div>

<!-- Settings pane -->
<h3>Settings pane (plain window)</h3>
<div class="frame settings">
  <SettingsPane title="Notifications">
    <SettingsGroup title="Alerts" footer="Shown as a banner from the system. Turn previews off to show only who wrote.">
      <SettingsRow title="Show notifications"><Switch bind:checked={notify} /></SettingsRow>
      <SettingsRow title="Message previews" description="Show the first lines of each message"><Switch bind:checked={previews} /></SettingsRow>
      <SettingsRow title="Delay after reading on phone"><Stepper bind:value={delay} min={0} max={5} step={0.5} unit="s" format={(v) => v.toFixed(1)} /></SettingsRow>
    </SettingsGroup>
    <SettingsGroup title="Appearance">
      <SettingsRow title="Theme"><Segmented bind:value={look} options={[
        { value: 'system', label: 'System' }, { value: 'light', label: 'Light' }, { value: 'dark', label: 'Dark' },
      ]} /></SettingsRow>
      <SettingsRow title="Streaming quality"><Picker bind:value={quality} options={[
        { value: 'low', label: 'Low' }, { value: 'high', label: 'High' }, { value: 'lossless', label: 'Lossless' },
      ]} /></SettingsRow>
    </SettingsGroup>
  </SettingsPane>
</div>

<!-- Appearance pane (the suite theme) -->
<h3>Appearance pane</h3>
<div class="frame settings appearance">
  <AppearancePane />
</div>

<!-- Dialogs and menus -->
<h3>Dialogs and menus</h3>
<div class="line">
  <Button onclick={() => (dialogOpen = true)}>Open dialog</Button>
  <Button onclick={openMenuFrom}>Open menu</Button>
</div>
<Dialog bind:open={dialogOpen} title="Unpair this computer?">
  <p>Your phone forgets this computer and the saved messages here are deleted. You can pair again at any time.</p>
  {#snippet actions()}
    <Button onclick={() => (dialogOpen = false)}>Cancel</Button>
    <Button variant="danger" onclick={() => { dialogOpen = false; toast('Unpaired') }}>Unpair</Button>
  {/snippet}
</Dialog>
<Menu bind:open={menuOpen} anchor={menuAnchor} items={menuItems} label="Conversation" />

<!-- Media transport -->
<h3>Media transport</h3>
<div class="frame pad">
  <Transport
    title="A Song With a Fairly Long Title"
    artist="Some Artist"
    {playing}
    {position}
    duration={214}
    onplay={() => (playing = true)}
    onpause={() => (playing = false)}
    onseek={(v) => (position = v)}
  />
</div>
<div class="frame pad">
  <Transport layout="compact" title="Another Song" artist="Another Artist" playing={false} can={{ play: true, pause: true, next: true, previous: false, seek: false }} />
</div>

<style>
  .theme { margin: 0 0 var(--space-2); font-size: var(--text-xl); }
  h3 { margin: var(--space-7) 0 var(--space-4); font-size: var(--text-sm); font-weight: var(--weight-semibold); color: var(--text-2); }
  .frame { border: 0.5px solid var(--separator); border-radius: var(--radius-xl); overflow: hidden; box-shadow: var(--shadow-md); }
  .frame :global(.gk-window) { height: 300px; }
  .frame.big :global(.gk-window) { height: 520px; }
  .frame.mid :global(.gk-window) { height: 400px; }
  .frame.settings { height: 420px; }
  .frame.appearance { height: 520px; }
  .frame.pad { padding: var(--space-6); background: var(--bg); margin-bottom: var(--space-4); }
  .rows { height: 100%; padding: var(--space-4); }
  .avatar {
    width: 32px; height: 32px; border-radius: 50%; display: grid; place-items: center; font-weight: var(--weight-semibold);
    background: color-mix(in srgb, var(--accent) 20%, var(--fill)); color: var(--accent-text);
  }
  :global(.selected) .avatar { background: color-mix(in srgb, var(--on-accent) 25%, transparent); color: var(--on-accent); }
  .hint { color: var(--text-2); font-size: var(--text-sm); margin: var(--space-4) var(--space-4) 0; }
  .line { display: flex; align-items: center; flex-wrap: wrap; gap: var(--space-4); margin-bottom: var(--space-4); }
  .gap { width: var(--space-6); }
  .grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: var(--space-5); align-items: start; }
  .stack { display: flex; flex-direction: column; gap: var(--space-4); }
</style>
