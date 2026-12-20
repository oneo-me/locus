<p align="center">
  <img src="source/assets/icon.png" alt="Locus" width="128">
</p>

<h1 align="center">Locus</h1>

<p align="center">
  <strong>English</strong> |
  <a href="docs/readme/README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <a href="https://github.com/oneo-me"><img alt="GitHub" src="https://img.shields.io/badge/GitHub-oneo--me-181717?logo=github&logoColor=white"></a>
  <a href="https://oneo.me"><img alt="Blog" src="https://img.shields.io/badge/Blog-oneo.me-0969da"></a>
  <a href="https://x.com/oneo666"><img alt="X" src="https://img.shields.io/badge/X-%40oneo666-000000?logo=x&logoColor=white"></a>
  <a href="https://github.com/sponsors/oneo-me"><img alt="GitHub Sponsors" src="https://img.shields.io/badge/GitHub%20Sponsors-ea4aaa?logo=githubsponsors&logoColor=white"></a>
</p>

<p align="center">
  Locus is a local-first Markdown notebook for macOS, Windows, and Linux. Notes stay ordinary files in a folder you choose, so you can read and organize them in Locus while editing them with any editor or Agent.
</p>

## Features

- Store each note as a folder with `index.md`, nested child folders, and attachments beside the note.
- Read Markdown with summaries, custom YAML properties, local images, galleries, and attachment rows.
- Explore note hierarchy, links, and optional attachments in a full-window relation graph.
- Give any note an interactive HTML/JavaScript or JSON-template canvas, with refresh and ZIP export.
- Chat with a built-in OpenAI-compatible Agent (`API URL`, `API Key`, `Model`) that inspects your library safely.
- Connect external Agents over an optional read-only MCP server and install the bundled authoring skill.
- Use light and dark themes, five languages, back/forward history, and remembered sidebar state.

## Install

Download the latest release from [GitHub Releases](https://github.com/oneo-me/locus/releases/latest).

- **macOS**: open the disk image and move `Locus.app` to Applications. Requires macOS 13 or later on Apple Silicon or Intel.
- **Windows**: run the `Locus Setup` installer for your architecture. Requires Windows 10 or later with WebView2 on x64 or ARM64.
- **Linux**: install the `.deb`, or unpack the archive and run `locus`. Requires GTK 3 and WebKitGTK on x64 or ARM64.

Packaged builds check for updates daily and install them from Settings > About; development builds and `.deb` packages do not self-update.

Releases are not yet signed or notarized. On first launch, allow Locus under System Settings > Privacy & Security > Open Anyway on macOS, or choose More info > Run anyway in Windows SmartScreen.

## Getting started

1. Launch Locus and choose **Open library** to select your notes folder; initialize it as a Git repository to track history.
2. Open **Settings** (`Command/Ctrl+,`) → **Agents** to configure the built-in Agent (`API URL`, `API Key`, `Model`) or install the authoring skill for external Agents.
3. Optionally enable read-only MCP under **Settings** → **MCP** and connect external Agents to `http://127.0.0.1:2301/mcp`. See [MCP access](docs/mcp.md).
4. Press `Command/Ctrl+Shift+A` to open the built-in Agent, or create a folder with `index.md` in any editor; Locus follows file changes automatically.

Use `Command/Ctrl+F` to search notes and commands, `Command/Ctrl+O` to switch libraries, and the sidebar graph button to view note connections.

## Development

Build and test from `source/` with Go 1.27.5 or later:

```sh
cd source
GOWORK=off go test ./...
GOWORK=off go vet ./...
GOWORK=off go tool nsgo dev ./cmd/locus
GOWORK=off go tool nsgo build ./cmd/locus
```

See [Running and building](docs/build.md) for dependencies, checks, and packaging, [Architecture](ARCHITECTURE.md) for design boundaries, and [AGENTS.md](AGENTS.md) for contributor rules. Latest release notes live in [CHANGELOG.md](CHANGELOG.md).

## License

[MIT](LICENSE) © 2026 ONEO.
