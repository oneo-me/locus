# Locus

Locus is a local-first Markdown notebook written in Go with NSGo. Read [ARCHITECTURE.md](ARCHITECTURE.md) before coding, then the relevant subjects; Go commands run in `source/`.

## Principles

- Note files own content facts; caches, projections, and presentation state never overwrite them.
- Use NSGo (`core`, `ui`, `desktop`, `base/textview`, `updater`) directly; keep `source/internal/ui/` only for Locus-specific views NSGo lacks (such as `GraphView`). Never build parallel rendering, input, theme, or native bridges, and never install or invoke Rust tooling.
- Frame builders never perform I/O or start processes; run scans, reads, image decoding, and canvas preparation off the UI thread.
- `source/internal/agent/` owns the built-in OpenAI-compatible Agent via `nsgo-agio` with lazy startup and read-only library tools; external MCP stays read-only, and Locus never launches external terminals or Agent CLIs.
- Manage UI translations with NSGo native i18n (`source/cmd/locus/locales/*.yaml` + `go tool nsgo i18n`) and keep the embedded authoring skill in `source/resources/skills/locus/`.
- Tests use `nsgotest` and temporary libraries and storage, never the user's library or `~/.locus/`.
- Write code comments and all documentation in English, except README translations under `docs/readme/`; locale catalogs and test fixtures are product content.

## Working with the user

- Never create sub-Agents or Git worktrees; work directly in the current checkout.
- Consume NSGo and `nsgo-agio` from the published versions in `source/go.mod`; discuss upstream changes with the user before copying code or adding `replace` directives.
- Commit only when authorized. Never push, tag, or publish without explicit authorization.
- An explicit request to publish a named version authorizes [Release notes](docs/build.md#release-notes): version bump, rewriting `CHANGELOG.md` from `changelog.d/`, release commit, tag, and push. Preparing a release or editing documents does not.
- UI changes require native review on the target platform; report what you could not verify.

## Verification

- While iterating, run `gofmt -l cmd internal` and `GOWORK=off go test` only for affected packages, narrowed with `-run` where helpful.
- Before handing off, run [Development checks](docs/build.md#development-checks) once and `git diff --check` from the repository root; do not rerun them when nothing changed since they passed.
- Leave opt-in `nsgotest` native smoke tests (`LOCUS_NATIVE_SMOKE=1`) to the user unless asked.
- Add tests for new behavior and fixed bugs, extending existing tests where one fits; omit tests for styling, copy, layout tweaks, or behavior-preserving refactors.

## Documentation

- Update a document only when a fact its reader needs changes; repair touched documents instead of only appending.
- Write only what code and comments cannot show: purpose, boundaries, and reasons, not names, fields, defaults, or step-by-step behavior.
- Avoid secondary labels and descriptions that restate a heading or value; let the layout explain.
- Update `source/resources/skills/locus/` when the note format, canvas contract, or MCP tools change.
- Keep budgets (`AGENTS.md` 4 KiB, each README 16 KiB, `ARCHITECTURE.md` 12 KiB, each subject 16 KiB) and trim over-budget documents before handing off.
- Record user-visible outcomes in kebab-case `changelog.d/` fragments (single-sentence bullets ≤120 chars with PR author credits like `(#12 by @alice)` under Keep a Changelog `###` headings), never directly in `CHANGELOG.md`.
- At release time, rewrite `CHANGELOG.md` from `changelog.d/` using one flat level of `###` headings.
- Do not add roadmap files in the repository; track planned work and platform gaps in GitHub Issues.
- Keep root `README.md` and `docs/readme/README.zh-CN.md` equivalent and update both in the same change.
- Keep documentation on the code branch and reconcile it during merges.
