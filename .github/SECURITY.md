# 安全策略（Security Policy）

[简体中文](#安全策略) | [English](#security-policy)

---

## 安全策略

感谢你关注 **百里工作台（BailiDesk）** 的安全性。我们非常重视负责任的安全披露，并致力于及时评估与修复安全问题。

### 支持版本

| 版本 | 支持状态 |
| :--- | :--- |
| `main` 分支 | ✅ 支持 |
| 最新发布版（GitHub Releases 最新 `v0.1.x` 预览版 / 正式版标签） | ✅ 支持 |
| 更早的历史标签 | ❌ 不再支持 |
| 非官方 Fork 或第三方二次打包产物 | ❌ 不再支持 |

### 报告安全漏洞

**请勿通过公开 Issue 或 Pull Request 报告安全漏洞。**

- **首选渠道（私密报告）**：前往本仓库 **Security → Advisories → Report a vulnerability**（[提交私密漏洞报告](https://github.com/bailicode/baili-desk/security/advisories/new)）。
- **备用渠道（邮件）**：发送至 <hi@bailicode.com>，邮件标题请以 `[Security] BailiDesk - <简要说明>` 开头。

为了加快排查，请尽量提供以下信息：

- 受影响的版本号 / Git 标签或 Commit；
- 操作系统与架构（Windows / macOS / Linux，x64 / ARM64）；
- 复现步骤或最小 PoC；
- 可能的影响范围与利用前提；
- 如有修复建议或补丁思路，欢迎一并附上。

### 响应与披露流程

- **确认收到**：收到报告后 **3 个工作日内** 确认受理；
- **评估与排期**：**7 个工作日内** 完成初步分诊并同步影响评估与修复计划；
- **修复目标**：对于确认的高危/严重漏洞，目标在 **30 天内** 发布修复版本或提供明确时间表；
- **协调披露**：修复发布后与报告者协商公开披露时间（默认最长 **90 天** 保护期），如报告者愿意可公开致谢；
- **关闭说明**：不在范围内或重复的报告，我们会说明原因后关闭。

### 安全模型与适用范围

BailiDesk 采用 **本地优先（Local-first）** 架构：

- 个人数据（待办、笔记、投资记录、配置、数据库等）默认仅保存在本机 `~/.bailidesk/`（Windows 为 `%USERPROFILE%\.bailidesk\`），不设自有云端后端，不进行遥测追踪；
- 仓库已启用自动化安全检测：CodeQL（`go` 与 `javascript-typescript`）、`govulncheck`、Secret Scanning + Push Protection 以及 Dependabot 依赖更新。

**纳入范围（In Scope）**：

- Wails Go ↔ WebView 桥接安全问题、XSS、任意命令或代码执行；
- 路径穿越或任意文件读写（例如热备份/恢复、笔记图片归档、自动更新归档解压）；
- 用户凭证或密钥泄露（如自定义 AI API Key、登录 Cookie）至日志、非预期外联地址或界面；
- 本地网络服务暴露风险（如音乐流代理、DLNA 投屏、监听端口绑定或 SSRF）；
- 自动更新完整性校验 / `SHA256SUMS.txt` 校验绕过。

**不在范围（Out of Scope）**：

- 需要攻击者已具备本机操作系统账户权限或物理接触 `~/.bailidesk/` 目录的场景；
- 上游第三方服务 / API 或第三方依赖库自身的漏洞（请直接向上游报告；若该问题对 BailiDesk 存在明确可利用影响，仍欢迎私下反馈或提交依赖升级 PR）；
- 未签名 Windows 安装包或 ad-hoc 签名 macOS 应用（需 `xattr -cr`）引发的正常系统安全提示；
- 用户主动启用的系统级功能预期行为（如健康管理严格模式的 `WH_KEYBOARD_LL` 全局键锁、用户手动结束进程）。

### 官方安装包校验

请仅从官方 [GitHub Releases](https://github.com/bailicode/baili-desk/releases) 下载安装包，并使用同版本附带的 `SHA256SUMS.txt` 校验文件完整性：

- **Linux**：`sha256sum -c SHA256SUMS.txt`
- **macOS**：`shasum -a 256 -c SHA256SUMS.txt`
- **Windows (PowerShell)**：`Get-FileHash <文件名> -Algorithm SHA256`

相关链接：[产品官网](https://desk.bailicode.com) · [在线使用手册](https://desk-docs.bailicode.com) · [免责声明](../DISCLAIMER.md)

---

## Security Policy

Thank you for helping keep **BailiDesk (百里工作台)** secure. We value responsible disclosure and commit to evaluating and addressing valid security reports promptly.

### Supported Versions

| Version | Supported |
| :--- | :--- |
| `main` branch | ✅ Supported |
| Latest official release (latest `v0.1.x` preview / stable tag on GitHub Releases) | ✅ Supported |
| Older release tags | ❌ Not supported |
| Unofficial forks or third-party builds | ❌ Not supported |

### Reporting a Vulnerability

**Please do NOT report security vulnerabilities through public GitHub Issues or Pull Requests.**

- **Primary (private report)**: Go to **Security → Advisories → Report a vulnerability** ([submit a private advisory](https://github.com/bailicode/baili-desk/security/advisories/new)).
- **Fallback (email)**: Send an email to <hi@bailicode.com> with the subject prefix `[Security] BailiDesk - <brief summary>`.

Please include, where possible:

- Affected version, tag, or commit hash;
- OS and architecture (Windows / macOS / Linux, x64 / ARM64);
- Reproduction steps or a minimal PoC;
- Impact assessment and prerequisites;
- Any suggested fix or mitigation.

### Response & Disclosure Timeline

- **Acknowledgement**: Within **3 business days**;
- **Triage & plan**: Within **7 business days** for initial assessment and remediation plan;
- **Fix target**: Within **30 days** for confirmed high/critical vulnerabilities (or an agreed timeline);
- **Coordinated disclosure**: Coordinated after a patch ships (default **90-day** maximum embargo; reporter credit available upon request);
- **Closed reports**: Out-of-scope or duplicate reports will be closed with an explanation.

### Security Architecture & Scope

BailiDesk is **local-first**:

- Personal data stays strictly on the local machine under `~/.bailidesk/` (`%USERPROFILE%\.bailidesk\` on Windows). There is no central cloud backend or telemetry tracking.
- Automated security checks include CodeQL (`go` and `javascript-typescript`), `govulncheck`, Secret Scanning with Push Protection, and Dependabot.

**In Scope**:

- Wails Go ↔ WebView bridge issues, XSS, or command/code execution;
- Path traversal or arbitrary file read/write (e.g., backup/restore, note image storage, self-updater archive extraction);
- Leakage of user credentials or API keys (AI keys, login cookies) into logs, unexpected endpoints, or UI;
- Local network exposure (e.g., music stream proxy, DLNA casting, listening port binding, or SSRF);
- Self-updater integrity or `SHA256SUMS.txt` verification bypass.

**Out of Scope**:

- Attacks requiring pre-existing local OS user access or physical access to `~/.bailidesk/`;
- Vulnerabilities solely in upstream third-party services/APIs or third-party dependencies (please report upstream; reports or dependency-bump PRs demonstrating concrete impact in BailiDesk are still welcome);
- Expected OS security prompts on unsigned Windows binaries or ad-hoc signed macOS builds (`xattr -cr`);
- Expected behavior of user-enabled system features (forced-rest strict mode `WH_KEYBOARD_LL` keyboard hook, user-initiated process termination).

### Verifying Official Releases

Download binaries only from [GitHub Releases](https://github.com/bailicode/baili-desk/releases) and verify them against the release `SHA256SUMS.txt`:

- **Linux**: `sha256sum -c SHA256SUMS.txt`
- **macOS**: `shasum -a 256 -c SHA256SUMS.txt`
- **Windows (PowerShell)**: `Get-FileHash <filename> -Algorithm SHA256`

Links: [Official Site](https://desk.bailicode.com) · [User Manual](https://desk-docs.bailicode.com) · [Disclaimer](../DISCLAIMER.md)
