<!--
  The window. Framed (the default): one background, --frame, holds the top bar, the sidebar, an optional side panel
  and an optional bottom bar, with no lines between them; the page sits in a rounded card (--card, a step lighter,
  outlined with --card-border) and scrolls inside it.

    <AppWindow sidebarWidth={232}>
      {#snippet sidebar()}…{/snippet}     the left column, on the frame
      {#snippet toolbar()}…{/snippet}     optional: a top bar across the whole window (search, back/forward, actions)
      {#snippet panel()}…{/snippet}       optional: right of the card, on the frame (use SidePanel)
      {#snippet bottom()}…{/snippet}      optional: a bar across the bottom (a transport bar)
      …the page: the card's content
    </AppWindow>

  The card is a flex column: give the page `flex: 1; min-height: 0` (or `height: 100%`) and let it scroll itself.
  Inside the card --bg is the card's colour (so anything "on the background" meets the card), settings groups take
  --card-group, SettingsPane draws no background of its own and --gk-titlebar is 0.

  macOS: the template hides the title bar and sets <html data-titlebar="inset">. With a toolbar the traffic lights
  sit at its left end: the toolbar leaves --gk-lights (84px) before its content and drags the window, its controls
  don't. Without one they sit over the sidebar, which leaves --gk-titlebar (46px) of room and drags by that strip.
  Elsewhere there are no traffic lights, so nothing is left for them.

  `framed={false}` keeps the plain look (sidebar with a hairline, toolbar over the content, no card).
-->
<script>
  let {
    sidebar,
    toolbar = undefined,
    panel = undefined,
    bottom = undefined,
    children,
    sidebarWidth = 220,
    framed = true,
  } = $props()
</script>

{#if framed}
  <div
    class="gk-window framed"
    class:has-toolbar={!!toolbar}
    class:has-bottom={!!bottom}
    class:no-sidebar={!sidebarWidth}
    style="--sidebar-width: {sidebarWidth}px"
  >
    {#if toolbar}
      <header class="toolbar gk-drag">{@render toolbar()}</header>
    {:else}
      <div class="top-strip gk-drag" aria-hidden="true"></div>
    {/if}
    {#if sidebarWidth}
      <aside class="sidebar">
        {#if !toolbar}<div class="titlebar gk-drag" aria-hidden="true"></div>{/if}
        {@render sidebar?.()}
      </aside>
    {/if}
    <div class="main">
      <main class="gk-card">{@render children?.()}</main>
      {@render panel?.()}
    </div>
    {#if bottom}<div class="bottom">{@render bottom()}</div>{/if}
  </div>
{:else}
  <div class="gk-window plain" style="--sidebar-width: {sidebarWidth}px">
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
{/if}

<style>
  .gk-window { --gk-titlebar: 0px; --gk-lights: var(--space-5); height: 100%; min-height: 0; }
  .toolbar :global(button), .toolbar :global(input), .toolbar :global(select) { --wails-draggable: no-drag; }

  /* ---------- Framed ---------- */
  .framed {
    --gk-gap: var(--space-5);  /* the frame around the card */
    display: grid; background: var(--frame); container: gk-window / inline-size;
    grid-template-columns: var(--sidebar-width) minmax(0, 1fr);
    grid-template-rows: var(--gk-top) minmax(0, 1fr) auto;
    grid-template-areas: 'side top' 'side main' 'bottom bottom';
    --gk-top: var(--gk-gap);  /* without a top bar the card sits the same distance from every edge */
  }
  .framed.has-toolbar { --gk-top: var(--topbar-height); grid-template-areas: 'top top' 'side main' 'bottom bottom'; }
  .framed.no-sidebar { grid-template-columns: 0 minmax(0, 1fr); }
  .framed .toolbar, .framed .top-strip { grid-area: top; min-width: 0; }
  .framed .toolbar {
    display: flex; align-items: center; gap: var(--space-4);
    padding: 0 var(--gk-gap) 0 var(--gk-lights);
  }
  .framed .sidebar {
    grid-area: side; position: relative; min-width: 0; min-height: 0; display: flex; flex-direction: column;
    padding-top: max(var(--gk-titlebar), var(--space-4));
  }
  .framed.has-toolbar .sidebar { padding-top: 0; }
  .framed .sidebar .titlebar { position: absolute; top: 0; left: 0; right: 0; height: var(--gk-titlebar); }
  .main {
    grid-area: main; min-width: 0; min-height: 0; position: relative; display: flex;
    padding: 0 var(--gk-gap) var(--gk-gap) 0;
  }
  .framed.no-sidebar .main { padding-left: var(--gk-gap); }
  .framed.has-bottom .main { padding-bottom: var(--space-2); }
  /* A docked side panel brings its own inner spacing. */
  .main:has(> :global(.gk-side-panel:not(.floating))) { padding-right: 0; }
  .gk-card {
    --bg: var(--card);
    --group: var(--card-group);
    --gk-titlebar: 0px;
    --gk-pane-bg: transparent;
    --focus-ring: 0 0 0 2px var(--bg), 0 0 0 4px var(--accent-text);
    flex: 1; min-width: 0; min-height: 0; position: relative; overflow: hidden; isolation: isolate;
    display: flex; flex-direction: column;
    background: var(--bg); border: 1px solid var(--card-border); border-radius: var(--radius-card);
  }
  .gk-card > :global(*) { flex: 1 1 auto; min-height: 0; }
  .bottom { grid-area: bottom; min-width: 0; }
  /* The frame is also the colour behind the web view's edges. */
  :global(html:has(.gk-window.framed) body) { background: var(--frame); }

  /* ---------- Plain ---------- */
  .plain { display: grid; grid-template-columns: var(--sidebar-width) 1fr; background: var(--bg); }
  .plain .sidebar {
    display: flex; flex-direction: column; min-width: 0; min-height: 0;
    background: var(--surface); border-right: 0.5px solid var(--separator);
  }
  .content { position: relative; display: flex; flex-direction: column; min-width: 0; min-height: 0; }
  .body { flex: 1; min-height: 0; position: relative; }
  .plain .titlebar { height: var(--gk-titlebar); flex: none; }
  .titlebar.overlay { position: absolute; top: 0; left: 0; right: 0; z-index: 2; }
  .plain .toolbar {
    display: flex; align-items: center; gap: var(--space-2); flex: none;
    height: 44px; padding: 0 var(--space-4) 0 var(--space-6); border-bottom: 0.5px solid var(--separator);
  }

  /* macOS with the hidden-inset title bar: room for the traffic lights, and these strips drag the window. */
  :global(html[data-titlebar='inset']) .gk-window { --gk-titlebar: 46px; --gk-lights: 84px; --topbar-height: 52px; }
  :global(html[data-titlebar='inset']) .plain .toolbar { height: 52px; }
</style>
