<!--
  Media transport: artwork, title and artist, previous / play-pause / next, and a seek bar with times.
  Buttons a source can't do are disabled (`can` mirrors the media source contract's capabilities).
  layout: full (window, panel) | compact (one row: artwork, text, buttons; no seek bar)
-->
<script>
  import Play from '@lucide/svelte/icons/play'
  import Pause from '@lucide/svelte/icons/pause'
  import SkipBack from '@lucide/svelte/icons/skip-back'
  import SkipForward from '@lucide/svelte/icons/skip-forward'
  import Music from '@lucide/svelte/icons/music'
  import IconButton from './IconButton.svelte'
  import Slider from './Slider.svelte'
  import { formatTime } from '../lib/format.js'

  let {
    title = '',
    artist = '',
    artwork = '',
    playing = false,
    position = 0,
    duration = 0,
    can = { play: true, pause: true, next: true, previous: true, seek: true },
    layout = 'full',
    onplay = undefined,
    onpause = undefined,
    onnext = undefined,
    onprevious = undefined,
    onseek = undefined,
  } = $props()

  // While dragging the seek bar, show where it would go rather than where playback is.
  let scrubbing = $state(null)
  const shown = $derived(scrubbing ?? position)
  let artFailed = $state(false)
  $effect(() => { artwork; artFailed = false })
</script>

<div class="gk-transport {layout}">
  <div class="now">
    <div class="art">
      {#if artwork && !artFailed}
        <img src={artwork} alt="" draggable="false" onerror={() => (artFailed = true)} />
      {:else}
        <Music size={layout === 'compact' ? 16 : 20} strokeWidth={1.75} aria-hidden="true" />
      {/if}
    </div>
    <div class="text">
      <span class="title">{title || 'Not playing'}</span>
      {#if artist}<span class="artist">{artist}</span>{/if}
    </div>
    {#if layout === 'compact'}
      <div class="buttons">
        <IconButton icon={SkipBack} label="Previous" size="sm" disabled={!can.previous} onclick={onprevious} />
        <IconButton icon={playing ? Pause : Play} label={playing ? 'Pause' : 'Play'} size="sm" disabled={playing ? !can.pause : !can.play} onclick={playing ? onpause : onplay} />
        <IconButton icon={SkipForward} label="Next" size="sm" disabled={!can.next} onclick={onnext} />
      </div>
    {/if}
  </div>

  {#if layout === 'full'}
    <div class="seek">
      <span class="time">{formatTime(shown)}</span>
      <Slider
        value={shown}
        min={0}
        max={duration || 1}
        label="Position"
        valueText="{formatTime(shown)} of {formatTime(duration)}"
        disabled={!can.seek || !duration}
        oninput={(v) => (scrubbing = v)}
        onchange={(v) => { scrubbing = null; onseek?.(v) }}
      />
      <span class="time">-{formatTime(Math.max(0, duration - shown))}</span>
    </div>
    <div class="buttons">
      <IconButton icon={SkipBack} label="Previous" variant="plain" disabled={!can.previous} onclick={onprevious} />
      <IconButton
        icon={playing ? Pause : Play}
        label={playing ? 'Pause' : 'Play'}
        variant="round-accent"
        size="lg"
        disabled={playing ? !can.pause : !can.play}
        onclick={playing ? onpause : onplay}
      />
      <IconButton icon={SkipForward} label="Next" variant="plain" disabled={!can.next} onclick={onnext} />
    </div>
  {/if}
</div>

<style>
  .gk-transport { display: flex; flex-direction: column; gap: var(--space-5); min-width: 0; }
  .now { display: flex; align-items: center; gap: var(--space-5); min-width: 0; }
  .art {
    width: 48px; height: 48px; border-radius: var(--radius-md); overflow: hidden; flex: none;
    display: grid; place-items: center; background: var(--fill); color: var(--text-3);
  }
  .compact .art { width: 32px; height: 32px; border-radius: var(--radius-sm); }
  img { width: 100%; height: 100%; object-fit: cover; }
  .text { flex: 1; min-width: 0; display: flex; flex-direction: column; }
  .title, .artist { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .title { font-weight: var(--weight-semibold); }
  .artist { font-size: var(--text-md); color: var(--text-2); }
  .compact .title { font-size: var(--text-md); }
  .compact .artist { font-size: var(--text-sm); }
  .seek { display: grid; grid-template-columns: 44px 1fr 44px; align-items: center; gap: var(--space-4); }
  .time { font-size: var(--text-xs); color: var(--text-2); font-variant-numeric: tabular-nums; }
  .time:first-child { text-align: right; }
  .buttons { display: flex; align-items: center; justify-content: center; gap: var(--space-6); }
  .compact .buttons { gap: var(--space-1); }
</style>
