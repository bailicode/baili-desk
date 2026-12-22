import assert from 'node:assert/strict'
import test from 'node:test'

import {
  areAllCollapsed,
  collectAncestorIdsOfId,
  collectAncestorIdsOfMatches,
  collectExpandableIds,
  hasCollapsibleChildren,
  isNodeCollapsed,
  parseCollapsedIds,
  pruneCollapsedIds,
  serializeCollapsedIds,
} from '../src/utils/todo-collapse.js'

const mkNode = (id, status = 'todo', children = []) => ({
  id,
  parentId: 0,
  title: `task-${id}`,
  status,
  done: status === 'done',
  children,
})

test('hasCollapsibleChildren only counts todo/done direct children', () => {
  assert.equal(hasCollapsibleChildren(mkNode(1, 'todo', [])), false)
  assert.equal(hasCollapsibleChildren(mkNode(1, 'todo', [mkNode(2, 'frozen')])), false)
  assert.equal(hasCollapsibleChildren(mkNode(1, 'todo', [mkNode(2, 'dropped')])), false)
  assert.equal(hasCollapsibleChildren(mkNode(1, 'todo', [mkNode(2, 'todo')])), true)
  assert.equal(hasCollapsibleChildren(mkNode(1, 'todo', [mkNode(2, 'done')])), true)
})

test('collectExpandableIds returns all multi-level parents with visible children', () => {
  const tree = [
    mkNode(1, 'todo', [
      mkNode(11, 'todo', [mkNode(111, 'todo')]),
      mkNode(12, 'done'),
    ]),
    mkNode(2, 'todo', []),
    mkNode(3, 'todo', [mkNode(31, 'frozen')]),
    mkNode(4, 'todo', [mkNode(41, 'done')]),
  ]
  assert.deepEqual(collectExpandableIds(tree), [1, 11, 4])
})

test('parseCollapsedIds / serializeCollapsedIds / pruneCollapsedIds handle invalid and stale values safely', () => {
  assert.deepEqual([...parseCollapsedIds(null)], [])
  assert.deepEqual([...parseCollapsedIds('')], [])
  assert.deepEqual([...parseCollapsedIds('{bad json')], [])
  assert.deepEqual([...parseCollapsedIds('{"a":1}')], [])
  assert.deepEqual([...parseCollapsedIds('[3, -1, 0, "x", 1.5, 1, 3, 2]')], [3, 1, 2])
  assert.equal(serializeCollapsedIds(new Set([5, 1, 3, -2, 0])), '[1,3,5]')

  const pruned = pruneCollapsedIds(new Set([1, 2, 99]), new Set([2, 3]))
  assert.deepEqual([...pruned], [2])
  assert.deepEqual([...pruneCollapsedIds(new Set([1, 2]), new Set())], [])
})

test('collectAncestorIdsOfMatches expands ancestors of matched descendants', () => {
  const tree = [
    mkNode(1, 'todo', [
      mkNode(11, 'todo', [mkNode(111, 'todo')]),
      mkNode(12, 'todo'),
    ]),
    mkNode(2, 'todo', [mkNode(21, 'todo')]),
  ]
  const ancestors = collectAncestorIdsOfMatches(tree, new Set([111]))
  assert.deepEqual([...ancestors].sort((a, b) => a - b), [1, 11])

  const rootMatchOnly = collectAncestorIdsOfMatches(tree, new Set([2]))
  assert.deepEqual([...rootMatchOnly], [])
})

test('collectAncestorIdsOfId returns root-to-parent chain without target itself', () => {
  const tree = [
    mkNode(1, 'todo', [
      mkNode(11, 'todo', [mkNode(111, 'todo')]),
    ]),
    mkNode(2, 'todo'),
  ]
  assert.deepEqual(collectAncestorIdsOfId(tree, 111), [1, 11])
  assert.deepEqual(collectAncestorIdsOfId(tree, 1), [])
  assert.deepEqual(collectAncestorIdsOfId(tree, 999), [])
})

test('isNodeCollapsed respects forced expansion and areAllCollapsed checks full list', () => {
  const collapsed = new Set([1, 11])
  assert.equal(isNodeCollapsed(1, collapsed, new Set()), true)
  assert.equal(isNodeCollapsed(1, collapsed, new Set([1])), false)
  assert.equal(isNodeCollapsed(2, collapsed, new Set()), false)

  assert.equal(areAllCollapsed([], collapsed), false)
  assert.equal(areAllCollapsed([1, 11], collapsed), true)
  assert.equal(areAllCollapsed([1, 11, 4], collapsed), false)
})
