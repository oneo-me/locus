# Locus architecture

Locus is one desktop process, written in Go on NSGo, over a folder of Markdown files. It projects those files into a reading workspace, hosts interactive canvases in a WebView, and gives a built-in Agent and external MCP clients a way to find notes.

## Code map

| Path | Responsibility |
| --- | --- |
| `source/cmd/locus/` | The app: window, workspace views, settings, updates, and coordination of the packages below |
| `source/cmd/locus/locales/` | UI message catalogs and their generated Go bindings |
| `source/internal/library/` | Note model, rooted file access, link extraction, file watching and Git status |
| `source/internal/workspace/` | Background scans and reads, and the selected note |
| `source/internal/canvas/` | Canvas preparation, resource serving and export |
| `source/internal/agent/` | Built-in Agent runtime and its library tools |
| `source/internal/discovery/` | Note discovery queries, and the MCP server for external Agents |
| `source/internal/preferences/` | Settings and presentation state files |
| `source/internal/ui/` | Views NSGo lacks |
| `source/resources/` | Authoring skill embedded in the app |
| `source/cmd/legacy-update/` | Release step that lets copies of 0.2026.1 update |
| `website/` | Static [official website](docs/website.md), independent of the Go module |

## Boundaries

- **Files own content.** Caches, projections and presentation state can always be rebuilt from note files and never overwrite them. The app itself writes to a library only when the user uploads a note icon.
- **Library access is rooted.** Every read of a note or its resources goes through `internal/library`, so path and symlink rules live in [one place](docs/architecture/library.md#rooted-access).
- **Domain packages stay UI-free.** Only `cmd/locus` and `internal/ui` import NSGo. `cmd/locus` passes settings to the other packages, which never read configuration files.
- **NSGo owns the platform.** Rendering, input, theme, WebView, localization and updates use NSGo directly. A second native bridge would have to track every platform change twice.
- **Frame builders do no I/O.** Scans, reads, image decoding and canvas preparation run in the background and return through the UI thread.
- **Canvas pages are untrusted.** They reach library files read-only and have no path to Go write, shell or Agent APIs. See [Canvas](docs/architecture/canvas.md#security).
- **Discovery is read-only.** Both Agent paths share the same queries, and neither offers a write tool. The built-in Agent's shell is [outside this boundary](docs/architecture/mcp.md#trust).

## Core flows

**Opening a library.** A background scan builds the note tree, then one recursive watcher follows the folder. Each change triggers a new scan rather than a patch, so the tree never drifts from disk.

**Reading a note.** Selecting a note reads its body and decodes its images in the background. A canvas note opens a session and mounts a WebView instead.

**Discarding stale work.** Every background task opens its own library handle and carries a ticket. A result whose ticket is no longer current is dropped, so switching libraries or notes needs no locking or cancellation order.

**Asking an Agent.** The built-in Agent starts when its drawer first opens with a library and a configured model. External Agents connect to the optional MCP server, then work on the files themselves.

## Data and state

| Location | Contents | Writer |
| --- | --- | --- |
| Selected library | Notes, attachments and canvases | The user's editors and Agents; the app for uploaded icons |
| `~/.locus/settings.yaml` | Preferences, including the Agent's API key in plain text | `internal/preferences` |
| `~/.locus/state.yaml` | Presentation state: last selection, tree and sidebar | `cmd/locus`, when the window closes or the app quits |
| `~/.locus/agent-sessions/` | Built-in Agent transcripts | `nsgo-agio` |
| `~/.locus/agent-skills/` | Disposable copy of the authoring skill | `internal/agent`, on each Agent start |
| NSGo's app storage | Automatic update choices and the last check | NSGo's updater |
| Export directory | Canvas ZIP files | `internal/canvas`, on request |

## Verification

Default tests are headless and use temporary libraries, storage and fake backends. Opt-in native smoke tests open real windows and WebViews. [Running and building](docs/build.md#development-checks) lists the commands and what still needs manual review.

## Subjects

| Document | When to read |
| --- | --- |
| [Library](docs/architecture/library.md) | Changing the note model, path rules, icon upload, links, watching or Git status |
| [Desktop workspace](docs/architecture/workspace.md) | Changing navigation, background work, the relation graph or window lifecycle |
| [Reading notes](docs/architecture/reading.md) | Changing Markdown rendering, images, galleries, attachments or article backgrounds |
| [Canvas](docs/architecture/canvas.md) | Changing canvas hosting, resource serving, page security or export |
| [Agent integration](docs/architecture/mcp.md) | Changing the built-in Agent, its tools or the MCP server |
| [Settings and persistence](docs/architecture/settings.md) | Changing settings, localization, the update flow or files under `~/.locus` |
