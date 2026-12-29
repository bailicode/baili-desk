## 关联 Issue

Closes #<!-- 若无关联 Issue（如小修复/文档），请写「无」并简要说明背景 -->

## 改动类型

- [ ] `feat`：新功能（**须已先开 Issue 对齐方向**）
- [ ] `fix`：Bug 修复
- [ ] `perf`：内存 / 性能 / 启动优化
- [ ] `refactor`：重构（不改变外部行为）
- [ ] `docs`：文档 / 手册
- [ ] `test`：补充或修复测试
- [ ] `chore` / `build` / `ci`：构建、依赖或工作流调整

## 改动说明

<!-- 请用几句话说明：改了什么、为什么这样改、是否影响现有行为或数据 -->

## 影响范围与风险

- 涉及模块 / 目录：
- 是否修改 SQLite 表结构或配置格式：`否` / `是（请说明迁移与兼容性）`
- 是否修改 `go.mod` / `frontend/package.json` 依赖：`否` / `是（请说明原因）`

## 界面截图 / 录屏（如涉及 UI 改动）

<!-- 修改前 / 修改后截图；纯后端或文档改动可留空 -->

## 提交前自检清单

- [ ] 本 PR 聚焦单一主题，未夹带无关重构、格式化或文件改动
- [ ] 已确认符合 [CONTRIBUTING.md](https://github.com/bailicode/baili-desk/blob/main/CONTRIBUTING.md) 的项目边界与红线（无云端依赖、无 CGO、无敏感文件/真实数据）
- [ ] 若改动了 `*App` 导出方法，已运行 `wails generate module` 并提交 `frontend/wailsjs/`
- [ ] 若新增用户可见文案，已补齐 `zh-CN` / `en` / `ja` 三语词典
- [ ] 若涉及前端弹窗 / 视图 / 图表，已遵循懒加载、`destroy-on-close` 与资源释放要求
- [ ] 已补充或更新对应单元测试（未删除或替换原有断言）
- [ ] 已在 `CHANGELOG.md` 的 `## [Unreleased]` 下追加条目（如对用户可见）
- [ ] 已在本地通过全量自检：`./scripts/check.ps1`（或 `npm run build/typecheck/test` + `go vet/test` + `check-conventions.mjs` + `node --test scripts/*.test.mjs`）

## AI 辅助与自测声明

- [ ] 本次改动**未使用** AI 辅助生成 / **已使用** AI 辅助生成（请保留或注明使用范围）：
- [ ] 我已通读并理解本 PR 的全部 diff，并已在本地亲自验证过实际效果
