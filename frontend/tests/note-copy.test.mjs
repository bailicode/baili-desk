import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import MarkdownIt from 'markdown-it'

import {
  buildRichTextHtml,
  composeNoteMarkdown,
  extractLocalAssetRefsFromHtml,
  inlineAssetDataUrlsInHtml,
  normalizeLocalAssetRef,
} from '../src/utils/note-copy.js'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const readSrc = (rel) => readFileSync(resolve(ROOT, rel), 'utf8')

const SAMPLE_DATA_URL = 'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=='

test('composeNoteMarkdown prepends H1 title and deduplicates matching leading H1', () => {
  assert.equal(composeNoteMarkdown('周报', '正文内容'), '# 周报\n\n正文内容')
  assert.equal(composeNoteMarkdown('周报', '# 周报\n\n正文内容'), '# 周报\n\n正文内容')
  assert.equal(composeNoteMarkdown('周报', '\n# **周报**\n\n正文内容'), '\n# **周报**\n\n正文内容')
  assert.equal(composeNoteMarkdown('周报', '   '), '# 周报')
  assert.equal(composeNoteMarkdown('', '仅正文'), '仅正文')
  assert.equal(composeNoteMarkdown('标题', 'line1\r\nline2'), '# 标题\n\nline1\nline2')
})

test('normalizeLocalAssetRef normalizes local paths and rejects external or traversal paths', () => {
  assert.equal(normalizeLocalAssetRef('assets/abc.png'), 'assets/abc.png')
  assert.equal(normalizeLocalAssetRef('/__notes_assets/abc.png'), 'assets/abc.png')
  assert.equal(normalizeLocalAssetRef('/custom/abc.jpg', '/custom/'), 'assets/abc.jpg')
  assert.equal(normalizeLocalAssetRef('https://example.com/a.png'), null)
  assert.equal(normalizeLocalAssetRef('data:image/png;base64,AAA'), null)
  assert.equal(normalizeLocalAssetRef('assets/../secret.png'), null)
  assert.equal(normalizeLocalAssetRef('/__notes_assets/a.png?x=1'), null)
})

test('extractLocalAssetRefsFromHtml collects unique canonical local asset refs', () => {
  const html = [
    '<img src="assets/a.png" alt="1">',
    '<img src="/__notes_assets/a.png" alt="dup">',
    '<img src="/__notes_assets/b.jpg" alt="2">',
    '<img src="https://example.com/c.png" alt="ext">',
  ].join('')
  assert.deepEqual(extractLocalAssetRefsFromHtml(html), ['assets/a.png', 'assets/b.jpg'])
})

test('inlineAssetDataUrlsInHtml embeds resolved data URLs and reports missing refs', () => {
  const html = '<p><img src="/__notes_assets/a.png" alt="a"><img src="assets/missing.png" alt="m"></p>'
  const res = inlineAssetDataUrlsInHtml(html, { 'assets/a.png': SAMPLE_DATA_URL })
  assert.equal(res.embeddedCount, 1)
  assert.deepEqual(res.missingRefs, ['assets/missing.png'])
  assert.ok(res.html.includes(`src="${SAMPLE_DATA_URL}"`))
  assert.ok(!res.html.includes('/__notes_assets/a.png'))
})

test('buildRichTextHtml produces self-contained light-styled HTML with embedded images and no UI controls', () => {
  const md = new MarkdownIt({ html: false, linkify: true, breaks: true })
  const body = [
    '> [!NOTE]',
    '> 重点说明',
    '',
    '- [x] 已完成项',
    '- [ ] 未完成项',
    '',
    '![配图](assets/pic.png)',
    '',
    '| 列A | 列B |',
    '| --- | --- |',
    '| 1 | 2 |',
    '',
    '```ts',
    'const x = 1',
    '```',
  ].join('\n')

  const result = buildRichTextHtml({
    title: '测试笔记',
    body,
    renderMarkdown: (input) => md.render(input),
    assetDataUrls: { 'assets/pic.png': SAMPLE_DATA_URL },
  })

  assert.equal(result.embeddedCount, 1)
  assert.deepEqual(result.missingRefs, [])
  assert.ok(result.html.includes(`src="${SAMPLE_DATA_URL}"`), 'image must be embedded as data URL')
  assert.ok(!result.html.includes('assets/pic.png'), 'must not retain local assets/ path')
  assert.ok(!result.html.includes('/__notes_assets/'), 'must not retain WebView asset route')
  assert.ok(!result.html.includes('notion-code__copy'), 'must not include interactive copy button')
  assert.ok(!result.html.includes('<button'), 'must not include button tags')
  assert.ok(!result.html.includes('var(--'), 'must not rely on dark-theme CSS variables')
  assert.ok(result.html.includes('☑') && result.html.includes('☐'), 'task checkboxes should render as static glyphs')
  assert.ok(result.html.includes('border-left:4px solid #0969da'), 'callout card should carry inline light styling')
  assert.ok(result.html.includes('border-collapse:collapse'), 'table should carry inline styling')
  assert.ok(result.plainText.includes('测试笔记'))
  assert.ok(result.plainText.includes('[配图]'))
})

test('Notes copy actions exist in NotesView and NotesSidebar without using fetch()', () => {
  const notesVue = readSrc('src/views/NotesView.vue')
  const sidebarVue = readSrc('src/components/notes/NotesSidebar.vue')
  const backendTs = readSrc('src/api/backend.ts')

  assert.match(notesVue, /data-note-copy-action="markdown"/, 'NotesView must expose pure Markdown copy action')
  assert.match(notesVue, /data-note-copy-action="rich"/, 'NotesView must expose rich text copy action')
  assert.match(notesVue, /noteReadAssetDataURL/, 'NotesView must load note assets via Go bridge noteReadAssetDataURL')
  assert.match(sidebarVue, /copy-markdown/, 'NotesSidebar must emit copy-markdown')
  assert.match(sidebarVue, /copy-rich/, 'NotesSidebar must emit copy-rich')
  assert.match(backendTs, /NoteReadAssetDataURL/, 'backend.ts must bridge NoteReadAssetDataURL')
  assert.doesNotMatch(notesVue, /\bfetch\(/, 'NotesView must not call fetch()')
  assert.doesNotMatch(backendTs, /\bfetch\(/, 'backend.ts must not call fetch()')
})
