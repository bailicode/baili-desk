import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { reconcileExpandedKeys } from '../src/utils/navigation-expand.js'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const readSrc = (rel) => readFileSync(resolve(ROOT, rel), 'utf8')

const SAMPLE_NODES = [
  { id: 'page-home', kind: 'page' },
  { id: 'group-todo', kind: 'group' },
  { id: 'group-notes', kind: 'group' },
  { id: 'group-system', kind: 'group' },
]

test('reconcileExpandedKeys expands all groups only on initial load', () => {
  assert.deepEqual(reconcileExpandedKeys(SAMPLE_NODES, [], false), [
    'group-todo',
    'group-notes',
    'group-system',
  ])
})

test('reconcileExpandedKeys keeps all collapsed when saving settings', () => {
  assert.deepEqual(reconcileExpandedKeys(SAMPLE_NODES, [], true), [])
})

test('reconcileExpandedKeys preserves partial expansion, drops removed groups, and never expands newly added groups', () => {
  const updatedNodes = [
    { id: 'page-home', kind: 'page' },
    { id: 'group-notes', kind: 'group' },
    { id: 'group-system', kind: 'group' },
    { id: 'group-music', kind: 'group' },
  ]
  assert.deepEqual(
    reconcileExpandedKeys(updatedNodes, ['group-system', 'group-todo', 'group-system'], true),
    ['group-system'],
  )
})

test('navigation store and app refreshBootstrap preserve expanded groups across saves', () => {
  const navTs = readSrc('src/stores/navigation.ts')
  assert.match(navTs, /reconcileExpandedKeys/, 'navigation.ts must delegate expansion reconciliation to reconcileExpandedKeys')
  assert.match(navTs, /preserveExpanded\?:\s*boolean/, 'navigation.ts setTree must accept preserveExpanded option')

  const appTs = readSrc('src/stores/app.ts')
  const refreshMatches = appTs.match(/setTree\([\s\S]{0,160}?preserveExpanded:\s*true/g) ?? []
  assert.ok(refreshMatches.length >= 2, 'app.ts refreshBootstrap must pass preserveExpanded: true in both preview and Wails branches')
})
