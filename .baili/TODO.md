# 开发任务看板（纵向切片）

> 状态图例：`[ ]` 待做 · `[~]` 进行中 · `[x]` 已完成（已附 Proof）· `[!]` 阻塞需人工
> 类型图例：`自动`（可由 `/baili-dodo` 连续推进）· `需确认`（必须停下来让人类拍板）

| ID | 状态 | 任务（端到端切片） | 类型 | 来源 | 依赖 | 验收 Proof 标准 |
| :--- | :---: | :--- | :---: | :---: | :---: | :--- |
| T1 | `[x]` | 模块路径与仓库地址全量迁移：`go.mod`、`.go` import、`ldflags`、`check-conventions.mjs`、`internal/selfupdate`、`links.ts`、`installer.iss`、`README*.md`、`manual/`、`landing/` 与法律说明迁至 `github.com/bailicode/bailidesk`（保留原版权归属声明） | 自动 | 插单 | 无 | 全仓零旧仓库路径引用；`go vet ./...`、`go test ./...`、`node scripts/check-conventions.mjs` 全绿 |
| T2 | `[x]` | 根目录脚本收口到 `scripts/`：移动 `dev.cmd`、`build.cmd`、`dev.ps1` 并修正上溯路径与纯 ASCII+CRLF 编码，更新 `README*.md` | 自动 | 插单 | T1 | 根目录无 `.cmd`/`.ps1`；从 `scripts/` 执行 `dev.cmd build` 成功并验证 `bailiwork.exe version` 注入真实版本/时间戳 |
| T3 | `[x]` | 极简源码档清理、`.gitignore` 补全与全量门禁终验：移动 `GLOSSARY.md` 至 `docs/GLOSSARY.md`、忽略 `.baili/` 与 `build/Output/`、移除 `docs/design/`、`scripts/capture-manual-screenshots.py`、`AGENTS.md`、`configs/`、同步精简 `check-conventions.mjs`、清理旧构建产物 | 自动 | 插单 | T2 | `./scripts/check.ps1` 与 `manual` 构建全绿；根目录保持整洁（14 文件 + 9 目录 Git 可见） |
| T4 | `[x]` | 侧边栏左下角腾空 & 主题入口收口：移除 `AppSidebar.vue` 底部语言/主题切换条（精简 `LanguageSwitcher.vue`），新增状态栏紧凑 `ThemeSwitcher.vue` 紧挨语言图标，并在 `SettingsView.vue`「基础设置」补齐「界面主题」卡片与三语 i18n | 自动 | 插单 | 无 | `./scripts/check.ps1` 全绿；浏览器预览验证侧边栏展开/折叠态左下角腾空、状态栏主题弹窗与设置页切换即时生效 |
| T5 | `[x]` | TODO 任务列表子任务树可收缩/展开：为有子任务的节点（一级及多级父任务，兼容双栏主区/沉淀栏/单栏/平铺/归档且不干扰看板紧凑卡）增加左侧折叠箭头与收起态子项数提示；支持 `localStorage` 记忆、列表头部一键「全部收起/全部展开」，以及加子任务、搜索命中子孙、拖入成为子任务时自动展开；同步三语 i18n 与规则单测 | 自动 | 插单 | 无 | `./scripts/check.ps1` 全绿；新增 `todo-collapse.test.mjs` 通过；浏览器实测单节点收缩/展开、刷新记忆、搜索自动展开、工具条一键全收/全展及看板卡片零干扰全部通过 |
| T6 | `[x]` | 添加子任务时父任务按子任务添加时间上浮排序：新增子任务（含多级嵌套）时，后端 `internal/todo/service.go` 与 `preview-todo.ts` 沿祖先链刷新父级排序权重（兼容手动拖拽 `Reorder` 后的高基准 `order_no`），前端 `api/todo.ts` 建树在默认/创建时间排序下按最新子任务添加时间让父任务上浮，子任务自身排序规则维持不变；补齐 Go 与前端单测 | 自动 | 插单 | 无 | `./scripts/check.ps1` 全绿；Go `TestAddSubtaskBumpsAncestorOrderNo` 与前端 `todo-sort.test.mjs` 全过；浏览器实测收起态加子任务后自动展开且父任务立即上浮至列表首位 |
| T7 | `[x]` | 新用户首次引导向导与 5 档角色模块预设：后端 `store` 新增 `onboarding.completed` 键、`Bootstrap` 下发 `needsOnboarding`（仅全新无数据安装触发，老用户升级静默跳过）并新增 `CompleteOnboarding` 导出方法（同步跑 `wails generate module`）；前端懒加载 2 步引导弹窗（① 欢迎亮点 + 顺手切换语言/主题 → ② 5 档角色预设 + 8 模块微调，遵守 `ADR-0009` 与 `destroy-on-close` 内存门禁）；「基础设置→模块管理」补充角色快捷套用与重开引导入口；同步三语 i18n、预览兜底与 Go/前端单测 | 自动 | 插单 | 无 | `./scripts/check.ps1` 全绿；Go `TestOnboarding*` 与前端 `module-presets.test.mjs` 全过；`wails generate module` 仅更新 `App.d.ts`/`App.js`/`models.ts`；浏览器实测 2 步引导、5 档切换、`普通用户`(4/8) 即时过滤导航及设置页重开引导（修复 `SettingsView.vue` TDZ 报错后复测零报错）全部通过 |
| T8 | `[x]` | 内置只读 MCP / REST 桥接服务（`internal/agentbridge`）与双模 `bailidesk` Skill（`skills/`）：零新增第三方依赖，仅监听 `127.0.0.1:23618`（首次自动落钉、锁定后冲突不静默漂移），暴露 Streamable HTTP MCP、18 个只读 REST 端点、OpenAPI 3.1 与 100% 离线 `/docs`；Skill 优先 MCP → 本地 REST → 离线只读 SQLite `mode=ro` 兜底（硬隔离 `secrets`、`401` 防绕过）；设置页新增「MCP / AI 接入」分组（自然语言一键安装 Prompt、HTTP JSON/CLI/Stdio 片段、7 个默认 Agent 目录含 WorkBuddy/WorkBuddy AI 与自定义目录探测安装） | 自动 | 插单 | 无 | `go vet ./...`、除 `internal/app` 外的全量 Go 单测、`internal/app` 测试编译、`python scripts/test-bailidesk-skill.py`（11/11）、`scripts/*.test.mjs`、前端 `typecheck` / `test` / `build` 全通过 |

## 变更说明
- 本看板由 `/baili-scan` 摸底时初始化为空看板；后续通过 `/baili-add <需求>` 追加纵向切片任务（`来源` 填 `插单`），保留原有编号不重排。
- [2026-12-22] 阶段收尾（`/baili-done`）：T1–T4 全部 `[x]` 验收通过，本阶段 0 遗留项。
- [2026-12-22] 阶段收尾（`/baili-done`）：T1–T7 全部 `[x]` 验收通过，连同 Linux/macOS 启动构建脚本、两轮极致内存优化与全仓品牌/关于页统一一并收尾，本阶段 0 遗留项。
