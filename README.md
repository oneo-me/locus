<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/banner/en-dark.webp">
    <img src=".github/banner/en-light.webp" alt="Locus: a local-first Markdown notebook" width="100%">
  </picture>
</p>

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
  Locus is a local-first Markdown notebook for macOS, Windows and Linux. Your notes stay ordinary files in a folder you choose, ready for any editor or Agent.
</p>

## Features

- Keep every note in its own folder, with its attachments and child notes beside it.
- Read Markdown with properties, images and galleries, and see edits from other apps as they are saved.
- Explore how notes connect in a full-window relation graph.
- Turn a note into an interactive HTML canvas and export it as a ZIP.
- Ask a built-in Agent to find, explain and edit notes through any OpenAI-compatible API.
- Let other Agents find your notes through an optional local MCP server.
- Use it in English, Simplified or Traditional Chinese, Japanese or Korean, in light or dark.

## Install

Download the latest version from [GitHub Releases](https://github.com/oneo-dev/locus/releases/latest). Every system has x64 and ARM64 builds.

| System | Install | Requires |
| --- | --- | --- |
| macOS | Open the disk image and drag Locus to Applications | macOS 13 or later |
| Windows | Run the setup program | Windows 10 or later, with WebView2 for canvases |
| Linux | Install the `.deb` or `.pkg.tar.gz` package, or run the AppImage | GTK 4.14 or later, with WebKitGTK 6.0 for canvases |

Releases are not signed with an Apple or Microsoft certificate, so the first launch needs your approval:

- **macOS**: choose Open Anyway in System Settings > Privacy & Security.
- **Windows**: choose More info > Run anyway in SmartScreen.

## Getting started

1. Open Locus and select a folder as your library.
2. Create a folder inside it with an `index.md` file, using any editor. The note appears in the sidebar.
3. Press `Command/Ctrl+F` to jump to a note or command.
4. To use the built-in Agent, enter an API key and model in **Settings → Agent**, then press `Command/Ctrl+Shift+A`.
5. To connect another Agent, follow [MCP access](docs/mcp.md).

The built-in Agent can run shell commands and change files with your user account's permissions. Keep your library in Git to review or undo its edits; Locus marks notes with uncommitted changes.

## Development

You need Go 1.27.5 or later:

```sh
cd source
GOWORK=off go tool nsgo dev ./cmd/locus
GOWORK=off go test ./...
```

- [Running and building](docs/build.md): platform requirements, checks, packaging and releases
- [Architecture](ARCHITECTURE.md): where things live and which boundaries to keep
- [AGENTS.md](AGENTS.md): working rules for contributors and Agents

Report bugs and propose features in [GitHub Issues](https://github.com/oneo-dev/locus/issues).

## License

[MIT](LICENSE) © 2026 ONEO.
