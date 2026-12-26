import assert from 'node:assert/strict'
import test from 'node:test'

import { LUNAR_DAY_NAMES as RULES_DAYS, LUNAR_MONTH_NAMES as RULES_MONTHS } from '../src/utils/countdown-rules.js'
import { LUNAR_DAY_NAMES, LUNAR_MONTH_NAMES } from '../src/utils/lunar-names.js'
import {
  DEFAULT_RECYCLE_VIEW_THRESHOLD,
  shouldTriggerForegroundRecycle,
  shouldTriggerTraySleep,
} from '../src/utils/memory-recycle.js'

const baseState = () => ({
  remainingTabCount: 1,
  visitedViewCount: DEFAULT_RECYCLE_VIEW_THRESHOLD,
  isPlayingAudio: false,
  hasActiveHealthLock: false,
  dirtyKeysCount: 0,
  hasUnsavedNoteDraft: false,
})

test('shouldTriggerForegroundRecycle allows clean reset after visiting enough views', () => {
  assert.equal(shouldTriggerForegroundRecycle(baseState()), true)
})

test('shouldTriggerForegroundRecycle enforces all 4 safety guards and tab thresholds', () => {
  assert.equal(shouldTriggerForegroundRecycle({ ...baseState(), remainingTabCount: 2 }), false)
  assert.equal(
    shouldTriggerForegroundRecycle({
      ...baseState(),
      visitedViewCount: DEFAULT_RECYCLE_VIEW_THRESHOLD - 1,
    }),
    false,
  )
  assert.equal(shouldTriggerForegroundRecycle({ ...baseState(), isPlayingAudio: true }), false)
  assert.equal(shouldTriggerForegroundRecycle({ ...baseState(), hasActiveHealthLock: true }), false)
  assert.equal(shouldTriggerForegroundRecycle({ ...baseState(), dirtyKeysCount: 1 }), false)
  assert.equal(shouldTriggerForegroundRecycle({ ...baseState(), hasUnsavedNoteDraft: true }), false)
})

test('shouldTriggerTraySleep enforces all 4 safety guards', () => {
  assert.equal(shouldTriggerTraySleep(baseState()), true)
  assert.equal(shouldTriggerTraySleep({ ...baseState(), isPlayingAudio: true }), false)
  assert.equal(shouldTriggerTraySleep({ ...baseState(), hasActiveHealthLock: true }), false)
  assert.equal(shouldTriggerTraySleep({ ...baseState(), dirtyKeysCount: 1 }), false)
  assert.equal(shouldTriggerTraySleep({ ...baseState(), hasUnsavedNoteDraft: true }), false)
})

test('lunar-names.js stays identical to countdown-rules.js re-exports', () => {
  assert.deepEqual(LUNAR_MONTH_NAMES, RULES_MONTHS)
  assert.deepEqual(LUNAR_DAY_NAMES, RULES_DAYS)
  assert.equal(LUNAR_MONTH_NAMES.length, 12)
  assert.equal(LUNAR_DAY_NAMES.length, 30)
})
