# Reading notes

Markdown notes render through NSGo's Markdown view. Locus adds local images, two custom code blocks and a generated background around it. Canvas notes use [their own page](canvas.md) instead.

## Preparation

Parsing, gallery checks and image loading depend only on the open note's body, so they run again only when it changes. Custom blocks are matched by their content rather than their position, which keeps them correct when NSGo parses the document its own way.

## Images

Local images load through the [library boundary](library.md#rooted-access) and decode in the background. One note has a fixed pixel budget. Large pictures are scaled down to share it, so later pictures still appear.

Web images in the body are loaded by NSGo when they are shown, so opening such a note contacts their host. Galleries accept local images only.

## Galleries and attachments

`gallery` and `attachments` code fences show thumbnails and file rows. Both accept only files in the open note's `assets/` directory. A block with any invalid entry shows an explanation instead of a partial result.

`attachments` is a legacy syntax kept for existing notes. A file is checked again when the user opens it, because it may have changed since the note was parsed.

The [attachment reference](../../source/resources/skills/locus/references/attachments.md) defines the syntax.

## Article backgrounds

Each background is derived from the note's title alone, so a note always looks the same and nothing is stored. Changing the theme recolors it without moving its shapes.

The generator is a port, and existing notes must keep their look. A reference data set in `source/cmd/locus/testdata/` pins its output; change the algorithm only on purpose.

Textures are painted as cell-sized paths. Full-width masks would crowd text glyphs out of the renderer's shared atlas.
