import assert from 'node:assert/strict'
import test from 'node:test'

import {
  findActiveBoard,
  normalizeTrendMeta,
  resolveTrendEmptyKind,
  trendSyncErrorKeys,
} from '../src/utils/trend-meta.js'

test('normalizeTrendMeta guarantees non-null boards array for null and malformed inputs', () => {
  for (const input of [null, undefined, {}, { boards: null }, { boards: 'invalid' }]) {
    const m = normalizeTrendMeta(input)
    assert.deepEqual(m.boards, [])
    assert.equal(m.empty, false)
    assert.equal(m.updating, false)
    assert.equal(m.last_sync_error, '')
    assert.equal(m.last_sync_error_kind, '')
  }

  const populated = normalizeTrendMeta({
    total_repos: 12,
    empty: false,
    updating: true,
    last_sync_error: 'timeout',
    last_sync_error_kind: 'timeout',
    boards: [{ source: 'daily', label: 'Daily', url: 'https://trendshift.io/', count: 12, latest_date: '2026-12-22', snapshot_days: 1, has_history: false }],
  })
  assert.equal(populated.total_repos, 12)
  assert.equal(populated.updating, true)
  assert.equal(populated.last_sync_error_kind, 'timeout')
  assert.equal(populated.boards.length, 1)
})

test('findActiveBoard never throws when meta or boards is null/missing', () => {
  assert.equal(findActiveBoard(null, 'daily'), null)
  assert.equal(findActiveBoard({ boards: null }, 'daily'), null)
  assert.equal(findActiveBoard({ boards: [] }, 'daily'), null)
  const daily = { source: 'daily', label: 'Daily' }
  assert.equal(findActiveBoard({ boards: [daily] }, 'daily'), daily)
  assert.equal(findActiveBoard({ boards: [daily] }, 'weekly'), null)
})

test('resolveTrendEmptyKind classifies syncing, network_error, initial_empty, load_error, and board_empty', () => {
  assert.equal(resolveTrendEmptyKind({ empty: true, updating: false }, '', true), 'syncing')
  assert.equal(resolveTrendEmptyKind({ empty: true, updating: true }, '', false), 'syncing')
  assert.equal(
    resolveTrendEmptyKind({ empty: true, total_repos: 0, last_sync_error: '无法连接' }, '', false),
    'network_error',
  )
  assert.equal(
    resolveTrendEmptyKind({ empty: true, total_repos: 0, last_sync_error: '' }, '工作台库中暂无榜单数据', false),
    'initial_empty',
  )
  assert.equal(
    resolveTrendEmptyKind({ empty: false, load_error: '工作台库未连接' }, '', false),
    'load_error',
  )
  assert.equal(
    resolveTrendEmptyKind({ empty: false, total_repos: 10 }, '查询失败', false),
    'load_error',
  )
  assert.equal(resolveTrendEmptyKind({ empty: false, total_repos: 10 }, '', false), 'board_empty')
})

test('trendSyncErrorKeys maps known error kinds to i18n keys', () => {
  assert.deepEqual(trendSyncErrorKeys('network'), {
    titleKey: 'trend.netErr.networkTitle',
    hintKey: 'trend.netErr.networkHint',
  })
  assert.deepEqual(trendSyncErrorKeys('timeout'), {
    titleKey: 'trend.netErr.timeoutTitle',
    hintKey: 'trend.netErr.timeoutHint',
  })
  assert.deepEqual(trendSyncErrorKeys('http'), {
    titleKey: 'trend.netErr.httpTitle',
    hintKey: 'trend.netErr.httpHint',
  })
  assert.deepEqual(trendSyncErrorKeys('parse'), {
    titleKey: 'trend.netErr.parseTitle',
    hintKey: 'trend.netErr.parseHint',
  })
  assert.deepEqual(trendSyncErrorKeys('unknown'), {
    titleKey: 'trend.netErr.genericTitle',
    hintKey: 'trend.netErr.genericHint',
  })
})
