# Library

`internal/library` decides what a note is and which files the rest of Locus may read. It has no UI dependency, so the workspace, canvases and Agents all share the same rules.

The [authoring skill](../../source/resources/skills/locus/SKILL.md) defines the note format for people and Agents who write notes.

## Note model

- A note is a directory with `index.md`, so attachments, canvases and child notes move with it.
- A directory without `index.md` appears only when it contains notes.
- The library root is never a note.
- `assets`, `canvas` and `node_modules`, hidden directories and symlinks are never notes.
- Frontmatter fields Locus does not know are shown as properties and never change behavior.

A scan reads only frontmatter, or the first line when there is none, so large bodies do not slow it down. It fails as a whole on malformed YAML or an I/O error, because a silently partial tree would look like lost notes.

## Rooted access

The library is opened as an `os.Root`, and every path component is also checked for symlinks. The check gives clear errors. The root keeps a concurrent path replacement from escaping the library, but reads are not a snapshot against other writers.

- Resources are limited to a note's `index.md` and files under its `assets/` and `canvas/`.
- Hidden files are allowed inside those two directories, but never as notes.
- `locus://` addresses are decoded exactly once, per segment, and rejected rather than normalized when unsafe.
- Library-relative paths from Agents are literal; they are encoded first and pass the same validation.

## Icon upload

Icon upload is the only place the app changes a note. It edits the `icon` line in place and keeps every other byte of `index.md`. Frontmatter it cannot edit that way is rejected instead of being reserialized.

The PNG and `index.md` are each replaced atomically, but not together. A failed `index.md` write restores the previous icon.

## Links

The relation graph counts only Markdown links between existing notes, written as `locus://` addresses or relative paths. A note that cannot be read is skipped, so one bad file does not hide the graph.

## Watching

The watcher has no polling fallback. After an error it stops and reports, because silent polling would hide that the tree may be stale. A change that arrives during a scan schedules another scan.

## Git status

Change indicators appear only when the library is the root of its Git repository. Git is optional: a failure or timeout removes the indicators and never blocks reading.
