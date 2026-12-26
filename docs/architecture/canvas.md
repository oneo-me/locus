# Canvas

A canvas replaces a note's reading area with a local HTML page. `internal/canvas` prepares and serves the page, and `cmd/locus` hosts it in NSGo's WebView.

The [canvas reference](../../source/resources/skills/locus/references/canvas.md) defines the files, templates and page API for authors.

## Preparation

A canvas has exactly one entry, either a page or a call to another note's page with data. Ambiguous or incomplete canvases fail with a message, because guessing would hide an authoring mistake.

Locus runs the files as they are. It has no build step, package installation or development server, so a canvas stays readable in the library and works offline.

## Session

Opening a canvas note creates a session with its own library handle and a random custom-scheme origin. Leaving the note closes both, so a page cannot outlive its note or guess another session's address.

- Requests are answered in process, with no TCP listener other programs could reach.
- Saved file changes do not reload a live page, because that would discard its state. Refreshing or reopening does.
- Theme changes are applied to the running page.

## Security

| Boundary | Enforced by |
| --- | --- |
| Pages read only note resources | The [library boundary](library.md#rooted-access) |
| Pages never navigate away or use media devices | The WebView's access policy |
| Pages load no remote scripts, styles, fonts or frames | Content Security Policy |
| Pages call no Go function that writes or runs anything | A single message that asks the app to open a link |

HTTPS images and requests are allowed so a canvas can show live data. A page can therefore send what it reads to the network.

The policy limits accidents and remote code. It does not separate notes from each other: any canvas can read the resources of every note in the library.

## Export

An export contains the page and the resources it loaded in this session. Locus does not search for others, because only the page knows what it needs, and it does not save the page's current state.

Exports have a size limit, never replace an existing file, and leave nothing behind when they fail. Browsers restrict modules opened from disk, so an exported page may need a local web server.
