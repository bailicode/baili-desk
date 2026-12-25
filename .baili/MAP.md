# 项目结构地图

> 本文件在 `init` / `scan` 创建，在目录、入口、命令发生变化时同步刷新。

## 技术栈
- **Go Module**：`github.com/bailicode/baili-desk`（Git 远端 `bailicode/baili-desk`）
- **后端与桌面外壳**：Go `1.26.12` + Wails `v2.17.2`（纯 Go 无 CGO）、`spf13/cobra`、`spf13/viper`、`rs/zerolog`、`modernc.org/sqlite`、`getlantern/systray`、`chaunsin/netease-cloud-music`
- **前端**：Node（本机 `v24.11.0`，CI 使用 Node 22）+ npm（唯一锁文件 `frontend/package-lock.json`）、Vue `3.5`（`<script setup lang="ts">`）+ TypeScript `6` + Pinia `2` + Vite `5` + Element Plus（按需注册）+ TailwindCSS `3` + ECharts `6`
- **文档与宣传页**：`manual/`（VitePress 1.6，GitHub Pages `/baili-desk/`）、`landing/`（纯静态三语宣传页，CF Pages）

## 目录职责表
| 路径 | 职责（人话） | 关键文件 |
| :--- | :--- | :--- |
| `main.go`, `cmd/BailiDesk/` | 极薄启动壳（嵌入图标并委托 `internal/cli.Main()`） | `main.go`, `cmd/BailiDesk/main.go` |
| `internal/cli/` | 命令行入口、单实例保护、旧数据迁移、备份恢复、依赖装配、托盘与 Wails 窗口启动 | `internal/cli/cli.go`, `internal/cli/binding_mode.go` |
| `internal/app/` | Wails 绑定编排层（`*App` 导出方法供前端调用、后台调度与事件推送） | `internal/app/app.go`、`internal/app/onboarding.go`、`internal/app/memory.go` 及按业务拆分文件 |
| `internal/store/`, `internal/config/`, `internal/userdir/` | 唯一 SQLite 工作台库（WAL + AES-GCM 密钥表）、Viper 配置加载、用户目录 `~/.bailiwork/` 管理 | `internal/store/store.go`, `internal/config/config.go`, `internal/config/config.example.yaml` |
| `internal/modules/`, `internal/navigation/` | 8 个可插拔模块开关与左侧导航树定义/过滤 | `internal/modules/config.go`, `internal/navigation/defaults.go` |
| `internal/<业务域>/` | 独立 Go 领域包：`ainews`, `todo`, `game`, `checkin`, `countdown`, `badge`, `note`, `investledger`, `stockmarket`, `health`, `music`, `collector`, `trendshift`, `trendstore`, `favorites`, `ai`, `backup`, `poetry`, `selfupdate`, `themeauto` | `internal/health/engine.go`, `internal/stockmarket/provider_quotes.go` |
| `internal/<系统与平台>/` | 本机系统工具、共享基础设施与桌面能力：`ports`, `gpu`, `processes`, `traffic`, `hardware`, `telemetry`, `memcache`, `httpx`, `tray`, `winui`, `autostart`, `singleinstance`, `logging`, `version` | `internal/gpu/nvml_windows.go`, `internal/winui/memtrim_windows.go`, `internal/telemetry/hub.go`, `internal/memcache/cache.go` |
| `internal/web/` | 通过 `//go:embed all:dist` 嵌入前端编译产物 | `internal/web/web.go` |
| `frontend/src/` | Vue 3 前端：`views/`(34 全懒加载)、`components/`(66，含懒加载 `OnboardingModal.vue`)、`stores/`(12 Pinia)、`api/`(21 桥接与预览降级)、`i18n/`(三语)、`utils/`(纯函数规则，含 `todo-collapse`/`todo-sort`/`module-presets`) | `frontend/src/main.ts`, `frontend/src/views/registry.ts`, `frontend/src/api/backend.ts`, `frontend/src/layouts/MainLayout.vue`, `frontend/src/components/layout/OnboardingModal.vue` |
| `frontend/tests/` | Node 原生测试套件（`node --test`，39 个 `.test.mjs` 规则测试） | `frontend/tests/game-rules.test.mjs`、`memory-lifecycle.test.mjs`、`todo-collapse.test.mjs`、`todo-sort.test.mjs`、`module-presets.test.mjs` 等 |
| `scripts/`, `.github/workflows/` | 全部构建/启动脚本（Windows + Linux/macOS）、一键门禁、跨语言规范检查、版本号同步、SHA256 与多平台 CI | `scripts/check.ps1`, `scripts/dev.cmd`, `scripts/build.cmd`, `scripts/dev.ps1`, `scripts/dev.sh`, `scripts/build.sh`, `scripts/check-conventions.mjs`, `scripts/sync-version.mjs`, `.github/workflows/verify.yml` |
| `docs/` | 11 份架构决策记录、领域术语真相源与技术专题文档 | `docs/GLOSSARY.md`, `docs/adr/0001~0011*.md` |
| `build/`, `manual/`, `landing/` | Wails 打包资源与 Inno Setup 脚本、VitePress 在线手册、三语静态宣传页 | `build/installer.iss`, `manual/package.json`, `landing/index.html` |

## 核心链路
1. **启动与装配链路**：`main.go` → `internal/cli/cli.go:run()`（单实例互斥锁 `singleinstance` → 旧目录迁移 `userdir` → 启动期备份替换 `backup` → 加载配置 `config` → 打开共享 SQLite 库 `store.Open` → 按 `modules.Load` 有条件初始化各业务 Service 并挂载全量导航树 → 启动 `tray` 线程与 Wails `AssetServer` 中间件）→ 前端 `frontend/src/main.ts` 并行 `bootstrap()`（拉取导航/主题/语言）→ 渲染 `MainLayout.vue`（侧边栏 + 多标签 `KeepAlive` + 底部播放器条 + 状态栏）。
2. **业务交互与数据链路**：Vue 懒加载视图（`views/registry.ts`）→ `frontend/src/api/*.ts`（Wails 运行时调用 `frontend/wailsjs/go/app/App` 绑定；纯浏览器 `npm run dev` 自动降级到 `preview-*.ts`）→ `internal/app/` 编排与路由（多模型 AI 经 `internal/ai.Router`）→ 对应领域包读写共享 `*sql.DB`（`~/.bailiwork/baili-desk.db`）或外部数据源 → 返回 JSON / 经 `wailsruntime.EventsEmit` 推送前端通知与事件。

## 常用命令
- 全量本地自检（**已实测**）：`./scripts/check.ps1`（串联 `check-conventions`、`go vet ./...`、`go test ./...`、前端 `typecheck`、`npm test`、`npm run build`）
- 规范门禁（**已实测**）：`node scripts/check-conventions.mjs`
- 开发模式（待实测）：`wails dev`（Windows 可直接运行 `scripts\dev.cmd` 或 `scripts\dev.ps1 dev`；Linux/macOS 运行 `./scripts/dev.sh`；纯前端预览：`cd frontend && npm run dev`）
- 构建桌面端（**已实测**）：`scripts\dev.cmd build`（或 `scripts\build.cmd`、`./scripts/build.sh`、`wails build`、`make build`）
- 重新生成 Wails TS 绑定（**构建时自动执行**）：`wails generate module`
- 版本号统一同步（待实测）：`node scripts/sync-version.mjs [新版本]`（唯一源为 `frontend/package.json`）
- **配置与环境变量**：无 `.env.example`；配置模板内嵌于 `internal/config/config.example.yaml`（首次启动自动写入 `~/.bailiwork/config.yaml`），支持 `BAILI_WORK_` 前缀环境变量覆盖（如 `BAILI_WORK_DB_SQLITEPATH`、`BAILI_WORK_APP_WIDTH`）。

## 已知约束与雷区
- **千行大文件集中**：`TodoView.vue`(2328)、`NotesView.vue`(1969)、`internal/app/app.go`(1852)、`TodoNode.vue`(1825)、`StockAIPanel.vue`(1776)、`api/stockMarket.ts`(1712)、`SettingsView.vue`(1698)、`StockBarometerTab.vue`(1416)、`TrendListView.vue`(1279)、`health/engine.go`(1267) 等，修改前须先划定小范围。
- **跨语言硬契约（CI 拦截）**：`scripts/check-conventions.mjs`（第 1–15 节）强制校验 11 份 ADR、`docs/GLOSSARY.md`、打卡阶段常量（Go↔JS）、健康预设音与锁屏媒体模式（Go↔JS）、可插拔模块 ID（Go↔TS）、导航标签宽度（≤4 汉字）、`internal/countdown` 禁引 `todo/game/checkin`（匹配 `baili-desk/internal/`）、版本号单源同步、第 13 节内存与生命周期门禁（`WebviewGpuIsDisabled`、`SetMemoryLimit(<= 32 << 20)`、`EChart` canvas 归零、禁静态导入 `@/api/preview*`、`PlayerBar` `<audio v-if="player.audioActive">` 等）、第 14 节品牌与关于页防回退门禁（含 `scripts/` 与 `frontend/tests/` 扫描：`百里工作台`、`bailicode`、`desk.bailicode.com`、`hi@bailicode.com`、`com.bailicode.desk`），以及第 15 节 `BailiDesk` 命名/脚本编码与自更新一致性门禁（`wails.json`、`Makefile`、`installer.iss`、`build.yml`、`cf-pages.yml`、`scripts/*`、自更新器、CLI/自启/自身进程名与文档）。
- **Go / Wails 绑定与嵌入前置**：改 `*App` 导出方法必须跑 `wails generate module`；前端禁用 `fetch` 直连本地服务；`go vet/test/build` 依赖 `internal/web/dist` 存在产物（gitignored，需先 `cd frontend && npm run build`）。
- **共享 SQLite 与隐私安全**：`store.Open` 使用 WAL + `busy_timeout(5000)`，严禁设 `SetMaxOpenConns(1)`（会触发自死锁）；本地用户数据落 `~/.bailiwork/`，绝不提交 `*.db`、`config.yaml`、`cookie.json`；设置页保存只写回 `config.yaml` 的 `trendshift` 与 `db` 段。
- **前端性能禁区**：禁止引入 Google Fonts、全量导入 Element Plus 或图标、在 `index.css` 使用 `backdrop-filter: blur()`；视图须在 `registry.ts` 用 `defineAsyncComponent` 懒加载；`AppSidebar.vue` 中 `TodoFocusCard` 须用 `:hidden` 而非 `v-show`。
- **编码与目录约定**：`scripts/dev.cmd` 与 `scripts/build.cmd` 须保持纯 ASCII + CRLF（防中文 Windows GBK 破坏注释）；`scripts/dev.ps1` 须保持 UTF-8 with BOM；`.baili/` 与 `AGENTS.md` 纳入 Git 版本控制，维护统一开发档案与工作流规范。
- **待留意历史瑕疵**：`internal/ports`、`internal/logging` 无单测；`README.md`/`Makefile`/`build.yml` 仍标注 Wails `v2.16.0`，实际 `go.mod` 与本机 CLI 为 `v2.17.2`。
