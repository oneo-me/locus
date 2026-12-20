<p align="center">
  <img src="../../source/assets/icon.png" alt="Locus" width="128">
</p>

<h1 align="center">Locus</h1>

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
  Locus 是面向 macOS、Windows 和 Linux 的本地优先 Markdown 笔记本。笔记始终是你所选文件夹中的普通文件，你可以在 Locus 中阅读与整理，同时用任意编辑器或 Agent 编辑。
</p>

## 功能

- 每篇笔记是包含 `index.md` 的文件夹，嵌套文件夹构成笔记树，附件保存在笔记目录内。
- 阅读 Markdown 正文、概要、自定义 YAML 属性、本地图片、画廊与附件列表。
- 在全窗口关系图谱中查看笔记层级、链接以及可选的附件节点。
- 为任意笔记配置可交互的 HTML/JavaScript 或 JSON 模板画布，支持刷新与 ZIP 导出。
- 内置 OpenAI 兼容 Agent（配置 `API URL`、`API Key` 与 `Model`），安全检索并阅读文档库笔记。
- 提供可选的只读 MCP 服务，并可一键安装内置写作技能供外部 Agent 使用。
- 支持亮色与暗色主题、五种界面语言、前进后退历史，并记住侧栏状态。

## 安装

从 [GitHub Releases](https://github.com/oneo-me/locus/releases/latest) 下载最新版本。

- **macOS**：打开磁盘映像并将 `Locus.app` 拖入“应用程序”。需要 macOS 13 或更高版本，支持 Apple Silicon 和 Intel。
- **Windows**：运行对应架构的 `Locus Setup` 安装程序。需要 Windows 10 或更高版本及 WebView2 运行时，支持 x64 和 ARM64。
- **Linux**：安装 `.deb`，或解压归档后运行 `locus`。需要 GTK 3 和 WebKitGTK，支持 x64 和 ARM64。

安装包每天检查一次更新，可在“设置 > 关于”中安装；开发构建与 `.deb` 安装包不支持自更新。

发布版本尚未签名或公证。首次启动时，macOS 请在“系统设置 > 隐私与安全性”中点击“仍要打开”，Windows SmartScreen 请选择“更多信息 > 仍要运行”。

## 快速开始

1. 启动 Locus 并选择**打开文档库**以指定笔记文件夹；建议将其初始化为 Git 仓库以保留历史记录。
2. 用 `Command/Ctrl+,` 打开**设置** → **Agents**，填写内置 Agent 配置（`API URL`、`API Key`、`Model`），或为外部 Agent 安装写作技能。
3. 如需接入外部 Agent，在**设置** → **MCP** 中启用只读发现服务，并连接到 `http://127.0.0.1:2301/mcp`。参见 [MCP 接入](../mcp.md)。
4. 按 `Command/Ctrl+Shift+A` 打开内置 Agent，或用任意编辑器创建包含 `index.md` 的文件夹，Locus 会自动跟随文件变化。

使用 `Command/Ctrl+F` 搜索笔记与命令，`Command/Ctrl+O` 切换文档库，点击侧栏图谱按钮即可查看笔记关联。

## 开发

在 `source/` 中使用 Go 1.27.5 或更高版本构建与测试：

```sh
cd source
GOWORK=off go test ./...
GOWORK=off go vet ./...
GOWORK=off go tool nsgo dev ./cmd/locus
GOWORK=off go tool nsgo build ./cmd/locus
```

依赖、检查与打包参见[运行与构建](../build.md)，设计边界参见[架构说明](../../ARCHITECTURE.md)，协作规则参见 [AGENTS.md](../../AGENTS.md)。最新版本变更见 [CHANGELOG.md](../../CHANGELOG.md)。

## 许可证

采用 [MIT](../../LICENSE) 协议 © 2026 ONEO。
