# Changelog

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 规范与[语义化版本](https://semver.org/lang/zh-CN/)。
每次修复 Bug 或完成功能后，请立即以列表项形式记录到下方 `## [Unreleased]` 对应分类（`### 🐛 修复与改进` / `### ✨ 新增功能` 等）；构建正式 Release 前执行 `node scripts/render-release-notes.mjs --tag vX.Y.Z --promote` 归档为版本章节（若直接推送 tag 未提前归档，GitHub Actions 也会自动读取 `[Unreleased]` 列表生成 Release 说明、下载矩阵与 SHA-256 校验表）。

## [Unreleased]

### 🐛 修复与改进

- **首次启动默认收起左侧导航栏**：全新安装首次打开时侧栏默认以 56px 图标轨呈现（Go 默认配置、内嵌 `config.example.yaml` 与前端共享纯函数 `sidebar-default.js` 三处默认值统一为收起）；用户手动展开/收起后仍以 `localStorage` 记忆为准，老用户既有配置不受影响。

## [v0.1.0-pre.4] - 2026-12-26

> **预览迭代版（Pre-release）**：新增本地只读 Agent Bridge（内置 MCP / REST 服务与双模 `bailidesk` Skill）和笔记纯 Markdown / 含内嵌图片富文本复制；完成 P0/P1 安全加固与性能治理，并落地阶段 1 内存与待机 CPU 根因治理（NVML 子进程隔离、Windows 跨源渲染进程回收与首屏冷启闭包瘦身），同时修复健康提醒、基础设置导航展开态、TODO 长文输入法末字裁切及音乐歌单封面直播等多项交互问题。

### ✨ 新增功能

- **内置本地只读 Agent Bridge（MCP / REST）与双模 `bailidesk` Skill**：仅监听本机回环 `127.0.0.1`（默认固定端口 `23618`，冲突不静默漂移），零新增第三方依赖提供 Streamable HTTP MCP、18 个 `/api/v1/*` 只读端点、OpenAPI 3.1 与 100% 离线 `/docs`；受应用模块开关与桥接暴露范围双重门控（投资模块默认关闭、`secrets` 表永久硬隔离、支持可选 Bearer Token），内置双模 Skill（优先 MCP → REST → 离线只读 SQLite 兜底）并在设置页提供「MCP / AI 接入」可视化配置与多 Agent 目录一键安装。
- **「笔记」支持复制纯 Markdown 与复制富文本（含内嵌图片）**：顶部工具栏与左侧笔记列表悬浮操作均新增复制菜单，支持「复制纯 Markdown」（默认带一级标题且自动去重）与「复制富文本（含图片）」（通过 Go 桥接读取本地图片并直接内嵌为 `data:image/...;base64,...`，`webp`/`bmp` 自动转 `png`，输出浅色安全内联样式 HTML 且剔除交互式复制按钮，兼容 Word / WPS / 飞书 / 微信等粘贴）。

### ⚡ 性能优化

- **阶段 1 内存与待机 CPU 根因治理（NVML 子进程隔离 + 跨源 WebView 回收 + 首屏瘦身）**：Windows 端将 `nvml.dll` 传感器采集隔离至按需隐藏子进程（空闲/关页自动退出彻底回收约 22 MB 显存库常驻内存）；新增 Windows 跨源渲染进程回收机制（严格校验无未保存草稿、无脏页、无播音、无锁屏，并在健康锁屏等事件时自动穿透唤醒）；`HomeView` 图表改由 `IntersectionObserver` 真按需挂载，首屏去除 `echarts`、`lunar-javascript` 与 124 KB `models.ts` 静态闭包，异步懒加载壳组件与股市子标签，移除常驻无限 CSS 呼吸动画并将空闲期 `health:tick` 节流至 5 秒，显著降低冷启内存、长开多页回退内存与待机 CPU 占用。
- **运行期与数据处理性能加固**：优化数据库 `synchronous(NORMAL)` / `cache_size` 与空闲连接收缩、状态栏 O(1) 轻量摘要采样、逐字歌词 `shallowRef` + `v-memo` 渲染、笔记编辑态跳过预览计算、全局命令面板投资持仓轻量检索、投资概览批量查询与趋势库读写效率。

### 🛡️ 安全加固

- **P0 / P1 全链路安全加固**：WebView 静态资源启用严格 CSP（`script-src 'self'`，外置 `boot-theme.js`、`X-Content-Type-Options: nosniff`、`Referrer-Policy: no-referrer`）；全量 Markdown 与 ECharts HTML 提示统一走安全渲染与 `escapeHtml` 转义及外链点击拦截；Windows 主密钥改用本机 DPAPI 保护；自动更新强制 HTTPS + GitHub 域名校验与安装前 SHA-256 二次复验；AI 接口禁止 URL 传参密钥并禁止重定向；DLNA 发现与投屏限制私网地址与重定向、音频代理默认仅绑 `127.0.0.1:0`、Windows 防火墙规则收敛至 `profile=private`、备份恢复增加 ZIP 条目数/体积与路径白名单校验、设置接口对 AI 密钥脱敏。

### 🐛 修复与改进

- **修复「健康提醒」编辑弹窗删除任务弹出二次确认窗口**：将弹窗底部「删除任务」的模态 `ElMessageBox.confirm` 替换为轻量 `<el-popconfirm>` 气泡确认，消除弹窗叠弹窗交互并保留防误删与防连点保护。
- **修复「系统管理-基础设置」保存设置后自动展开全部左侧导航**：优化 `navigation` store 的 `setTree` 展开态协调逻辑，仅首次启动默认展开全部导航分组；后续刷新（含保存基础设置）严格保留用户当前的展开/折叠状态，仅裁剪已关闭模块的分组 ID。
- **修复「TODO-任务」输入长文字时最后一个字被裁切不可见**：将行内加子任务、双击重命名与顶部快速录入条三处任务输入框升级为「单行起步、超长自动折行」的自适应 `<textarea rows="1">`（粘贴换行自动转空格，回车仍直接提交并保留中文选词防误触），并全局挂载单行 `<input>` 中文输入法 `compositionend` 末尾滚显兜底，修复 Edge/Chromium 下简拼上屏末字藏在框外的问题。
- **修复「音乐-歌单」点击封面播放图标误进歌单详情**：将歌单封面右下角播放图标改为独立可点击按钮并阻止事件冒泡，点击播放图标直接将歌单曲目填入本地队列并开始播放；点击封面其他区域或卡片标题仍进入歌单详情列表。
- **修复自动更新下载超时、关闭竞态与发布清单机制**：自更新下载改用独立无短超时的下载客户端，修复应用关闭阶段的上下文并发竞态；新增 `CHANGELOG.md` `[Unreleased]` 自动回退与 `--promote` 归档能力，并清理根目录冗余 `docs/` 历史文档。

## [v0.1.0-pre.3] - 2026-12-23

> **预览迭代版（Pre-release）**：新增顶部标签栏常驻版本更新胶囊按钮与全音乐模块原地官方二维码登录弹窗，修复未登录访问「发现音乐」空白、安装失败状态卡死及股市大盘主力资金流断连问题，并同步刷新三语 README 视觉与安全策略文档。

### ✨ 新增功能

- **顶部栏常驻版本更新胶囊按钮**：检测到新版本时在顶部标签栏右上角显示圆角更新按钮，点击直接下载当前系统与架构对应的安装包并展示实时下载进度，SHA-256 校验通过后切换为「重启以更新 →」（手动安装平台为「打开安装包 →」），平时自动隐藏零干扰；同时整合 `useUpdateStore` 统一驱动顶部胶囊、全局通知与关于页。
- **音乐模块全入口原地官方二维码扫码登录**：抽离全局懒加载 `MusicQRDialog`，在发现音乐、歌单、搜索、播放页、仪表盘「正在播放卡」及基础设置点击「扫码登录」均直接原地弹出二维码，扫码成功后自动关闭并原地刷新内容；弹窗内置「官方接口直连 · 数据仅存本地」安心提示。

### 🐛 修复与改进

- **修复「发现音乐」未登录空白与音乐绑定空切片隐患**：Go 侧 `MusicDiscover`、`MusicSearch`、`MusicPlaylists`、`MusicPlaylistDetail`、`MusicPlayAll` 所有早退与空结果分支均返回非 `nil` 空切片（杜绝 JSON `null`），前端 API 层与发现页补齐归一化及未登录/凭证失效/不可用/空结果互斥引导状态。
- **修复自动更新安装失败状态未复位**：`InstallUpdate()` 出错时将状态回退至 `downloaded` 并广播错误提示，避免界面停留在「正在安装」。
- **修复股市晴雨表大盘主力资金流断连与新浪分页**：主力资金流升级为三层主备链（东财 `dataapi/bkzj` → `push2his` → 新浪历史资金流）并补齐盘前防护；新浪个股资金流补齐 `page=1&sort=opendate&asc=0` 分页参数与条数截断。

### 📚 文档与发布

- **刷新三语 README 视觉与安全策略**：重构英/日文 README 布局，新增三语实机演示动图与 SVG 首图/工作流图（`assets/readme/`），并完善 `.github/SECURITY.md` 安全响应说明。

## [v0.1.0-pre.2] - 2026-12-23

> **预览迭代版（Pre-release）**：优化 macOS 自动化发版流水线以规避 CI 队列超时，刷新官网与使用手册品牌视觉素材，并将在线使用手册部署至 Cloudflare Pages（`desk-docs.bailicode.com`）。

### 📚 文档与发布

- **macOS 构建流水线优化**：合并 `darwin/arm64` 与 `darwin/amd64` 至单台 `macos-15-intel` 托管机串行构建并支持手动切换 runner，同时移除 `push main` 重复打包触发，解决发版时 macOS 队列长时间排队超时问题。
- **手册与主页视觉更新及 Cloudflare Pages 部署**：刷新官网宣传页（`landing/`）与三语使用手册（`manual/`）界面截图素材；新增 `cf-pages-manual.yml` 自动部署使用手册至 `https://desk-docs.bailicode.com`，并统一应用内入口、README 与 Release 说明链接。

## [v0.1.0-pre.1] - 2026-12-23

> **预览迭代版（Pre-release）**：新增首次启动 3 步引导与自定义工作台命名、修复模块插拔「极简专注」模式下的仪表盘降级提示与底部状态栏常驻采集、精简关于页，并补齐多项安全加固与文档更新。

### ✨ 新增功能

- **3 步首次启动引导与工作台自定义命名**：首次启动向导拆分为「命名工作台 → 欢迎与偏好 → 角色与模块」，支持自由命名、三语随机名称与留空默认「我的工作台」；名称落库于 `workspace.name` 并同步至窗口标题、任务栏、托盘菜单与「基础设置」。

### 🐛 修复与改进

- **模块插拔与极简专注体验修复**：`GetDashboard()` 按模块开关跳过已禁用与待重启模块的采集与降级告警，消除「极简专注」下的 4 条「服务未初始化」提示与失效快照状态；仪表盘卡片/图表/副标题、底部播放器条与状态栏音乐/专注/流量提示均随模块开关同步显隐；为 `ListListeningPorts`、`GetGpuSnapshot`、`KillGpuProcess` 补齐 `nil` 防护。
- **底部状态栏基础遥测常驻**：将 `gpu`、`processes`、`traffic` 基础采集从「系统工具」开关解耦，无论启用哪些模块，底部状态栏 `CPU / 内存 / 显存 / 下载上传速度` 始终以轻量 `CapSummary` 模式实时显示。
- **关于页极简低调化**：精简关于页中的开发者个人署名与邮箱入口，仅在页脚与声明弹窗保留官网与 GitHub 仓库链接，问题反馈统一导向 GitHub Issues。
- **安全加固**：AI 冷却分组键与配置指纹改用进程内双随机种子 128-bit `maphash` 避免明文密钥进入内存键；Linux 自动更新归档解压增加 `filepath.IsLocal` 与目录前缀边界校验防止路径穿越；宣传页 `landing/index.html` 改为安全 DOM 渲染。

### 📚 文档与发布

- **中文 README 视觉重设计**：重构 README 首页布局并新增纯 SVG 首图与工作流示意图（`assets/readme/`）。
- **依赖与仓库规范更新**：升级 Vite 8、Pinia 4、Wails v2 及 GitHub Actions 工作流依赖；`.gitattributes` 固定 `go.mod` / `go.sum` 为 LF 消除 Windows 换行假改动。

## [v0.1.0-pre] - 2026-12-22

> **首个公开预览版（Pre-release）**：基于 **Go + Wails v2 + Vue 3** 的本地优先跨平台桌面工作台，覆盖首页仪表盘、AI 新闻、GitHub 榜单、TODO / 打卡 / 倒计时 / 修行、Markdown 笔记、投资管理与股票投研、健康管理与强制休息、音乐与 DLNA 投屏及本机系统监控。全部个人数据仅存本机 `~/.bailidesk/`。

### ✨ 新增功能

- **9 大核心模块与按需插拔**：首页仪表盘、AI 新闻与额度重置监控、GitHub 榜单（TrendShift 六周期 + 仓库星图 + 收藏）、TODO / 修行 / 独立打卡 / 徽章墙、Markdown 自由笔记、投资管理与 A 股投研、健康管理（多屏强制锁屏 / 全局键锁 / 智能空闲重置）、音乐与局域网 DLNA 投屏、本机系统监控（进程 / GPU / 端口 / 物理网卡流量）。8 大业务分组支持即时隐藏并在下次启动彻底卸载后端服务（[ADR-0009](./docs/adr/0009-pluggable-modules.md)）。
- **`Ctrl+K` 全局命令面板与跨模块联动**：跨页面跳转、新建笔记/待办、全库秒搜，支持 AI 资讯与 GitHub 榜单仓库一键「转笔记 / 转待办」并自动跳转定位。
- **公农历倒计时与任务引导**：新增公农历倒计时子模块，支持自定义重复、多档托盘桌面提醒与仪表盘临期上墙（[ADR-0011](./docs/adr/0011-countdown-module.md)）；新增首次启动引导流程与树形 TODO 任务管理。
- **Windows 系统代理自动检测**：内置 WinINET 注册表代理读取与常见代理格式解析，改善受限网络环境下的数据抓取与在线服务连通性。
- **热备份、恢复与自动更新**：基于 SQLite `VACUUM INTO` 一键导出完整 ZIP 热备份（库 + 配置 + 笔记图片），恢复采用启动期暂存替换并保留回滚副本；内置 6 目标 CI 打包与 `SHA256SUMS.txt` 校验的自动更新器。

### 🐛 修复与改进

- **GitHub 榜单（TrendShift）诊断与空态体验**：采集器新增结构化错误分类（`network` / `timeout` / `http` / `parse` / `canceled`），前端细化初始空态、同步中、网络异常与加载失败等状态提示，避免误报。
- **统一品牌与数据目录命名**：统一产品名、可执行文件、安装包、自动更新资产与本地数据目录为 `BailiDesk` / `~/.bailidesk/`（`baili-desk.db`、`baili-desk.log`），兼容旧版 `.bailiwork` 目录自动迁移及 Windows 安装器旧规则清理。

### ⚡ 性能优化

- **内存占用与视图调度优化**：优化运行时内存占用，使用 `<KeepAlive :max="6">` LRU 缓存最近 6 个视图，配合 `useTabActive` 在切走标签页时暂停后台轮询，并在禁用模块重启后跳过对应 Go 服务初始化。

### 📚 文档与发布

- **重构中文 README**：升级为产品官网风结构，新增痛点对比表、深/浅色自适应首图、2×4 实机画廊、Star History 曲线与折叠式开发/合规明细。
- **在线手册与自动化发布流水线**：提供 VitePress 在线使用手册（`manual/`）、三语产品宣传页（`landing/`），以及基于 `CHANGELOG.md` 自动渲染下载矩阵与折叠式 SHA-256 校验表的 GitHub Release 流程。
