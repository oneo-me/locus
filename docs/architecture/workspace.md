# Desktop workspace

`cmd/locus` assembles the NSGo desktop application; `internal/workspace` owns asynchronous scans and selection reads. NSGo provides the sidebar shell, virtual tree, command palette, dialogs, toasts, Markdown view, and WebView; `internal/ui` adds only Locus-specific views NSGo lacks (currently `GraphView`).

## Composition and navigation

The workspace uses NSGo's `ui.SidebarShell` for sidebar collapse, resizing, native materials, and the floating titlebar. Markdown articles scroll underneath the floating header so their generated atmosphere extends into the titlebar; scrolling down reveals a translucent header backdrop and border that clear at the top. Canvas and empty views inset below the header.

Without an open library, a standalone picker page replaces the shell while keeping Settings accessible. Opening a library restores the workspace without resetting sidebar presentation. When a library is open with no note selected, the reading pane stays blank.

The sidebar houses a command-palette search trigger, back/forward history controls in the header slot, the virtual document tree, and a footer toolbar for Settings, the relation graph, MCP status, and theme switching. Header actions provide reference copying, external editor opening, folder reveal, the built-in Agent drawer toggle, and a trailing menu for icon upload and canvas export.

In-library `locus://` and relative note links navigate internally; HTTP, HTTPS, and mail links delegate to the OS; other schemes are ignored. Mouse back/forward buttons and keyboard shortcuts share the same history and action handlers, ignoring navigation while modal overlays are open.

## Tree and icons

The virtual tree keys rows by library-relative paths so projections avoid rescanning the hierarchy during rendering. Rows and the header title share note icons: frontmatter Emoji, a decoded `assets/icon.png` thumbnail, or fallback icons for notes, organizing directories, and canvases, alongside optional Git modification dots.

Reserved PNG icons decode asynchronously through the library resource boundary after each scan, including external asset edits. Generation checks isolate stale results across library switches, and frame builders never read icon files directly. Invalid or missing icons fall back to the default icon.

## Async state and notices

Each background scan or read opens its own rooted library handle behind generation tickets so superseded library switches or selections cannot overwrite newer state. Refreshes retain current content while rebuilding, re-verify the active selection, and reload its body.

Background workers report outcomes through a notice queue drained on the UI thread into NSGo's `ui.Toaster`. Model errors report once until cleared so persistent scan or watch failures do not repeat every frame. Canvas load errors appear both in-pane and as a toast.

[Reading notes](reading.md) owns the Markdown view, article backgrounds, galleries, and attachments.

## Relation graph

The relation graph opens as a full-window dialog over a dimmed backdrop, always using a dark palette independent of workspace theme so note groups stay distinct. `internal/ui` implements `GraphView` using NSGo's camera primitives for pan, zoom, and node dragging, while `cmd/locus` projects notes, links, and optional attachments.

Nodes represent notes grouped by top-level directory, joined by faint hierarchy edges and explicit Markdown links. An options menu optionally includes regular, non-hidden files directly in each note's `assets/` directory (excluding `icon.png`) as non-openable attachment nodes in a reserved color band; the toggle persists in presentation state. Double-clicking a note closes the dialog and navigates with history.

Link extraction and attachment listing run together in one background task per scan behind generation checks. Hierarchy nodes render immediately while link edges and attachments merge when ready, with projected graph data cached until inputs change.

## Agent drawer, canvas, and window lifecycle

Toggling the Agent button opens a right-hand drawer beside the reading or canvas pane without disturbing note selection or draft state; see [Agent integration](mcp.md). Selecting a canvas note prepares resources off the UI thread and mounts NSGo's `core.WebView`; Settings keeps the live canvas mounted beneath the modal dialog, and leaving the note releases the session. See [Canvas](canvas.md).

Startup enforces single-instance activation so a second launch brings the existing window forward. On macOS, closing the main window saves presentation state; packaged builds hide the retained window while keeping watchers and MCP alive, whereas development runs exit cleanly. Explicit quit closes services, shuts down the Agent runtime, and flushes settings. Other platforms exit when the window closes; see [Settings and persistence](settings.md).

## Acceptance boundaries

Headless tests verify out-of-order task isolation, history, graph projection and caching, and the macOS development-versus-packaged close policy. Opt-in `nsgotest` smoke tests cover Markdown reading, galleries, atmosphere drawing, canvas WebView lifecycle, Settings retention, tree expansion, and macOS close-to-hide restoration.

Manual target-platform acceptance remains necessary for native file pickers, long-tree scrolling, keyboard and pointer traversal, accessibility, OS materials, graph gesture feel, and Windows or Linux execution. Sidebar sibling reordering, custom font controls, and full window-bounds restoration are not implemented.
