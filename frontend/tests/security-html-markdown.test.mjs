import assert from 'node:assert/strict'
import test from 'node:test'
import MarkdownIt from 'markdown-it'

import { escapeHtml, isAllowedMarkdownLink, isSafeHttpUrl } from '../src/utils/html.js'

test('escapeHtml escapes all HTML special characters safely', () => {
  assert.equal(
    escapeHtml('<img src=x onerror="alert(\'xss\')">&'),
    '&lt;img src=x onerror=&quot;alert(&#39;xss&#39;)&quot;&gt;&amp;',
  )
  assert.equal(escapeHtml(null), '')
  assert.equal(escapeHtml(undefined), '')
  assert.equal(escapeHtml(42), '42')
})

test('isSafeHttpUrl accepts only absolute http/https URLs', () => {
  assert.equal(isSafeHttpUrl('https://desk.bailicode.com/docs'), true)
  assert.equal(isSafeHttpUrl('http://example.com:8080/a?b=1'), true)
  assert.equal(isSafeHttpUrl('  https://github.com/bailicode/baili-desk  '), true)

  for (const bad of [
    '',
    'javascript:alert(1)',
    'JAVASCRIPT:alert(1)',
    '//evil.example/payload',
    'file:///C:/Windows/win.ini',
    'search-ms:query=foo',
    'ms-msdt:/id',
    'mailto:a@b.com',
    'data:text/html,<script>alert(1)</script>',
    'ftp://example.com/file',
    '/relative/path',
    'https://',
  ]) {
    assert.equal(isSafeHttpUrl(bad), false, `expected rejected URL: ${bad}`)
  }
})

test('isAllowedMarkdownLink enforces http(s) and optional managed asset refs', () => {
  const validAsset = 'assets/0123456789abcdef0123456789abcdef.png'
  assert.equal(isAllowedMarkdownLink(validAsset, false), false)
  assert.equal(isAllowedMarkdownLink(validAsset, true), true)
  assert.equal(isAllowedMarkdownLink('assets/../../etc/passwd.png', true), false)
  assert.equal(isAllowedMarkdownLink('assets/not-a-hash.svg', true), false)
  assert.equal(isAllowedMarkdownLink('search-ms:displayname=x', true), false)
  assert.equal(isAllowedMarkdownLink('//evil.example/a', true), false)
  assert.equal(isAllowedMarkdownLink('https://example.com', false), true)
})

test('hardened MarkdownIt blocks unsafe schemes and remote images', () => {
  const md = new MarkdownIt({ html: false, linkify: true, breaks: true })
  md.validateLink = (url) => isAllowedMarkdownLink(url, false)
  md.disable('image')

  const rendered = md.render([
    '[ok](https://example.com)',
    '[proto](//evil.example/x)',
    '[win](search-ms:query=secret)',
    '[mail](mailto:test@example.com)',
    '![pixel](https://attacker.example/track.png)',
    '<script>alert(1)</script>',
  ].join('\n'))

  assert.match(rendered, /<a href="https:\/\/example\.com">ok<\/a>/)
  assert.doesNotMatch(rendered, /href="\/\/evil\.example/)
  assert.doesNotMatch(rendered, /href="search-ms:/)
  assert.doesNotMatch(rendered, /href="mailto:/)
  assert.doesNotMatch(rendered, /<img\b/i)
  assert.doesNotMatch(rendered, /<script>/i)
})
