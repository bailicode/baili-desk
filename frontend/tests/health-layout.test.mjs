import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const readSrc = (rel) => readFileSync(resolve(ROOT, rel), 'utf8')

test('HealthOverviewView uses ElPopconfirm for deleting custom tasks instead of nested ElMessageBox', () => {
  const src = readSrc('src/views/HealthOverviewView.vue')

  assert.match(src, /\bElPopconfirm\b/, 'HealthOverviewView must import ElPopconfirm')
  assert.match(
    src,
    /element-plus\/es\/components\/popconfirm\/style\/css/,
    'HealthOverviewView must import popconfirm CSS on demand',
  )
  assert.match(
    src,
    /<el-popconfirm[\s\S]*?@confirm="deleteTaskConfirmed\(taskForm\)"/,
    'Edit dialog delete button must be wrapped in el-popconfirm',
  )
  assert.match(src, /destroy-on-close/, 'Edit dialog must retain destroy-on-close')

  const handlerMatch = src.match(/async function deleteTaskConfirmed[\s\S]*?\n\}/)
  assert.ok(handlerMatch, 'deleteTaskConfirmed handler must exist')
  assert.doesNotMatch(
    handlerMatch[0],
    /ElMessageBox/,
    'deleteTaskConfirmed must not open a second-layer ElMessageBox modal',
  )
  assert.doesNotMatch(
    src,
    /confirmDeleteTask/,
    'legacy modal-on-modal confirmDeleteTask must be removed',
  )
  assert.match(
    src,
    /async function confirmRestoreDefaultTasks/,
    'confirmRestoreDefaultTasks should remain intact',
  )
})
