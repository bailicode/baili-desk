import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

import { formatVersionTag, resolveUpdatePill } from '../src/utils/update-pill.js'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const readSrc = (rel) => readFileSync(resolve(ROOT, rel), 'utf8')

test('formatVersionTag normalizes leading v prefix and ignores blanks', () => {
  assert.equal(formatVersionTag('0.2.0'), 'v0.2.0')
  assert.equal(formatVersionTag('v0.2.0'), 'v0.2.0')
  assert.equal(formatVersionTag(' V1.0.0 '), 'v1.0.0')
  assert.equal(formatVersionTag(''), '')
  assert.equal(formatVersionTag(null), '')
})

test('resolveUpdatePill hides pill on idle, checking, latest, incomplete download, and check errors', () => {
  assert.equal(resolveUpdatePill(null), null)
  assert.equal(resolveUpdatePill({ state: 'idle' }), null)
  assert.equal(resolveUpdatePill({ state: 'checking' }), null)
  assert.equal(resolveUpdatePill({ state: 'latest' }), null)
  assert.equal(resolveUpdatePill({ state: 'error', latestVersion: '' }), null)
  assert.equal(resolveUpdatePill({ state: 'downloaded', downloadPath: '' }), null)
})

test('resolveUpdatePill maps actionable states cleanly and clamps download percent', () => {
  assert.deepEqual(resolveUpdatePill({ state: 'available', latestVersion: '0.2.0' }), {
    mode: 'available',
    version: 'v0.2.0',
    percent: 0,
    busy: false,
    tone: 'primary',
  })
  assert.deepEqual(resolveUpdatePill({ state: 'downloading', latestVersion: 'v0.2.0', percent: 47.6 }), {
    mode: 'downloading',
    version: 'v0.2.0',
    percent: 48,
    busy: true,
    tone: 'primary',
  })
  assert.equal(resolveUpdatePill({ state: 'downloading', percent: 150 })?.percent, 100)
  assert.equal(resolveUpdatePill({ state: 'downloading', percent: -12 })?.percent, 0)
  assert.deepEqual(
    resolveUpdatePill({ state: 'downloaded', latestVersion: '0.2.0', downloadPath: '/tmp/pkg.exe', manualInstall: false }),
    { mode: 'downloaded', version: 'v0.2.0', percent: 100, busy: false, tone: 'ready' },
  )
  assert.deepEqual(
    resolveUpdatePill({ state: 'downloaded', latestVersion: '0.2.0', downloadPath: '/tmp/pkg.dmg', manualInstall: true }),
    { mode: 'manual-install', version: 'v0.2.0', percent: 100, busy: false, tone: 'ready' },
  )
  assert.deepEqual(resolveUpdatePill({ state: 'installing', latestVersion: '0.2.0' }), {
    mode: 'installing',
    version: 'v0.2.0',
    percent: 100,
    busy: true,
    tone: 'ready',
  })
  assert.deepEqual(resolveUpdatePill({ state: 'error', latestVersion: '0.2.0' }), {
    mode: 'retry',
    version: 'v0.2.0',
    percent: 0,
    busy: false,
    tone: 'warning',
  })
})

test('TabBar mounts UpdatePillButton backed by shared useUpdateStore in MainLayout and AboutView', () => {
  const tabBar = readSrc('src/components/tabs/TabBar.vue')
  assert.match(tabBar, /<UpdatePillButton\s*\/>/, 'TabBar must render UpdatePillButton in top-right actions')

  const pill = readSrc('src/components/layout/UpdatePillButton.vue')
  assert.match(pill, /updateStore\.download\(\)/, 'UpdatePillButton must download matching package directly')
  assert.match(pill, /updateStore\.install\(\)/, 'UpdatePillButton must install verified package')
  assert.match(pill, /updateStore\.openAsset\(\)/, 'UpdatePillButton must reveal manual-install package')

  const mainLayout = readSrc('src/layouts/MainLayout.vue')
  assert.match(mainLayout, /useUpdateStore\(\)/, 'MainLayout must use shared update store')
  assert.match(mainLayout, /updateStore\.init\(/, 'MainLayout must initialize update store')
  assert.match(mainLayout, /updateStore\.dispose\(/, 'MainLayout must dispose update store')

  const about = readSrc('src/views/AboutView.vue')
  assert.match(about, /useUpdateStore\(\)/, 'AboutView must share update store state')
})
