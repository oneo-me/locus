# Running and building

Locus is one Go module in `source/`, built and packaged with the NSGo CLI that `source/go.mod` pins. Run every command here from `source/`.

## Requirements

Go 1.27.5 or later is enough to build and test. No Rust toolchain or local NSGo checkout is needed. Running the app also needs:

| System | Requires |
| --- | --- |
| macOS | macOS 13 or later; Xcode to package the app |
| Windows | WebView2 for canvases |
| Linux | GTK 4.14 or later; WebKitGTK 6.0 for canvases |

`GOWORK=off` keeps a Go workspace on your machine from replacing the pinned versions.

## Running

```sh
GOWORK=off go tool nsgo dev ./cmd/locus
GOWORK=off go run ./cmd/locus -library /path/to/library
```

Both use your real settings in `~/.locus`. `-library` opens another library for that run without saving the choice.

After editing a catalog in `source/cmd/locus/locales/`, regenerate its bindings:

```sh
GOWORK=off go tool nsgo i18n ./cmd/locus/locales
```

## Development checks

```sh
gofmt -l cmd internal
GOWORK=off go test ./...
GOWORK=off go test -race ./internal/...
GOWORK=off go vet ./...
GOWORK=off go tool nsgo check ./cmd/locus
GOWORK=off go build -o ../dist/locus ./cmd/locus
```

`gofmt` must print nothing. The tests open no windows, call no live API and never touch `~/.locus`.

Native smoke tests open real windows and need a desktop session:

```sh
LOCUS_NATIVE_SMOKE=1 GOWORK=off go test ./cmd/locus -run TestNative -count=1 -timeout=90s
```

They prove only the system they run on. Review these by hand on each target platform:

- file pickers, menus and revealing files
- keyboard, pointer and input method behavior, and accessibility
- window materials, and dialogs over a live canvas
- a live OpenAI-compatible API and an external MCP client
- installing an update from a signed release

## Packaging

```sh
GOWORK=off go tool nsgo build ./cmd/locus
GOWORK=off go tool nsgo build -target macos_arm64 ./cmd/locus
```

`source/cmd/locus/nsgo.yaml` sets the app's identity, version, targets and update channel. Output goes to `dist/`, with installers in `dist/releases/`. Disk images need a Mac; a successful build for another system proves only that it compiles.

The authoring skill and the canvas runtime are embedded in the binary, so `go run` and packaged apps behave the same.

## Release notes

[CHANGELOG.md](../CHANGELOG.md) holds the latest release, and `changelog.d/` collects the next one. Publishing needs [explicit authorization](../AGENTS.md#working-with-the-user):

1. Set the version in `source/cmd/locus/nsgo.yaml` and `source/internal/discovery/discovery.go`.
2. Rewrite `CHANGELOG.md` from `changelog.d/` under `## [<version>] - <YYYY-MM-DD>`, and delete the used fragments.
3. Run the [development checks](#development-checks).
4. Commit to `main` and push the tag `v<version>`, which starts [release.yml](../.github/workflows/release.yml).

The workflow checks the tag, changelog and signing key, then builds every target on one Mac. It publishes the draft release only after the packages pass NSGo's preflight, so a failed run leaves nothing public.

### Signing key

Installed copies accept only updates signed with the key whose public half is `updates.key` in `nsgo.yaml`. Keep the private key out of the repository. Losing or replacing it cuts existing users off from updates.

The workflow reads the private key from the repository secret `NSGO_UPDATES_KEY`, the base64 of the 32-byte Ed25519 seed. Version 0.2026.1 was signed with the same key in a 64-byte form, whose first half is that seed. Convert the old key file without printing it:

```sh
base64 -d < mygo-update.key | head -c 32 | base64 | gh secret set NSGO_UPDATES_KEY --repo oneo-dev/locus
```

### Updating from 0.2026.1

The updater in 0.2026.1 reads its own manifest and archive format from the latest release, through GitHub's redirect from the repository's old address. `source/cmd/legacy-update` writes those files for macOS and Windows after each build. Keep that step while such copies are in use, and never create a new repository at the old address.

Linux copies must be installed by hand. The old updater would leave the previous executable in place and start it again, and the new one needs system libraries the old one did not.
