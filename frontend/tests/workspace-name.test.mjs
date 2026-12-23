import assert from 'node:assert/strict'
import test from 'node:test'

import {
  DEFAULT_PERSONAL_WORKSPACE_NAMES,
  MAX_WORKSPACE_NAME_LENGTH,
  RANDOM_WORKSPACE_NAMES,
  defaultPersonalWorkspaceName,
  isDefaultPersonalWorkspaceName,
  pickRandomWorkspaceName,
  resolveWorkspaceNameOrDefault,
  sanitizeWorkspaceName,
} from '../src/utils/workspace-name.js'

test('defaultPersonalWorkspaceName returns localized defaults and falls back to zh-CN', () => {
  assert.equal(defaultPersonalWorkspaceName('zh-CN'), '我的工作台')
  assert.equal(defaultPersonalWorkspaceName('en'), 'My Workbench')
  assert.equal(defaultPersonalWorkspaceName('ja'), 'マイワークベンチ')
  assert.equal(defaultPersonalWorkspaceName('fr-FR'), '我的工作台')
})

test('sanitizeWorkspaceName trims, collapses whitespace, and caps length by Unicode characters', () => {
  assert.equal(sanitizeWorkspaceName('   小李\t工作台 \n '), '小李 工作台')
  assert.equal(sanitizeWorkspaceName(''), '')
  assert.equal(sanitizeWorkspaceName(null), '')

  const overlong = '云'.repeat(MAX_WORKSPACE_NAME_LENGTH + 10)
  assert.equal([...sanitizeWorkspaceName(overlong)].length, MAX_WORKSPACE_NAME_LENGTH)
})

test('resolveWorkspaceNameOrDefault falls back to personal default when blank', () => {
  assert.equal(resolveWorkspaceNameOrDefault('   ', 'zh-CN'), '我的工作台')
  assert.equal(resolveWorkspaceNameOrDefault('', 'en'), 'My Workbench')
  assert.equal(resolveWorkspaceNameOrDefault(undefined, 'ja'), 'マイワークベンチ')
  assert.equal(resolveWorkspaceNameOrDefault('  小李工作台  ', 'zh-CN'), '小李工作台')
})

test('isDefaultPersonalWorkspaceName recognizes all 3 localized defaults only', () => {
  for (const name of Object.values(DEFAULT_PERSONAL_WORKSPACE_NAMES)) {
    assert.equal(isDefaultPersonalWorkspaceName(name), true)
  }
  assert.equal(isDefaultPersonalWorkspaceName('小李工作台'), false)
  assert.equal(isDefaultPersonalWorkspaceName('百里工作台'), false)
})

test('pickRandomWorkspaceName returns non-empty unique pool items and avoids repeating current', () => {
  for (const loc of ['zh-CN', 'en', 'ja']) {
    const pool = RANDOM_WORKSPACE_NAMES[loc]
    assert.ok(pool.length >= 12, `${loc} random pool should have at least 12 entries`)
    assert.equal(new Set(pool).size, pool.length, `${loc} random pool must have unique entries`)

    const first = pickRandomWorkspaceName(loc, '', () => 0)
    assert.equal(first, pool[0])

    const second = pickRandomWorkspaceName(loc, first, () => 0)
    assert.notEqual(second, first)
    assert.ok(pool.includes(second))

    const last = pickRandomWorkspaceName(loc, first, () => 0.99999)
    assert.notEqual(last, first)
    assert.ok(pool.includes(last))
  }
})
