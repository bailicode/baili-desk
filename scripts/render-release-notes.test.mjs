import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import test from 'node:test'
import {
  extractChangelogSection,
  parseChecksums,
  promoteUnreleased,
  renderReleaseNotes,
} from './render-release-notes.mjs'

const SAMPLE_CHANGELOG = `# Changelog

## [v0.2.0] - 2026-12-30

### ✨ 新增功能
- 支持新特性 A

## [v0.1.0-pre] - 2026-12-22

> 首个公开预览版

### 🐛 修复与改进
- 修复采集器报错提示
`

test('extractChangelogSection extracts matching prerelease section from CHANGELOG.md', () => {
  const realChangelog = readFileSync(join(process.cwd(), 'CHANGELOG.md'), 'utf8')
  const section = extractChangelogSection(realChangelog, 'v0.1.0-pre')
  assert.match(section, /首个公开预览版/)
  assert.match(section, /### ✨ 新增功能/)
  assert.match(section, /### 🐛 修复与改进/)
  assert.doesNotMatch(section, /^## \[v0\.1\.0-pre\]/m)
})

test('extractChangelogSection extracts exact section without bleeding into neighbors', () => {
  const section = extractChangelogSection(SAMPLE_CHANGELOG, 'v0.2.0')
  assert.match(section, /支持新特性 A/)
  assert.doesNotMatch(section, /修复采集器报错提示/)
})

test('extractChangelogSection falls back cleanly when tag is missing', () => {
  const section = extractChangelogSection(SAMPLE_CHANGELOG, 'v9.9.9')
  assert.match(section, /v9\.9\.9/)
  assert.match(section, /BailiDesk/)
})

test('renderReleaseNotes includes all 10 clickable platform download links', () => {
  const md = renderReleaseNotes({
    tag: 'v0.1.0-pre',
    changelogText: SAMPLE_CHANGELOG,
    repo: 'bailicode/baili-desk',
  })

  const expectedAssets = [
    'BailiDesk-windows-amd64-Setup.exe',
    'BailiDesk-windows-arm64-Setup.exe',
    'BailiDesk-windows-amd64.zip',
    'BailiDesk-windows-arm64.zip',
    'BailiDesk-macos-amd64.dmg',
    'BailiDesk-macos-arm64.dmg',
    'BailiDesk-macos-amd64.zip',
    'BailiDesk-macos-arm64.zip',
    'BailiDesk-linux-amd64.tar.gz',
    'BailiDesk-linux-arm64.tar.gz',
  ]

  for (const asset of expectedAssets) {
    assert.ok(
      md.includes(`https://github.com/bailicode/baili-desk/releases/download/v0.1.0-pre/${asset}`),
      `missing download link for ${asset}`,
    )
  }
  assert.match(md, /Pre-release 预览版/)
  assert.match(md, /\[All release assets\]\(https:\/\/github\.com\/bailicode\/baili-desk\/releases\/tag\/v0\.1\.0-pre\)/)
})

test('parseChecksums sorts entries and renderReleaseNotes wraps table in collapsible details', () => {
  const hashA = 'a'.repeat(64)
  const hashB = 'b'.repeat(64)
  const raw = `${hashB}  BailiDesk-windows-amd64.zip\n${hashA}  BailiDesk-linux-amd64.tar.gz\n`

  const parsed = parseChecksums(raw)
  assert.deepEqual(parsed, [
    { file: 'BailiDesk-linux-amd64.tar.gz', sha256: hashA },
    { file: 'BailiDesk-windows-amd64.zip', sha256: hashB },
  ])

  const md = renderReleaseNotes({
    tag: 'v0.1.0-pre',
    changelogText: SAMPLE_CHANGELOG,
    checksumsText: raw,
    repo: 'bailicode/baili-desk',
  })

  const detailsSection = md.slice(md.indexOf('<details>'))
  assert.match(detailsSection, /<details>\n<summary>SHA-256 checksums<\/summary>\n\n\| File \| SHA-256 \|/)
  assert.ok(detailsSection.indexOf('BailiDesk-linux-amd64.tar.gz') < detailsSection.indexOf('BailiDesk-windows-amd64.zip'))
  assert.match(detailsSection, /sha256sum -c SHA256SUMS\.txt/)
  assert.match(detailsSection, /\n\n<\/details>/)
})

test('renderReleaseNotes includes Full Changelog link only when prevTag is provided', () => {
  const withoutPrev = renderReleaseNotes({
    tag: 'v0.1.0-pre',
    changelogText: SAMPLE_CHANGELOG,
    repo: 'bailicode/baili-desk',
  })
  assert.doesNotMatch(withoutPrev, /Full Changelog/)

  const withPrev = renderReleaseNotes({
    tag: 'v0.2.0',
    changelogText: SAMPLE_CHANGELOG,
    repo: 'bailicode/baili-desk',
    prevTag: 'v0.1.0-pre',
  })
  assert.match(
    withPrev,
    /\*\*Full Changelog\*\*: https:\/\/github\.com\/bailicode\/baili-desk\/compare\/v0\.1\.0-pre\.\.\.v0\.2\.0/,
  )
})

test('extractChangelogSection falls back to non-empty Unreleased when tag is not promoted yet', () => {
  const changelog = `# Changelog

## [Unreleased]

### 🐛 修复与改进

- **修复示例缺陷**：说明 1
- **修复示例缺陷 2**：说明 2

## [v0.1.0-pre] - 2026-12-22

### 🐛 修复与改进
- 历史版本修复
`
  const nextSection = extractChangelogSection(changelog, 'v0.1.1')
  assert.match(nextSection, /### 🐛 修复与改进/)
  assert.match(nextSection, /- \*\*修复示例缺陷\*\*：说明 1/)
  assert.match(nextSection, /- \*\*修复示例缺陷 2\*\*：说明 2/)
  assert.doesNotMatch(nextSection, /历史版本修复/)

  const historicalSection = extractChangelogSection(changelog, 'v0.1.0-pre')
  assert.match(historicalSection, /历史版本修复/)
  assert.doesNotMatch(historicalSection, /修复示例缺陷/)
})

test('extractChangelogSection ignores empty Unreleased section and falls back cleanly', () => {
  const emptyCases = [
    '# Changelog\n\n## [Unreleased]\n\n## [v0.1.0-pre] - 2026-12-22\n\n- old\n',
    '# Changelog\n\n## [Unreleased]\n\n### 🐛 修复与改进\n\n<!-- 暂无 -->\n\n## [v0.1.0-pre] - 2026-12-22\n\n- old\n',
  ]
  for (const text of emptyCases) {
    const section = extractChangelogSection(text, 'v9.9.9')
    assert.match(section, /v9\.9\.9/)
    assert.match(section, /BailiDesk/)
    assert.doesNotMatch(section, /old/)
  }
})

test('promoteUnreleased archives Unreleased items into versioned heading and keeps empty Unreleased', () => {
  const input = `# Changelog

说明文字

## [Unreleased]

### 🐛 修复与改进

- **修复问题 A**：详细说明

## [v0.1.0-pre.3] - 2026-12-23

- 已有条目
`
  const promoted = promoteUnreleased(input, 'v0.1.0-pre.4', '2026-12-24')
  assert.equal(
    promoted,
    `# Changelog

说明文字

## [Unreleased]

## [v0.1.0-pre.4] - 2026-12-24

### 🐛 修复与改进

- **修复问题 A**：详细说明

## [v0.1.0-pre.3] - 2026-12-23

- 已有条目
`,
  )

  assert.throws(() => promoteUnreleased(promoted, 'v0.1.0-pre.4', '2026-12-24'), /already exists/)
  assert.throws(() => promoteUnreleased(promoted, 'v0.1.0-pre.5', '2026-12-24'), /no entries/)
})

test('renderReleaseNotes outputs real CHANGELOG Unreleased fix list above Download section', () => {
  const realChangelog = readFileSync(join(process.cwd(), 'CHANGELOG.md'), 'utf8')
  const md = renderReleaseNotes({
    tag: 'v0.1.0-pre.4',
    changelogText: realChangelog,
    repo: 'bailicode/baili-desk',
  })
  const fixIdx = md.indexOf('### 🐛 修复与改进')
  const itemIdx = md.indexOf('音乐-歌单')
  const downloadIdx = md.indexOf('## Download')
  assert.ok(fixIdx > 0, 'rendered release notes must include fix heading')
  assert.ok(itemIdx > fixIdx && itemIdx < downloadIdx, 'fix list item must appear before Download section')
})
