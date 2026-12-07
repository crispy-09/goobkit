<!--
  A settings pane: the content shown when a pane is chosen in the sidebar. A title, then SettingsGroups.
  Scrolls on its own; the width is capped so rows don't stretch across a wide window. In a framed AppWindow the
  pane is the card: it draws no background of its own and its groups take --card-group.
-->
<script>
  let { title, children } = $props()
</script>

<div class="gk-settings-pane gk-scroll">
  <div class="inner">
    <h2>{title}</h2>
    {@render children?.()}
  </div>
</div>

<style>
  .gk-settings-pane { height: 100%; background: var(--gk-pane-bg, var(--surface)); }
  .inner { max-width: 620px; margin: 0 auto; padding: calc(var(--space-6) + var(--gk-titlebar, 0px)) var(--space-7) var(--space-8); display: flex; flex-direction: column; gap: var(--space-7); }
  h2 { margin: 0; font-size: var(--text-2xl); font-weight: var(--weight-semibold); }
</style>
