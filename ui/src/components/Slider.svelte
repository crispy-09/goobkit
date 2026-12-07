<!--
  A horizontal slider (volume, seek). Drag, click anywhere on the track, or use the arrow keys.
  `oninput` fires while dragging, `onchange` once when let go: seek on change, show the time on input.
  thumb: 'hover' (shown while pointed at, focused or dragged) | 'always' (a seek or volume bar that is always there).
-->
<script>
  import { snap } from '../lib/format.js'

  let {
    value = $bindable(0),
    min = 0,
    max = 1,
    step = 0,
    label,
    valueText = undefined,
    disabled = false,
    thumb = 'hover',
    oninput = undefined,
    onchange = undefined,
  } = $props()

  let track
  let dragging = $state(false)
  const pct = $derived(max > min ? ((value - min) / (max - min)) * 100 : 0)

  function fromPointer(e) {
    const r = track.getBoundingClientRect()
    const t = Math.min(1, Math.max(0, (e.clientX - r.left) / r.width))
    return snap(min + t * (max - min), min, max, step)
  }
  function down(e) {
    if (disabled || e.button !== 0) return
    dragging = true
    e.currentTarget.setPointerCapture(e.pointerId)
    value = fromPointer(e)
    oninput?.(value)
  }
  function move(e) {
    if (!dragging) return
    value = fromPointer(e)
    oninput?.(value)
  }
  function up() {
    if (!dragging) return
    dragging = false
    onchange?.(value)
  }
  function key(e) {
    const s = step || (max - min) / 100
    const d = { ArrowRight: s, ArrowUp: s, ArrowLeft: -s, ArrowDown: -s, PageUp: s * 10, PageDown: -s * 10 }[e.key]
    let next
    if (d) next = value + d
    else if (e.key === 'Home') next = min
    else if (e.key === 'End') next = max
    else return
    e.preventDefault()
    value = snap(next, min, max, step)
    oninput?.(value)
    onchange?.(value)
  }
</script>

<div
  class="gk-slider"
  class:dragging
  class:disabled
  class:thumb-always={thumb === 'always'}
  role="slider"
  tabindex={disabled ? -1 : 0}
  aria-label={label}
  aria-valuemin={min}
  aria-valuemax={max}
  aria-valuenow={value}
  aria-valuetext={valueText}
  aria-disabled={disabled}
  bind:this={track}
  onpointerdown={down}
  onpointermove={move}
  onpointerup={up}
  onpointercancel={up}
  onkeydown={key}
  style="--pct: {pct}%"
>
  <div class="rail"><div class="fill"></div></div>
  <div class="thumb"></div>
</div>

<style>
  .gk-slider { position: relative; height: 18px; display: flex; align-items: center; touch-action: none; border-radius: var(--radius-full); }
  .rail { position: relative; width: 100%; height: 4px; border-radius: var(--radius-full); background: var(--fill); overflow: hidden; }
  .fill { position: absolute; inset: 0 auto 0 0; width: var(--pct); background: var(--accent); }
  .thumb {
    position: absolute; left: var(--pct); top: 50%; width: 14px; height: 14px; margin: -7px 0 0 -7px;
    border-radius: 50%; background: #fff; box-shadow: var(--shadow-sm), 0 0 0 0.5px rgba(0, 0, 0, 0.15);
    transform: scale(0.85); opacity: 0; transition: transform var(--duration-fast), opacity var(--duration-fast);
  }
  .gk-slider:hover .thumb, .gk-slider:focus-visible .thumb, .dragging .thumb { opacity: 1; transform: scale(1); }
  .thumb-always:not(.disabled) .thumb { opacity: 1; transform: none; }
  .gk-slider:focus-visible { box-shadow: none; }
  .gk-slider:focus-visible .thumb { box-shadow: var(--focus-ring); }
  .disabled { opacity: 0.45; }
</style>
