<!--
  Progress, shown in one place as a bar (never as a stream of notices). `value` from 0 to 1, or leave it out for
  "working, length unknown". `label` names it; `detail` (e.g. "12 of 40") is shown at the right.
-->
<script>
  let { value = undefined, label = '', detail = '', showLabel = true } = $props()
  const known = $derived(typeof value === 'number')
  const pct = $derived(known ? Math.round(Math.min(1, Math.max(0, value)) * 100) : 0)
</script>

<div class="gk-progress">
  {#if showLabel && (label || detail)}
    <div class="text"><span>{label}</span><span class="detail">{detail}</span></div>
  {/if}
  <div
    class="track"
    role="progressbar"
    aria-label={label || 'Progress'}
    aria-valuemin={known ? 0 : undefined}
    aria-valuemax={known ? 100 : undefined}
    aria-valuenow={known ? pct : undefined}
    aria-valuetext={detail || undefined}
  >
    <div class="bar" class:indeterminate={!known} style:width={known ? `${pct}%` : undefined}></div>
  </div>
</div>

<style>
  .gk-progress { display: flex; flex-direction: column; gap: var(--space-2); min-width: 0; }
  .text { display: flex; justify-content: space-between; gap: var(--space-4); font-size: var(--text-sm); color: var(--text-2); }
  .detail { font-variant-numeric: tabular-nums; }
  .track { height: 4px; border-radius: var(--radius-full); background: var(--fill); overflow: hidden; }
  .bar { height: 100%; border-radius: inherit; background: var(--accent); transition: width var(--duration) var(--ease); }
  .indeterminate { width: 35%; animation: slide 1.2s var(--ease) infinite; }
  @keyframes slide { from { transform: translateX(-100%); } to { transform: translateX(290%); } }
  @media (prefers-reduced-motion: reduce) { .indeterminate { animation-duration: 3s; } }
</style>
