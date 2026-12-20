# Changelog fragments

Add a kebab-case `.md` file in this directory for each user-visible change instead of editing `CHANGELOG.md` directly.

```markdown
### Fixed

- Keep the caret after pasting on Linux. (#12 by @alice)
```

- Use only Keep a Changelog `###` headings: `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, and `Security`.
- Write one single-line sentence per bullet (at most 120 characters, excluding references), describing the user-visible outcome with no internals or root causes.
- Prefix breaking changes with `Breaking:` under `### Changed` or `### Removed`.
- End bullets with issue/PR numbers and contributor handles when applicable, such as `(#12 by @alice)`.
- Omit refactors, tests, tooling, documentation, styling, and copy tweaks.
- At release time, rewrite `CHANGELOG.md` from these fragments and delete the consumed files.
