import assert from 'node:assert/strict'
import test from 'node:test'

import { musicCoverThumb } from '../src/utils/music-cover.js'

test('musicCoverThumb appends ?param=SIZEySIZE for NetEase CDN URLs', () => {
  assert.equal(
    musicCoverThumb('https://p1.music.126.net/abc/123.jpg', 80),
    'https://p1.music.126.net/abc/123.jpg?param=80y80',
  )
  assert.equal(
    musicCoverThumb('https://p2.music.126.net/abc/123.jpg?type=1', 240),
    'https://p2.music.126.net/abc/123.jpg?type=1&param=240y240',
  )
  // Already resized URLs remain untouched.
  assert.equal(
    musicCoverThumb('https://p1.music.126.net/abc/123.jpg?param=120y120', 80),
    'https://p1.music.126.net/abc/123.jpg?param=120y120',
  )
  // Clamps tiny sizes to at least 32px.
  assert.equal(
    musicCoverThumb('https://p1.music.126.net/abc/123.jpg', 10),
    'https://p1.music.126.net/abc/123.jpg?param=32y32',
  )
})

test('musicCoverThumb preserves non-NetEase and empty URLs', () => {
  assert.equal(musicCoverThumb(''), '')
  assert.equal(musicCoverThumb('https://example.com/a.png', 80), 'https://example.com/a.png')
  assert.equal(musicCoverThumb('data:image/png;base64,AAA', 80), 'data:image/png;base64,AAA')
})
