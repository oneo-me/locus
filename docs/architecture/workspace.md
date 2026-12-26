# Desktop workspace

`cmd/locus` assembles the window from NSGo components, and `internal/workspace` keeps its scans and reads in order. This subject covers what those two must preserve.

## Background work

- `internal/workspace` belongs to the UI thread; its results return through one dispatch function.
- Scans and reads have separate tickets, so selecting a note never discards a running scan.
- A refresh keeps the current tree and note visible, then checks that the selection still exists.
- Icons, images, links and canvas sessions follow the same ticket rule with their own counters.
- A persistent scan or watch error is reported once until it clears, not on every refresh.

## Navigation

The tree, command palette, links, graph and history all change the same selection. Rows are keyed by library-relative path, so the tree survives a rescan without losing its state.

Links inside the library navigate in place, and a relative link to another library file reveals it. Web and mail links open in the system's default app, and other schemes are ignored.

Overlays block history navigation, so a mouse back button cannot change the note behind a dialog.

## Relation graph

`internal/ui` draws and lays out the graph without knowing about notes; `cmd/locus` projects notes, links and attachments into it. The hierarchy appears at once, and links join when their background read finishes.

The graph is always dark so its group colors keep the same contrast in both themes. Attachments have a reserved color that no note group can use.

## Window lifecycle

| Event | Result |
| --- | --- |
| Close on macOS, packaged build | The window hides; the watcher, MCP server and Agent keep running |
| Close on macOS, development run | The app quits, leaving no Dock icon behind |
| Close on Windows or Linux | The app quits |
| Second launch | NSGo brings the running instance forward |

Presentation state is saved on every close, including one that only hides the window. Quitting also flushes pending [settings](settings.md#writing-settings).

Opening Settings over a canvas keeps its WebView mounted, so a page never loses its state to a dialog.
