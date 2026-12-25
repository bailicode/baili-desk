# 项目概览：百里工作台（Bailiwork / baili-desk）

## 一句话定位
面向个人效率与开发者日常的本地优先跨平台桌面工作台（Windows / macOS / Linux），基于 Go + Wails v2 + Vue 3 将 AI 新闻、GitHub 榜单、TODO/修行/打卡/倒计时、Markdown 笔记、投资管理与 A 股投研、健康强制休息、音乐与 DLNA 投屏、本机系统监控整合在单一桌面应用中，全部个人数据仅落本机 `~/.bailiwork/`。

## 核心闭环（存量能力全景）
1. **工作台外壳与全局入口**：多选项卡（加权 LRU `<KeepAlive>` 预算 2 + 3 分钟空闲休眠 + 30 秒托盘隐藏深度休眠）+ `Ctrl+K` 全局命令面板 + 系统托盘常驻 + 左侧 8 个可插拔业务模块（即时隐藏、重启卸载，见 `docs/adr/0009-pluggable-modules.md`）。
2. **本地统一持久化**：所有业务数据与榜单快照共享唯一纯 Go SQLite 工作台库（`~/.bailiwork/baili-desk.db`，WAL 模式），敏感密钥经 AES-GCM 加密存于 `secrets` 表，支持 `VACUUM INTO` 热备份与启动期安全恢复。
3. **跨模块联动与多模型 AI**：AI 资讯 / GitHub 榜单支持一键转笔记/转待办；内置 OpenAI / Anthropic / Gemini 多候选轮询路由与限速退避，驱动仓库解读、持仓审计、个股投研与进程中文名标注。

## 明确不做（Out of Scope / 架构边界）
- 不依赖云端账号同步或自建中转后端，个人数据不离开本机。
- 不随包托管 Node.js 音乐 API 服务（音乐采用 Go 直连网易云接口，见 ADR-0003），不提供音频离线下载或绕过 VIP/版权限制。
- 不引入 CGO / DuckDB 等重型原生数据库依赖（纯 Go `modernc.org/sqlite`，见 ADR-0001）。
- 不托管、镜像或二次分发第三方原始数据（AIHOT / TrendShift / 行情源），投研内容不构成投资建议。

## 护栏档位
- 当前档位：`strict`
- 说明：多模块全栈桌面应用，涉及本地持久化、加密密钥、前后端契约与多平台构建；仓库已内置完整一键门禁 `./scripts/check.ps1` 与 CI（`.github/workflows/verify.yml`）。

## 浏览器兼容基线（自原 AGENTS.md 沉淀）
- 目标环境：常青 Windows WebView2 与现代桌面浏览器。
- 允许使用 Baseline Newly Available 特性（Popover API、`<dialog>`、CSS Anchor Positioning、Container Queries、`@starting-style`、View Transitions、`content-visibility: auto`、`scrollbar-color`/`scrollbar-width`）。
- 关键交互仅保留轻量原生特性探测降级（≤20 行），零外部 polyfill 依赖。

## 术语词典（高频易混摘录）

> 完整领域术语以 `docs/GLOSSARY.md` 为真相源，架构决策背景见 `docs/adr/`（阅读 ADR 前务必先核对 `## Status`，部分条款已被后续 ADR 替代）。

| 术语 | 一句话定义 | 避免混用为 |
| :--- | :--- | :--- |
| 工作台库 | 唯一本地 SQLite 库 `~/.bailiwork/baili-desk.db`，全部模块共享同一连接 | 统一库 / 榜单库 / 主库 |
| 榜单 (Board) | 仅指 TrendShift 六周期 GitHub 榜单（`daily` / `weekly` / `monthly` / `yearly` / `live-mentions` / `github-trending`） | 市场板块 |
| 收藏 (Favorite) | 仓库收藏（按 `repo` 去重，与来源榜单无关） | 关注清单 / 歌单 |
| 笔记 (Note) | Markdown 自由笔记（图片独立存 `notes/assets/`，与修行零耦合） | 日记本 / 备忘录 |
| 灵石 / 修为 / 境界 | 灵石 = 可消费货币；修为 = 只增不减成长值（唯一回退通道为冲正或重置）；境界 = 用户成长等级 | 积分 / 经验 / 任务优先级 |
| 打卡目标 / 倒计时 | 均独立于 TODO 任务；倒计时与修行体系完全零耦合（ADR-0011） | 打卡任务 / 待办倒计时 |
| 投资管理 / 股票市场 | 持仓账本与公开只读投研工作台分离；股票分类区分「交易所 / 市场板块 / 行业 / 概念题材」 | 投资账本 / 混称板块 |
| 股票 AI 投研记录 / 持仓分析报告 | 前者面向公开标的（`stock_ai_analyses`），后者面向用户已持仓位（`invest_reports`），严格独立（ADR-0010） | 混称持仓报告 / 个股研报 |
| 徽章 / 角标 | 徽章 = 荣誉成就（撤销与重置不回收，ADR-0006）；角标 = 导航未读或状态视觉标记 | 勋章 / 混称徽章 |
| 工作集 (Working Set) | 仪表盘进程树实际驻留物理内存读数（`memoryBytes`） | 私有字节 |
