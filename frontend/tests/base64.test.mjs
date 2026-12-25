import assert from 'node:assert/strict'
import test from 'node:test'

import { bytesToBase64 } from '../src/utils/base64.js'

test('bytesToBase64 matches Buffer across empty, small, and multi-chunk buffers', () => {
  assert.equal(bytesToBase64(new Uint8Array(0)), '')

  const small = new Uint8Array([0, 1, 2, 127, 128, 254, 255])
  assert.equal(bytesToBase64(small), Buffer.from(small).toString('base64'))

  const large = new Uint8Array(100 * 1024 + 13)
  for (let i = 0; i < large.length; i++) large[i] = (i * 31 + 7) & 0xff
  assert.equal(bytesToBase64(large), Buffer.from(large).toString('base64'))
})
