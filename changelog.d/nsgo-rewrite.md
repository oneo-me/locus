### Added

- Add a built-in Agent that works on the open library through any OpenAI-compatible API. (#2, #3 by @oneo-me)

### Changed

- Rebuild the interface with native platform controls. (#2 by @oneo-me)
- Breaking: Require GTK 4.14 on Linux, and WebKitGTK 6.0 for canvases. (#2 by @oneo-me)
- Breaking: Install this version by hand on Linux when updating from 0.2026.1. (#4 by @oneo-me)

### Removed

- Breaking: Remove the built-in terminal in favor of the built-in Agent. (#2 by @oneo-me)
- Breaking: Remove authoring skill installation from Settings. (#3 by @oneo-me)

### Fixed

- Keep checking for updates in the background after switching libraries. (#4 by @oneo-me)
- Remember when Locus last checked for updates after a restart. (#4 by @oneo-me)
