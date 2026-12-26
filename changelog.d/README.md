# Changelog fragments

Add one kebab-case `.md` file here for each user-visible change. A release rewrites `CHANGELOG.md` from these files and deletes them.

```markdown
### Fixed

- Keep the caret after pasting on Linux. (#12 by @alice)
```

- Use only the headings `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed` and `Security`.
- Write one sentence per bullet, on one line, at most 120 characters without references.
- Say what changed for the user, never how or why it was implemented.
- Start breaking changes with `Breaking:` under `Changed` or `Removed`.
- End with the issue or pull request numbers and their authors.
- Extend an existing fragment when a change belongs to the same feature.
- Leave out refactors, tests, tooling, documentation, styling and copy changes.
