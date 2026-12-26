# Settings and persistence

`internal/preferences` owns the files under `~/.locus`, and `cmd/locus` turns them into the Settings dialog and the running app's behavior. Preferences and presentation state are separate files because they are written at different times and fail differently.

## Writing settings

Users may edit `settings.yaml` by hand while Locus runs, so saving must never lose their work:

- Fields Locus does not know are kept.
- A file changed since it was loaded is not overwritten; Locus asks for a restart.
- A file that cannot be read or parsed is left alone, and nothing is saved during that run.
- Each save replaces the file atomically, and only if it is a regular file.

This detects conflicts but is not a lock between processes. One background writer saves in order and keeps only the newest pending change, so a slow disk never blocks the UI.

## Presentation state

`state.yaml` holds what the user would not call a setting, such as the open note, expanded folders and sidebar width. It is written only on close and quit. A damaged file is reported and left untouched, and state is not saved during that run.

Expanded folders are stored per library and restored after a successful scan. A failed or unfinished scan keeps the saved list, so a disconnected drive does not erase it.

## Data directory

A former `~/.oneo/locus` directory is moved to `~/.locus` at startup, only when the new one does not exist. The two are never merged.

## Language

Catalogs in `source/cmd/locus/locales/` compile into typed bindings, so code cannot use a message that does not exist. NSGo's own components follow the chosen language where NSGo has a translation. Note content is never translated.

## Updates

NSGo's `updater` finds, verifies and installs releases, and it alone schedules background checks. It keeps the automatic update choices and the last check time in the app's own storage, not under `~/.locus`. A second scheduler or a copied preference in Locus would drift from what NSGo does.

- NSGo's daily check presents what it finds itself, in an alert or as a silent download.
- Settings → About shows NSGo's state and answers the checks the user asks for. A manual check never installs anything by itself.
- NSGo decides from how a copy was installed whether it updates itself or only opens the release page. Development builds do neither.
- Version 0.2026.1 kept the choices in `settings.yaml`. They move to NSGo at the first start that can apply them.

Copies of 0.2026.1 also use an older updater, which cannot read NSGo's manifest. Every release carries [files for them](../build.md#updating-from-020261) as well.

[Release notes](../build.md#release-notes) covers signing and publishing.
