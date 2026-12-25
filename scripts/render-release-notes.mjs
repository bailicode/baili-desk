#!/usr/bin/env node
/**
 * 渲染开源标准 GitHub Release 说明（版本介绍/更新日志 + 可点击 Download 矩阵 + 折叠 SHA-256 校验表）。
 *
 * 用法：
 *   node scripts/render-release-notes.mjs --tag v0.1.0-pre [options]
 *
 * 选项：
 *   --tag <tag>           必填，Git 标签（如 v0.1.0-pre）
 *   --changelog <path>    CHANGELOG 文件路径（默认 CHANGELOG.md）
 *   --checksums <path>    SHA256SUMS.txt 文件路径（可选）
 *   --repo <owner/repo>   GitHub 仓库（默认 bailicode/baili-desk）
 *   --prev-tag <tag>      上一个发布标签，用于生成 Full Changelog 对比链接（可选）
 *   --out <path>          输出文件路径（省略则输出至 stdout）
 *   --changelog-only      仅输出提取的更新日志章节（供 git tag -a -F 使用）
 *   --promote             将 CHANGELOG 中 [Unreleased] 条目归档为指定版本章节并保留空的 [Unreleased] 标题
 *   --date <YYYY-MM-DD>   配合 --promote 使用的发布日期（默认当天 UTC）
 */
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { pathToFileURL } from 'node:url'

const DEFAULT_REPO = 'bailicode/baili-desk'
const DEFAULT_CHANGELOG = 'CHANGELOG.md'

function escapeRegExp(str) {
  return str.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

export function normalizeVersion(tag) {
  return String(tag ?? '').trim().replace(/^v/i, '')
}

function findHeadingRange(lines, headingRe) {
  let headingIdx = -1
  for (let i = 0; i < lines.length; i++) {
    if (headingRe.test(lines[i].trim())) {
      headingIdx = i
      break
    }
  }
  if (headingIdx < 0) return null

  const startIdx = headingIdx + 1
  let endIdx = lines.length
  for (let i = startIdx; i < lines.length; i++) {
    if (/^##\s+/.test(lines[i])) {
      endIdx = i
      break
    }
  }
  return { headingIdx, startIdx, endIdx }
}

/**
 * 判断章节正文是否包含实质内容（忽略空行、HTML 注释和下面没有内容的空 `###` 子标题）。
 */
function hasSubstantiveContent(section) {
  const withoutComments = String(section ?? '').replace(/<!--[\s\S]*?-->/g, '')
  for (const rawLine of withoutComments.replace(/\r\n/g, '\n').split('\n')) {
    const line = rawLine.trim()
    if (!line) continue
    if (/^###\s+/.test(line)) continue
    return true
  }
  return false
}

/**
 * 从 CHANGELOG.md 提取指定版本章节（## [v0.1.0-pre] - 2026-12-22 等常见写法）。
 * 优先匹配精确版本；若尚未归档但存在非空的 `## [Unreleased]` 章节，则自动回退提取其中的列表条目；
 * 否则返回兜底简介，避免发布空说明。
 */
export function extractChangelogSection(changelogText, tag) {
  const version = normalizeVersion(tag)
  const fallback = `> 百里工作台（BailiDesk）\`v${version}\`：本地优先跨平台桌面工作台，覆盖 AI 新闻、GitHub 榜单、TODO / 打卡 / 倒计时 / 修行、Markdown 笔记、投资管理与股票投研、健康强制休息、音乐与 DLNA 投屏及本机系统监控。`
  if (!changelogText || !version) return fallback

  const lines = changelogText.replace(/\r\n/g, '\n').split('\n')
  const versionHeadingRe = new RegExp(`^##\\s+\\[?v?${escapeRegExp(version)}\\]?(?:\\s+[-–—]\\s+.*|\\s*)$`, 'i')
  const versionRange = findHeadingRange(lines, versionHeadingRe)
  if (versionRange) {
    const section = lines.slice(versionRange.startIdx, versionRange.endIdx).join('\n').trim()
    return section || fallback
  }

  const unreleasedHeadingRe = /^##\s+\[?Unreleased\]?(?:\s+[-–—]\s+.*|\s*)$/i
  const unreleasedRange = findHeadingRange(lines, unreleasedHeadingRe)
  if (unreleasedRange) {
    const section = lines.slice(unreleasedRange.startIdx, unreleasedRange.endIdx).join('\n').trim()
    if (hasSubstantiveContent(section)) return section
  }

  return fallback
}

/**
 * 将 CHANGELOG.md 中的 `## [Unreleased]` 条目归档为 `## [v<version>] - <date>`，并在顶部保留空的 `## [Unreleased]`。
 */
export function promoteUnreleased(
  changelogText,
  tag,
  dateStr = new Date().toISOString().slice(0, 10),
) {
  const version = normalizeVersion(tag)
  if (!version) throw new Error('promoteUnreleased: tag is required')
  const cleanDate = String(dateStr ?? '').trim()
  if (!/^\d{4}-\d{2}-\d{2}$/.test(cleanDate)) {
    throw new Error(`promoteUnreleased: invalid date "${cleanDate}" (expected YYYY-MM-DD)`)
  }

  const eol = String(changelogText ?? '').includes('\r\n') ? '\r\n' : '\n'
  const lines = String(changelogText ?? '').replace(/\r\n/g, '\n').split('\n')

  const versionHeadingRe = new RegExp(`^##\\s+\\[?v?${escapeRegExp(version)}\\]?(?:\\s+[-–—]\\s+.*|\\s*)$`, 'i')
  if (findHeadingRange(lines, versionHeadingRe)) {
    throw new Error(`promoteUnreleased: version v${version} already exists in changelog`)
  }

  const unreleasedHeadingRe = /^##\s+\[?Unreleased\]?(?:\s+[-–—]\s+.*|\s*)$/i
  const unreleasedRange = findHeadingRange(lines, unreleasedHeadingRe)
  if (!unreleasedRange) {
    throw new Error('promoteUnreleased: missing ## [Unreleased] section in changelog')
  }

  const unreleasedBody = lines.slice(unreleasedRange.startIdx, unreleasedRange.endIdx).join('\n').trim()
  if (!hasSubstantiveContent(unreleasedBody)) {
    throw new Error('promoteUnreleased: ## [Unreleased] section has no entries to promote')
  }

  const before = lines.slice(0, unreleasedRange.headingIdx)
  const after = lines.slice(unreleasedRange.endIdx)
  const promoted = [
    ...before,
    '## [Unreleased]',
    '',
    `## [v${version}] - ${cleanDate}`,
    '',
    ...unreleasedBody.split('\n'),
    ...(after.length > 0 ? ['', ...after] : ['']),
  ]

  return promoted.join(eol)
}

/**
 * 解析 sha256sum 风格清单（`<64位hex>  <文件名>`），按文件名升序排列。
 */
export function parseChecksums(text) {
  if (!text) return []
  const items = []
  for (const rawLine of text.replace(/\r\n/g, '\n').split('\n')) {
    const line = rawLine.trim()
    if (!line || line.startsWith('#')) continue
    const match = line.match(/^([0-9a-fA-F]{64})\s+\*?(.+)$/)
    if (!match) continue
    items.push({ file: match[2].trim(), sha256: match[1].toLowerCase() })
  }
  return items.sort((a, b) => a.file.localeCompare(b.file))
}

export function renderReleaseNotes({
  tag,
  changelogText = '',
  checksumsText = '',
  repo = DEFAULT_REPO,
  prevTag = '',
}) {
  const cleanTag = String(tag ?? '').trim()
  if (!cleanTag) throw new Error('renderReleaseNotes: tag is required')
  const version = normalizeVersion(cleanTag)
  const isPrerelease = version.includes('-')
  const baseDownload = `https://github.com/${repo}/releases/download/${cleanTag}`
  const releaseTagUrl = `https://github.com/${repo}/releases/tag/${cleanTag}`
  const titleSuffix = isPrerelease ? '（Pre-release 预览版）' : ''

  const body = extractChangelogSection(changelogText, cleanTag)
    .replace(/\]\(\.\/([^)\s]+)\)/g, `](https://github.com/${repo}/blob/${cleanTag}/$1)`)

  const parts = [
    `## 百里工作台 · BailiDesk v${version}${titleSuffix}`,
    '',
    body,
    '',
    '## Download',
    '',
    '| Package | x64 | ARM64 |',
    '| :--- | :--- | :--- |',
    `| Windows installer | [x64](${baseDownload}/BailiDesk-windows-amd64-Setup.exe) | [ARM64](${baseDownload}/BailiDesk-windows-arm64-Setup.exe) |`,
    `| Windows portable ZIP | [x64](${baseDownload}/BailiDesk-windows-amd64.zip) | [ARM64](${baseDownload}/BailiDesk-windows-arm64.zip) |`,
    `| macOS DMG | [Intel](${baseDownload}/BailiDesk-macos-amd64.dmg) | [Apple silicon](${baseDownload}/BailiDesk-macos-arm64.dmg) |`,
    `| macOS portable ZIP | [Intel](${baseDownload}/BailiDesk-macos-amd64.zip) | [Apple silicon](${baseDownload}/BailiDesk-macos-arm64.zip) |`,
    `| Linux portable tar.gz | [x64](${baseDownload}/BailiDesk-linux-amd64.tar.gz) | [ARM64](${baseDownload}/BailiDesk-linux-arm64.tar.gz) |`,
    '',
    `所有平台统一将个人数据存于本机 \`~/.bailidesk/\`（Windows 为 \`%USERPROFILE%\\.bailidesk\\\`），首次启动自动生成默认 \`config.yaml\`。Windows 需 WebView2 Runtime（Win11 自带）；macOS 安装包采用 ad-hoc 签名，若首次启动被 Gatekeeper 拦截可执行 \`xattr -cr /Applications/BailiDesk.app\` 或右键「打开」；Linux 需 GTK3 与 WebKit2GTK 4.1（\`sudo apt install libgtk-3-0t64 libwebkit2gtk-4.1-0\`）。[All release assets](${releaseTagUrl})`,
  ]

  const checksums = parseChecksums(checksumsText)
  if (checksums.length > 0) {
    parts.push(
      '',
      '<details>',
      '<summary>SHA-256 checksums</summary>',
      '',
      '| File | SHA-256 |',
      '| :--- | :--- |',
      ...checksums.map((entry) => `| \`${entry.file}\` | \`${entry.sha256}\` |`),
      '',
      `> 也可下载 [\`SHA256SUMS.txt\`](${baseDownload}/SHA256SUMS.txt) 执行 \`sha256sum -c SHA256SUMS.txt\` 校验完整性。`,
      '',
      '</details>',
    )
  }

  const cleanPrev = String(prevTag ?? '').trim()
  if (cleanPrev && cleanPrev !== cleanTag) {
    parts.push(
      '',
      `**Full Changelog**: https://github.com/${repo}/compare/${cleanPrev}...${cleanTag}`,
    )
  }

  parts.push(
    '',
    '---',
    '',
    `> 作者：**百里觅码 (bailicode)** · 主页：[desk.bailicode.com](https://desk.bailicode.com) · 手册：[desk-docs.bailicode.com](https://desk-docs.bailicode.com/) · 协议：Apache-2.0（含 [NOTICE](https://github.com/${repo}/blob/${cleanTag}/NOTICE)） · [免责声明](https://github.com/${repo}/blob/${cleanTag}/DISCLAIMER.md) · [第三方许可声明](https://github.com/${repo}/blob/${cleanTag}/THIRD_PARTY_NOTICES.md)`,
  )

  return `${parts.join('\n')}\n`
}

function parseArgs(argv) {
  const opts = {
    tag: '',
    changelog: DEFAULT_CHANGELOG,
    checksums: '',
    repo: DEFAULT_REPO,
    prevTag: '',
    out: '',
    changelogOnly: false,
    promote: false,
    date: '',
  }
  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i]
    switch (arg) {
      case '--tag':
        opts.tag = argv[++i] ?? ''
        break
      case '--changelog':
        opts.changelog = argv[++i] ?? DEFAULT_CHANGELOG
        break
      case '--checksums':
        opts.checksums = argv[++i] ?? ''
        break
      case '--repo':
        opts.repo = argv[++i] ?? DEFAULT_REPO
        break
      case '--prev-tag':
        opts.prevTag = argv[++i] ?? ''
        break
      case '--out':
        opts.out = argv[++i] ?? ''
        break
      case '--changelog-only':
        opts.changelogOnly = true
        break
      case '--promote':
        opts.promote = true
        break
      case '--date':
        opts.date = argv[++i] ?? ''
        break
      default:
        throw new Error(`未知参数: ${arg}`)
    }
  }
  return opts
}

function main() {
  const opts = parseArgs(process.argv.slice(2))
  if (!opts.tag) {
    console.error('用法: node scripts/render-release-notes.mjs --tag <tag> [--changelog CHANGELOG.md] [--checksums artifacts/SHA256SUMS.txt] [--repo owner/repo] [--prev-tag tag] [--out file] [--changelog-only] [--promote] [--date YYYY-MM-DD]')
    process.exit(1)
  }

  if (opts.promote) {
    const changelogPath = resolve(opts.changelog)
    if (!existsSync(changelogPath)) {
      throw new Error(`CHANGELOG file not found: ${changelogPath}`)
    }
    const updated = promoteUnreleased(
      readFileSync(changelogPath, 'utf8'),
      opts.tag,
      opts.date || new Date().toISOString().slice(0, 10),
    )
    writeFileSync(changelogPath, updated, 'utf8')
    console.log(`Promoted [Unreleased] to v${normalizeVersion(opts.tag)} in ${opts.changelog}`)
    return
  }

  const changelogText = opts.changelog && existsSync(opts.changelog)
    ? readFileSync(opts.changelog, 'utf8')
    : ''
  const checksumsText = opts.checksums && existsSync(opts.checksums)
    ? readFileSync(opts.checksums, 'utf8')
    : ''

  const output = opts.changelogOnly
    ? `${extractChangelogSection(changelogText, opts.tag)}\n`
    : renderReleaseNotes({
        tag: opts.tag,
        changelogText,
        checksumsText,
        repo: opts.repo,
        prevTag: opts.prevTag,
      })

  if (opts.out) {
    const target = resolve(opts.out)
    mkdirSync(dirname(target), { recursive: true })
    writeFileSync(target, output, 'utf8')
  } else {
    process.stdout.write(output)
  }
}

if (process.argv[1] && pathToFileURL(resolve(process.argv[1])).href === import.meta.url) {
  main()
}
