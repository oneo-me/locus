# Library

`internal/library` owns note interpretation, rooted filesystem access, and rebuildable projections with no UI dependencies. The workspace consumes its public API for presentation and selection.

## File model and navigation

A note is a non-hidden directory containing `index.md`; the selected root itself is not a note. Organizing directories appear only when they contain visible descendants. Reserved `assets`, `canvas`, and `node_modules` directories and symlinks are excluded from note discovery.

Frontmatter supplies title, summary, and icon; missing titles fall back to directory names. Custom fields—including any `archived` flag—remain ordinary metadata and never hide notes. Source files are never rewritten simply to display projections.

Scans read bounded frontmatter or opening body lines, while selected reads and resource access enforce size and nesting depth limits. Malformed YAML, unsafe inputs, and I/O failures surface as visible scan errors rather than silently fabricating a partial tree.

Icon upload validates regular PNG files before decoding, scales oversized images down proportionally, and atomically writes `assets/icon.png` while setting `icon: assets/icon.png` in frontmatter. Unrelated frontmatter, body bytes, BOM, and newline style are preserved; complex icon values or flow-style frontmatter are rejected rather than rewritten. If updating `index.md` fails, the icon file rolls back, though the pair is not a cross-process transaction.

## Addresses and rooted access

`locus://` addresses percent-encode individual path segments and decode once. Validation rejects hidden or reserved note segments, traversal, empty segments, encoded separators, invalid UTF-8, null bytes, queries, fragments, absolute paths, and backslashes. Plain relative paths from MCP remain literal until encoded for the same validator.

The library root is canonicalized and opened through Go's rooted filesystem API (`os.Root`). Body and resource reads reject symlinks and non-regular files, preventing concurrent path replacements from escaping the root without claiming a transactional snapshot against external mutators.

Resource access allows only a note's `index.md` and files under its `assets/` and `canvas/` trees. Hidden files are allowed inside those resource trees; `node_modules`, traversal, symlinks, directory listings, and unrelated files are rejected. Note-part extraction returns original YAML or body bytes rather than reserializing.

## Relations

`Library.Relations` scans note bodies to produce directed links between existing notes for the relation graph. Only Markdown links targeting `locus://` addresses or in-library relative note paths (optionally ending in `/index.md`) resolve. Images, autolinks, external URLs, fragments, traversal, and invalid targets are ignored, and unreadable bodies are skipped so one bad file does not break the graph.

## Watching and Git

One cancellable recursive `fsnotify` watcher runs per open library, excluding hidden directories and `node_modules`. Events coalesce briefly before requesting reconciliation, and new directories update watch subscriptions. Changes arriving during an in-flight scan schedule a follow-up scan instead of dropping freshness; watch errors surface visibly rather than falling back to polling.

Optional Git status runs with a timeout only when the library root is itself the Git repository root. Porcelain output attributes body, attachment, and canvas changes to their notes and aggregates modified state up to ancestors. Git failures clear indicators without blocking reading, and Git indexes are never treated as content authorities.

## Verification

Unit tests cover hierarchy rules, Unicode addresses, unsafe paths and symlinks, BOM/CRLF preservation, malformed and oversized inputs, icon upload rollback, relation extraction, recursive watch cancellation, and resource boundaries. Target-platform checks remain necessary for external-editor races, permission failures, and very large libraries; see [Development checks](../build.md#development-checks).
