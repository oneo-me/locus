# Canvas

`internal/canvas` owns page preparation, custom-scheme resource serving, bootstrap injection, CSP, and ZIP export. `cmd/locus` owns the active session and hosts NSGo's `core.WebView` directly without copying a native bridge.

## Entry points and lifecycle

A note owns at most one canvas entry under `canvas/`: either `index.html` paired with a required `main.js` module exporting `async main(data)`, or a mutually exclusive `index.json` containing only `template` and `data`. Templates must resolve directly to an HTML canvas in the same library. Dual entries, extra JSON fields, template chains, missing modules, and empty fragments fail visibly.

The host injects base styling, embedded Tailwind CSS, appearance state, and a bootstrap script that imports and awaits `main` once after page load (`null` for direct HTML opens, caller JSON for templates). Locus does not run Node, install packages, transpile TypeScript, or start a web server.

Session preparation runs off the UI thread behind a generation check before mounting `core.WebView`. Each session allocates a random `locus-canvas` custom-scheme origin bound to its own rooted library handle. Settings keeps `core.WebView` mounted underneath the modal overlay; leaving the note or shutting down closes the session, releases its origin, and unmounts the WebView.

File watching updates note facts and canvas availability without automatically rerunning a live page's scripts. Explicit theme changes update the retained page in place, while refresh or reopening reloads the canvas and reruns `main`.

## Resource and security boundaries

`cmd/locus` registers the `locus-canvas` scheme with NSGo's scope and dispatches requests through `canvas.Router` with no TCP listener. Only GET and HEAD are accepted; unknown or released origins and unsafe paths fail. Every resource read goes through the [library boundary](library.md#addresses-and-rooted-access) with no directory browsing or general filesystem endpoint.

Relative paths resolve against the rendering canvas (or template for JSON callers), and module imports resolve against the importing module. The bootstrap rewrites `fetch('locus://…')`, exposes `locus.resourceUrl`, and adapts resource attributes; arbitrary CSS text is not rewritten.

Canvas access policy restricts top-level WebView navigation to the session's custom-scheme origin and denies media/browser permissions. An injected click hook forwards `locus://`, relative note, and external links to the Go host via `window.nsgo.postMessage` so note links navigate the workspace and external URLs open in the OS browser. No Go write, shell, or Agent APIs are exposed to page JavaScript.

CSP permits local scripts, styles, and fonts, HTTPS images and fetch, and local/blob Workers while blocking remote scripts, styles, fonts, frames, plugins, form submissions, and arbitrary file URLs. CSP is a defense-in-depth boundary, not a multi-tenant trust boundary between notes in the same library.

## Export

Export writes a new, non-overwriting ZIP into the configured export directory containing `canvas.html`, Tailwind's license, and bounded snapshots of resources fetched during the current session (with separate filenames for `?part=yaml` and `?part=body`). Failed writes remove partial archives.

Export requires `main` to have finished loading and enforces a total snapshot budget. It captures only session-loaded resources rather than crawling unused files or saving transient DOM state, and unpacked archives may require local HTTP serving when browser rules restrict `file://` modules or fetches. See the bundled [canvas authoring reference](../../source/resources/skills/locus/references/canvas.md).

## Platform and verification

NSGo supplies native WebView composition on macOS, Windows, and Linux. Verification on macOS does not prove Windows WebView2 or Linux WebKitGTK overlay, focus, or input behavior.

Unit tests cover template resolution, JSON escaping, CSP, traversal and symlink rejection, origin release, and export snapshots. Opt-in `nsgotest` smoke tests verify template canvas mounting, Settings overlay retention, and WebView/session cleanup on note departure. Pointer routing, IME input, accessibility, and Windows/Linux execution remain manual checks.
