import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import {
  DEFAULT_SIDEBAR_COLLAPSED,
  SIDEBAR_COLLAPSED_KEY,
  readSavedCollapsed,
  resolveSidebarCollapsed,
} from '../src/utils/sidebar-default.js'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const readSrc = (rel) => readFileSync(resolve(ROOT, rel), 'utf8')

function mockStorage(map = new Map()) {
  return {
    getItem: (k) => (map.has(k) ? map.get(k) : null),
    setItem: (k, v) => map.set(k, String(v)),
  }
}

test('first launch collapses the sidebar by default', () => {
  assert.equal(DEFAULT_SIDEBAR_COLLAPSED, true)
  assert.equal(SIDEBAR_COLLAPSED_KEY, 'wb-sidebar-collapsed')
  assert.equal(resolveSidebarCollapsed(true, mockStorage()), true)
  assert.equal(resolveSidebarCollapsed(undefined, mockStorage()), true)
})

test('user manual expand/collapse takes precedence over the first-launch default', () => {
  const expanded = mockStorage(new Map([[SIDEBAR_COLLAPSED_KEY, '0']]))
  assert.equal(readSavedCollapsed(expanded), false)
  assert.equal(resolveSidebarCollapsed(true, expanded), false)

  const collapsed = mockStorage(new Map([[SIDEBAR_COLLAPSED_KEY, '1']]))
  assert.equal(readSavedCollapsed(collapsed), true)
  assert.equal(resolveSidebarCollapsed(false, collapsed), true)
})

test('storage read failure falls back to backend preference or first-launch default', () => {
  const broken = { getItem: () => { throw new Error('storage disabled') } }
  assert.equal(readSavedCollapsed(broken), null)
  assert.equal(resolveSidebarCollapsed(false, broken), false)
  assert.equal(resolveSidebarCollapsed(undefined, broken), true)
})

test('app store and preview bootstrap share the single sidebar default', () => {
  const appTs = readSrc('src/stores/app.ts')
  assert.match(appTs, /resolveSidebarCollapsed\(/, 'app.ts must delegate to resolveSidebarCollapsed')
  assert.match(appTs, /SIDEBAR_COLLAPSED_KEY/, 'app.ts must persist via shared SIDEBAR_COLLAPSED_KEY')
  assert.doesNotMatch(appTs, /readSavedCollapsed\(\)\s*\?\?\s*false/, 'app.ts must not fall back to expanded default')

  const previewTs = readSrc('src/api/preview.ts')
  assert.match(previewTs, /sidebarCollapsed:\s*true/, 'preview bootstrap must default to collapsed')
})
