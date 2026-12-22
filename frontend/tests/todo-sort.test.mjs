import assert from 'node:assert/strict'
import test from 'node:test'

import { effectiveCreatedAt, sortTodoTree } from '../src/utils/todo-sort.js'

const mk = (id, title, createdAt, orderNo = createdAt, dueAt = 0, children = []) => ({
  id,
  parentId: 0,
  title,
  createdAt,
  orderNo,
  dueAt,
  status: 'todo',
  done: false,
  children,
})

test('effectiveCreatedAt propagates newest descendant createdAt upward', () => {
  const leaf = mk(111, 'grandchild', 500)
  const child = mk(11, 'child', 200, 200, 0, [leaf])
  const root = mk(1, 'root', 100, 100, 0, [child])
  assert.equal(effectiveCreatedAt(leaf), 500)
  assert.equal(effectiveCreatedAt(child), 500)
  assert.equal(effectiveCreatedAt(root), 500)
})

test('manual sort respects orderNo and bubbles parent via latest subtask createdAt on tie', () => {
  const olderParentWithNewSub = mk(1, 'A', 100, 300, 0, [
    mk(11, 'sub-1', 150, 150),
    mk(12, 'sub-2', 500, 500),
  ])
  const newerRoot = mk(2, 'B', 300, 300)
  const manuallyPinnedRoot = mk(3, 'C', 50, 999)

  const roots = [olderParentWithNewSub, newerRoot, manuallyPinnedRoot]
  sortTodoTree(roots, 'manual')
  assert.deepEqual(roots.map((n) => n.id), [3, 1, 2])
  // Subtasks under the same parent preserve their own order (sub-2 newer than sub-1)
  assert.deepEqual(olderParentWithNewSub.children.map((c) => c.id), [12, 11])
})

test('created sort floats parent with newer subtask above newer root without affecting sibling subtasks', () => {
  const oldRoot = mk(1, 'Old', 100, 100, 0, [
    mk(11, 'first', 200, 200),
    mk(12, 'second', 450, 450),
  ])
  const midRoot = mk(2, 'Mid', 300, 300)
  const roots = [midRoot, oldRoot]
  sortTodoTree(roots, 'created')
  assert.deepEqual(roots.map((n) => n.id), [1, 2])
  assert.deepEqual(oldRoot.children.map((c) => c.id), [12, 11])
})

test('due sort keeps dated tasks before undated and falls back to effectiveCreatedAt', () => {
  const undatedOldWithFreshSub = mk(1, 'UndatedOld', 100, 100, 0, [mk(11, 'sub', 600, 600)])
  const undatedNew = mk(2, 'UndatedNew', 300, 300, 0)
  const datedLater = mk(3, 'DatedLater', 50, 50, 2000)
  const datedSoon = mk(4, 'DatedSoon', 50, 50, 1000)
  const roots = [undatedNew, datedLater, undatedOldWithFreshSub, datedSoon]
  sortTodoTree(roots, 'due')
  assert.deepEqual(roots.map((n) => n.id), [4, 3, 1, 2])
})

test('title sort orders deterministically by title then id desc', () => {
  const roots = [mk(1, 'Beta', 100), mk(2, 'Alpha', 100), mk(5, 'Alpha', 100)]
  sortTodoTree(roots, 'title')
  assert.deepEqual(roots.map((n) => n.id), [5, 2, 1])
})
