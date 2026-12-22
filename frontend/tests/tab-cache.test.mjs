import assert from 'node:assert/strict'
import test from 'node:test'

import {
  DEFAULT_IDLE_TTL_MS,
  DEFAULT_KEEP_ALIVE_BUDGET,
  TRAY_HIDE_HIBERNATE_MS,
  clampSidebarWidth,
  evictBackgroundTabs,
  evictIdleTabs,
  pruneTabCache,
  touchTabCache,
  touchWeightedTabCache,
  viewWeight,
} from '../src/utils/tab-cache.js'

test('touchTabCache enforces LRU eviction at max=6 and refreshes active recency', () => {
  let cache = []
  for (const k of ['a', 'b', 'c', 'd', 'e', 'f']) {
    cache = touchTabCache(cache, k, 6)
  }
  assert.deepEqual(cache, ['a', 'b', 'c', 'd', 'e', 'f'])

  // Accessing 'a' moves it to most-recent; adding 'g' evicts 'b' instead of 'a'.
  cache = touchTabCache(cache, 'a', 6)
  cache = touchTabCache(cache, 'g', 6)
  assert.deepEqual(cache, ['c', 'd', 'e', 'f', 'a', 'g'])
})

test('pruneTabCache drops closed tabs and retains active tab', () => {
  const next = pruneTabCache(['home', 'todo', 'notes', 'gpu'], ['home', 'notes'], 'notes', 6)
  assert.deepEqual(next, ['home', 'notes'])
})

test('touchWeightedTabCache enforces budget=2 with heavy=2 and normal=1', () => {
  assert.equal(DEFAULT_KEEP_ALIVE_BUDGET, 2)
  assert.equal(TRAY_HIDE_HIBERNATE_MS, 30_000)
  assert.equal(viewWeight('invest-market'), 2)
  assert.equal(viewWeight('system-gpu'), 2)
  assert.equal(viewWeight('settings'), 1)

  const map = (k) => k
  let r = touchWeightedTabCache([], 'settings', map, 2) // weight 1
  r = touchWeightedTabCache(r.next, 'about', map, 2) // weight 2
  assert.deepEqual(r.next, ['settings', 'about'])
  assert.deepEqual(r.evicted, [])

  // Adding a heavy view (weight 2) must immediately evict both normal views.
  r = touchWeightedTabCache(r.next, 'invest-market', map, 2)
  assert.deepEqual(r.next, ['invest-market'])
  assert.deepEqual(r.evicted, ['settings', 'about'])

  // Switching to another heavy view immediately evicts the previous heavy view.
  r = touchWeightedTabCache(r.next, 'system-gpu', map, 2)
  assert.deepEqual(r.next, ['system-gpu'])
  assert.deepEqual(r.evicted, ['invest-market'])
})

test('evictIdleTabs drops tabs older than 3m while protecting active and dirty tabs', () => {
  assert.equal(DEFAULT_IDLE_TTL_MS, 180_000)
  const now = 1_000_000
  const lastActive = {
    home: now - 300_000,
    notes: now - 300_000,
    settings: now - 200_000,
    about: now - 30_000,
  }
  const { next, evicted } = evictIdleTabs(
    ['home', 'notes', 'settings', 'about'],
    lastActive,
    'home',
    ['notes'],
    now,
  )
  assert.deepEqual(next, ['home', 'notes', 'about'])
  assert.deepEqual(evicted, ['settings'])
})

test('evictBackgroundTabs drops all non-active non-dirty tabs on tray hide', () => {
  const { next, evicted } = evictBackgroundTabs(['home', 'notes', 'invest-market'], 'home', ['notes'])
  assert.deepEqual(next, ['home', 'notes'])
  assert.deepEqual(evicted, ['invest-market'])
})

test('clampSidebarWidth bounds drag width cleanly', () => {
  assert.equal(clampSidebarWidth(120), 180)
  assert.equal(clampSidebarWidth(240.4), 240)
  assert.equal(clampSidebarWidth(500), 320)
  assert.equal(clampSidebarWidth(Number.NaN), 224)
})
