# Running and building

Locus has one Go module under `source/` and packages with NSGo's CLI. No Rust toolchain is required or used. Read [ARCHITECTURE.md](../ARCHITECTURE.md) and [AGENTS.md](../AGENTS.md) before changing mechanisms.

## Dependencies

Use Go 1.27.5 or later and a native desktop session. `source/go.mod` pins published `github.com/nsgo-dev/nsgo`, `github.com/nsgo-dev/nsgo-agio`, and the `nsgo` CLI tool; `source/go.sum` records their checksums. No local replacements or preparation scripts are needed.

Download dependencies from `source/`:

```sh
GOWORK=off go mod download
```

macOS requires macOS 13 or later with Xcode and Command Line Tools for native packaging. Windows (WebView2) and Linux (GTK 3 and WebKitGTK) require their respective native runtimes and separate verification.

## Running

From the repository root:

```sh
cd source
GOWORK=off go run ./cmd/locus
GOWORK=off go run ./cmd/locus -library /path/to/library
```

On macOS, development runs exit when the main window closes so they leave no Dock activity; packaged builds hide the retained window instead. Preferences load from `~/.locus/settings.yaml`, affecting real local settings unless a test supplies isolated storage.

File watching follows external note edits. Open canvases do not automatically rerun scripts on save; refresh or reopen the note to reload them.

## Building the app

From `source/`:

```sh
GOWORK=off go tool nsgo dev ./cmd/locus
GOWORK=off go tool nsgo build ./cmd/locus
```

`nsgo dev` runs the native development app configured in `source/cmd/locus/nsgo.yaml`. `nsgo build` compiles the configured desktop targets into `dist/`. Pass `-target <name>` before `./cmd/locus` to build a single target. [`.vscode/tasks.json`](../.vscode/tasks.json) runs the same commands in `source/` with `GOWORK=off`.

After editing `source/cmd/locus/locales/*.yaml`, regenerate the typed localization bindings from `source/`:

```sh
GOWORK=off go tool nsgo i18n ./cmd/locus/locales
```

Both `source/resources/skills/locus/` and the canvas Tailwind runtime are embedded in the Go binary via `//go:embed`, so bare executables include them. See [App packaging](architecture/packaging.md) for icons, targets, and release artifacts.

## Development checks

From `source/`:

```sh
gofmt -l cmd internal
GOWORK=off go test ./...
GOWORK=off go test -race ./internal/...
GOWORK=off go vet ./...
GOWORK=off go tool nsgo check ./cmd/locus
GOWORK=off go build -o ../dist/locus ./cmd/locus
```

Formatting must print no paths. Default tests run headlessly without opening windows, calling live Agent APIs, or touching `~/.locus/`. MCP and Agent tests use temporary loopback listeners and fake backends; watch tests use temporary directories.

In an available desktop session, run opt-in `nsgotest` native smoke tests from `source/`:

```sh
LOCUS_NATIVE_SMOKE=1 GOWORK=off go test ./cmd/locus -run TestNative -count=1 -timeout=90s
```

These tests exercise Markdown reading, galleries, atmosphere drawing, canvas WebView mounting and release, Settings retention, tree state, library picker, and macOS close-to-hide lifecycle against temporary fixtures. Full pointer/keyboard traversal, accessibility, OS materials, and Windows/Linux execution remain manual checks.

When changing documentation, verify budgets, `Subjects` coverage, relative links and anchors, changelog formatting, and `git diff --check` from the repository root, keeping `README.md` and `docs/readme/README.zh-CN.md` equivalent.

## Release notes

[CHANGELOG.md](../CHANGELOG.md) holds the latest release's user-facing notes; day-to-day changes live as fragments in `changelog.d/`. See [AGENTS.md](../AGENTS.md#documentation) for fragment and release-note rules.

To release, with explicit authorization:

1. Update the version in `source/cmd/locus/nsgo.yaml` and the MCP server version in `source/internal/discovery/discovery.go`.
2. Rewrite `CHANGELOG.md` from `changelog.d/` under `## [<version>] - <YYYY-MM-DD>` (replacing any previous release section) and delete the consumed fragments.
3. Run [Development checks](#development-checks), commit to `main`, and push the tag `v<version>`.

See [Release](architecture/packaging.md#release) for update signing and workflow notes.
