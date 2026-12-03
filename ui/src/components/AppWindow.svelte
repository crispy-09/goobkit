<!--
  The window frame: a sidebar on the left and the content on the right, with an optional toolbar above the content.
  On macOS the template hides the title bar and the traffic lights sit over the sidebar; set
  <html data-titlebar="inset"> and the sidebar and toolbar leave room for them and drag the window. Without a
  toolbar, a transparent strip over the top of the content drags the window, and --gk-titlebar tells the content
  how tall it is (SettingsPane pads its top by it).
-->
<script>
  let { sidebar, toolbar = undefined, children, sidebarWidth = 220 } = $props()
</script>

<div class="gk-window" style="--sidebar-width: {sidebarWidth}px">
  <aside class="sidebar">
    <div class="titlebar gk-drag" aria-hidden="true"></div>
    {@render sidebar?.()}
  </aside>
  <main class="content">
    {#if toolbar}
      <header class="toolbar gk-drag">{@render toolbar()}</header>
    {:else}
      <div class="titlebar overlay gk-drag" aria-hidden="true"></div>
    {/if}
    <div class="body">{@render children?.()}</div>
  </main>
</div>

<style>
  .gk-window { --gk-titlebar: 0px; display: grid; grid-template-columns: var(--sidebar-width) 1fr; height: 100%; min-height: 0; background: var(--bg); }
  .sidebar {
    display: flex; flex-direction: column; min-width: 0; min-height: 0;
    background: var(--surface); border-right: 0.5px solid var(--separator);
  }
  .content { position: relative; display: flex; flex-direction: column; min-width: 0; min-height: 0; }
  .body { flex: 1; min-height: 0; position: relative; }
  .titlebar { height: var(--gk-titlebar); flex: none; }
  .titlebar.overlay { position: absolute; top: 0; left: 0; right: 0; z-index: 2; }
  .toolbar {
    display: flex; align-items: center; gap: var(--space-2); flex: none;
    height: 44px; padding: 0 var(--space-4) 0 var(--space-6); border-bottom: 0.5px solid var(--separator);
  }
  .toolbar :global(button), .toolbar :global(input) { --wails-draggable: no-drag; }

  /* macOS with the hidden-inset title bar: room for the traffic lights, and these strips drag the window. */
  :global(html[data-titlebar='inset']) .gk-window { --gk-titlebar: 46px; }
  :global(html[data-titlebar='inset']) .toolbar { height: 52px; }
</style>
