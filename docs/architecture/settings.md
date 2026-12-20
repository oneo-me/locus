# Settings and persistence

`cmd/locus` composes NSGo's `ui.SettingsDialog` and `ui.Settings` while `internal/preferences` owns YAML persistence and the ordered background writer. Domain packages do not read configuration files directly; the application maps settings onto library, canvas, Agent, MCP, and updater operations.

## Runtime preferences

Settings opens as a modal dialog over either the workspace or the library picker, retaining any mounted canvas underneath. It groups preferences into General (library, editor, export directory), Appearance (theme, language), About (version and updates), Agents (built-in OpenAI-compatible Agent settings and skill installation), and MCP (discovery toggle, port, apply, and status).

Theme stores `system`, `light`, or `dark`, synchronized with the sidebar theme menu through NSGo's theme source. Switching themes updates live canvases in place without reloading them.

Language stores `system`, `en`, `zh-Hans`, `zh-Hant`, `ja`, or `ko`, keeping legacy names readable on load. UI translations live in `source/cmd/locus/locales/*.yaml` and compile into typed Go bindings with `go tool nsgo i18n ./cmd/locus/locales`. Changing the preference updates the NSGo scope locale reactively so both Locus and NSGo built-in components switch languages immediately; user note content is never translated.

### About and updates

About displays the running version (or development build), links to GitHub Releases, and drives NSGo's `updater` API directly rather than opening a separate update window. Triggering Check for Updates from the menu or command palette opens About and starts a check.

Automatic checks (`update_checks`, enabled by default) poll periodically after launch and notify at most once per version per run via a toast and an accented Settings button. Optional automatic downloads (`update_downloads`, disabled by default) download and stage updates in the background and prompt to restart; manual checks never install automatically. Development builds and non-writable installs (such as a `.deb` under `/opt`) disable self-updates.

## Configuration ownership and safety

Preferences live in `~/.locus/settings.yaml`. On startup, if `~/.locus` does not exist, a legacy `~/.oneo/locus` directory moves there once without ever merging into or overwriting an existing `~/.locus`. Missing files yield defaults; legacy TOML or JSON files are ignored.

Unrecognized YAML keys are preserved across saves, and multi-document YAML files are rejected. A load or parse failure leaves the file untouched, disables the writer, and reports a toast so runtime tweaks are not misrepresented as saved.

Before writing, the store compares current file bytes against its last loaded or saved snapshot, merges recognized fields over preserved keys, refuses non-regular targets, and atomically replaces the file via a temporary file in the same directory. External modifications block overwrites and ask for a restart; this is optimistic coordination rather than a cross-process lock.

One background writer goroutine serializes configuration snapshots, coalescing pending writes to the latest values and draining cleanly on shutdown. Write errors post back to the UI thread as toasts.

## Presentation state

`~/.locus/state.yaml` stores presentation state separately from preferences and notes: active library and selected note, per-library tree expansion keyed by canonical root, sidebar width and collapse state, relation-graph attachment visibility, and last successful update check time.

State saves on window close and quit rather than continuously. Tree restoration waits for a successful scan, prunes missing paths, and preserves collapsed ancestors instead of auto-expanding them for restored selections. Explicit navigation still reveals its destination.

A damaged state file disables state writes for that run without overwriting the file. Single-instance startup prevents routine concurrent Locus processes from clobbering state; full window bounds and sibling ordering are not persisted.

## Verification

Headless tests cover YAML defaults, unknown-field preservation, external-edit conflicts, malformed files, symlink refusal, ordered writer flushing, locale resolution, tree expansion round trips, and updater flows against fake release sources. Native `nsgotest` checks cover Settings retention over live canvases and tree expansion across switches.

Live theme/language visuals, native menus, slow-disk shutdown, real relaunch restoration, and live signed updates require manual acceptance on target platforms.
