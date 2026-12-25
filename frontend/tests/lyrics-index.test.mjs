import assert from 'node:assert/strict'
import test from 'node:test'

import { findActiveLineIndex, findActiveWordIndex, normalizeLyricLines } from '../src/utils/lyrics-index.js'

test('normalizeLyricLines precomputes words and plainText', () => {
  const prepared = normalizeLyricLines([
    { start_ms: 1000, end_ms: 2000, text: 'hello', words: [] },
    {
      start_ms: 2500,
      end_ms: 4000,
      text: '',
      words: [
        { text: '世', start_ms: 2500, end_ms: 3000 },
        { text: '界', start_ms: 3000, end_ms: 4000 },
      ],
    },
  ])
  assert.equal(prepared.length, 2)
  assert.equal(prepared[0].words.length, 1)
  assert.equal(prepared[0].plainText, 'hello')
  assert.equal(prepared[1].plainText, '世界')
})

test('findActiveLineIndex and findActiveWordIndex use binary search boundaries', () => {
  const prepared = normalizeLyricLines([
    { start_ms: 1000, end_ms: 2000, text: 'a', words: [] },
    { start_ms: 2000, end_ms: 3000, text: 'b', words: [] },
    { start_ms: 5000, end_ms: 6000, text: 'c', words: [] },
  ])
  assert.equal(findActiveLineIndex(prepared, 500), -1)
  assert.equal(findActiveLineIndex(prepared, 1000), 0)
  assert.equal(findActiveLineIndex(prepared, 1999), 0)
  assert.equal(findActiveLineIndex(prepared, 2000), 1)
  assert.equal(findActiveLineIndex(prepared, 4999), 1)
  assert.equal(findActiveLineIndex(prepared, 9000), 2)

  const words = [
    { text: 'one', start_ms: 100, end_ms: 200 },
    { text: 'two', start_ms: 200, end_ms: 300 },
    { text: 'three', start_ms: 450, end_ms: 600 },
  ]
  assert.equal(findActiveWordIndex(words, 50), -1)
  assert.equal(findActiveWordIndex(words, 100), 0)
  assert.equal(findActiveWordIndex(words, 300), 1)
  assert.equal(findActiveWordIndex(words, 450), 2)
})
