export const repositoryUrl = "https://github.com/oneo-dev/locus";
// GitHub redirects to the newest published release, or to the release list when none exists.
export const downloadUrl = `${repositoryUrl}/releases/latest`;
export const releasesUrl = `${repositoryUrl}/releases`;

export type Locale = "en" | "zh-CN" | "zh-TW" | "ja" | "ko";

export const localePaths: Record<Locale, string> = {
  en: "/",
  "zh-CN": "/zh-CN",
  "zh-TW": "/zh-TW",
  ja: "/ja",
  ko: "/ko",
};

export const locales = Object.keys(localePaths) as Locale[];

export type Content = {
  title: string;
  description: string;
  languageName: string;
  languageLabel: string;
  themeLabel: string;
  themeLight: string;
  themeDark: string;
  themeSystem: string;
  badge: string;
  heading: string;
  lead: string;
  download: string;
  platform: string;
  source: string;
  allReleases: string;
  featuresHeading: string;
  features: { title: string; body: string }[];
  usageHeading: string;
  usage: { title: string; body: string }[];
  tipsHeading: string;
  tips: string[];
  license: string;
};

export const content: Record<Locale, Content> = {
  en: {
    title: "Locus — local-first Markdown notebook",
    description:
      "A native desktop notebook for Markdown notes that stay ordinary files, with HTML canvases, a built-in Agent and MCP access for other Agents.",
    languageName: "English",
    languageLabel: "Language",
    themeLabel: "Theme",
    themeLight: "Light",
    themeDark: "Dark",
    themeSystem: "System",
    badge: "Open source · MIT",
    heading: "Your notes, as plain files.",
    lead: "Locus is a local-first Markdown notebook with a native desktop interface. Read and explore notes in Locus, edit them in your favorite editor, and let Agents work with the same files.",
    download: "Download Locus",
    platform: "Apple Silicon and Intel macOS · Windows x64 and ARM64 · Linux x64 and ARM64",
    source: "View on GitHub",
    allReleases: "All releases",
    featuresHeading: "Built around your files",
    features: [
      {
        title: "Plain Markdown",
        body: "Each note is a directory with index.md, attachments, and child notes. Nothing is locked in a database.",
      },
      {
        title: "Canvases",
        body: "Turn a note into an interactive HTML canvas that runs inside Locus, and export it as a ZIP.",
      },
      {
        title: "Access for other Agents",
        body: "An optional local MCP server lets other Agents search and locate notes, which they edit with their own tools.",
      },
      {
        title: "Built-in Agent",
        body: "Ask it to find, explain and edit notes through any OpenAI-compatible API. It runs commands and changes files with your account's permissions.",
      },
    ],
    usageHeading: "Get started",
    usage: [
      {
        title: "Choose a library",
        body: "Launch Locus and select the folder for your notes. Initialize it as a Git repository so every change has history.",
      },
      {
        title: "Set up the Agent",
        body: "To use the built-in Agent, enter an API key and model in Settings → Agent. It already knows how to write Locus notes.",
      },
      {
        title: "Connect MCP",
        body: "To use another Agent, enable MCP and add its address there, or send the address to the Agent and ask it to configure itself.",
      },
      {
        title: "Start writing",
        body: "Ask your Agent, or use any editor, to create notes. Locus follows file changes automatically.",
      },
    ],
    tipsHeading: "Tips",
    tips: [
      "Have your Agent write a note with your library's conventions, then link it from the library's AGENTS.md for Agents that read that file.",
      "A canvas's HTML can serve as a template that other notes call with their own data. The built-in Agent knows how to use it.",
      "In Markdown, an attachments code block lists a note's files, and a gallery code block shows its images as thumbnails.",
    ],
    license: "Released under the MIT License.",
  },
  "zh-CN": {
    title: "Locus — 本地优先的 Markdown 笔记本",
    description:
      "原生桌面 Markdown 笔记本：笔记始终是普通文件，支持 HTML 画布，带有内置 Agent，并可通过 MCP 供其他 Agent 使用。",
    languageName: "简体中文",
    languageLabel: "语言",
    themeLabel: "主题",
    themeLight: "浅色",
    themeDark: "深色",
    themeSystem: "跟随系统",
    badge: "开源 · MIT",
    heading: "你的笔记，就是普通文件。",
    lead: "Locus 是一款本地优先、拥有原生桌面界面的 Markdown 笔记本。在 Locus 中阅读和浏览笔记，用你喜欢的编辑器编辑，并让 Agent 使用同一批文件。",
    download: "下载 Locus",
    platform: "Apple Silicon 与 Intel macOS · Windows x64 与 ARM64 · Linux x64 与 ARM64",
    source: "在 GitHub 上查看",
    allReleases: "全部版本",
    featuresHeading: "围绕你的文件构建",
    features: [
      {
        title: "纯 Markdown",
        body: "每篇笔记都是一个包含 index.md、附件和子笔记的目录，内容不被锁在数据库里。",
      },
      {
        title: "画布",
        body: "把笔记变成可交互的 HTML 画布，直接在 Locus 中运行，并可导出为 ZIP。",
      },
      {
        title: "接入其他 Agent",
        body: "可选的本地 MCP 服务让其他 Agent 搜索和定位笔记，编辑由它们自己的工具完成。",
      },
      {
        title: "内置 Agent",
        body: "通过任意 OpenAI 兼容 API，让它查找、解释和编辑笔记。它会以你的用户权限运行命令并修改文件。",
      },
    ],
    usageHeading: "使用方法",
    usage: [
      {
        title: "选择文档库",
        body: "启动 Locus，选择存放笔记的文件夹。请将它初始化为 Git 仓库，让每次修改都有历史记录。",
      },
      {
        title: "配置 Agent",
        body: "要使用内置 Agent，请在“设置 → Agent”中填写 API 密钥和模型。它已经知道如何编写 Locus 笔记。",
      },
      {
        title: "连接 MCP",
        body: "要使用其他 Agent，请启用 MCP 并在该 Agent 中添加这个服务，也可以把 MCP 地址发给它，让它自己配置。",
      },
      {
        title: "开始使用",
        body: "让 Agent 或任意编辑器创建笔记，Locus 会自动跟随文件变化。",
      },
    ],
    tipsHeading: "小教程",
    tips: [
      "让 Agent 创建一篇写明文档库规范的笔记，然后在文档库的 AGENTS.md 中链接它，会读取该文件的 Agent 就会遵循这些规范。",
      "画布中的 HTML 可以作为模板，被其他笔记传入自己的数据调用。内置 Agent 知道如何使用。",
      "在 Markdown 中，attachments 代码块列出笔记的附件，gallery 代码块把图片显示为画廊缩略图。",
    ],
    license: "基于 MIT 许可证发布。",
  },
  "zh-TW": {
    title: "Locus — 本地優先的 Markdown 筆記本",
    description:
      "原生桌面 Markdown 筆記本：筆記始終是普通檔案，支援 HTML 畫布，附有內建 Agent，並可透過 MCP 供其他 Agent 使用。",
    languageName: "繁體中文",
    languageLabel: "語言",
    themeLabel: "主題",
    themeLight: "淺色",
    themeDark: "深色",
    themeSystem: "跟隨系統",
    badge: "開源 · MIT",
    heading: "你的筆記，就是普通檔案。",
    lead: "Locus 是一款本地優先、擁有原生桌面介面的 Markdown 筆記本。在 Locus 中閱讀和瀏覽筆記，用你喜歡的編輯器編輯，並讓 Agent 使用同一批檔案。",
    download: "下載 Locus",
    platform: "Apple Silicon 與 Intel macOS · Windows x64 與 ARM64 · Linux x64 與 ARM64",
    source: "在 GitHub 上查看",
    allReleases: "全部版本",
    featuresHeading: "圍繞你的檔案構建",
    features: [
      {
        title: "純 Markdown",
        body: "每篇筆記都是一個包含 index.md、附件和子筆記的目錄，內容不被鎖在資料庫裡。",
      },
      {
        title: "畫布",
        body: "把筆記變成可互動的 HTML 畫布，直接在 Locus 中執行，並可匯出為 ZIP。",
      },
      {
        title: "接入其他 Agent",
        body: "可選的本地 MCP 服務讓其他 Agent 搜尋和定位筆記，編輯由它們自己的工具完成。",
      },
      {
        title: "內建 Agent",
        body: "透過任意 OpenAI 相容 API，讓它尋找、解釋和編輯筆記。它會以你的使用者權限執行指令並修改檔案。",
      },
    ],
    usageHeading: "使用方法",
    usage: [
      {
        title: "選擇文件庫",
        body: "啟動 Locus，選擇存放筆記的資料夾。請將它初始化為 Git 儲存庫，讓每次修改都有歷史紀錄。",
      },
      {
        title: "設定 Agent",
        body: "要使用內建 Agent，請在「設定 → Agent」中填寫 API 金鑰和模型。它已經知道如何撰寫 Locus 筆記。",
      },
      {
        title: "連接 MCP",
        body: "要使用其他 Agent，請啟用 MCP 並在該 Agent 中加入這個服務，也可以把 MCP 位址傳給它，讓它自己設定。",
      },
      {
        title: "開始使用",
        body: "讓 Agent 或任意編輯器建立筆記，Locus 會自動跟隨檔案變化。",
      },
    ],
    tipsHeading: "小教學",
    tips: [
      "讓 Agent 建立一篇寫明文件庫規範的筆記，然後在文件庫的 AGENTS.md 中連結它，會讀取該檔案的 Agent 就會遵循這些規範。",
      "畫布中的 HTML 可以作為範本，被其他筆記傳入自己的資料呼叫。內建 Agent 知道如何使用。",
      "在 Markdown 中，attachments 程式碼區塊列出筆記的附件，gallery 程式碼區塊把圖片顯示為畫廊縮圖。",
    ],
    license: "基於 MIT 授權發布。",
  },
  ja: {
    title: "Locus — ローカルファーストの Markdown ノートブック",
    description:
      "ノートが普通のファイルのまま残る、ネイティブのデスクトップ Markdown ノートブック。HTML キャンバス、内蔵 Agent、ほかの Agent 向けの MCP に対応します。",
    languageName: "日本語",
    languageLabel: "言語",
    themeLabel: "テーマ",
    themeLight: "ライト",
    themeDark: "ダーク",
    themeSystem: "システム",
    badge: "オープンソース · MIT",
    heading: "ノートは、普通のファイルです。",
    lead: "Locus は、ネイティブのデスクトップ画面を持つローカルファーストの Markdown ノートブックです。Locus でノートを読み、たどり、好きなエディタで編集し、同じファイルを Agent にも扱わせます。",
    download: "Locus をダウンロード",
    platform: "Apple Silicon と Intel の macOS · Windows x64 と ARM64 · Linux x64 と ARM64",
    source: "GitHub で見る",
    allReleases: "すべてのリリース",
    featuresHeading: "ファイルを中心に",
    features: [
      {
        title: "プレーンな Markdown",
        body: "各ノートは index.md、添付ファイル、子ノートを含むディレクトリです。データベースには閉じ込めません。",
      },
      {
        title: "キャンバス",
        body: "ノートを対話的な HTML キャンバスにして Locus の中で動かし、ZIP で書き出せます。",
      },
      {
        title: "ほかの Agent との連携",
        body: "任意で使えるローカル MCP サーバーで、ほかの Agent がノートを検索、特定できます。編集は Agent 自身のツールが行います。",
      },
      {
        title: "内蔵 Agent",
        body: "OpenAI 互換 API を通じて、ノートの検索、説明、編集を任せられます。あなたのユーザー権限でコマンドを実行し、ファイルを変更します。",
      },
    ],
    usageHeading: "使い方",
    usage: [
      {
        title: "ライブラリを選ぶ",
        body: "Locus を起動し、ノートを置くフォルダを選びます。変更履歴が残るよう、Git リポジトリとして初期化してください。",
      },
      {
        title: "Agent を設定する",
        body: "内蔵 Agent を使うには、「設定 → Agent」で API キーとモデルを入力します。Locus のノートの書き方はすでに知っています。",
      },
      {
        title: "MCP をつなぐ",
        body: "ほかの Agent を使うには、MCP を有効にしてその Agent に登録します。MCP のアドレスを送り、自分で設定させることもできます。",
      },
      {
        title: "使い始める",
        body: "Agent や好きなエディタでノートを作成します。Locus はファイルの変更に自動で追従します。",
      },
    ],
    tipsHeading: "ちょっとしたコツ",
    tips: [
      "ライブラリの規約を書いたノートを Agent に作らせ、ライブラリの AGENTS.md からリンクすると、そのファイルを読む Agent が規約に従います。",
      "キャンバスの HTML はテンプレートとして、ほかのノートから独自のデータで呼び出せます。内蔵 Agent は使い方を知っています。",
      "Markdown では、attachments コードブロックがノートの添付ファイルを一覧にし、gallery コードブロックが画像をサムネイルで並べます。",
    ],
    license: "MIT ライセンスで公開しています。",
  },
  ko: {
    title: "Locus — 로컬 우선 Markdown 노트북",
    description:
      "노트가 평범한 파일로 남는 네이티브 데스크톱 Markdown 노트북입니다. HTML 캔버스, 내장 Agent, 다른 Agent를 위한 MCP를 제공합니다.",
    languageName: "한국어",
    languageLabel: "언어",
    themeLabel: "테마",
    themeLight: "라이트",
    themeDark: "다크",
    themeSystem: "시스템",
    badge: "오픈 소스 · MIT",
    heading: "노트는 평범한 파일입니다.",
    lead: "Locus는 네이티브 데스크톱 화면을 갖춘 로컬 우선 Markdown 노트북입니다. Locus에서 노트를 읽고 둘러보고, 원하는 편집기에서 수정하고, Agent도 같은 파일을 다루게 하세요.",
    download: "Locus 다운로드",
    platform: "Apple Silicon 및 Intel macOS · Windows x64 및 ARM64 · Linux x64 및 ARM64",
    source: "GitHub에서 보기",
    allReleases: "모든 릴리스",
    featuresHeading: "파일을 중심으로",
    features: [
      {
        title: "플레인 Markdown",
        body: "각 노트는 index.md, 첨부 파일, 하위 노트가 있는 디렉터리입니다. 데이터베이스에 잠기지 않습니다.",
      },
      {
        title: "캔버스",
        body: "노트를 대화형 HTML 캔버스로 만들어 Locus 안에서 실행하고 ZIP으로 내보낼 수 있습니다.",
      },
      {
        title: "다른 Agent 연결",
        body: "선택적으로 켜는 로컬 MCP 서버로 다른 Agent가 노트를 검색하고 찾습니다. 편집은 Agent 자신의 도구가 합니다.",
      },
      {
        title: "내장 Agent",
        body: "OpenAI 호환 API를 통해 노트를 찾고, 설명하고, 편집하게 하세요. 사용자 계정의 권한으로 명령을 실행하고 파일을 변경합니다.",
      },
    ],
    usageHeading: "사용 방법",
    usage: [
      {
        title: "라이브러리 선택",
        body: "Locus를 실행하고 노트를 둘 폴더를 선택합니다. 모든 변경 기록이 남도록 Git 저장소로 초기화하세요.",
      },
      {
        title: "Agent 설정",
        body: "내장 Agent를 사용하려면 '설정 → Agent'에서 API 키와 모델을 입력합니다. Locus 노트를 작성하는 방법은 이미 알고 있습니다.",
      },
      {
        title: "MCP 연결",
        body: "다른 Agent를 사용하려면 MCP를 켜고 그 Agent에 등록합니다. MCP 주소를 보내 스스로 설정하게 할 수도 있습니다.",
      },
      {
        title: "사용 시작",
        body: "Agent나 원하는 편집기로 노트를 만드세요. Locus가 파일 변경을 자동으로 따라갑니다.",
      },
    ],
    tipsHeading: "간단한 팁",
    tips: [
      "라이브러리 규칙을 적은 노트를 Agent에게 만들게 하고 라이브러리의 AGENTS.md에서 링크하면, 그 파일을 읽는 Agent가 규칙을 따릅니다.",
      "캔버스의 HTML은 템플릿이 되어 다른 노트가 자신의 데이터로 호출할 수 있습니다. 내장 Agent는 사용법을 알고 있습니다.",
      "Markdown에서 attachments 코드 블록은 노트의 첨부 파일을 나열하고, gallery 코드 블록은 이미지를 썸네일로 보여 줍니다.",
    ],
    license: "MIT 라이선스로 배포합니다.",
  },
};
