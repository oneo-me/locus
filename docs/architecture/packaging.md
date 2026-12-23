# App packaging

Locus packages with NSGo's CLI, pinned as a Go tool in `source/go.mod`. `source/cmd/locus/nsgo.yaml` owns the app name (`Locus`), identifier (`me.oneo.locus`), version, icon paths, update configuration, dev target, output directory, and target platforms.

## Inputs and ownership

Dependencies and the `nsgo` CLI resolve from published modules pinned in `source/go.mod` and `source/go.sum`, with no local checkouts or project-owned native bridges. See [Dependencies](../build.md#dependencies).

`source/assets/icon.png` supplies the cross-platform app icon, and `source/assets/icon.icon` is the Apple Icon Composer project for macOS; `source/assets/icon.ico` stays beside them in `source/assets/`. `source/cmd/locus/nsgo.yaml` references both icon paths relative to `source/cmd/locus/`.

Runtime resources—the authoring skill under `source/resources/skills/locus/` and the canvas Tailwind bundle—are embedded directly in the Go binary via `//go:embed`. No separate external payload directory is needed for `go run`, `go tool nsgo dev`, or packaged binaries.

## Outputs

Run NSGo commands from `source/` with `GOWORK=off`:

```sh
GOWORK=off go tool nsgo dev ./cmd/locus
GOWORK=off go tool nsgo build ./cmd/locus
```

`nsgo dev` runs the native development build (`dev.target: native`). `nsgo build` reads `build.output: ../../../dist` and `build.targets` from `source/cmd/locus/nsgo.yaml`, writing outputs for `macos_arm64`, `macos_x64`, `windows_x64`, `windows_arm64`, `linux_x64`, and `linux_arm64` into `dist/`. Pass `-target <name>` before `./cmd/locus` to build a subset.

| Platform | Expected artifacts |
| --- | --- |
| macOS (`macos_arm64`, `macos_x64`) | `Locus.app` and disk image (`.dmg`, built on macOS) |
| Windows (`windows_x64`, `windows_arm64`) | `Locus.exe` and Windows installer (requires NSIS when packaging installers) |
| Linux (`linux_x64`, `linux_arm64`) | `locus`, `.desktop` entry, archive, and `.deb` package |

Inspect app identity, version, icon, and built-in Agent skill loading on target platforms before treating a build as releasable.

## Release

`updates` in `source/cmd/locus/nsgo.yaml` configures the `direct` channel against `oneo-me/locus` and embeds the public update signing key; keep the matching private key out of the repository. Packaged builds verify signed manifests and install updates through Settings → About; see [About and updates](settings.md#about-and-updates).

Development builds and read-only installs such as `/opt` `.deb` packages keep self-updates disabled. macOS Developer ID signing, notarization, and Windows Authenticode are not yet configured, so Gatekeeper and SmartScreen may warn on first launch.

Note that [release.yml](../../.github/workflows/release.yml) has not yet been migrated from the previous build workflow to NSGo; update it before tagging the next release. See [Release notes](../build.md#release-notes) for the version, changelog, and tagging steps.

## Verification

Run [Development checks](../build.md#development-checks), then verify `go tool nsgo build ./cmd/locus`. Cross-compilation confirms compilation only; native WebView2, GTK 3/WebKitGTK, installer trust, and live update installation must be verified on their respective platforms.
