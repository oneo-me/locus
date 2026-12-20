# Reading notes

Selected Markdown notes render through NSGo's `base/textview` Markdown view inside the [desktop workspace](workspace.md). This subject owns the reading surface: Markdown presentation, article backgrounds, local image loading, galleries, and legacy attachment blocks.

## Markdown view

NSGo's Markdown view parses documents incrementally and owns text selection, copying, tables, and code blocks. Summaries and custom YAML frontmatter render in a shared header panel above the body, expanding nested mappings and arrays recursively rather than showing raw YAML or editable forms.

Gallery and attachment code-block projections, along with decoded local images, recompute only when the selected note or body changes. Local images decode off the UI thread through the library resource boundary under count and pixel budgets; remote images are never fetched automatically.

## Article backgrounds

Article backgrounds deterministically derive a cool palette, backdrop pattern, and geometric accents from the note title. Switching light and dark themes recolors the composition without shifting geometry.

Atmosphere layers scroll with the article, never intercept pointer or text selection events, and need no animation loop. Texture cells paint as small paths rather than full-viewport rotated masks so they do not evict text glyphs from the shared rendering atlas. Canvas notes keep their own presentation.

## Galleries

Exact, case-sensitive `gallery` code fences render local Markdown images as wrapping thumbnails through NSGo's custom code-block builder. Activating a thumbnail opens a full-window preview with alternative text, dismissed via Close, Escape, or the backdrop.

Gallery parsing caches with the selected document and shares the asynchronous local-image loader, scaling oversized pictures to fit the note's pixel budget and showing placeholders for missing or unsupported files. Empty blocks, missing alternative text, non-image content, and non-local destinations display a localized validation error.

Gallery paths resolve inside the owning note's `assets/` directory (bare legacy filenames resolve there too). Absolute paths, traversal, cross-note addresses, remote URLs, queries, and fragments are rejected. See the [bundled attachment reference](../../source/resources/skills/locus/references/attachments.md) for authoring syntax.

## Attachments

Legacy `attachments` fences render ordered, keyboard-accessible file buttons through the same custom code-block interface, accepting only Markdown links to direct `assets/` children whose labels match their filenames (excluding `icon.png`). Invalid blocks display a localized explanation.

Activating an attachment verifies the owning note and regular file through rooted library access in a background task before revealing it in the OS file manager. Frame builders perform no filesystem I/O.

## Acceptance boundaries

Parity tests verify the deterministic atmosphere formulas across all layouts, shape families, backdrop variants, themes, and Unicode titles. Headless and `nsgotest` smoke tests cover gallery validation, local-path boundaries, missing-image placeholders, preview opening and dismissal on note switch, attachment blocks, and watcher-driven icon refresh.

Surface tests do not verify OS-composited materials, file-manager reveal behavior, or full keyboard and accessibility traversal, which remain manual checks on each target platform.
