<!--
  ‹ › as one pair of outlined square buttons: paging a shelf or a section sideways. An end that can't go further is
  disabled, not hidden, so the pair doesn't jump. Both buttons have tooltips (`backLabel`, `forwardLabel`).
  size: 'sm' (32 px, beside a section title) | 'md' (40 px).
-->
<script>
  import ChevronLeft from '@lucide/svelte/icons/chevron-left'
  import ChevronRight from '@lucide/svelte/icons/chevron-right'
  import IconButton from './IconButton.svelte'

  let {
    onback = undefined,
    onforward = undefined,
    canBack = true,
    canForward = true,
    backLabel = 'Back',
    forwardLabel = 'Forward',
    size = 'sm',
  } = $props()
</script>

<span class="gk-arrow-pair" role="group">
  <IconButton icon={ChevronLeft} label={backLabel} variant="outlined" {size} disabled={!canBack} onclick={onback} />
  <IconButton icon={ChevronRight} label={forwardLabel} variant="outlined" {size} disabled={!canForward} onclick={onforward} />
</span>

<style>
  .gk-arrow-pair { display: inline-flex; gap: var(--space-3); flex: none; }
</style>
