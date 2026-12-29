# 参与贡献（Contributing Guide）

感谢你关注并愿意为 **百里工作台（BailiDesk）** 贡献代码、文档或改进建议。为了保证仓库整洁、架构稳定以及跨平台质量，请在提交前阅读本指南。

> 发现安全漏洞？**请勿提交公开 Issue 或 PR**，请按 [安全策略（SECURITY.md）](./.github/SECURITY.md) 私下报告。

---

## 一、基本原则

1. **先讨论，后写代码（新增功能必做）**
   - 提交新功能或较大改动前，请先创建 [Feature Request Issue](https://github.com/bailicode/baili-desk/issues/new?template=feature_request.yml)，说明要解决的问题和大致方案，待维护者确认符合项目方向后再动手。
   - 纯 Bug 修复、拼写修正或小型文档改进可直接提 PR，但在 PR 中仍需写清原因与复现方式。
2. **小而聚焦（单一职责）**
   - 一个 PR 只做一件事。请勿把新功能、重构、顺手格式化、无关 Bug 修复混在同一个 PR 中。
   - 建议单个 PR 改动控制在 **300–500 行** 以内；较大的功能请拆分为多个可独立审核、可独立通过测试的 PR。
3. **不乱改无关内容**
   - 未经确认，请勿修改与本次任务无关的源码或文档；
   - 请勿无故升级无关依赖（改动 `go.mod`、`go.sum`、`frontend/package.json`、`frontend/package-lock.json` 须在 PR 中说明理由）；
   - 请勿手动修改版本号（统一以 `frontend/package.json` 为唯一来源，由维护者在发布前通过 `node scripts/sync-version.mjs` 同步）；
   - 请勿删除、放宽或绕过 [scripts/check-conventions.mjs](./scripts/check-conventions.mjs) 与已有测试断言（只能补充新用例，不得替换旧断言）。

---

## 二、项目边界（明确不做什么）

为保持产品定位清晰，以下方向的 PR 默认**不会被合入**：

- 不引入云端账号体系、云端同步或自建中转后端，个人数据始终只存本机 `~/.bailidesk/`；
- 不随包托管 Node.js 等额外运行时服务；
- 不引入 CGO 或重型原生数据库依赖（持久化统一使用纯 Go `modernc.org/sqlite`）；
- 不提供音频离线下载、绕过版权 / VIP 限制或破坏第三方服务条款的功能；
- 不托管、镜像或二次分发第三方原始数据；
- 不将 AI 投研内容或健康提醒包装成投资建议或医疗建议。

---

## 三、开发环境准备

- **Go**：`1.26.12`（见 `go.mod`）
- **Node.js**：`22`（与 CI 一致，前端仅使用 `npm` 与 `frontend/package-lock.json`）
- **Wails CLI**：`v2.17.3`（需与 `go.mod` 严格同版本）
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.3
  ```
- **平台系统依赖**：详见 [README.md](./README.md) 中的「开发者指南 → 前置依赖」。

本地常用开发命令：

```bash
# 桌面热重载开发（Windows: scripts\dev.cmd；macOS/Linux: ./scripts/dev.sh）
wails dev

# 仅前端预览（自动启用 preview-*.ts mock 数据）
cd frontend && npm ci && npm run dev
```

---

## 四、技术与仓库红线

所有 PR 均须遵守以下约束，其中绝大多数已由 CI 与 [scripts/check-conventions.mjs](./scripts/check-conventions.mjs) 自动拦截：

### 1. 数据与隐私安全
- 业务数据统一使用共享纯 Go SQLite 工作台库（`~/.bailidesk/baili-desk.db`），**严禁**设置 `SetMaxOpenConns(1)`（会引发自死锁）。
- 敏感凭证须加密存储在 `secrets` 表中，严禁写入明文日志或界面调试输出。
- **严禁提交**任何本机数据或敏感文件：`*.db`、`config.yaml`、`cookie.json`、API Key、带个人隐私的截图。

### 2. Go / Wails 与前端契约
- 新增或修改 `internal/app/` 中 `*App` 的导出方法后，**必须**运行 `wails generate module` 并一并提交更新后的 `frontend/wailsjs/`。
- 前端一律通过 `frontend/src/api/*.ts` 调用 Wails 绑定，**禁止**使用 `fetch` 直连本地服务。
- 修改模块 ID、健康预设、打卡规则等跨语言常量时，Go 与 JS/TS 两侧必须保持同步。
- 倒计时模块（`internal/countdown`）须保持与 TODO / 修行 / 打卡零耦合。

### 3. 前端性能、界面与多语言
- 新增页面须在 `frontend/src/views/registry.ts` 中使用 `defineAsyncComponent` 懒加载。
- 按需引入 Element Plus 组件与图标，**禁止**全量导入 Element Plus、引入外部 Google Fonts、或在 `index.css` 中使用 `backdrop-filter: blur()`。
- `<el-dialog>` / `<el-drawer>` 须配置 `destroy-on-close`，图表组件与重型视图切走/卸载时须释放资源，避免抬高常驻内存。
- 新增用户可见文案须同时补齐 **简体中文（`zh-CN`）、英文（`en`）、日文（`ja`）** 三语词典（位于 `frontend/src/i18n/locales/`）。
- 左侧导航菜单标签长度不得超过 4 个汉字（等效宽度 ≤ 8）。

### 4. 测试、脚本编码与变更记录
- 新功能或 Bug 修复须补充对应的单元测试（Go `*_test.go` 或前端 `frontend/tests/*.test.mjs`）。
- 面向用户的修复或功能新增，请在 [CHANGELOG.md](./CHANGELOG.md) 顶部的 `## [Unreleased]` 下追加简洁条目。
- 脚本编码约定：`scripts/*.cmd` 保持纯 ASCII + CRLF，`scripts/*.sh` 保持 LF，`scripts/*.ps1` 保持 UTF-8 with BOM。

---

## 五、提交前本地自检

在发起 PR 前，请确保本地全量门禁通过：

**Windows（PowerShell 一键自检）：**
```powershell
./scripts/check.ps1
```

**macOS / Linux 或手动分步执行：**
```bash
# 1. 前端依赖、构建（生成 internal/web/dist 供 go:embed 使用）、类型检查与单测
cd frontend
npm ci
npm run build
npm run typecheck
npm test
cd ..

# 2. Go 静态检查与单元测试
go vet ./...
go test ./...

# 3. 仓库规范门禁与脚本单测
node scripts/check-conventions.mjs
node --test scripts/*.test.mjs
```

如改动了 `manual/` 文档，请额外执行：
```bash
cd manual && npm ci && npm run build
```

---

## 六、分支、Commit 与 PR 规范

1. **工作流**：Fork 本仓库 → 从 `main` 切出新分支（如 `feat/xxx`、`fix/xxx`、`docs/xxx`）→ 推送到你的 Fork → 向 `main` 发起 PR。
2. **PR 标题（强制遵循 Conventional Commits，合并默认使用 Squash and merge）**：
   - 格式：`<type>(<scope>): <简短说明>`（`scope` 可选；破坏性变更可加 `!`）
   - 允许的 `type`：`feat`、`fix`、`docs`、`style`、`refactor`、`perf`、`test`、`build`、`ci`、`chore`、`revert`
   - 示例：
     - `feat(notes): 支持导出单篇笔记为 HTML`
     - `fix(todo): 修复长标题输入末字不可见`
     - `docs: 补充 Linux Wayland 启动说明`
3. **PR 描述与自检清单**：请完整填写 PR 模板；涉及界面改动请附修改前/后截图或录屏。
4. **AI 辅助贡献说明**：欢迎合理使用 AI 工具提效，但请你在 PR 中如实勾选/说明是否使用了 AI 辅助，并确保**完全理解改动内容且已亲自运行验证**。未经验证的大段 AI 生成代码可能会被直接退回或关闭。

---

## 七、Review 与合并说明

- 所有外部 PR 均需通过 CI（`verify`、`pr-title`）以及维护者（`@bailicode`）Review 后方可合并。
- 涉及核心存储、启动装配、安全、CI 工作流、门禁脚本与依赖清单的改动会重点审查。
- 若 Review 中提出修改意见，请在同一分支继续追加提交；所有讨论解决且检查全绿后会以 **Squash and merge** 方式合入 `main`。
