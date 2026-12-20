# Locus architecture

Locus is a local-first Markdown notebook built in Go with NSGo and `nsgo-agio`. A single desktop process coordinates rooted note discovery, asynchronous workspace projections, native Markdown and WebView rendering, an embedded OpenAI-compatible Agent, and an optional loopback MCP server. Read [Running and building](docs/build.md) for commands and [Subjects](#subjects) before changing a subsystem.

## Code map

| Path | Responsibility |
| --- | --- |
| `source/cmd/locus/` | NSGo desktop app, menus, workspace UI, settings, updater flow, canvas hosting, Agent drawer, and `nsgotest` smoke tests |
| `source/cmd/locus/locales/` | NSGo native YAML message catalogs (`en`, `zh-Hans`, `zh-Hant`, `ja`, `ko`) and generated Go bindings |
| `source/internal/library/` | Note hierarchy, frontmatter/icon rules, rooted path and resource boundaries, file watching, link relations, and Git status |
| `source/internal/workspace/` | Asynchronous library scans, note reads, selected document state, and generation-based stale-result isolation |
| `source/internal/canvas/` | HTML/JSON canvas resolution, custom-scheme resource router, bootstrap/CSP injection, and ZIP snapshot export |
| `source/internal/discovery/` | Optional read-only loopback MCP server (`list_articles`, `resolve_article`, `search_articles`) for external Agents |
| `source/internal/agent/` | Built-in `nsgo-agio` OpenAI-compatible Agent runtime and its rooted read-only library MCP tools |
| `source/internal/preferences/` | YAML configuration and presentation state persistence, atomic replacement, external-edit detection, and ordered writer |
| `source/internal/skills/` | Explicit, non-overwriting installation of the embedded authoring skill into a library or home directory |
| `source/internal/ui/` | Locus-specific NSGo views not supplied by NSGo itself (currently `GraphView`) |
| `source/resources/` | Embedded authoring skill (`skills/locus/`) shipped inside the Go binary via `//go:embed` |
| `website/` | Standalone static React Router official website; independent of the Go module (see [Official website](docs/website.md)) |

## Boundaries

- **Files own content facts.** Each note is a directory with `index.md` plus optional `assets/`, `canvas/`, and child notes. Caches, projections, and presentation state are rebuildable and never overwrite note content.
- **Domain packages stay UI-free.** Packages under `internal/` (except `internal/ui`) do not import NSGo UI packages or read configuration files directly; `cmd/locus` coordinates them through public APIs.
- **NSGo owns platform primitives.** `cmd/locus` uses NSGo's native loop, `ui` shell/controls, `base/textview` Markdown renderer, `core.WebView`, `i18n`, and `updater` directly, with no parallel native bridge or Rust tooling.
- **Frame builders do no I/O.** Library scans, note reads, icon/image decoding, relation extraction, and canvas preparation run off the UI thread behind generation checks before updating reactive signals.
- **Canvases stay sandboxed to the library.** Each open canvas runs under a per-session random custom-scheme origin backed by rooted read-only library access, with no bound Go write, shell, or Agent APIs.
- **Agent capabilities stay explicit and read-only on the host side.** The built-in Agent starts lazily when opened and inspects the open library through rooted read-only tools. External MCP stays loopback-only and read-only; Locus never launches external terminals or Agent CLIs.

## Core flows

**Library scanning and watching.** Opening a library creates a rooted handle, scans the hierarchy in the background, and starts one cancellable recursive `fsnotify` watcher. File changes trigger debounced reconciliation and optional Git status updates while generation tickets discard results from superseded libraries or selections.

**Reading and canvases.** Selecting a Markdown note loads its body and decodes local images and icons off the UI thread for NSGo's Markdown view. Selecting a canvas note prepares a session in the background and mounts `core.WebView` on the `locus-canvas` scheme; Settings overlays keep the live WebView mounted, and leaving the note unmounts it and releases its origin.

**Built-in Agent and external MCP.** Opening the right-hand Agent drawer initializes an `nsgo-agio` runtime bound to the open library on demand, passing the configured OpenAI-compatible model, embedded authoring guide, and loopback read-only library tools. Independently, enabling MCP in Settings runs a stateless Streamable HTTP server on loopback so external Agents can locate real note files and edit them with their own tools.

**Persistence and window lifecycle.** Preference changes flow through a single ordered background writer that checks for external edits before atomic replacement. Presentation state writes on window close and quit. On macOS, packaged builds hide the retained window on close while keeping watchers and services alive; development runs exit cleanly.

## Data and state

| Location | Contents | Owner / writer |
| --- | --- | --- |
| Selected library | Notes (`index.md`), frontmatter, `assets/`, `canvas/`, child directories | External editors and Agents; Locus writes only `assets/icon.png` and frontmatter `icon` on explicit upload |
| `~/.locus/settings.yaml` | Library path, theme, language, editor, built-in Agent config, export path, MCP and update settings | Ordered `internal/preferences` writer (preserves unknown YAML keys; refuses overwrite on external edits) |
| `~/.locus/state.yaml` | Active library/selection, per-library tree expansion, sidebar width/collapse, graph attachment toggle, last update check | `cmd/locus` on window close and quit (never overwritten when damaged) |
| `~/.locus/agent-sessions/` | Built-in Agent conversation transcripts and session state | `nsgo-agio` built-in driver managed by `internal/agent` |
| Chosen export directory | Non-overwriting canvas ZIP snapshots | `internal/canvas` on explicit user export |
| `<library>` or `~/.agents/skills/locus` | Installed copy of embedded authoring skill | `internal/skills` on explicit user install |

## Verification

Headless tests (`go test ./...`, `-race ./internal/...`), `go tool nsgo check ./cmd/locus`, and opt-in `nsgotest` smoke tests (`LOCUS_NATIVE_SMOKE=1`) cover library boundaries, async workspace isolation, Markdown/galleries/atmosphere, relation graph projection, real WebView canvas sessions, built-in Agent tools/UI, MCP discovery, preferences safety, updater flows, and macOS close-to-hide lifecycle. See [Development checks](docs/build.md#development-checks).

Target-platform manual verification remains necessary for native file pickers, full keyboard and pointer traversal, accessibility, OS materials, Windows/Linux WebView composition, live OpenAI-compatible API calls, and signed update installation. Sidebar sibling reordering, custom font controls, and full window-bounds restoration are not implemented.

## Subjects

| Document | When to read |
| --- | --- |
| [Library](docs/architecture/library.md) | Changing note structure, rooted path/resource rules, icon upload, relation extraction, watching, or Git status |
| [Desktop workspace](docs/architecture/workspace.md) | Changing workspace composition, async orchestration, navigation, relation graph, or macOS window lifecycle |
| [Reading notes](docs/architecture/reading.md) | Changing Markdown rendering, article backgrounds, local image loading, galleries, or attachment rows |
| [Canvas](docs/architecture/canvas.md) | Changing HTML/JSON canvas resolution, custom-scheme WebView hosting, CSP, or ZIP export |
| [Agent integration](docs/architecture/mcp.md) | Changing the built-in `nsgo-agio` Agent, external read-only MCP discovery, or embedded skill installation |
| [Settings and persistence](docs/architecture/settings.md) | Changing Settings composition, NSGo i18n/theme integration, updater flow, or YAML persistence safety |
| [App packaging](docs/architecture/packaging.md) | Changing `nsgo.yaml`, icons, embedded resources, multi-target builds, or release/update signing |
