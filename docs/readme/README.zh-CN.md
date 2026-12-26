<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/zh-dark.webp">
    <img src="../../.github/banner/zh-light.webp" alt="Locus：本地优先的 Markdown 笔记本" width="100%">
  </picture>
</p>

<p align="center">
  <a href="../../README.md">English</a> |
  <strong>简体中文</strong>
</p>

<p align="center">
  <a href="https://github.com/oneo-me"><img alt="GitHub" src="https://img.shields.io/badge/GitHub-oneo--me-181717?logo=github&logoColor=white"></a>
  <a href="https://oneo.me"><img alt="博客" src="https://img.shields.io/badge/%E5%8D%9A%E5%AE%A2-oneo.me-0969da"></a>
  <a href="https://x.com/oneo666"><img alt="X" src="https://img.shields.io/badge/X-%40oneo666-000000?logo=x&logoColor=white"></a>
  <a href="https://github.com/sponsors/oneo-me"><img alt="GitHub 赞助" src="https://img.shields.io/badge/GitHub%20%E8%B5%9E%E5%8A%A9-ea4aaa?logo=githubsponsors&logoColor=white"></a>
</p>

<p align="center">
  Locus 是一款本地优先的 Markdown 笔记本，支持 macOS、Windows 和 Linux。笔记始终是你所选文件夹里的普通文件，任何编辑器和 Agent 都能直接使用。
</p>

## 功能

- 每篇笔记都有自己的文件夹，附件和子笔记就放在旁边。
- 阅读 Markdown，查看属性、图片和画廊；其他应用保存的修改会自动显示。
- 在全窗口关系图谱中查看笔记之间的联系。
- 把笔记变成可交互的 HTML 画布，并导出为 ZIP。
- 通过任意 OpenAI 兼容 API，让内置 Agent 查找、解释和编辑笔记。
- 通过可选的本地 MCP 服务，让其他 Agent 找到你的笔记。
- 提供英语、简体中文、繁体中文、日语和韩语界面，支持亮色与暗色主题。

## 安装

从 [GitHub Releases](https://github.com/oneo-dev/locus/releases/latest) 下载最新版本。每个系统都提供 x64 和 ARM64 版本。

| 系统 | 安装方式 | 系统要求 |
| --- | --- | --- |
| macOS | 打开磁盘映像，将 Locus 拖入“应用程序” | macOS 13 或更高版本 |
| Windows | 运行安装程序 | Windows 10 或更高版本，画布需要 WebView2 |
| Linux | 安装 `.deb` 或 `.pkg.tar.gz` 软件包，或直接运行 AppImage | GTK 4.14 或更高版本，画布需要 WebKitGTK 6.0 |

发布版本没有 Apple 或 Microsoft 证书签名，首次启动时需要你手动允许：

- **macOS**：在“系统设置 > 隐私与安全性”中点击“仍要打开”。
- **Windows**：在 SmartScreen 中选择“更多信息 > 仍要运行”。

## 快速开始

1. 打开 Locus，选择一个文件夹作为文档库。
2. 用任意编辑器在其中新建一个包含 `index.md` 的文件夹，笔记就会出现在侧栏。
3. 按 `Command/Ctrl+F` 快速跳转到笔记或命令。
4. 要使用内置 Agent，先在**设置 → Agent** 中填写 API 密钥和模型，再按 `Command/Ctrl+Shift+A`。
5. 要连接其他 Agent，请参阅 [MCP 接入](../mcp.md)。

内置 Agent 能以你的用户权限运行 Shell 命令并修改文件。建议用 Git 管理文档库，方便检查或撤销它的修改；Locus 会标出有未提交更改的笔记。

## 开发

需要 Go 1.27.5 或更高版本：

```sh
cd source
GOWORK=off go tool nsgo dev ./cmd/locus
GOWORK=off go test ./...
```

- [运行与构建](../build.md)：平台要求、检查、打包与发布
- [架构说明](../../ARCHITECTURE.md)：代码分布与需要遵守的边界
- [AGENTS.md](../../AGENTS.md)：贡献者和 Agent 的协作规则

请在 [GitHub Issues](https://github.com/oneo-dev/locus/issues) 报告问题或提出功能建议。

## 许可证

[MIT](../../LICENSE) © 2026 ONEO。
