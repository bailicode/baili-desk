# 决策、变更与护栏台账

> 记录“为什么这么选”、中途变更、过夜默认假设，以及修 Bug 沉淀的永久护栏。

## 记录列表

### [2026-12-22] 二开摸底基线（baili-scan）
- **Git 基线**：当前仓库已初始化 `main` 分支，但尚无任何 commit（全量工作区处于未提交初始状态）。
- **护栏档位**：`strict`（原因：Go + Wails + Vue 3 多模块全栈桌面端，含统一 SQLite 持久化、加密密钥、多平台编译与跨语言规则同步；仓库已原生具备 `./scripts/check.ps1` 与 `.github/workflows/verify.yml` 完整门禁）。
- **已有基线门禁**：`node scripts/check-conventions.mjs` 已实测通过（11 份 ADR、4 个打卡阶段及 12 项工程红线全部合规）；完整门禁 `./scripts/check.ps1` 待首次开发前按需执行。
- **既有架构决策索引**：历史核心决策继续以 `docs/adr/0001~0011*.md` 为准（注意 `ADR-0005` 替代了 `ADR-0004` 的打卡奖励公式条款），领域术语以 `GLOSSARY.md` 为准，`.baili/` 不重复抄写，只做索引与增量记录。
- **摸底发现的非阻塞待关注项**：
  1. `README.md` 与 `Makefile` 注释中的 Wails 版本标注（`v2.16.0`）落后于 `go.mod` 与本机 CLI（`v2.17.2`）。
  2. `internal/ports`、`internal/logging` 缺少单元测试。
  3. 多个核心视图与 `internal/app/app.go` 超过 1500 行，后续二开需注意解耦与限定修改范围。

### [2026-12-22] 插单变更：T1–T3 仓库迁移与开源目录整理
- **来源需求**：将根目录脚本集中到 `scripts/` 并保证可用；Go module 改为 `github.com/bailicode/bailidesk` 并测试；删除或忽略不相干文件。
- **影响评估**：无在途任务冲突；涉及 Go module 路径、CI `ldflags`、自更新仓库地址、前端外链、手册 `DOCS_BASE`、`check-conventions.mjs` 边界规则与文档目录结构。
- **插单方式**：顺延追加（T1 → T2 → T3）。
- **范围/决策调整**：
  1. Go `module` 路径规范不支持冒号（SSH 格式 `github.com:bailicode/bailidesk`），统一使用 `github.com/bailicode/bailidesk`。
  2. 一并迁移 GitHub 仓库、自更新 API、GitHub Pages 与文档链接至 `bailicode/bailidesk`；保留原作者 `百里觅码` 版权归属声明。
  3. 按「极简源码档」清理：脚本集中至小写 `scripts/`（兼容 Linux CI）、`GLOSSARY.md` 移至 `docs/GLOSSARY.md`、`.baili/` 与 `build/Output/` 加入 `.gitignore`、删除 `docs/design/`、`scripts/capture-manual-screenshots.py`、`AGENTS.md`（浏览器支持策略沉淀进 `.baili/PROJECT.md`）、`configs/triage-labels.json` 及空 `configs/`，并同步精简 `scripts/check-conventions.mjs` 对应规则。

### [2026-12-22] 插单变更：T4 移除侧边栏左下角语言/主题切换并收口至设置页与状态栏
- **来源需求**：左下角语言与主题切换使用频率低、占用宝贵侧边栏垂直空间。
- **影响评估**：纯前端布局调整，无在途任务冲突，不改 Go API 或数据库；保留 `AppSidebar.vue` 中 `<TodoFocusCard :hidden="...">` 门禁约束。
- **插单方式**：顺延追加（T4）。
- **范围/决策调整**：彻底移除侧边栏展开/折叠态底部的语言与主题切换器；语言保留在「基础设置」+ 底部状态栏 + 命令面板，主题补齐至「基础设置」并新增底部状态栏 18px 紧凑弹窗图标（紧挨语言图标）。

### [2026-12-22] 仓库与 Module 更名：bailidesk → baili-desk
- **原因**：中划线 `baili-desk` 词边界清晰，远端仓库 `origin` 已迁至 `git@github.com:bailicode/baili-desk.git`。
- **范围**：全仓替换 `bailidesk` → `baili-desk`（含 `go.mod`、Go import、CI/脚本 `ldflags`、`check-conventions.mjs`、自更新 API、前端外链、`manual/`、`landing/`、`README*.md` 与法律声明）。

### [2026-12-22] 阶段收尾快照（baili-done）
- **任务完成情况**：`T1`–`T4` 全部 `[x]`（0 进行中 / 0 阻塞 / 0 待做）。
- **最终验收 Proof**：
  - `scripts\dev.cmd build` 构建成功（`github.com/bailicode/baili-desk/internal/version` `ldflags` 注入生效，验证后已清理 `build/bin/`）。
  - `./scripts/check.ps1` 全绿退出码 0（`ALL L1-L2 GATES PASSED!`）。
  - `manual` VitePress 构建通过（0 死链，构建后已清理临时 `dist/` 与 `cache/`）。
  - `T4` 浏览器预览实测 4 项全通过（侧栏展开/折叠左下角腾空、状态栏主题弹窗与设置页三态切换即时生效）。
- **生效永久护栏**：`scripts/check.ps1`、`scripts/check-conventions.mjs`（11 ADR、`docs/GLOSSARY.md`、Go↔JS 打卡/健康/模块契约、`baili-desk/internal/` 倒计时边界、版本号单源同步）、`i18n-catalog.test.mjs`、`scripts/dev.cmd`/`build.cmd` 纯 ASCII+CRLF、`.gitignore` 屏蔽 `.baili/` 与 `build/Output/`。
- **仓库安全审计**：待跟踪文件 869 个，0 敏感文件，0 个 >500KB 文件，`.baili/` 已被忽略。

### [2026-12-22] 内存与性能极致优化（baili-fix · strict）
- **根因诊断**（36 标签全开约 500 MiB）：
  1. 后端多 goroutine 重复采集 GPU/进程：`resourceBarLoop` 每 2 秒触发 `nvidia-smi.exe` 子进程，GPU/进程监听各自再开独立采样循环；健康服务每 1 秒执行 5 条 SQLite 查询并广播完整快照；`ainews`/`stockmarket` L1 无字节上限，`traffic` 保留已断开网卡历史，`ports` 无短时缓存，12+ 独立 `http.Client` 连接池，SQLite 未设连接回收与 `cache_size`，Go GC 未调优。
  2. 前端 `<KeepAlive :max="6">` 无加权预算与空闲休眠；`EChart`/`GpuChart`/`TrafficChart` 失活不释放 Canvas/ZRender；`StockMarketView` 5 个子页 `v-show` 常驻；22 处 `<el-drawer>/<el-dialog>` 缺 `destroy-on-close`（`AINewsHotView` 显式设为 `false`）；网易云封面未加 `?param=` 缩略图；`PlayerBar` 无条件跑 DLNA 定时器；`AppStatusBar`/`now-tick` 隐藏态不暂停；`health.ts`/`stockMarket.ts` 预览模拟器打入桌面启动包；多页重复拉取 `favorites`/`tasks`。
- **架构决策（含 Go 缓存选型评估）**：
  - Go L1 缓存采用**自写纯标准库泛型 `internal/memcache`**（`container/list` + `map` + `sync.Mutex`，约 200 字节基线、0 额外 goroutine、支持 `MaxBytes` + `MaxEntries` + `TTL` + `GetStale` + `Clear()`），优于 `ristretto`/`bigcache`/`golang-lru`/`go-cache`。
  - 单 goroutine `internal/telemetry.Hub`（1s/2s/4s/暂停自适应）统一驱动状态栏、GPU/进程监控与流量摘要；纯 Go `nvml.dll` 动态加载替代 `nvidia-smi.exe`（回退 3s 节流），PDH 零正则解析 + 复用 `pdhBuf` + `SampleSummary()` 轻量路径。
  - 健康服务新增 `TickDelta` / `health:tick` 与缓存统计（`statsDirty`/`statsDay`），隐藏态无锁屏时抑制 1s IPC 广播。
  - `internal/httpx` 共享连接池；SQLite 池 `4/2/2m idle` + `cache_size(-4000)` + `temp_store(FILE)` + `ShrinkMemory()`（严禁 `SetMaxOpenConns(1)`）；Go `GOGC=60`、`GOMEMLIMIT=96MiB`。
  - 前端加权 `<KeepAlive>`（budget=4，重型页权重 2、普通页权重 1）+ 3 分钟空闲休眠（脏页受保护）+ 托盘隐藏 60s 深度休眠 + 关页联动 Go `ReleaseModuleMemory`（含关闭 GPU/进程页立即清归档）；`EChart`/`GpuChart`/`TrafficChart` 失活 1.2s 释放；`TodoStatsView` 10 图启用 `lazy`；全量 `<el-drawer>/<el-dialog>` `destroy-on-close`；`musicCoverThumb` 缩放解码；`preview-health.ts`/`preview-stockMarket.ts` 按需动态加载；共享 `useFavoritesStore` 与 `useTodoFocusStore`；全量重型视图 `shallowRef` + 后台事件延迟刷新。
- **新增永久护栏**：
  - `scripts/check-conventions.mjs` 第 13 节 6 条硬门禁（`ViewContainer` 加权+休眠、`EChart` 失活销毁、全量 `destroy-on-close`、`store.go` 禁单连接且配连接回收与 `cache_size`、`PlayerBar` DLNA 门控、`health/service.go` 缓存统计）。
  - 回归单测：`internal/memcache/cache_test.go`、`internal/telemetry/hub_test.go`、`internal/gpu/parse_test.go`、`internal/health/service_test.go`、`internal/ainews/cache_test.go`、`internal/stockmarket/cache_test.go`、`internal/gpu/monitor_test.go`、`internal/processes/monitor_test.go`、`internal/store/store_test.go`、`internal/traffic/traffic_test.go`、`frontend/tests/tab-cache.test.mjs`、`frontend/tests/memory-lifecycle.test.mjs`。

### [2026-12-22] 内存二轮深压：目标 <100 MiB（baili-fix · strict）
- **实测差异根因**：
  1. 截图 1（`540.4 MB`）实为开发态 `bailiwork-dev.exe`（`wails dev`：未打包 ESM + source map + HMR + Vue DEV devtools，渲染进程占 391.7 MB）。
  2. 截图 2（`196.9 MB`）为旧版已安装生产包 `bailiwork.exe`：其中 WebView2 GPU 进程占 40.8 MB（全站无 WebGL / `<video>` / `backdrop-filter: blur`）、渲染进程占 79.9 MB（启动包内含全量三语词典、静态 `preview-*` 链路、`lunar-javascript`、11 个重型 Element Plus 全局组件与常驻 `<audio>`）。
- **核心改动**：
  1. **Windows 进程树与 GPU**：`internal/cli/cli.go` 通过 Wails 原生 `WebviewGpuIsDisabled` 关闭 GPU 进程（保留 `BAILIWORK_ENABLE_GPU=1` 回退开关）；Go GC 收紧至 `GOGC=25` / `GOMEMLIMIT=24MiB`；新增 `winui.TrimAppProcessTree()`（启动 20s 后与释放模块时对 Go 主进程及全部 `msedgewebview2.exe` 子进程温和裁剪工作集）。
  2. **后端按需加载与缓存收紧**：音乐曲库/代理/DLNA 改为首次调用懒加载；`trendshift` 启动后与非榜单页立即 `ReleaseSnapshot()`；SQLite 调整为 `cache_size(-1000)` / `temp_store(FILE)` / `mmap_size(0)` / `MaxIdleConns=1` / `ConnMaxIdleTime=30s`（仍严格保持 `MaxOpenConns=4` 防死锁）；`ainews`（48/1MiB）、`stockmarket`（64/1.5MiB）上限下调；AI 健康检查后关闭空闲连接。
  3. **前端启动包瘦身与渲染释放**：`vite.config.ts` 新增 `splitI18nLocalesPlugin` 按语言拆出 `virtual:i18n/{zh-CN,en,ja}` 运行时只常驻单语词典，移除 `lodash-unified`/`lodash-es` 对 `el-table` 分包的误绑定；消除 `todo`/`game`/`checkin`/`countdown`/`backend`/`stores/app.ts` 中全部静态 `preview-*` 引用并拆出 `preview-ainews`/`preview-investLedger`；`element-plus.ts` 移出 11 个非首屏重型组件改由 18 个消费组件局部按需引入；`HomeView` 异步加载 `EChart` 与 `lunar-calendar`；`EChart` 销毁前将 canvas 宽高归零；`PlayerBar` 按 `player.audioActive` 懒挂载 `<audio>`（并补齐 `stopCast()` 在无本地 `<audio>` 时的回落播放）。
  4. **标签预算与卸载清理**：`DEFAULT_KEEP_ALIVE_BUDGET` 由 4 降至 2，`TRAY_HIDE_HIBERNATE_MS` 由 60s 降至 30s；补齐 9 个重型视图（含 `GpuMonitorView`、`AINewsFeedView`、`InvestLedgerView`）`onBeforeUnmount` 引用释放。
- **新增永久护栏**（`scripts/check-conventions.mjs` 第 13 节）：`WebviewGpuIsDisabled`、`SetMemoryLimit(<= 32 << 20)`、`EChart` canvas 归零、关键入口禁止静态导入 `@/api/preview*`、`HomeView` 异步加载 `EChart`、`PlayerBar` `<audio v-if="player.audioActive">`。

### [2026-12-22] 品牌与关于页信息全仓统一（baili-fix · strict）
- **根因**：产品名、作者 handle、主页域名、联系邮箱与 macOS 包 ID 分散硬编码在 `AboutView.vue`（域名在模板中重复 3 次）、i18n 词典、Go 默认值、打包配置及法律/文档中；日文词典还残留 `百里觅码ワークベンチ` 不一致译名。
- **统一规范**（选项 1 全仓同步，保留作者名「百里觅码」本身）：
  - 应用名：`百里觅码工作台` → `百里工作台`（日文统一 `百里ワークベンチ`，英文保持 `Baili Workbench`）；`internal/app/locale.go` 与 `frontend/src/i18n/index.ts` 保留旧名 `百里觅码工作台` 作为默认标题兼容别名，确保老用户 `~/.bailiwork/config.yaml` 自动升级显示。
  - 作者 handle：旧 handle → `bailicode`（`百里觅码 (bailicode)`）。
  - 主页与邮箱：旧域名 → `desk.bailicode.com`（`AboutView.vue` 改用 `AUTHOR_HOMEPAGE_LABEL` 单源派生），旧个人邮箱 → `hi@bailicode.com`。
  - 关于页标语（`about.tagline`）：`您的个人工作空间，完全本地。` / `Your Personal Workspace, Entirely Local.` / `あなた専用のワークスペース、すべてローカルで完結。`
  - macOS Bundle ID 与 LaunchAgent label：旧个人反向域名 ID → `com.bailicode.desk`（对应 `desk.bailicode.com` 反向域名）。
- **新增永久护栏**：
  - `scripts/check-conventions.mjs` 第 14 节：强校验 `AboutView.vue` 单源常量与模板引用、`settings.ts` 中英标语、`Info.plist` + `autostart.go` 的 `com.bailicode.desk`，并全仓扫描拦截旧域名、旧个人邮箱、旧反向域名 ID、旧应用名与旧 handle 回流（仅白名单放行两处旧标题兼容别名）。
  - 回归单测：`internal/app/locale_test.go` 新增 `TestLocalizedAppTitleMapsLegacyDefault`。

### [2026-12-22] 阶段收尾快照（baili-done · T5–T7 + 内存深优 + 品牌统一）
- **任务完成情况**：`T1`–`T7` 全部 `[x]`（0 进行中 / 0 阻塞 / 0 待做），加上 `scripts/dev.sh`/`scripts/build.sh`（Linux/macOS 脚本）、两轮极致内存深优与全仓品牌/关于页统一。
- **最终验收 Proof**：
  - `./scripts/check.ps1` 全绿退出码 0（`ALL L1-L2 GATES PASSED!`，0 error / 0 warning）。
  - `wails build` 生成 `build/bin/bailiwork.exe`（`29.33 MB`，版本 `0.1.0` / commit `95355b9`）。
  - `manual` VitePress 构建 0 死链（构建后已清理临时 `dist/` 与 `cache/`）。
  - Git 安全审计：`171` 修改 + `39` 新增待跟踪文件，0 敏感文件，0 个 >500KB 文件；`build/bin/`、`internal/web/dist/`、`.baili/` 均已正确忽略。
- **生效永久护栏**：`scripts/check-conventions.mjs` 全量 14 节门禁（含第 13 节内存/生命周期门禁、第 14 节品牌/关于页/macOS `com.bailicode.desk` 防回退门禁）与对应 Go/前端回归单测。

### [2026-12-22] 插单变更：T5–T6 TODO 任务列表子任务树收缩与添加子任务父级上浮排序
- **来源需求**：1. TODO 任务列表可以收缩（如一级任务收缩）；2. 添加子任务时，排序按子任务的添加时间来算。
- **影响评估**：无在途 `[~]` 任务冲突；不改 SQLite 表结构，不改 Wails Go 方法签名；改动集中在 `TodoView.vue`、`TodoNode.vue`、`api/todo.ts`、`preview-todo.ts`、`internal/todo/service.go` 及对应单测/三语词典。
- **插单方式**：顺延追加（T5 → T6）。
- **范围/决策调整**：无冲突；已确认口径为：
  1. `T5`：支持一级及多级有子任务的父节点收缩/展开，收起态保留子项数提示；提供列表头部一键「收起/展开子任务」与 `localStorage` 记忆；加子任务、搜索/标签命中子孙、拖入成为子任务时自动展开；看板紧凑卡片不受干扰。
  2. `T6`：添加子任务时仅沿祖先链上浮父任务排序（兼容拖拽后的高基准 `order_no`），子任务自身排序规则维持不变；前端建树在默认/创建时间排序下按子树最新创建时刻辅助排序。

### [2026-12-22] 插单变更：T7 新用户首次引导向导与 5 档角色模块预设
- **来源需求**：新用户安装时引导一下，再引导设置开启哪些模块；内置多个角色（如开发人员、普通人等推荐模块）。
- **影响评估**：无在途任务冲突；在现有 `settings` KV 表新增 `onboarding.completed` 键（不改表结构），扩展 `Bootstrap.NeedsOnboarding` 与 `*App.CompleteOnboarding`（需跑 `wails generate module`）；前端新增懒加载 `OnboardingModal.vue`（遵守 `destroy-on-close` 与无 `backdrop-filter: blur()` 门禁）。
- **插单方式**：顺延追加（T7）。
- **范围/决策调整**：遵守 `ADR-0009`（即时隐藏导航 + 下次启动彻底卸载后端服务，仪表盘与系统管理恒可见）；仅全新空库安装自动弹出（老用户升级与旧库迁移静默跳过）；内置 5 档角色预设（开发人员 / 普通用户 / 投资理财 / 极简专注 / 全能全开）+ 下方 8 模块自由微调，并在「基础设置→模块管理」提供快捷套用与重开引导入口。

### [2026-12-22] 过夜默认决策（baili-dodo：T5–T7）
- `T5`：列表头部按钮文案采用「收起子任务 / 展开子任务」（与右侧沉淀栏的「全部收起 / 全部展开」时间层按钮区分，避免语义混淆）；折叠态摘要胶囊按子节点状态动态展示「`{count} 项未完成` / `{count} 项已完成` / `{active} 待办 / {done} 已完成`」。
- `T6`：添加子任务时，后端事务内沿祖先链将 `order_no` 刷为 `max(now, maxSibling + 1)`，既满足按子任务添加时间上浮，也保证手动拖拽高基准 `order_no`（`now + 100000`）后依然能正常顶到最前，且不污染子任务自身顺序。
- `T7`：新用户首次打开引导向导第 2 步时默认预选「全能全开（8/8）」，避免用户未仔细查看就误关模块；同时在「开发人员」与「普通用户」卡片标注「推荐」徽章，方便一键套用。
- **实测修复**：浏览器预览捕获 `SettingsView.vue` 中 `watch(() => appStore.modulesRevision)` 早于 `const appStore = useAppStore()` 引发 TDZ `ReferenceError`，已移至声明下方并复测通过。
- **新增护栏单测**：`frontend/tests/todo-collapse.test.mjs`、`frontend/tests/todo-sort.test.mjs`、`frontend/tests/module-presets.test.mjs`（含与 `internal/modules/config.go` 模块 ID 一致性校验）、`internal/todo/service_test.go`（`TestAddSubtaskBumpsAncestorOrderNo`）、`internal/app/onboarding_test.go`。

### [2026-12-22] 构建产物、脚本与对外标识全仓统一为 BailiDesk（baili-fix · strict）
- **根因**：仓库迁至 `baili-desk` 后，构建配置、打包脚本、CI 发布、自更新器、运行期标识及对外文档仍分散硬编码 `bailiwork` / `baili-desk`，`.github/workflows/cf-pages.yml` 部署 URL 仍为 `https://bailiwork.pages.dev`；`scripts/` 与 `frontend/tests/` 未纳入第 14 节品牌扫描，导致 `scripts/dev.sh` 漏留旧应用名/旧 handle/旧域名/旧邮箱，`frontend/tests/note-markdown.test.mjs` 漏留旧 handle 链接。另修复 `internal/processes/terminate.go` 中 `guardReason` 对混合大小写 `selfName`（`"BailiDesk.exe"`）未用 `strings.EqualFold` 比较的边界缺陷。
- **范围与兼容边界（选项 1）**：
  - 统一为 `BailiDesk`：`wails.json`、`Makefile`、`build/installer.iss`（并清理旧 `bailiwork.exe`、旧 `BailiWork` 启动项与防火墙规则、`MyAppName` → `百里工作台`）、`scripts/{dev,build}.{cmd,sh}` 与 `scripts/dev.ps1`、`.github/workflows/build.yml`、`cmd/BailiDesk/`、`main.go`、`internal/selfupdate/*`、`internal/cli/cli.go`（GPU 开关兼容 `BAILIDESK_ENABLE_GPU` 与 `BAILIWORK_ENABLE_GPU`）、`internal/app/{dashboard,backup,zread}.go`、`internal/config/{config.go,config.example.yaml}`、`internal/autostart/*`（启动同步与显式开关自动清理旧版 `BailiWork` / `bailiwork.desktop`）、`internal/singleinstance/*`、`internal/processes/*`、`internal/health/lock_windows.go`、`internal/backup/*` 临时前缀、`internal/favorites/fetch.go`、`internal/investledger/provider.go`、`internal/themeauto/themeauto.go`、`internal/music/{dlna/soap,netease/adapter}.go`、`frontend/package*.json`（`bailidesk-frontend`）、`manual/package*.json`（`bailidesk-manual`）、预览 mock、`about.ts`、`README*.md`、`NOTICE`、`DISCLAIMER.md`、`THIRD_PARTY_NOTICES.md`、`landing/index.html`、`manual/.vitepress/config.mts` 及 `manual/**/*.md`。
  - `.github/workflows/cf-pages.yml` 的 `url` 改为 `https://desk.bailicode.com`（保留 `--project-name=bailiwork` 以防 CF 域名失联）。
  - **保留不变（零数据迁移风险）**：`~/.bailiwork/`、`baili-desk.db`、`baili-desk.log`、`BAILI_WORK_*` 环境变量前缀、`localStorage` `bailiwork.*` 键、`frontend/src/components/baili-desk/` 与 `frontend/src/types/baili-desk.ts`、英文 UI 标题 `Baili Workbench`。
- **新增永久护栏**：
  - `scripts/check-conventions.mjs` 第 14 节扩展扫描 `.sh`/`.ps1`/`.cmd`、`scripts/` 与 `frontend/tests/`。
  - `scripts/check-conventions.mjs` 新增第 15 节：`BailiDesk` 构建/脚本/CI/自更新/运行期/文档跨文件一致性门禁，以及 `dev.cmd`/`build.cmd` 纯 ASCII+CRLF、`dev.sh`/`build.sh` LF、`dev.ps1` UTF-8 BOM 编码护栏，并校验 `cf-pages.yml` 不回退 `bailiwork.pages.dev`。
  - 回归单测：`internal/autostart/autostart_windows_test.go` 新增 `TestWindowsManagerCleansLegacyBailiWorkValue`；`internal/processes/terminate_test.go` 覆盖混合大小写 `BailiDesk.exe` 自保护判断。

### [2026-12-23] 首次引导工作台命名（3 步向导）与关于页极简去开发者化（baili-fix · strict）
- **根因**：
  1. 新用户首次引导（`OnboardingModal.vue`）缺少工作台命名步骤，后端 SQLite `settings` 表无 `workspace.name` 键，窗口标题、托盘、前端 `document.title` 与关于页固定读取默认标题。
  2. `AboutView.vue` 与 `frontend/src/i18n/locales/about.ts` 多处硬编码开发者署名与邮箱 `hi@bailicode.com`，且 `scripts/check-conventions.mjs` 第 14 节原规则强锁了 `AUTHOR_HANDLE` / `AUTHOR_EMAIL`。
- **方案与改动（方案 2：3 步向导 + 极简低调关于页）**：
  1. **3 步首次引导与名称持久化**：`OnboardingModal.vue` 拆为「1/3 命名工作台 → 2/3 欢迎与偏好 → 3/3 角色与模块」；第 1 步支持输入（占位示例「如：小李工作台」，限 32 字符）、三语随机名称按钮（连续点击不重复）、留空默认「我的工作台」（英 `My Workbench` / 日 `マイワークベンチ`）。新增 `internal/store.SettingWorkspaceName`（`workspace.name`），同步至 `GetBootstrap` / `GetAppInfo` / `GetSettings` / `SaveSettings` / `CompleteOnboarding`、窗口标题、任务栏、系统托盘菜单标题与悬浮提示（`tray.SetAppTitle`）及 `App.vue` 监听的 `document.title`；`SettingsView.vue`「模块与界面」增加随时改名与随机按钮，老用户升级未设置该键时保持原样不受影响。
  2. **关于页极简低调化**：移除 `AboutView.vue` 顶部作者名片行、所有 `hi@bailicode.com` 邮箱按钮、免责声明弹窗与页脚中的作者署名，同步清理 `about.ts` 第 1/9 条中的作者名/邮箱（侵权反馈统一指向 GitHub Issues）；官网 `desk.bailicode.com` 与仓库地址仅以低调小字文本链保留在页面页脚与声明弹窗底部。根目录 `NOTICE` / `DISCLAIMER.md` 保持 Apache-2.0 合规归属不变。
- **新增永久护栏**：
  - `scripts/check-conventions.mjs` 第 14 节：强制 `AboutView.vue` 仅维护单源 `OFFICIAL_SITE_URL` / `OFFICIAL_SITE_LABEL` / `REPO_URL` 且模板禁硬编码域名，并拦截 `AboutView.vue` 与 `about.ts` 回流 `hi@bailicode.com`、`AUTHOR_EMAIL`、`AUTHOR_NAME`、`AUTHOR_HANDLE`、`百里觅码`、`Baili Mima`。
  - 回归单测：`frontend/tests/workspace-name.test.mjs`、`frontend/tests/settings-dirty.test.mjs`、`internal/app/onboarding_test.go`、`internal/app/locale_test.go`。
- **验证环境说明**：`check-conventions.mjs`、`go vet ./...`、其余全部 Go 包单测、`vue-tsc --noEmit`、`npm test`（209/209）与 `npm run build` 均通过；本机 `%TEMP%` 执行策略拦截了 `wailsbindings.exe` 与 `app.test.exe`（`Access is denied`），`frontend/wailsjs/` 已按 Wails v2 原格式同步 3 处签名，可在无拦截环境补跑 `wails generate module` 与 `go test ./internal/app`。

### [2026-12-23] 极简专注模式告警消除与状态栏基础遥测常驻（baili-fix · strict）
- **根因**：
  1. `internal/cli/cli.go` 将 `gpu`、`processes`、`traffic` 采集服务误放入 `if mods.Enabled(modules.Tools)`，导致关闭「系统工具」并重启后底部状态栏 `CPU / 内存 / 显存 / 流量` 全部退化为 `—`。
  2. `internal/app/dashboard.go` 的 `GetDashboard()` 未按 `a.currentModules()` 过滤已禁用或待重启模块，强行采集并写入 4 条「服务未初始化」降级告警；`HomeView.vue`、`MainLayout.vue` 与 `AppStatusBar.vue` 也未同步隐藏已关闭模块对应的榜单区块、端口/GPU 瓦片及音乐壳控件。
- **方案与改动（方案 1）**：
  - `internal/cli/cli.go`：`gpu.New()`、`processes.New()`、`traffic.New()` 改为始终初始化（由 `telemetryHub` 维持轻量 `CapSummary` 采样），仅 `ports.New()` 保留在 `modules.Tools` 门控内。
  - `internal/app/dashboard.go` 与 `internal/app/app.go`：`GetDashboard()` 按模块开关跳过禁用/待重启模块的采集与降级告警；补齐 `ListListeningPorts`、`GetGpuSnapshot`、`KillGpuProcess` 的 `nil` 防护。
  - `HomeView.vue`、`dashboard.ts`、`MainLayout.vue`、`AppStatusBar.vue`：仪表盘卡片、副标题、榜单快照/指标/图表与端口/GPU 瓦片随模块开关显隐并监听 `appStore.modulesRevision`；关闭音乐模块时同步卸载 `PlayerBar`（含停播 DLNA）并隐藏仪表盘「正在播放」卡与状态栏音乐图标组；状态栏 `focus` 胶囊与 `openTraffic` 提示按对应模块显隐。
- **新增永久护栏**：
  - `scripts/check-conventions.mjs` 第 16 节：校验 `cli.go` 始终初始化 `gpu.New()`/`processes.New()`/`traffic.New()` 且不放进 `if mods.Enabled(modules.Tools)`，并校验 `GetDashboard()` 按 `TrendShift`/`Tools` 开关过滤告警。
  - Go 回归单测：`internal/app/dashboard_modules_test.go`（覆盖极简专注无告警、关闭未重启无告警、重开待重启无告警不 panic、关闭系统工具时状态栏资源仍可用）。
  - 前端回归单测：`frontend/tests/dashboard-layout.test.mjs` 新增仪表盘模块显隐、快照新鲜度门控、`MainLayout` 播放器条与 `AppStatusBar` 音乐/流量提示门控断言。
- **验证 Proof**：`./scripts/check.ps1` 全绿退出码 0（`check-conventions`、`go vet ./...`、`go test ./...` 含 `internal/app` 全部通过、`vue-tsc --noEmit`、`npm test` 与 `npm run build` 均通过）。

### [2026-12-23] 大盘主力资金流 `push2his` EOF 断连修复与新浪分页上限修正（baili-fix · strict）
- **根因**：
  1. `Service.buildBarometer` 仅单源直连 `https://push2his.eastmoney.com/api/qt/stock/fflow/daykline/get?...&secid=1.000001&secid2=0.399001`，无任何备源；该边缘节点在直连与代理下均持续异常断连（`EOF` / `missing close_notify`）。
  2. 伴随缺陷：实测 `fetchSinaStockFlow` 未传 `page=1&sort=opendate&asc=0`，导致新浪忽略 `num=20` 返回全量 4,077 条历史记录。
- **方案与改动**：
  - `internal/stockmarket/provider_quotes.go`：新增 `EastmoneyMarketFlowURL`（`data.eastmoney.com/dataapi/bkzj/getbkzj`）与 `SinaMarketFlowURL`（`MoneyFlow.ssl_bkzj_zjlrqs`）端点配置及 `parseOptionalFloat` 安全解析函数（区分盘前 `"-"`/`"--"`/`"null"` 与真实数值）。
  - `internal/stockmarket/provider_market.go`：`fetchMarketCapitalFlow` 升级为三层主备链（主源东财 `dataapi/bkzj/getbkzj?code=i:1.000001,i:0.399001` 汇总去重 + 盘前全零/`"-"` 防护 → 备源 1 `push2his` `daykline` → 备源 2 新浪 `hs_a` 历史资金流）；抽取共享 `parseSinaCapitalFlowJSON`，补齐 `page=1&sort=opendate&asc=0` 并按 `limit` 截断最新 N 条；`fetchSinaStockFlow` 同步复用。
  - `internal/stockmarket/service.go`：`buildBarometer` 动态记录实际命中来源 `mktFlowSrc`（不再硬编码 `"eastmoney-fflow"`）。
  - `internal/stockmarket/ai_research_test.go`：补齐新增两个端点的本地 stub，保持离线单测完全隔离。
- **新增永久护栏**：
  - `internal/stockmarket/provider_test.go` 新增 `TestMarketCapitalFlowDataAPIFallbackChainAndPreMarketGuard`（使用 `http.Hijacker` 真实模拟 TCP 断开 `EOF`，覆盖主源成功不触达 `push2his`、盘前 `"-"` + `EOF` 降级新浪 `hs_a`、主源 500 回退 `push2his`、`Barometer` 端到端无资金流告警，以及新浪个股分页与 `limit` 截断）。
  - `TestLiveSmoke` 收紧断言：禁现「大盘主力资金流获取失败」告警、`MarketFlows` 非空、`DeepProfile(600519)` `len(CapitalFlow) <= 20`。
- **验证 Proof**：
  - `go test -v ./internal/stockmarket` 全绿通过（含 5 个新回归子用例）。
  - `LIVE_STOCK_SMOKE=1 go test -v -run TestLiveSmoke ./internal/stockmarket` 通过：`Barometer` 返回 `flow=-300.72亿`（无资金流告警），`DeepProfile(600519)` 返回 `flows=20`（由 `4077` 恢复正常）。
  - `node scripts/check-conventions.mjs`、`go vet ./...`、除 `internal/app` 外的全部 Go 包单测、`vue-tsc --noEmit`、`npm test`（211/211）与 `npm run build` 均通过；`./scripts/check.ps1` 在 `[2/4]` 遇到本机 `%TEMP%` 执行策略拦截（`app.test.exe: Access is denied`，与 2026-12-23 上条记录注记一致），未做绕过。

### [2026-12-24] 音乐歌单封面播放图标直播修复与 Release 修复清单机制（baili-fix · strict）
- **根因**：
  1. `frontend/src/views/MusicPlaylistsView.vue` 将整个歌单卡片渲染为 `<button class="playlist-card">`，右下角封面播放图标只是装饰性 `<span class="card-play" aria-hidden="true">`，未绑定独立点击与冒泡拦截，导致点击播放图标恒触发外层 `openPlaylist(playlist)` 进入详情页。
  2. `CHANGELOG.md` 缺少固定的 `## [Unreleased]` 待发布修复累积区，`scripts/render-release-notes.mjs` 仅匹配精确版本章节，若推送新 tag 前未手工归档则会退回兜底简介，且 `scripts/check.ps1` 与 `verify.yml` 未执行 `scripts/*.test.mjs`。
- **最小改动**：
  - `frontend/src/utils/musicPlaylists.{js,d.ts}`：抽离共享纯函数 `resolvePlayAllOutcome` 统一处理 `musicPlayAll` 的失败原因、空曲目与首曲不可播提示。
  - `frontend/src/views/MusicPlaylistsView.vue` + `frontend/src/i18n/locales/music.ts`：卡片容器改为 `<div role="button" tabindex="0">`（键盘用 `@keydown.enter.self` / `@keydown.space.self.prevent`）；右下角播放图标改为独立 `<button type="button" class="card-play" @click.stop="playPlaylistDirect(playlist)">`（不绑原生 `:disabled`，改用 `:aria-disabled` 防快速连点冒泡穿透），并补齐列表态非破坏性错误提示条 `playNotice` 与扫码登录恢复按钮。
  - `CHANGELOG.md`：顶部新增常驻 `## [Unreleased]` → `### 🐛 修复与改进` 并记录本次修复；此后**每次修 Bug 都必须在 `## [Unreleased]` 下追加列表项**，发布前运行 `node scripts/render-release-notes.mjs --tag vX.Y.Z --promote` 归档（或直接打 tag 时由 CI 自动读取 `[Unreleased]` 列表生成 Release 说明）。
  - `scripts/render-release-notes.mjs`：`extractChangelogSection` 在精确版本不存在时自动回退提取非空 `## [Unreleased]`；新增 `promoteUnreleased` 与 `--promote` / `--date` 参数。
- **新增永久护栏**：
  - 回归单测：`frontend/tests/musicPlaylists.test.mjs`（修前红、修后绿）、`scripts/render-release-notes.test.mjs` 新增 4 个 `[Unreleased]` 回退与归档用例。
  - 门禁规则：`scripts/check-conventions.mjs` 第 17 节（校验 `MusicPlaylistsView.vue` 播放按钮与卡片事件解耦、`CHANGELOG.md` 顶部 `## [Unreleased]`、`render-release-notes.mjs` 支持回退与 `promoteUnreleased`、`build.yml` 渲染参数）。
  - CI 与本地门禁联动：`scripts/check.ps1` 与 `.github/workflows/verify.yml` 均新增执行 `node --test scripts/*.test.mjs`。

### [2026-12-24] TODO 长文字任务输入末字不可见修复（baili-fix · strict）
- **根因**：
  1. Chromium / Edge WebView2 单行 `<input type="text">` 横向溢出后，中文 IME 提交比拼写串更宽的汉字（如 `h`→`环`、`hj`→`环境`）时不会自动推进 `scrollLeft`（实测 `h`→`环` 少滚 `6px`，`hj`→`环境` 少滚 `15px`），导致末字被裁切或藏在框外。
  2. `TodoNode.vue` 行内加子任务输入框（`.todo-inline-input`）、双击重命名输入框（`.todo-title-input`）与 `TodoComposer.vue` 顶部快速录入框均为单行 `<input>`，双栏窄列宽约 230–300px 时不足 20 个汉字即横向溢出。
- **方案与改动（方案 1）**：
  - `frontend/src/utils/ime.{js,d.ts}`：新增 `normalizeSingleLineText`、`revealInputCaretAtEnd`、`installImeInputScrollGuard`、`syncAutoGrowTextarea`（含 `border-box` 边框补偿、`max-height` 封顶滚动与末行 `scrollTop` 同步）。
  - `frontend/src/main.ts`：启动时全局挂载 `installImeInputScrollGuard()`，在捕获阶段监听 `compositionend`（同步 + `rAF` 复查）兜底全站单行 `<input>`。
  - `frontend/src/components/todo/TodoNode.vue` 与 `TodoComposer.vue`：将 3 处任务标题输入框升级为 `<textarea rows="1">`（短内容保持原单行高度、超长自动折行、超上限纵向滚动；非 IME 组合态过滤换行并保持光标位置，`ResizeObserver` 联动重算高度并卸载清理）。
  - `CHANGELOG.md`：在 `## [Unreleased]` → `### 🐛 修复与改进` 下登记修复项。
- **新增永久护栏**：
  - 回归单测：`frontend/tests/ime.test.mjs` 新增 4 组纯函数与守护监听单测；`frontend/tests/todo-layout.test.mjs` 新增 3 处 `<textarea rows="1">` 与 `installImeInputScrollGuard()` 断言。
  - 门禁规则：`scripts/check-conventions.mjs` 第 18 节（禁止 TODO 3 处任务输入框回退为单行 `<input>`，强制 `main.ts` 挂载全局 IME 滚显护栏）。
- **验证 Proof**：
  - `check-conventions.mjs`（11 ADR、4 签到阶段、新增第 18 节）、`scripts/*.test.mjs`（10/10）、`go vet ./...`、除 `internal/app` 外的全部 Go 包单测、`vue-tsc --noEmit`、`npm test`（229/229）、`npm run build` 均全绿通过；本机 `%TEMP%` 执行策略拦截 `app.test.exe`（`Access is denied`，与前序记录一致，未做绕过）。
  - Edge Headless（`--disable-gpu`、`device_scale_factor=1.5`）模拟 CDP 中文 IME 简拼上屏（`h`→`环境吗`）实测 A–D 四场景全绿：行内加子任务（`26px`→`44px`、`cw=sw=233`、`sl=0`）、顶部快速录入条（`26px`→`46px`、`cw=sw=781`、Esc 回缩至 `26px`）、双击重命名（`cw=sw=272`、`65px`）、搜索单行 `<input>` 全局兜底（`sw-cw-sl=0`）。

### [2026-12-24] 健康提醒删除气泡确认、基础设置保存保持导航折叠、笔记复制纯 Markdown/富文本（baili-fix · strict）
- **根因**：
  1. `HealthOverviewView.vue` 编辑弹窗底部「删除任务」调用了 `ElMessageBox.confirm`，形成弹窗叠弹窗二次模态交互。
  2. `SettingsView.vue` 保存后调用 `appStore.refreshBootstrap()` → `navigation.ts` `setTree()`，后者每次无条件将 `expandedKeys` 重置为全部分组 ID。
  3. 笔记模块缺少将本地图片资源转为内嵌 `data:image/...;base64,...` 的 Go 桥接与富文本/纯 Markdown 复制能力；另 `preview-notes.ts` 的 `resolvePreviewAssets` 未匹配改写后的 `/__notes_assets/` 前缀。
- **方案与改动**：
  1. **健康提醒删除**：按用户确认方案 1，`HealthOverviewView.vue` 引入 `ElPopconfirm` 及按需样式，移除 `confirmDeleteTask` 改为 `deleteTaskConfirmed`（保留 `deletingTask` 防连点与 `confirmRestoreDefaultTasks` 不变）。
  2. **导航展开态保持**：抽离纯函数 `frontend/src/utils/navigation-expand.{js,d.ts}`（`reconcileExpandedKeys`），`navigation.ts` 仅首次启动默认展开全部分组，后续刷新保留用户展开态并裁剪已移除分组；`app.ts` `refreshBootstrap()` 显式传 `{ preserveExpanded: true }` 并保留侧栏宽度/折叠态。
  3. **笔记双格式复制（含真实图片数据）**：`internal/note/service.go` 新增 `ReadAssetDataURL`（严格复用 `validAssetName` 防路径穿越），`internal/app/notes.go` 导出 `NoteReadAssetDataURL` 并通过 `wails generate module` 同步 TS 绑定；前端新增 `frontend/src/utils/note-copy.{js,d.ts}`、`getNotesRichMarkdown` 与 `clipboard.ts` 的 `copyRichContent`/`normalizeDataUrlForRichClipboard`（`webp`/`bmp` 自动转 `png` 并清零临时 canvas，零 `fetch()`、零暗色 CSS 变量、零交互复制按钮）；`NotesView.vue` 顶栏与 `NotesSidebar.vue` 悬浮行（改为非受控 `trigger="click"` + ref map 收起，修复实测捕捉到的双击关闭竞态）均提供「复制纯 Markdown」与「复制富文本（含图片）」，并补齐三语词典。
- **新增永久护栏**：
  - 回归单测：`internal/note/service_test.go`（`TestReadAssetDataURL`）、`frontend/tests/health-layout.test.mjs`、`frontend/tests/navigation-expand.test.mjs`、`frontend/tests/note-copy.test.mjs`。
  - 门禁规则：`scripts/check-conventions.mjs` 第 19 节（校验 `<el-popconfirm>` 删除、导航 `reconcileExpandedKeys` + `preserveExpanded: true`、`ReadAssetDataURL` 校验、双入口复制与禁 `fetch()`）。
- **验证 Proof**：
  - `check-conventions.mjs`（11 ADR、4 签到阶段、含第 19 节）、`scripts/*.test.mjs`（10/10）、`go vet ./...`、`go test ./internal/note ./internal/health`、`vue-tsc --noEmit`、`npm test`（240/240）、`npm run build` 均全绿通过；`go test ./internal/app` 在本机仍被 `%TEMP%` 执行策略拦截（`app.test.exe: Access is denied`，与前序记录一致，未做绕过）。
  - 无头 Edge（Playwright，`device_scale_factor=1.5`）端到端实测并截图留证（存会话产物 `scratch/` 目录，未污染仓库）：① `fix1-health-popconfirm.png`（气泡确认可见、`ElMessageBox=0`、确认后弹窗关闭且任务移除）；② `fix2-settings-nav-collapsed.png`（保存成功提示且左侧导航 `aria-expanded="true"` 前后均为 `0`）；③ `fix3-notes-copy-menu.png`（顶栏复制菜单 + 示例配图 240×80 PNG 渲染正常，纯 Markdown `len=782`、富文本 `html_len=8824` 含 `data:image/png;base64,` 且无 `assets/` / `/__notes_assets/` / `notion-code__copy` / `var(--`）；④ `fix3b-notes-sidebar-copy-menu.png`（侧栏悬浮复制不切换当前笔记）。

### [2026-12-25] 插单变更：T8 本地只读 Agent Bridge（Streamable HTTP MCP、REST API 与双模 Skill）
- **决策与取舍**：
  - **进程内置回环服务（零额外 CLI）**：仅用 Go 标准库实现 `internal/agentbridge`，监听 `127.0.0.1` 提供 `POST /mcp`（协议 `2025-03-26`，兼容 `2024-11-05`）、18 个 `GET /api/v1/*` 只读端点、`/health`、`/.well-known/bailidesk`、`/openapi.json` 与 100% 离线自包含 `/docs`（零外网 CDN）。
  - **固定端口锁定策略**：默认 `23618`；首次启动自动落钉 `portPinned: true`（被占则探测 `23619..23699` / `:0` 并写库）；已锁定后遇到冲突绝不静默漂移或覆盖配置，通过 `internal/ports` 报告占用进程并由用户在设置页选择重试原端口或分配并固定新端口。
  - **安全硬隔离与双模 Skill**：`invest` 默认关闭，所有接口受 `appModules && bridgeExpose`（ADR-0009）双重门控；`secrets` 表永久硬隔离；可选 Bearer Token（AES-GCM 存 `secrets` 主键 `agentbridge.token`，`subtle.ConstantTimeCompare` 校验）；`skills/embed.go` 内嵌 `SKILL.md` 与纯标准库 `bailidesk_query.py`（优先 MCP → REST → 离线 `mode=ro` SQLite 兜底，`401` 严禁绕过），支持 7 个默认 Agent 目录（含 `.workbuddy/skills` 与 `.workbuddy-ai/skills`）及自定义目录真实状态探测安装。
  - **说明**：合入 `main` 时 `docs/` 已由 `12f63bd` 整体删除，故本决策记录直接归档于 `.baili/DECISIONS.md` 而不再恢复 `docs/adr/0012-*`；`internal/app/agent_bridge.go` 同步采用 `main` 引入的线程安全 `a.wailsCtx()`。

### [2026-12-25] 阶段 1（P0）内存与待机 CPU 根因治理：NVML 子进程隔离（A1）+ 跨源渲染进程回收（B1）+ 首屏闭包瘦身（baili-fix · strict）
- **根因**：
  1. **Go 宿主冷启 `49→54 MB` 中 `nvml.dll` 占 `~22.1 MB`**：`Devices()`、`dashboardGPU(NeedSensors: true)` 与 `Message()` → `c.nv.available()` 三处均在冷启触发 `nvmlInit_v2()`；且本机实测证明 `nvmlShutdown()` + `FreeLibrary()` 在主进程内释放 **`0.00 MB`**。另 `GetDashboard()` 为取 PID 误触发全量进程枚举，`store.go` 设 `cache_size(-4000)` 且 `ShrinkMemory()` 仅缩单连接。
  2. **冷启 Renderer `88.6 MB`（加载 `2.32 MB` JS/CSS = 全站 59.9%）**：`HomeView.vue` `<EChart lazy />` 为假懒加载（实测净耗 `9.6 MB PrivWS / 14 MB Commit`）；`lunar-javascript`（`299.3 KB`）通过 `HomeView.vue` 动态导入与 `countdown-format.ts` → `countdown-rules.js` 隐藏静态链双路进首屏；`api/{ainews,countdown,health}.ts` 仅 4 处 `createFrom()` 运行时导入 8,537 行 / `124.7 KB` `wailsjs/go/models.ts`；壳组件 `CommandPalette`/`HealthLockOverlay`/`MusicQueuePanel` 急切挂载。
  3. **36 页关闭回仪表盘仍占 `300+ MB`**：单渲染进程 PartitionAlloc 高水位（`132.6 MB`）+ ES Module/JIT（`9.7 MB`）+ 39 张样式表不会因组件 unmount 释放；`58b886d` 门控拦截了前台 Go GC 与所有回收。
  4. **待机 CPU `2.2%`（32.2% 单核）**：`HomeView.vue` `.live-dot`、`TodoFocusCard.vue`、`StockMarketView.vue` 存在 60 FPS 无限 CSS 呼吸动画，叠加 1 Hz `health:tick` 持续触发 `--disable-gpu-compositing` / WARP 软件光栅重绘。
- **方案与改动（共识：`1 + A1 + B1`）**：
  - **A1 NVML 子进程隔离**：`internal/cli/cli.go` 在 `MarkStartup()` / `singleinstance.Acquire()` 前直通 `_nvml-sensor` → `gpu.RunNVMLSensorWorker()`；`internal/gpu/nvml_worker_windows.go` 托管按需隐藏子进程（空闲 30s / 关页 / 自看门狗 35s 自动退出由 OS 100% 回收 22 MB）；`collect_windows.go` `Devices()` 仅读注册表、`Message()` 禁止探测 NVML、`dashboardGPU()` 传 `NeedSensors: false`。
  - **Go 杂项回收**：`internal/app/dashboard.go` 用 `lunar-go` 返回 `LunarDateZh` 并使 `GetDashboard()` 仅读 `LastSnapshot()`；`store.go` 调低 `cache_size(-1000)` 并在 `ShrinkMemory()` 排空空闲连接；`memory.go` 解耦轻量 Go GC（`<2ms`）与后台工作集裁剪，补齐 `ReleaseSensors()`、`ports.ClearCache()`、`dashTrendCache` 清理与空闲 `musicStreamProxy` 关闭。
  - **B1 跨源 Renderer 回收（Windows 专属）**：新增 `internal/app/webview_recycle.go`（`127.0.0.1:0` 随机令牌 + `CSP: default-src 'none'; style-src 'unsafe-inline'` + 主题白名单背景色 + `WakeWebView` 待办队列 + 健康锁屏穿透唤醒 + `safeEmit`）；前端新增 `utils/memory-recycle.{js,d.ts}`，在 `tabs.ts` 与 `ViewContainer.vue` 严格执行 4 项安全守卫（无未保存笔记草稿、无脏页、无播音、无锁屏）；`todo-focus.ts` 将 `asked` 持久化到 `sessionStorage`；`health.go` 空闲期将 `health:tick` 节流至 5s（锁屏/健康页/最后 60s 保持 1s）。
  - **前端瘦身与去动画**：`HomeView.vue` 外层 `IntersectionObserver` 真门控 `<EChart>` + 消费 `lunarDateZh`；拆出零依赖 `lunar-names.{js,d.ts}` 切断 `countdown-format.ts` 静态链；`api/{ainews,countdown,health}.ts` 改为 `import type` 彻底移除 `124.7 KB` `models.ts`；异步按需挂载 `CommandPalette` / `HealthLockOverlay` / `MusicQueuePanel`；移除 3 处常驻无限 CSS 呼吸动画；`StockMarketView` 子标签异步拆分 + 全部 17 处 `<EChart>` 补 `lazy`；`health-sound.ts` 2.5s 自动关闭 `AudioContext`；`musicPlayer.ts` 暂停 60s 自动卸载 `<audio>` 并改为 `shallowRef<Set>`；清理 `notes-markdown`/`musicAccent` 单例与 `HealthSettingsView` 定时器。
- **新增永久护栏**：
  - 门禁规则：`scripts/check-conventions.mjs` **第 22 节**（Go NVML/Dashboard 契约、前端 `import type` / `lunar-names` / `IntersectionObserver` / 禁无限 `.live-dot` 动画 / `AudioContext.close()` / 壳组件懒加载，以及 **生产构建产物冷启闭包门禁**：`internal/web/dist/index.html` + `HomeView` 静态导入图禁止出现 `echarts-*`/`lunar-*`/`models-*`）。
  - 回归单测：`internal/gpu/nvml_worker_test.go`、`internal/app/dashboard_test.go`、`internal/app/webview_recycle_test.go`、`frontend/tests/memory-recycle.test.mjs`。

### [2026-12-28] 首次启动左侧导航栏默认收起（baili-fix · strict）
- **根因**：首启默认折叠态分散硬编码在四处且均为 `false`（展开）：`internal/config/config.go` `Default().UI.SidebarCollapsed`、`internal/config/config.example.yaml` `ui.sidebarCollapsed`（首次安装写入 `~/.bailidesk/config.yaml` 并被 `GetBootstrap` 返回）、`frontend/src/stores/app.ts` `readSavedCollapsed() ?? false` 与 `frontend/src/api/preview.ts` `PREVIEW_BOOTSTRAP.preferences.sidebarCollapsed`。首次打开无 `localStorage.wb-sidebar-collapsed` 记忆时，四处默认值一致使侧栏展开为 200px。
- **方案与改动（共识：仅改首启默认，保留用户记忆）**：
  - 四处默认值统一改为 `true`（56px 图标轨）；抽离共享纯函数 `frontend/src/utils/sidebar-default.{js,d.ts}`（`DEFAULT_SIDEBAR_COLLAPSED`、`SIDEBAR_COLLAPSED_KEY`、`readSavedCollapsed`、`resolveSidebarCollapsed`），`app.ts` 全量委托，用户手动展开/收起仍以 `localStorage` `'0'/'1'` 为准，老用户既有 `config.yaml` 显式 `false` 不受影响。
  - `CHANGELOG.md` `[Unreleased] → ### 🐛 修复与改进` 登记本次改动。
- **新增永久护栏**：
  - 门禁规则：`scripts/check-conventions.mjs` 第 23 节，跨语言锁定 Go 内置默认、内嵌 `config.example.yaml`、前端 `sidebar-default.js`、`app.ts` 委托与 `preview.ts` 五处一致性，防止任一端回退到首启展开。
  - 回归单测：`internal/config/config_test.go` `TestFirstLaunchSidebarCollapsedByDefault`（首启默认 true + 内嵌模板 true + 老用户显式 false 保留）与 `frontend/tests/sidebar-default.test.mjs`（首启收起、用户记忆优先、存储异常回退、store/preview 契约）。
- **验证 Proof**：`check-conventions.mjs`、`scripts/*.test.mjs`（10/10）、`go vet ./...`、`go test ./internal/config`、`vue-tsc --noEmit`、`npm test`（256/256）、`npm run build` 全绿；无头 Chromium 端到端实测并截图留证（存系统临时目录，未污染仓库）：首启侧栏 `56px` 且未写偏好 → 手动展开 `200px`（`0`）刷新保持 `200px` → 手动收起（`1`）刷新保持 `56px`，0 页面报错。
