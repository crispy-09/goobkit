<!--
  A group of settings rows in one rounded box, with an optional title above and a short explanation below
  (`footer`: a line or two, never more). The box is --group: --raised on a plain pane, --card-group inside a
  framed window's card (the frame's colour, so it reads as a box against the lighter card in both themes).
-->
<script>
  let { title = '', footer = '', children, footerSnippet = undefined } = $props()
</script>

<section class="gk-settings-group">
  {#if title}<h3>{title}</h3>{/if}
  <div class="box">{@render children?.()}</div>
  {#if footer || footerSnippet}
    <p class="footer">{#if footerSnippet}{@render footerSnippet()}{:else}{footer}{/if}</p>
  {/if}
</section>

<style>
  .gk-settings-group { display: flex; flex-direction: column; gap: var(--space-3); }
  h3 { margin: 0 var(--space-5); font-size: var(--text-sm); font-weight: var(--weight-semibold); color: var(--text-2); }
  .box {
    display: flex; flex-direction: column; background: var(--group, var(--raised)); border: 0.5px solid var(--separator);
    border-radius: var(--radius-lg); overflow: hidden;
  }
  .box > :global(* + *) { border-top: 0.5px solid var(--separator); }
  .footer { margin: 0 var(--space-5); font-size: var(--text-sm); color: var(--text-2); line-height: var(--leading-tight); }
</style>
