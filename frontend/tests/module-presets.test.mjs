import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import {
  MODULE_KEYS,
  MODULE_PRESETS,
  countEnabledModules,
  detectMatchingPreset,
  filterMenuByModules,
  presetModulesById,
} from '../src/utils/module-presets.js'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '../..')

test('MODULE_KEYS stays in parity with Go internal/modules/config.go', () => {
  const goSrc = readFileSync(resolve(ROOT, 'internal/modules/config.go'), 'utf8')
  const goIds = [...goSrc.matchAll(/^\s+\w+\s+=\s+"([a-z]+)"$/gm)]
    .map((m) => m[1])
    .filter((id) => id !== 'system')
    .sort()
  assert.deepEqual([...MODULE_KEYS].sort(), goIds)
})

test('MODULE_PRESETS defines all 5 role presets with expected modules', () => {
  assert.deepEqual(
    MODULE_PRESETS.map((p) => p.id),
    ['developer', 'general', 'investor', 'minimal', 'all'],
  )

  const enabledOf = (id) => {
    const mods = presetModulesById(id)
    return MODULE_KEYS.filter((k) => mods[k]).sort()
  }

  assert.deepEqual(enabledOf('developer'), ['ainews', 'health', 'notes', 'todo', 'tools', 'trendshift'])
  assert.deepEqual(enabledOf('general'), ['health', 'music', 'notes', 'todo'])
  assert.deepEqual(enabledOf('investor'), ['ainews', 'health', 'invest', 'notes', 'todo'])
  assert.deepEqual(enabledOf('minimal'), ['health', 'notes', 'todo'])
  assert.deepEqual(enabledOf('all'), [...MODULE_KEYS].sort())

  assert.equal(countEnabledModules(presetModulesById('developer')), 6)
  assert.equal(countEnabledModules(presetModulesById('general')), 4)
  assert.equal(countEnabledModules(presetModulesById('investor')), 5)
  assert.equal(countEnabledModules(presetModulesById('minimal')), 3)
  assert.equal(countEnabledModules(presetModulesById('all')), 8)
})

test('detectMatchingPreset matches each role preset and returns null for custom mix', () => {
  for (const preset of MODULE_PRESETS) {
    assert.equal(detectMatchingPreset(presetModulesById(preset.id)), preset.id)
  }
  const custom = presetModulesById('general')
  custom.tools = true
  assert.equal(detectMatchingPreset(custom), null)
  assert.equal(detectMatchingPreset(null), null)
})

test('filterMenuByModules keeps home and system while hiding disabled groups', () => {
  const menu = [
    { id: 'page.home' },
    { id: 'group.demo' },
    { id: 'group.invest' },
    { id: 'group.music' },
    { id: 'group.notes' },
    { id: 'group.trendshift' },
    { id: 'group.ainews' },
    { id: 'group.health' },
    { id: 'group.tools' },
    { id: 'group.system' },
  ]
  const filtered = filterMenuByModules(menu, presetModulesById('general'))
  assert.deepEqual(
    filtered.map((n) => n.id),
    ['page.home', 'group.demo', 'group.music', 'group.notes', 'group.health', 'group.system'],
  )
})
