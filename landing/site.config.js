// Generated from landing.config.json — edit config and re-run init-landing.mjs.
export const SITE = {
  "name": "BailiDesk",
  "slug": "bailicode/baili-desk",
  "tagline": "本地优先、模块按需插拔的跨平台桌面工作台",
  "description": "百里工作台（BailiDesk）用 Go + Wails v2 + Vue 3 把日常高频工具收进一个原生桌面工作台：AI 新闻、GitHub 榜单、TODO 与倒计时、Markdown 笔记、投资投研、健康强制休息、音乐投屏与系统监控，全部个人数据仅存本机 ~/.bailidesk/。Apache-2.0 免费开源。",
  "repoUrl": "https://github.com/bailicode/baili-desk",
  "siteUrl": "https://desk.bailicode.com/",
  "socials": {
    "github": "https://github.com/bailicode/baili-desk",
    "x": "https://x.com/bailicode"
  },
  "branch": "main",
  "outDir": "landing",
  "languages": [
    "zh-CN",
    "en",
    "ja"
  ],
  "defaultLanguage": "zh-CN",
  "theme": {
    "default": "dark",
    "accent": ""
  },
  "features": {
    "nav": true,
    "progress": true,
    "backToTop": true,
    "themeToggle": true,
    "palette": true,
    "sectionRail": true,
    "langSwitch": true
  },
  "assets": {
    "logo": "./assets/logo-logo.svg",
    "hero": "./assets/hero-china-v2_compressed.gif",
    "favicon": "./assets/favicon-logo.svg",
    "heroByLang": {
      "zh-CN": "./assets/hero-china-v2_compressed.gif",
      "en": "./assets/hero-english-v2_compressed.gif",
      "ja": "./assets/hero-japan-v2_compressed.gif"
    }
  },
  "hero": {
    "promise": "把日常工具收进一台本地桌面工作台",
    "subtitle": "AI 资讯、GitHub 榜单、TODO、笔记、投资、健康、音乐与系统监控 —— 9 个模块，一处沉着。",
    "lead": "Go + Wails v2 + Vue 3 构建，原生系统 WebView + Go 单二进制；不捆绑 Chromium，不收集、不上传个人数据，Apache-2.0 开源。",
    "highlights": [
      {
        "key": "9 模块",
        "label": "按需插拔，关闭后重启卸载后端服务"
      },
      {
        "key": "6 目标 / 10 产物",
        "label": "Windows / macOS / Linux × 双架构"
      },
      {
        "key": "0 上传",
        "label": "数据落盘 ~/.bailidesk/，Apache-2.0 免费开源"
      }
    ],
    "primaryCta": "下载安装包",
    "primaryHref": "https://github.com/bailicode/baili-desk/releases",
    "secondaryCta": "阅读使用手册",
    "secondaryHref": "https://desk-docs.bailicode.com/"
  },
  "sections": [
    {
      "id": "quickstart",
      "navLabel": "快速上手",
      "kind": "steps",
      "title": "2 分钟上手",
      "lead": "前往 GitHub Releases 下载对应平台安装包，首次启动自动生成配置；不配置 AI Key 也能完整使用全部核心本地功能。",
      "items": [
        {
          "title": "按下 Ctrl+K（macOS 为 ⌘K）",
          "summary": "随时跳转页面、新建笔记或待办、跨模块检索笔记 / TODO / 收藏 / AI 新闻 / 持仓，或直达在线使用手册。"
        },
        {
          "title": "裁剪你的工作台",
          "summary": "在「系统管理 → 基础设置 → 模块与界面」关闭不需要的模块，菜单即刻隐藏，下次启动彻底卸载对应后端服务，原有数据安全保留。"
        },
        {
          "title": "按需接入 AI 大模型（可选）",
          "summary": "在「基础设置 → AI 模型」填入任意 OpenAI 兼容 / Anthropic / Gemini Key，即可解锁榜单 AI 中文解读、进程中文标注与股票 AI 投研；不配置也能完整使用全部核心本地功能。"
        }
      ]
    },
    {
      "id": "modules",
      "navLabel": "功能模块",
      "kind": "cards",
      "title": "9 个模块，一张工作台",
      "lead": "所有截图均采自真实运行中的客户端；按需插拔，不用的模块可即时隐藏入口，下次启动彻底卸载后端服务。",
      "tabs": [
        "全部",
        "效率",
        "资讯",
        "生活",
        "系统"
      ],
      "items": [
        {
          "id": "dashboard",
          "tab": "效率",
          "badge": "01 / DASH",
          "title": "首页仪表盘",
          "summary": "每日诗词、今日待办、临期倒计时、打卡进度、AI 资讯速览、正在播放卡与整机资源占用，一屏掌握。",
          "image": "./assets/home-dashboard-charts.webp"
        },
        {
          "id": "ai-news",
          "tab": "资讯",
          "badge": "02 / AINEWS",
          "title": "AI 新闻与额度监控",
          "summary": "直连 AIHOT 编辑精选、Top 10 热点脉络、日报周报月报与主流 AI 编码服务额度重置提醒。",
          "image": "./assets/ainews-hot.webp"
        },
        {
          "id": "trends",
          "tab": "资讯",
          "badge": "03 / TRENDS",
          "title": "GitHub 榜单与星图",
          "summary": "TrendShift 六周期榜单内置采集，历史快照回看、AI 中文解读、主题星图与仓库收藏。",
          "image": "./assets/trend-atlas.webp"
        },
        {
          "id": "todo",
          "tab": "效率",
          "badge": "04 / TODO",
          "title": "TODO、倒计时与修行",
          "summary": "自然语言录入、树形子任务与列表/看板双视图，配合专注计时、公农历倒计时、习惯打卡热力图、灵石修为与徽章墙。",
          "image": "./assets/todo-board.webp"
        },
        {
          "id": "notes",
          "tab": "效率",
          "badge": "05 / NOTES",
          "title": "Markdown 自由笔记",
          "summary": "实时预览、/ 斜杠命令、自动目录、标签全文检索、本地图片隔离与回收站保护，支持资讯与榜单一键转笔记。",
          "image": "./assets/notes-editor.webp"
        },
        {
          "id": "investment",
          "tab": "生活",
          "badge": "06 / INVEST",
          "title": "投资管理与股票投研",
          "summary": "跨平台持仓追踪、股市晴雨表、板块热力图、全市场选股与带收益回溯的 AI 投研记录。",
          "image": "./assets/stock-detail.webp"
        },
        {
          "id": "health",
          "tab": "生活",
          "badge": "07 / HEALTH",
          "title": "健康管理与强制休息",
          "summary": "久坐、补水、护眼精准排程，多屏强制锁屏与全局键锁，智能空闲重置与近 7 日统计。",
          "image": "./assets/health-overview.webp"
        },
        {
          "id": "music",
          "tab": "生活",
          "badge": "08 / MUSIC",
          "title": "音乐与 DLNA 投屏",
          "summary": "发现音乐、逐字歌词播放页、歌单与红心曲目、跨重启续播，一键投屏至局域网音箱。",
          "image": "./assets/music-player.webp"
        },
        {
          "id": "system",
          "tab": "系统",
          "badge": "09 / SYSTEM",
          "title": "系统监控与热备份",
          "summary": "物理网卡流量波形、进程 TCP 连接、GPU 曲线与端口排查；SQLite 热备份与启动期恢复。",
          "image": "./assets/system-processes.webp"
        }
      ]
    },
    {
      "id": "localfirst",
      "navLabel": "本地优先",
      "kind": "cards",
      "title": "你的数据，只属于你的机器",
      "lead": "全部可变数据、API Key 与登录凭证仅存本机 ~/.bailidesk/（Windows 为 %USERPROFILE%\\.bailidesk\\），不写入安装目录。",
      "tabs": [
        "全部"
      ],
      "items": [
        {
          "id": "local-storage",
          "tab": "全部",
          "badge": "P/01",
          "title": "零上传、无账号",
          "summary": "笔记、待办、持仓、收藏与个人偏好全部落在单文件 SQLite，安装目录不含用户数据，本项目不收集不上传用户数据。"
        },
        {
          "id": "hot-backup",
          "tab": "全部",
          "badge": "P/02",
          "title": "不停机热备份",
          "summary": "使用 SQLite VACUUM INTO 热导出完整 ZIP（工作台库 + config.yaml + notes/assets/），后台导出不中断当前使用。"
        },
        {
          "id": "safe-restore",
          "tab": "全部",
          "badge": "P/03",
          "title": "可回滚安全恢复",
          "summary": "恢复采用启动期暂存替换机制并保留安全回滚副本，误操作也可退回。"
        },
        {
          "id": "cross-flow",
          "tab": "全部",
          "badge": "P/04",
          "title": "跨模块联动",
          "summary": "Ctrl+K 全局中枢：资讯与榜单一键转笔记或转待办，自动跳转定位，不必手动复制粘贴链接。"
        }
      ]
    },
    {
      "id": "specs",
      "navLabel": "技术规格",
      "kind": "specs",
      "title": "扎实的工程底座",
      "lead": "Go 1.26+ · Wails v2.17.3 · Vue 3 + Pinia + Vite · Element Plus · TailwindCSS · ECharts · modernc.org/sqlite · Apache-2.0。",
      "items": [
        {
          "command": "go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.3",
          "description": "安装与 go.mod 同版本的 Wails CLI"
        },
        {
          "command": "wails dev",
          "description": "开发模式热重载（Windows 双击 scripts/dev.cmd，macOS / Linux 运行 ./scripts/dev.sh）"
        },
        {
          "command": "wails build",
          "description": "构建生产程序（Linux 需加 -tags webkit2_41）"
        },
        {
          "command": "./scripts/check.ps1",
          "description": "全量本地自检：规范门禁 + go vet/test + vue-tsc + test + vite build"
        }
      ]
    }
  ],
  "i18n": {
    "en": {
      "本地优先、模块按需插拔的跨平台桌面工作台": "A local-first, pluggable cross-platform desktop workbench",
      "百里工作台（BailiDesk）用 Go + Wails v2 + Vue 3 把日常高频工具收进一个原生桌面工作台：AI 新闻、GitHub 榜单、TODO 与倒计时、Markdown 笔记、投资投研、健康强制休息、音乐投屏与系统监控，全部个人数据仅存本机 ~/.bailidesk/。Apache-2.0 免费开源。": "Baili Workbench (BailiDesk) uses Go + Wails v2 + Vue 3 to bring your daily tools into one native desktop workbench: AI news, GitHub trends, tasks and countdowns, Markdown notes, investing research, health breaks, music casting and system monitoring. All personal data stays on your machine at ~/.bailidesk/. Free and open source under Apache-2.0.",
      "把日常工具收进一台本地桌面工作台": "All your daily tools in one local desktop workbench",
      "AI 资讯、GitHub 榜单、TODO、笔记、投资、健康、音乐与系统监控 —— 9 个模块，一处沉着。": "AI news, GitHub trends, tasks, notes, investing, health, music and system monitoring — nine modules, one calm workspace.",
      "Go + Wails v2 + Vue 3 构建，原生系统 WebView + Go 单二进制；不捆绑 Chromium，不收集、不上传个人数据，Apache-2.0 开源。": "Built with Go + Wails v2 + Vue 3: native system WebView plus a single Go binary, no bundled Chromium, no data collection or uploads. Apache-2.0 open source.",
      "9 模块": "9 modules",
      "按需插拔，关闭后重启卸载后端服务": "Plug and unplug on demand; unload backend services on restart",
      "6 目标 / 10 产物": "6 targets / 10 artifacts",
      "Windows / macOS / Linux × 双架构": "Windows / macOS / Linux × both architectures",
      "0 上传": "0 uploads",
      "数据落盘 ~/.bailidesk/，Apache-2.0 免费开源": "Data stored in ~/.bailidesk/ · Free Apache-2.0",
      "下载安装包": "Download installer",
      "阅读使用手册": "Read the manual",
      "百里工作台实机演示动图：仪表盘、命令面板与各功能模块": "Baili Workbench live demo GIF: dashboard, command palette and modules",
      "快速上手": "Quickstart",
      "2 分钟上手": "2-minute quick start",
      "前往 GitHub Releases 下载对应平台安装包，首次启动自动生成配置；不配置 AI Key 也能完整使用全部核心本地功能。": "Download your platform installer from GitHub Releases; config is generated on first launch. All core local features work without an AI key.",
      "按下 Ctrl+K（macOS 为 ⌘K）": "Press Ctrl+K (⌘K on macOS)",
      "随时跳转页面、新建笔记或待办、跨模块检索笔记 / TODO / 收藏 / AI 新闻 / 持仓，或直达在线使用手册。": "Jump between pages, create notes or tasks, search notes / TODOs / favorites / AI news / holdings, or open the online manual.",
      "裁剪你的工作台": "Trim your workbench",
      "在「系统管理 → 基础设置 → 模块与界面」关闭不需要的模块，菜单即刻隐藏，下次启动彻底卸载对应后端服务，原有数据安全保留。": "Disable unused modules in Settings → Modules & UI. Their entries hide immediately, backend services unload on next launch, and existing data stays safe.",
      "按需接入 AI 大模型（可选）": "Connect an AI model (optional)",
      "在「基础设置 → AI 模型」填入任意 OpenAI 兼容 / Anthropic / Gemini Key，即可解锁榜单 AI 中文解读、进程中文标注与股票 AI 投研；不配置也能完整使用全部核心本地功能。": "Add any OpenAI-compatible / Anthropic / Gemini key in Settings → AI Models to unlock AI board summaries, Chinese process labels and stock research. Core local features need no key.",
      "功能模块": "Modules",
      "9 个模块，一张工作台": "Nine modules, one workbench",
      "所有截图均采自真实运行中的客户端；按需插拔，不用的模块可即时隐藏入口，下次启动彻底卸载后端服务。": "Every screenshot is captured from the live running client. Hide unused modules instantly and fully unload their backend services on next launch.",
      "全部": "All",
      "效率": "Productivity",
      "资讯": "Intelligence",
      "生活": "Everyday",
      "系统": "System",
      "首页仪表盘": "Dashboard",
      "每日诗词、今日待办、临期倒计时、打卡进度、AI 资讯速览、正在播放卡与整机资源占用，一屏掌握。": "Daily poem, today's tasks, imminent countdowns, check-in progress, AI news, now-playing card and system resources — all on one screen.",
      "AI 新闻与额度监控": "AI News & Quota Watch",
      "直连 AIHOT 编辑精选、Top 10 热点脉络、日报周报月报与主流 AI 编码服务额度重置提醒。": "Direct from AIHOT: editor picks, Top 10 story threads, daily/weekly/monthly briefs and quota-reset alerts for AI coding services.",
      "GitHub 榜单与星图": "GitHub Trends & Atlas",
      "TrendShift 六周期榜单内置采集，历史快照回看、AI 中文解读、主题星图与仓库收藏。": "Built-in collector for six TrendShift periods, history snapshots, AI summaries, topic atlas and repo favorites.",
      "TODO、倒计时与修行": "Tasks, Countdowns & Cultivation",
      "自然语言录入、树形子任务与列表/看板双视图，配合专注计时、公农历倒计时、习惯打卡热力图、灵石修为与徽章墙。": "Natural-language entry, tree subtasks, list and board views, focus timer, solar/lunar countdowns, habit heatmaps, spirit-stone progression and a badge wall.",
      "Markdown 自由笔记": "Markdown Notes",
      "实时预览、/ 斜杠命令、自动目录、标签全文检索、本地图片隔离与回收站保护，支持资讯与榜单一键转笔记。": "Live preview, / slash commands, auto TOC, full-text tag search, isolated local image assets and trash recovery, plus one-click notes from news or repos.",
      "投资管理与股票投研": "Investing & Stock Research",
      "跨平台持仓追踪、股市晴雨表、板块热力图、全市场选股与带收益回溯的 AI 投研记录。": "Cross-platform holdings, market barometer, sector heatmap, stock screener and AI research notes with return tracking.",
      "健康管理与强制休息": "Health & Forced Breaks",
      "久坐、补水、护眼精准排程，多屏强制锁屏与全局键锁，智能空闲重置与近 7 日统计。": "Precise schedules for sitting, hydration and eye care, multi-monitor forced lock, global key lock, idle reset and 7-day stats.",
      "音乐与 DLNA 投屏": "Music & DLNA Casting",
      "发现音乐、逐字歌词播放页、歌单与红心曲目、跨重启续播，一键投屏至局域网音箱。": "Discover music, word-by-word lyrics, playlists and favorites, resume across restarts, and one-tap DLNA casting.",
      "系统监控与热备份": "System Monitor & Hot Backup",
      "物理网卡流量波形、进程 TCP 连接、GPU 曲线与端口排查；SQLite 热备份与启动期恢复。": "Per-NIC traffic waveforms, process TCP connections, GPU curves and port checks; SQLite hot backup and startup recovery.",
      "本地优先": "Local-first",
      "你的数据，只属于你的机器": "Your data belongs only to your machine",
      "全部可变数据、API Key 与登录凭证仅存本机 ~/.bailidesk/（Windows 为 %USERPROFILE%\\.bailidesk\\），不写入安装目录。": "All mutable data, API keys and credentials stay on this machine at ~/.bailidesk/ (%USERPROFILE%\\.bailidesk\\ on Windows) and never in the install directory.",
      "零上传、无账号": "Zero uploads, no account",
      "笔记、待办、持仓、收藏与个人偏好全部落在单文件 SQLite，安装目录不含用户数据，本项目不收集不上传用户数据。": "Notes, tasks, holdings, favorites and preferences all live in a single SQLite file; the install directory holds no user data and nothing is collected or uploaded.",
      "不停机热备份": "Live hot backup",
      "使用 SQLite VACUUM INTO 热导出完整 ZIP（工作台库 + config.yaml + notes/assets/），后台导出不中断当前使用。": "SQLite VACUUM INTO exports a complete ZIP (workbench DB + config.yaml + notes/assets/) in the background without interrupting your session.",
      "可回滚安全恢复": "Safe, reversible restore",
      "恢复采用启动期暂存替换机制并保留安全回滚副本，误操作也可退回。": "Restore swaps in at startup from a staged copy and keeps a rollback copy, so mistakes are reversible.",
      "跨模块联动": "Cross-module flow",
      "Ctrl+K 全局中枢：资讯与榜单一键转笔记或转待办，自动跳转定位，不必手动复制粘贴链接。": "The Ctrl+K hub turns news or rankings into notes or tasks with one click, then jumps straight to them — no manual copy-paste.",
      "技术规格": "Specs",
      "扎实的工程底座": "Built on solid engineering",
      "Go 1.26+ · Wails v2.17.3 · Vue 3 + Pinia + Vite · Element Plus · TailwindCSS · ECharts · modernc.org/sqlite · Apache-2.0。": "Go 1.26+ · Wails v2.17.3 · Vue 3 + Pinia + Vite · Element Plus · TailwindCSS · ECharts · modernc.org/sqlite · Apache-2.0.",
      "安装与 go.mod 同版本的 Wails CLI": "Install the Wails CLI matching go.mod",
      "开发模式热重载（Windows 双击 scripts/dev.cmd，macOS / Linux 运行 ./scripts/dev.sh）": "Hot-reload dev mode (double-click scripts/dev.cmd on Windows, or run ./scripts/dev.sh on macOS / Linux)",
      "构建生产程序（Linux 需加 -tags webkit2_41）": "Build the production app (add -tags webkit2_41 on Linux)",
      "全量本地自检：规范门禁 + go vet/test + vue-tsc + test + vite build": "Full local self-check: conventions + go vet/test + vue-tsc + test + vite build"
    },
    "ja": {
      "本地优先、模块按需插拔的跨平台桌面工作台": "ローカルファースト、モジュール着脱式のクロスプラットフォーム・デスクトップ作業台",
      "百里工作台（BailiDesk）用 Go + Wails v2 + Vue 3 把日常高频工具收进一个原生桌面工作台：AI 新闻、GitHub 榜单、TODO 与倒计时、Markdown 笔记、投资投研、健康强制休息、音乐投屏与系统监控，全部个人数据仅存本机 ~/.bailidesk/。Apache-2.0 免费开源。": "百里ワークベンチ（BailiDesk）は Go + Wails v2 + Vue 3 で、AIニュース、GitHubランキング、タスクとカウントダウン、Markdownノート、投資リサーチ、健康管理、音楽キャスト、システム監視をひとつのネイティブ作業台にまとめます。個人データはすべてローカル ~/.bailidesk/ に保存。Apache-2.0 のオープンソース。",
      "把日常工具收进一台本地桌面工作台": "日常のツールをひとつのローカル作業台に",
      "AI 资讯、GitHub 榜单、TODO、笔记、投资、健康、音乐与系统监控 —— 9 个模块，一处沉着。": "AIニュース、GitHubランキング、タスク、ノート、投資、健康管理、音楽、システム監視——9つのモジュールをひとつの場所に。",
      "Go + Wails v2 + Vue 3 构建，原生系统 WebView + Go 单二进制；不捆绑 Chromium，不收集、不上传个人数据，Apache-2.0 开源。": "Go + Wails v2 + Vue 3 で構築。OS ネイティブ WebView と Go 単一バイナリ、Chromium 同梱なし、個人データの収集・アップロードなし。Apache-2.0 オープンソース。",
      "9 模块": "9 モジュール",
      "按需插拔，关闭后重启卸载后端服务": "必要に応じて着脱、無効化後は再起動でバックエンドを解放",
      "6 目标 / 10 产物": "6ターゲット / 10成果物",
      "Windows / macOS / Linux × 双架构": "Windows / macOS / Linux × 各アーキテクチャ",
      "0 上传": "アップロード 0",
      "数据落盘 ~/.bailidesk/，Apache-2.0 免费开源": "データは ~/.bailidesk/ に保存 · Apache-2.0 無料オープンソース",
      "下载安装包": "インストーラーをダウンロード",
      "阅读使用手册": "マニュアルを読む",
      "百里工作台实机演示动图：仪表盘、命令面板与各功能模块": "百里ワークベンチの実機デモGIF：ダッシュボード、コマンドパレット、各モジュール",
      "快速上手": "はじめる",
      "2 分钟上手": "2分クイックスタート",
      "前往 GitHub Releases 下载对应平台安装包，首次启动自动生成配置；不配置 AI Key 也能完整使用全部核心本地功能。": "GitHub Releases から対象プラットフォームのインストーラーを取得。初回起動時に設定を自動生成。AIキーなしでもコアのローカル機能はすべて使えます。",
      "按下 Ctrl+K（macOS 为 ⌘K）": "Ctrl+K を押す（macOS は ⌘K）",
      "随时跳转页面、新建笔记或待办、跨模块检索笔记 / TODO / 收藏 / AI 新闻 / 持仓，或直达在线使用手册。": "ページ移動、ノートやタスクの作成、ノート・TODO・お気に入り・AIニュース・保有資産の横断検索、オンラインマニュアルへの移動ができます。",
      "裁剪你的工作台": "作業台を絞り込む",
      "在「系统管理 → 基础设置 → 模块与界面」关闭不需要的模块，菜单即刻隐藏，下次启动彻底卸载对应后端服务，原有数据安全保留。": "「システム管理 → 基本設定 → モジュールと画面」で不要なモジュールをオフにすると、メニューから即座に消え、次回起動時にバックエンドサービスも解放されます。既存データは安全に保持されます。",
      "按需接入 AI 大模型（可选）": "AIモデルを接続（任意）",
      "在「基础设置 → AI 模型」填入任意 OpenAI 兼容 / Anthropic / Gemini Key，即可解锁榜单 AI 中文解读、进程中文标注与股票 AI 投研；不配置也能完整使用全部核心本地功能。": "「基本設定 → AIモデル」に OpenAI 互換 / Anthropic / Gemini のキーを入力すると、ランキングのAI解説、プロセス名の日本語・中国語注記、株式AIリサーチが有効になります。未設定でもコア機能はすべて利用可能です。",
      "功能模块": "モジュール",
      "9 个模块，一张工作台": "9つのモジュール、ひとつの作業台",
      "所有截图均采自真实运行中的客户端；按需插拔，不用的模块可即时隐藏入口，下次启动彻底卸载后端服务。": "すべてのスクリーンショットは実稼働中のクライアントから取得。不要なモジュールは入口をすぐ隠し、次回起動時にバックエンドサービスを完全にアンロードします。",
      "全部": "すべて",
      "效率": "生産性",
      "资讯": "インテリジェンス",
      "生活": "日常",
      "系统": "システム",
      "首页仪表盘": "ダッシュボード",
      "每日诗词、今日待办、临期倒计时、打卡进度、AI 资讯速览、正在播放卡与整机资源占用，一屏掌握。": "毎日の詩、今日のタスク、期限間近のカウントダウン、チェックイン状況、AIニュース、再生中カード、システムリソースを一枚に。",
      "AI 新闻与额度监控": "AIニュースとクォータ監視",
      "直连 AIHOT 编辑精选、Top 10 热点脉络、日报周报月报与主流 AI 编码服务额度重置提醒。": "AIHOT 直結。編集部セレクション、トップ10の話題、日次/週次/月次レポート、主要AIコーディングサービスのクォータリセット通知。",
      "GitHub 榜单与星图": "GitHubトレンドと星図",
      "TrendShift 六周期榜单内置采集，历史快照回看、AI 中文解读、主题星图与仓库收藏。": "TrendShift の6期間ランキングを内蔵収集。履歴スナップショット、AI解説、トピック星図、リポジトリのお気に入り。",
      "TODO、倒计时与修行": "タスク・カウントダウン・修行",
      "自然语言录入、树形子任务与列表/看板双视图，配合专注计时、公农历倒计时、习惯打卡热力图、灵石修为与徽章墙。": "自然言語入力、ツリー階層タスク、リスト／ボード表示、集中タイマー、新暦・旧暦カウントダウン、習慣ヒートマップ、修行報酬、バッジウォール。",
      "Markdown 自由笔记": "Markdownノート",
      "实时预览、/ 斜杠命令、自动目录、标签全文检索、本地图片隔离与回收站保护，支持资讯与榜单一键转笔记。": "ライブプレビュー、/ スラッシュコマンド、自動目次、タグ全文検索、ローカル画像分離とゴミ箱保護。ニュースやランキングからワンクリックでノートへ。",
      "投资管理与股票投研": "投資管理と株式リサーチ",
      "跨平台持仓追踪、股市晴雨表、板块热力图、全市场选股与带收益回溯的 AI 投研记录。": "複数プラットフォームの保有資産、市場バロメーター、セクターヒートマップ、全市場スクリーナー、AIリサーチ記録。",
      "健康管理与强制休息": "健康管理と強制休憩",
      "久坐、补水、护眼精准排程，多屏强制锁屏与全局键锁，智能空闲重置与近 7 日统计。": "座りっぱなし・水分・目のケアを正確にスケジュール。複数画面の強制ロック、グローバルキーロック、アイドルリセット、7日間の統計。",
      "音乐与 DLNA 投屏": "音楽とDLNAキャスト",
      "发现音乐、逐字歌词播放页、歌单与红心曲目、跨重启续播，一键投屏至局域网音箱。": "音楽発見、逐次歌詞プレイヤー、プレイリストとお気に入り、再起動後の再開、LANスピーカーへのワンタップDLNAキャスト。",
      "系统监控与热备份": "システム監視とホットバックアップ",
      "物理网卡流量波形、进程 TCP 连接、GPU 曲线与端口排查；SQLite 热备份与启动期恢复。": "物理NICごとの通信波形、プロセスのTCP接続、GPUカーブ、ポート調査。SQLiteホットバックアップと起動時復元。",
      "本地优先": "ローカルファースト",
      "你的数据，只属于你的机器": "あなたのデータは、あなたの機械だけのもの",
      "全部可变数据、API Key 与登录凭证仅存本机 ~/.bailidesk/（Windows 为 %USERPROFILE%\\.bailidesk\\），不写入安装目录。": "すべての可変データ、APIキー、認証情報はローカル ~/.bailidesk/（Windows は %USERPROFILE%\\.bailidesk\\）にのみ保存され、インストール先には書き込まれません。",
      "零上传、无账号": "アップロードゼロ・アカウント不要",
      "笔记、待办、持仓、收藏与个人偏好全部落在单文件 SQLite，安装目录不含用户数据，本项目不收集不上传用户数据。": "ノート、タスク、保有資産、お気に入り、設定は単一のSQLiteファイルに。インストール先にユーザーデータはなく、収集・アップロードも行いません。",
      "不停机热备份": "無停止ホットバックアップ",
      "使用 SQLite VACUUM INTO 热导出完整 ZIP（工作台库 + config.yaml + notes/assets/），后台导出不中断当前使用。": "SQLite VACUUM INTO で完全なZIP（作業台DB + config.yaml + notes/assets/）をバックグラウンド書き出し。作業中でも中断しません。",
      "可回滚安全恢复": "ロールバック可能な安全な復元",
      "恢复采用启动期暂存替换机制并保留安全回滚副本，误操作也可退回。": "起動時にステージング差し替えで復元し、ロールバック用コピーを保持。誤操作も元に戻せます。",
      "跨模块联动": "モジュール間連携",
      "Ctrl+K 全局中枢：资讯与榜单一键转笔记或转待办，自动跳转定位，不必手动复制粘贴链接。": "Ctrl+K のグローバル中枢から、ニュースやランキングをワンクリックでノートやタスクへ変換し自動で移動。手動コピーは不要です。",
      "技术规格": "仕様",
      "扎实的工程底座": "堅実な技術基盤",
      "Go 1.26+ · Wails v2.17.3 · Vue 3 + Pinia + Vite · Element Plus · TailwindCSS · ECharts · modernc.org/sqlite · Apache-2.0。": "Go 1.26+ · Wails v2.17.3 · Vue 3 + Pinia + Vite · Element Plus · TailwindCSS · ECharts · modernc.org/sqlite · Apache-2.0。",
      "安装与 go.mod 同版本的 Wails CLI": "go.mod と同一バージョンの Wails CLI をインストール",
      "开发模式热重载（Windows 双击 scripts/dev.cmd，macOS / Linux 运行 ./scripts/dev.sh）": "ホットリロード開発モード（Windows は scripts/dev.cmd、macOS / Linux は ./scripts/dev.sh）",
      "构建生产程序（Linux 需加 -tags webkit2_41）": "本番プログラムをビルド（Linux は -tags webkit2_41 が必要）",
      "全量本地自检：规范门禁 + go vet/test + vue-tsc + test + vite build": "ローカル全項目セルフチェック：規約ゲート + go vet/test + vue-tsc + test + vite build"
    }
  },
  "deploy": {
    "enablePages": false,
    "enablement": true,
    "customDomain": "",
    "workflowName": "pages.yml",
    "buildCommand": ""
  }
};
