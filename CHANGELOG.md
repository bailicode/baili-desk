# Changelog

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 规范与[语义化版本](https://semver.org/lang/zh-CN/)。
每次发布新版本前，请在文件顶部新增对应版本章节（简介 / 新增功能 / 修复与改进 / 性能优化 / 文档与发布），GitHub Actions 会自动读取并拼装为 Release 说明、下载矩阵与 SHA-256 校验表。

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
