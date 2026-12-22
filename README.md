<div align="center">

<img src="./manual/public/logo.svg" alt="百里工作台 BailiDesk" width="112" />

# 百里工作台 · BailiDesk

**本地优先，数据仅在本机 —— 一个工作台，装下你的全部数字生活。**

<p>
  <a href="https://github.com/bailicode/baili-desk/stargazers"><img src="https://img.shields.io/github/stars/bailicode/baili-desk?style=flat-square&logo=github" alt="GitHub Stars" /></a>
  <a href="https://github.com/bailicode/baili-desk/actions/workflows/verify.yml"><img src="https://img.shields.io/github/actions/workflow/status/bailicode/baili-desk/verify.yml?style=flat-square&label=CI" alt="Verify" /></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-Apache--2.0-blue?style=flat-square" alt="License: Apache-2.0" /></a>
  <img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.26+" />
  <img src="https://img.shields.io/badge/Vue-3-4FC08D?style=flat-square&logo=vuedotjs&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/Wails-v2.16-e5352b?style=flat-square" alt="Wails v2.16" />
  <a href="https://github.com/bailicode/baili-desk/releases"><img src="https://img.shields.io/badge/Platforms-Windows%20%7C%20macOS%20%7C%20Linux-114229?style=flat-square" alt="Platforms" /></a>
</p>

<p>
  <strong><a href="https://github.com/bailicode/baili-desk/releases">下载安装包</a></strong> ·
  <strong><a href="https://desk.bailicode.com">产品官网</a></strong> ·
  <strong><a href="https://bailicode.github.io/baili-desk/">在线使用手册</a></strong> ·
  <strong><a href="https://github.com/bailicode/baili-desk/issues">问题反馈</a></strong>
</p>

<p>🌐 <strong>语言 / Language / 言語</strong>：<a href="./README.md">简体中文</a> · <a href="./README.en.md">English</a> · <a href="./README.ja.md">日本語</a></p>

<br />

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./manual/public/images/home-dashboard.webp" />
  <source media="(prefers-color-scheme: light)" srcset="./manual/public/images/theme-light.webp" />
  <img src="./manual/public/images/home-dashboard.webp" alt="百里工作台首页仪表盘" width="100%" />
</picture>

<p><sub>自动适配 GitHub 深/浅色模式预览 · 应用内支持暗色 / 亮色 / 日出日落自动切换</sub></p>

</div>

<p align="center">
  <a href="#why">为什么用</a> •
  <a href="#showcase">产品展示</a> •
  <a href="#download">下载安装</a> •
  <a href="#privacy">隐私与备份</a> •
  <a href="#shortcuts">快捷键</a> •
  <a href="#developer">开发者指南</a> •
  <a href="#faq">FAQ</a> •
  <a href="#community">社区与趋势</a> •
  <a href="#license">协议与声明</a>
</p>

---

<a id="why"></a>

## ✨ 为什么选择百里工作台？

每天打开电脑，你的屏幕是不是也被拆得支离破碎：浏览器里常驻 30 个标签页（AI 资讯、GitHub 榜单、股市行情、在线文档），桌面又挂着 6 个各自收费或吃掉数 GB 内存的客户端？

**百里工作台（BailiDesk）** 基于 **Go + Wails v2 + Vue 3**，将日常高频数字工具收拢进一个原生桌面工作台：

| 对比维度 | 散落多款工具 / 浏览器标签 | 传统 Electron 桌面端 | **百里工作台 BailiDesk** |
| :--- | :--- | :--- | :--- |
| **安装包与资源占用** | 多标签页持续吃内存 | 单应用常驻数百 MB ~ GB | **原生 WebView + Go 单二进制（~30MB 级）** |
| **数据与隐私** | 分散在多家云端，强制注册 | 多数绑定账号云同步 | **100% 本地优先**，单文件 SQLite 存 `~/.bailidesk/` |
| **功能臃肿度** | 工具越多切换越累 | 全量加载无法裁剪 | **8 大业务模块按需插拔**，关闭即隐、重启彻底卸载后端服务（[ADR-0009](./docs/adr/0009-pluggable-modules.md)） |
| **跨工具联动** | 手动复制粘贴链接 | 孤岛应用难互通 | **`Ctrl+K` 全局中枢**，资讯/榜单一键转笔记与待办 |
| **费用与授权** | 多项按月订阅 | 免费版限制重重 | **Apache-2.0 免费开源**，自带一键热备份 |

> 📖 **在线使用手册（GitHub Pages）**：[https://bailicode.github.io/baili-desk/](https://bailicode.github.io/baili-desk/)（含全部模块功能介绍、快捷键速查与高清实机截图；工作台状态栏、`Ctrl+K` 命令面板与「关于」页均可一键直达）

---

<a id="showcase"></a>

## 🖼️ 产品实机展示

> 所有截图均采自真实运行中的客户端。点击模块标题可直达 [在线使用手册](https://bailicode.github.io/baili-desk/) 查看完整说明。

<table>
  <tr>
    <td width="50%" valign="top">
      <b>⚡ <a href="https://bailicode.github.io/baili-desk/modules/dashboard">全局命令面板（Ctrl+K）</a></b><br />
      <sub>跨页面跳转、新建笔记与待办、一站检索笔记 / TODO / 收藏 / AI 资讯 / 持仓。</sub><br /><br />
      <img src="./manual/public/images/command-palette.webp" alt="全局命令面板" />
    </td>
    <td width="50%" valign="top">
      <b>🗞️ <a href="https://bailicode.github.io/baili-desk/modules/ai-news">AI 新闻与额度重置监控</a></b><br />
      <sub>直连 AIHOT 编辑精选、Top 10 热点脉络、日报/周报/月报与主流 AI 编码服务额度提醒。</sub><br /><br />
      <img src="./manual/public/images/ainews-hot.webp" alt="AI 新闻热点" />
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b>📈 <a href="https://bailicode.github.io/baili-desk/modules/github-trends">GitHub 榜单与主题星图</a></b><br />
      <sub>TrendShift 六周期榜单内置采集、历史排名变化、多模型 AI 中文解读、星座星图与仓库收藏。</sub><br /><br />
      <img src="./manual/public/images/trend-atlas.webp" alt="GitHub 仓库星图" />
    </td>
    <td width="50%" valign="top">
      <b>✅ <a href="https://bailicode.github.io/baili-desk/modules/todo">TODO、打卡、倒计时与修行</a></b><br />
      <sub>列表/看板/树形任务、专注计时、公农历倒计时、习惯热力图、修仙灵石流水账与徽章墙。</sub><br /><br />
      <img src="./manual/public/images/todo-board.webp" alt="TODO 看板" />
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b>📝 <a href="https://bailicode.github.io/baili-desk/modules/notes">Markdown 自由笔记</a></b><br />
      <sub>实时预览、自动目录、标签全文检索、本地图片资产隔离存储，支持资讯与榜单一键转笔记。</sub><br /><br />
      <img src="./manual/public/images/notes-editor.webp" alt="Markdown 笔记" />
    </td>
    <td width="50%" valign="top">
      <b>💼 <a href="https://bailicode.github.io/baili-desk/modules/investment">投资管理与股票投研</a></b><br />
      <sub>跨平台持仓与净值快照、股市晴雨表、板块热力图、全市场选股与带收益回溯的 AI 投研记录。</sub><br /><br />
      <img src="./manual/public/images/stock-detail.webp" alt="个股研究台" />
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <b>💚 <a href="https://bailicode.github.io/baili-desk/modules/health">健康管理与多屏强制休息</a></b><br />
      <sub>久坐/补水/护眼多任务错峰排程、多显示器强制锁屏与全局键锁、智能空闲检测重置与 7 日统计。</sub><br /><br />
      <img src="./manual/public/images/health-overview.webp" alt="健康管理" />
    </td>
    <td width="50%" valign="top">
      <b>🎵 <a href="https://bailicode.github.io/baili-desk/modules/music">音乐播放与 DLNA 投屏</a></b><br />
      <sub>发现音乐、沉浸逐字歌词、跨重启续播、底部常驻隐藏条，一键投屏至局域网音箱。</sub><br /><br />
      <img src="./manual/public/images/music-player.webp" alt="音乐播放页" />
    </td>
  </tr>
</table>

<details>
<summary><b>🖥️ 展开查看：系统监控（进程 / 流量 / GPU / 端口）、亮色主题与模块插拔截图</b></summary>

<br />

<table>
  <tr>
    <td width="50%"><b>进程监控与 AI 中文软件名标注</b><br /><img src="./manual/public/images/system-processes.webp" alt="进程监控" /></td>
    <td width="50%"><b>物理网卡实时流量与 TCP 连接</b><br /><img src="./manual/public/images/system-traffic.webp" alt="流量监控" /></td>
  </tr>
  <tr>
    <td width="50%"><b>亮色纸感主题</b><br /><img src="./manual/public/images/theme-light.webp" alt="亮色主题" /></td>
    <td width="50%"><b>模块按需插拔与工作台设置</b><br /><img src="./manual/public/images/settings-workspace.webp" alt="模块插拔设置" /></td>
  </tr>
</table>

</details>

<details>
<summary><b>📋 展开查看：十大分组完整功能清单</b></summary>

左侧导航支持按模块独立插拔（即时隐藏入口 + 下次启动彻底卸载后端服务，见 [ADR-0009](./docs/adr/0009-pluggable-modules.md)）：

| 分组 | 页面与能力 |
| --- | --- |
| **首页仪表盘** | 每日诗词、今日待办、打卡进度、AI 资讯速览、正在播放卡、整机与工作台自身资源占用（工作集内存 / CPU / GPU） |
| **AI 新闻** | 最新 AI 资讯、今日 AI 日报、热门 AI 事件追踪、模型与配额重置监控（支持桌面推送提醒，直连 AIHOT 公共 API 并带缓存） |
| **TODO 与修行** | 层次化任务与专注计时、统计报表、独立习惯打卡（支持补签/阶段发放）、公农历倒计时（含重复与多档托盘提醒，见 [ADR-0011](./docs/adr/0011-countdown-module.md)）、修仙境界/灵石/修为流水账、奖励兑换与徽章墙 |
| **笔记** | Markdown 自由笔记、标签检索、本地图片资产管理（`notes/assets/`）、回收站与跨模块「转笔记」联动 |
| **投资管理** | 持仓管理与收益追踪、历史净值快照、AI 深度分析报告、全市场 A 股只读清单与行业图谱（股票市场 / 关注清单） |
| **健康管理** | 久坐 / 补水 / 护眼与自定义提醒的多任务排程（间隔循环 / 每日定点）、多闹钟动态错峰防连环休息、强制多屏锁屏与全局键盘拦截、锁屏媒体处理、3 款内置提示音与自定义音频、智能空闲检测重置与近 7 日休息统计 |
| **音乐模块** | 发现音乐、播放页（逐字歌词）、歌单、搜索、我喜欢的音乐、底部常驻播放器条、跨重启续播与局域网 DLNA 投屏 |
| **GitHub 榜单** | TrendShift 6 周期榜单（今日/周/月/年/实时提及/GitHub 趋势）+ 仓库星图 + 仓库收藏；内置 Go 采集器、多模型 AI 中文解读与历史排名上下文 |
| **系统工具** | 物理网卡去重实时流量波形与进程 TCP 连接、进程监控（AI 中文软件名标注）、端口占用、GPU 监控与硬件规格 |
| **系统管理** | 基础设置（多模型 AI 候选与限速转移、模块插拔、主题日出日落自动切换、AI 资讯通知、工作台数据热备份与恢复）、关于 |

</details>

---

<a id="download"></a>

## 📦 下载与安装

前往 [**GitHub Releases**](https://github.com/bailicode/baili-desk/releases) 下载对应平台的预构建包（覆盖 **Windows / macOS / Linux × 双架构，共 6 个目标、10 份产物**）：

| 平台 | 架构 | 推荐安装包 | 免安装 / 便携版 |
| :--- | :--- | :--- | :--- |
| **Windows** | `amd64` (x64) / `arm64` | `BailiDesk-windows-<arch>-Setup.exe` | `BailiDesk-windows-<arch>.zip` |
| **macOS** | `arm64` (Apple Silicon M 系列) / `amd64` (Intel) | `BailiDesk-macos-<arch>.dmg` | `BailiDesk-macos-<arch>.zip` |
| **Linux** | `amd64` (x86_64) / `arm64` (aarch64) | — | `BailiDesk-linux-<arch>.tar.gz`（含可执行文件、`BailiDesk.desktop` 与图标） |

### 各平台首次启动提示

- **Windows**：需要 WebView2 Runtime（Win11 默认自带）；三端所有分发形态统一读写 `~/.bailidesk/`（Windows 为 `%USERPROFILE%\.bailidesk\`），卸载时自动保留用户数据。
- **macOS**：当前版本未做 Apple 公证签名，首次启动若触发 Gatekeeper 拦截，右键点击「打开」或在终端执行一次：
  ```bash
  xattr -cr /Applications/BailiDesk.app
  ```
- **Linux**：运行前需确保系统安装 `libgtk-3` 与 `libwebkit2gtk-4.1`（Ubuntu / Debian）：
  ```bash
  sudo apt install libgtk-3-0t64 libwebkit2gtk-4.1-0
  # 旧版 Ubuntu / Debian 若无 t64 包名，改用 libgtk-3-0
  ```
- **自动更新**：默认开启，启动后约 10 秒、此后每 6 小时检查 GitHub 最新稳定版；用户确认下载后用随 Release 发布的 `SHA256SUMS.txt` 校验，再按平台安装并自动重启。可在「基础设置 → 模块与界面」关闭检查。

### 🚀 首次启动 2 分钟上手

1. **接上 AI 大模型（可选）**：进入 `系统管理 → 基础设置 → AI 模型`，填入任意 OpenAI 兼容 / Anthropic / Gemini Key，即可解锁榜单 AI 中文解读、进程中文标注与股票 AI 投研。
2. **裁剪你的模块**：在 `基础设置 → 模块与界面` 关闭不需要的模块，菜单即刻隐藏、下次启动彻底卸载后端服务。
3. **按下 `Ctrl+K`**：随时跳转页面、搜索全库内容或打开 [在线使用手册](https://bailicode.github.io/baili-desk/)。

---

<a id="privacy"></a>

## 🔒 本地优先与数据安全

- **零上传、无账号**：全部个人数据、API Key 与登录凭证仅存本机 `~/.bailidesk/`（Windows 为 `%USERPROFILE%\.bailidesk\`），不写入安装目录，本项目不收集不上传用户数据。
- **不停机热备份**：使用 SQLite `VACUUM INTO` 热导出完整 ZIP（数据库 + `config.yaml` + `notes/assets/`），后台导出不中断当前使用。
- **可回滚安全恢复**：恢复采用启动期暂存替换机制并保留安全回滚副本，误操作也可退回。

<details>
<summary><b>📂 展开查看：本地数据目录结构与配置加载优先级</b></summary>

所有可变数据统一放在当前用户主目录 `~/.bailidesk/`（Windows 为 `%USERPROFILE%\.bailidesk\`），不写入安装目录：

```text
~/.bailidesk/
├── baili-desk.db              # 工作台库：设置 / 密钥 / 笔记 / TODO / 修行 / 打卡 / 投资 / 收藏 / 榜单
├── config.yaml                # 本地配置（设置页保存写回 trendshift 与 db 段）
├── process-names.zh.json      # 进程中文名缓存
├── notes/assets/              # 笔记引用的本地图片资源
├── backups/                   # 导出的工作台热备份与待恢复暂存
├── logs/                      # baili-desk.log / crash.log / startup.log
└── .migration.json            # 旧布局自动迁移标记
```

配置加载顺序（后者覆盖前者）：

1. 内置默认值；
2. 配置文件：`--config` 显式指定，否则依次查找 `~/.bailidesk/config.yaml` → `./config.yaml` → `./configs/config.yaml`；
3. 环境变量（前缀 `BAILI_WORK_`，层级用 `_` 连接，如 `BAILI_WORK_DB_SQLITEPATH`）。

首次启动若 `~/.bailidesk/config.yaml` 缺失或为空，程序会自动用内嵌模板 `internal/config/config.example.yaml` 生成；界面主题、模块插拔、AI 候选与加密密钥等运行时偏好统一持久化在工作台库 `settings` / `secrets` 表中。

</details>

---

<a id="shortcuts"></a>

## ⌨️ 快捷键与工作流

| 操作 / 快捷键 | 行为 |
| --- | --- |
| `Ctrl + K` / `⌘K` | 打开全局命令面板（跳转页面、新建笔记/待办、跨模块搜索） |
| `Ctrl + B` / `⌘B` | 折叠 / 展开左侧导航栏（折叠后支持原生 Popover 悬停子菜单） |
| `Ctrl + W` / `⌘W` / 鼠标中键 | 关闭当前或指定选项卡（首页固定不可关闭） |
| `Ctrl + ,` / `⌘,` | 快速打开「系统管理 → 设置」 |
| `Ctrl + Tab` / `Ctrl + 1..9` | 切换上一个/下一个或指定序号选项卡 |
| 右键选项卡 / 拖拽 | 关闭当前/其他/所有/左侧/右侧；拖拽调整顺序 |
| 状态保留 | 使用 `<KeepAlive :max="6">` 按 LRU 缓存最近 6 个视图，配合 `useTabActive` 在切走时暂停轮询，未保存草稿由 `stores/drafts.ts` 保护 |

> **跨模块联动**：浏览 **AI 新闻** 或 **GitHub 榜单** 时，支持一键「转笔记 / 转待办」并自动跳转定位。

<details>
<summary><b>📐 展开查看：桌面界面五区拓扑结构</b></summary>

```text
┌────────────┬──────────────────────────────────────────────┐
│            │ TabBar       多选项卡 + 右键菜单 + 拖拽排序     │
│ AppSidebar ├──────────────────────────────────────────────┤
│ 品牌行 +    │ ViewContainer  内容区（<KeepAlive :max="6">）  │
│ 两级导航 +  │                                              │
│ 专注计时卡  │         [Ctrl+K] CommandPalette 浮层          │
│            ├──────────────────────────────────────────────┤
│            │ PlayerBar    全局底部播放器条（可隐藏不中断播放）│
├────────────┴──────────────────────────────────────────────┤
│ AppStatusBar  当前视图 / 整机资源 / 播放器开关 / 托盘与退出   │
└───────────────────────────────────────────────────────────┘
```

</details>

---

<a id="developer"></a>

## 🛠️ 开发者指南

<details>
<summary><b>展开查看：技术栈、源码构建、命令行参数、打包发布与扩展开发</b></summary>

### 技术栈

桌面端为 **Go + Wails v2**（`github.com/wailsapp/wails/v2` v2.16），命令行 / 配置 / 日志分别用 `spf13/cobra`、`spf13/viper`、`rs/zerolog`，本地库为纯 Go、无 CGO 的 `modernc.org/sqlite`（配合 `samber/lo`）；前端为 **Vue 3**（`<script setup lang="ts">`）+ Pinia + Vite，UI 与可视化用 Element Plus（按需注册于 `src/plugins/element-plus.ts`）、TailwindCSS 与 ECharts。

### 前置依赖

- **Go 1.26+**（与 `go.mod` 的 `go 1.26.0` 一致）
- **Node.js 18+**（CI 使用 Node 22）
- **Wails CLI v2.16.0**（需与 `go.mod` 严格同版本）：
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@v2.16.0
  ```
- **平台系统依赖**：
  - **Windows**：WebView2 Runtime（Win11 自带）
  - **macOS**：Xcode Command Line Tools（`xcode-select --install`），支持 Apple Silicon（`arm64`）与 Intel（`amd64`）
  - **Linux**：GTK3 与 WebKit2GTK 4.1 开发库（Ubuntu 24.04 / Debian：`sudo apt install pkg-config build-essential libgtk-3-dev libwebkit2gtk-4.1-dev`），编译时附带 `-tags webkit2_41`

### 开发与构建

```bash
# 开发模式（热重载；Windows 双击 scripts/dev.cmd，macOS / Linux 运行 ./scripts/dev.sh）
wails dev

# 构建生产程序（Windows 双击 scripts/build.cmd，macOS / Linux 运行 ./scripts/build.sh）
# Windows / macOS:
wails build
# macOS 指定 Apple Silicon / Intel 架构：
wails build -platform darwin/arm64
CGO_CFLAGS="-arch x86_64" CGO_LDFLAGS="-arch x86_64" wails build -platform darwin/amd64
# Linux（WebKit2GTK 4.1）：
wails build -tags webkit2_41

# 全量本地自检（规范门禁 + go vet/test + vue-tsc + vitest + vite build）
./scripts/check.ps1
```

### 仅前端构建与浏览器预览

```bash
cd frontend
npm install
npm run build      # 产物输出至 ../internal/web/dist，供 Go embed
npm run dev        # 纯浏览器预览模式（自动启用 api/preview-*.ts 降级数据）
```

> 前端 Vite `outDir` 指向 `../internal/web/dist`，因为 `go:embed` 不支持 `..` 路径。

### 命令行参数

```bash
BailiDesk --help                 # 查看命令
BailiDesk --config ./my.yaml     # 指定配置文件
BailiDesk --debug                # 调试模式（日志级别降为 debug）
BailiDesk version                # 打印版本信息
```

### 在线使用手册与正式打包发布

- **在线使用手册**：手册源码位于 `manual/`（VitePress），推送 `main` 时由 [pages.yml](./.github/workflows/pages.yml) 自动部署至 GitHub Pages。
- **CI 正式打包**：由 GitHub Actions（[.github/workflows/build.yml](./.github/workflows/build.yml)）自动执行，覆盖 Windows / macOS / Linux 三大平台 × 双架构（共 6 个目标、10 份产物）。
- **打标签发布**：`git tag v1.1.0 && git push origin v1.1.0`，自动构建全部 6 个目标并创建 GitHub Release 上传 10 份资产。
- **本机生成 Windows 安装包**：执行 `scripts\dev.cmd build installer`（或 `make package`），需安装 Inno Setup 6（`iscc`），脚本位于 `build/installer.iss`。构建产物目录会同步生成 `SHA256SUMS.txt`（程序在 `build/bin/`，安装包在 `build/Output/`）。

### 扩展指南

- **新增页面**：在 `frontend/src/views/` 新建组件 → 在 `frontend/src/views/registry.ts` 用 `defineAsyncComponent` 懒加载登记 → 在 Go 侧 `internal/navigation/defaults.go` 或对应模块 `Nodes()` 声明同 `viewKey` 的节点（新增一级模块另需登记至 `internal/modules`，见 [ADR-0009](./docs/adr/0009-pluggable-modules.md)）。未登记的 `viewKey` 会回退到 `PlaceholderView`，不会白屏；用到的 Element Plus 组件 / 图标请补进 `frontend/src/plugins/element-plus.ts`。
- **新增 Go API**：在 `internal/app/` 为 `*App` 增加导出方法 → 运行 `wails generate module` 同步 `frontend/wailsjs/` → 在 `frontend/src/api/` 封装中调用绑定，**不要**用 `fetch` 直连本地服务。

### GitHub 榜单（TrendShift）模块说明

侧边栏「GitHub 榜单」分组下共 8 个页面：

- **6 个周期榜单**（共用 `TrendListView.vue`）：今日榜（`trend-daily`）、周榜（`trend-weekly`）、月榜（`trend-monthly`）、年榜（`trend-yearly`）、实时提及（`trend-live-mentions`）、GitHub 趋势（`trend-github-trending`）；
- **仓库星图**（`trend-atlas`）与 **收藏**（`trend-favorites`）。

数据链路：内置 Go 采集器 `internal/collector` 抓取 trendshift.io 六榜写入工作台库 `snapshots` 表，AI 解读写入 `repo_profiles` 表，`internal/trendshift` 直读工作台库并计算历史上下文（`is_new`、`times_listed`、`prev_rank`、`rank_change`、`last_seen_date`）。

### 规范与参考文档

领域术语见 [docs/GLOSSARY.md](./docs/GLOSSARY.md)，架构决策见 [docs/adr/](./docs/adr/)。

</details>

---

<a id="faq"></a>

## ❓ 常见问题 (FAQ)

<details>
<summary><b>不用的模块（如投资、音乐）会一直占后台内存吗？</b></summary>

不会。在「系统管理 → 基础设置」关闭对应模块后，入口立即隐藏，下次重启时 Go 侧根本不会初始化该模块的服务与后台任务（详见 [ADR-0009](./docs/adr/0009-pluggable-modules.md)），原有数据则安全保留不会删除。

</details>

<details>
<summary><b>没有配置 AI API Key 能正常使用吗？</b></summary>

完全可以。仪表盘、TODO / 打卡 / 倒计时、Markdown 笔记、健康强制休息、音乐投屏、系统监控、基础行情与榜单浏览均无需 AI Key；仅在需要 AI 榜单解读、股票深度投研分析、进程中文标注时才调用你自行配置的模型 Key。

</details>

<details>
<summary><b>如何迁移数据到新电脑？</b></summary>

在设置页点击「导出热备份」生成 ZIP，在新电脑安装 BailiDesk 后选择该 ZIP 导入重启即可（或直接迁移 `~/.bailidesk/` 目录）。

</details>

<details>
<summary><b>macOS 提示「无法验证开发者」或「已损坏」怎么解决？</b></summary>

当前发布包尚未经过 Apple 公证签名。右键点击应用选择「打开」，或在终端执行一次 `xattr -cr /Applications/BailiDesk.app` 即可正常启动。

</details>

---

<a id="community"></a>

## 🤝 社区、反馈与 Star 趋势

- 作者：**百里觅码（bailicode）** · 产品首页：[desk.bailicode.com](https://desk.bailicode.com) · 联系邮箱：[hi@bailicode.com](mailto:hi@bailicode.com)
- 遇到 Bug 或有新模块想法？欢迎提交 [GitHub Issue](https://github.com/bailicode/baili-desk/issues)。
- 发现安全漏洞请遵循 [SECURITY.md](./.github/SECURITY.md) 私下报告。
- 如果百里工作台帮你省下了浏览器标签页与订阅费，欢迎点一颗 ⭐ **Star** 支持持续更新！

<div align="center">

<a href="https://www.star-history.com/#bailicode/baili-desk&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=bailicode/baili-desk&type=Date&theme=dark" />
    <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=bailicode/baili-desk&type=Date" />
    <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=bailicode/baili-desk&type=Date" width="640" />
  </picture>
</a>

</div>

---

<a id="license"></a>

## 📜 开源协议、参考借鉴与免责声明

- **开源协议**：本项目自研源代码以 [**Apache License 2.0**](./LICENSE) 开源（`Copyright 2026 百里觅码 (bailicode)`），二次分发或衍生作品须按协议第 4(d) 条保留 [**NOTICE**](./NOTICE) 归属声明；「百里觅码」「百里工作台」「BailiDesk」名称及原创图标依第 6 条归作者所有。
- **第三方边界**：完整的第三方版权、上游 `NOTICE` 摘录及接口条款边界请见 [**THIRD_PARTY_NOTICES.md**](./THIRD_PARTY_NOTICES.md)；外部数据均仅在用户本机按需直连，本仓库不托管、不镜像、不二次分发第三方原始数据。
- **免责声明**：本软件免费开源、按「现状（AS IS）」提供；行情与 AI 投研分析**绝对不构成任何投资建议**，健康提醒**不构成任何医学诊断或治疗建议**，严格锁屏与结束进程涉及系统高权限操作请谨慎使用。完整条款见 [**DISCLAIMER.md**](./DISCLAIMER.md)（软件内「系统管理 → 关于」页亦可随时离线查看全文）。

<details>
<summary><b>📋 展开查看：借鉴项目、外部数据来源合规边界与完整免责条款</b></summary>

### 1. 借鉴与参考项目

| 项目 | 协议 | 说明 |
| --- | --- | --- |
| [Health Reminder（健康办公助手）](https://github.com/kaima2022/Health-reminder) | MIT（`Copyright (c) 2025 健康办公助手项目组`） | 本项目健康管理模块的多任务排程、全屏强制休息、严格模式、空闲检测重置与媒体处理等产品理念与交互设计参考自该项目；代码由 Go + Wails + Vue 3 独立重写，未复制原项目源码或音频资源。 |
| [NeteaseCloudMusicApiEnhanced](https://github.com/NeteaseCloudMusicApiEnhanced/api-enhanced) | MIT | 仅作为 [ADR-0003](./docs/adr/0003-go-direct-netease-api.md) 音乐模块选型参考，未引入其代码或 Node.js 运行时。 |

### 2. 外部数据来源与第三方服务

以下外部服务均仅在用户本机运行时按需直连请求，本仓库不托管、不镜像、不二次分发任何第三方原始数据：

| 来源 / 服务 | 对应模块 | 协议与使用边界 |
| --- | --- | --- |
| [AIHOT](https://aihot.news/)（[使用规则](https://aihot.news/terms)） | AI 新闻、日报/周报/月报、热点与额度重置 | 遵循 AIHOT Public Usage Rules（非开源数据）：**个人/公益非商业及组织内部使用免费**；**任何对外商业产品、付费服务、公开镜像或模型训练均须提前取得书面授权**（仅标注来源不构成商业授权）。客户端遵守 gzip、ETag/304、Cache-Control 与限流规则，并保留原始信源与 AIHOT 规范链接。 |
| [TrendShift](https://trendshift.io/)（[服务条款](https://trendshift.io/tos)） | GitHub 榜单（六榜快照与仓库星图） | 榜单排名、趋势分析与编排属于 TrendShift 知识产权；仅限本机低频刷新并存本地库供个人浏览与研究，**禁止公开镜像、转售或再分发原始榜单数据**。各开源仓库版权归各自维护者所有。 |
| [zread.ai](https://zread.ai/) | 仓库 AI 解读速览与外链 | 遵循 `robots.txt`（`use=reference, ai-train=no`），仅按需实时预览不落库、不用于模型训练，并保留原站全文链接。 |
| [诗泉 / chinese-poetry-api](https://github.com/palemoky/chinese-poetry-api)（[poetry.palemoky.com](https://poetry.palemoky.com/)） | 首页「每日诗」卡片 | 仅低频 HTTP GET 调用在线随机诗词接口，未嵌入或链接其 GPL-3.0 服务端源码；底层古诗词数据源自 [chinese-poetry](https://github.com/chinese-poetry/chinese-poetry)。 |
| [GitHub REST API](https://api.github.com/) | 按地址手动收藏仓库兜底元数据 | 遵守 GitHub 服务条款与未认证速率限制（60 次/小时）。 |
| 东方财富 / 天天基金 / 新浪财经 / 腾讯财经 | 投资管理、A 股股票市场与财经快讯 | 公开 Web 行情与资讯端点，原始数据版权归各数据源方及交易所所有；**仅供个人查看与研究，禁止商业再分发，数据仅供参考、不构成任何投资建议**。 |
| 网易云音乐（经 [chaunsin/netease-cloud-music](https://github.com/chaunsin/netease-cloud-music)） | 音乐在线播放与局域网 DLNA 投屏 | 依赖库为 MIT，但库作者明确声明 **「仅供个人学习使用，切勿用于商业用途或非法用途」**；仅支持用户自主登录本人账号在线播放，不提供离线下载、不绕过版权/VIP 限制。 |
| [ipwho.is](https://ipwho.is/) / [ipapi.co](https://ipapi.co/) + NOAA 太阳位置算法 | 主题日出日落自动切换 | 仅查询粗略经纬度并本地缓存，遵守免费额度限制；NOAA 太阳位置公式属公有领域。 |

### 3. 开源许可与品牌声明

- **许可边界**：[Apache License 2.0](./LICENSE) 仅覆盖本项目原创源码，**不适用于**上述第三方在线数据、网站内容、音频流媒体及外部服务；本项目所有编译进二进制的 Go/前端开源依赖均为 MIT / Apache-2.0 / BSD 宽松许可（详见 [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)）。
- **商标与个人 IP 保护**：根据 Apache-2.0 第 6 条，「百里觅码」「百里工作台」「BailiDesk」名称及原创图标归作者 **百里觅码（bailicode）** 所有；二次分发修改版须保留 [NOTICE](./NOTICE)，且不得冒用官方名义发布或宣传。

### 4. 免责声明（Disclaimer）核心原则

完整条款请阅读 **[DISCLAIMER.md](./DISCLAIMER.md)**（软件内「系统管理 → 关于」页亦可随时离线查看全文）。使用本软件即视为您理解并同意以下核心原则：

1. **按现状提供**：本软件免费开源、按「现状（AS IS）」提供，不作任何明示或暗示担保，因使用或无法使用本软件造成的任何直接或间接损失由使用者自行承担。
2. **第三方接口与非商业边界**：开源协议不代表第三方数据接口的商业授权；集成的 AIHOT、TrendShift、财经行情及网易云音乐等服务均受各自条款约束，如需对外商用或公网再分发，请先取得对应服务方书面授权或移除相关模块。
3. **非投资与非医疗建议**：股票/基金行情、技术指标及 AI 投研分析可能存在延迟或偏差，**绝对不构成任何投资建议**；健康管理定时提醒仅作日常辅助，**不构成任何医学诊断或治疗建议**。
4. **系统高权限操作风险**：健康管理的严格锁屏（全局键盘钩子 `WH_KEYBOARD_LL`）与系统监控的结束进程功能涉及系统级操作，请在非关键作业场景下谨慎使用并自行确认。
5. **本地数据与隐私**：所有个人数据、API Key 与登录凭证仅存本机 `~/.bailidesk/`，本项目不收集不上传用户数据；请妥善保护本机安全并定期热备份。
6. **侵权反馈与联系**：如任何权利人认为本项目的引用或接口调用存在不妥，请联系 **[hi@bailicode.com](mailto:hi@bailicode.com)** 或提交 [GitHub Issue](https://github.com/bailicode/baili-desk/issues)，核实后第一时间更正或下线。

</details>
