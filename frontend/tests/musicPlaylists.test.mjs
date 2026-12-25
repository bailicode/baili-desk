import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

import { resolvePlayAllOutcome } from '../src/utils/musicPlaylists.js'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const readSrc = (rel) => readFileSync(resolve(ROOT, rel), 'utf8')

const MESSAGES = {
  playFailedMessage: '播放失败，请稍后重试',
  emptyMessage: '这张歌单还没有曲目',
}

test('resolvePlayAllOutcome returns filtered valid tracks when reason and first.reason are ok', () => {
  const validTrack = { id: 't1', title: 'Song 1', artist: 'A', album: 'B', cover_url: '', duration_ms: 1000 }
  const outcome = resolvePlayAllOutcome(
    {
      playlist_id: 'p1',
      tracks: [validTrack, null, { id: '', title: 'bad' }],
      first: { track_id: 't1', duration_ms: 1000, reason: 'ok', message: 'ok' },
      reason: 'ok',
      message: '已将 1 首曲目加入播放队列',
    },
    MESSAGES,
  )
  assert.deepEqual(outcome, {
    ok: true,
    tracks: [validTrack],
    notice: '',
    reason: 'ok',
  })
})

test('resolvePlayAllOutcome preserves non-ok first.reason notice while still returning tracks', () => {
  const track = { id: 't1', title: 'Song 1', artist: 'A', album: 'B', cover_url: '', duration_ms: 1000 }
  const outcome = resolvePlayAllOutcome(
    {
      playlist_id: 'p1',
      tracks: [track],
      first: { track_id: 't1', duration_ms: 0, reason: 'track_unavailable', message: '首曲不可播' },
      reason: 'ok',
      message: '首曲暂时不可播，已加入队列',
    },
    MESSAGES,
  )
  assert.deepEqual(outcome, {
    ok: true,
    tracks: [track],
    notice: '首曲暂时不可播，已加入队列',
    reason: 'track_unavailable',
  })
})

test('resolvePlayAllOutcome returns failure for non-ok reasons and malformed payloads', () => {
  for (const reason of ['logged_out', 'credential_invalid', 'unavailable', 'track_unavailable']) {
    const withMsg = resolvePlayAllOutcome({ reason, message: `err:${reason}`, tracks: [{ id: 't1' }] }, MESSAGES)
    assert.deepEqual(withMsg, { ok: false, tracks: [], notice: `err:${reason}`, reason })

    const withoutMsg = resolvePlayAllOutcome({ reason, message: '', tracks: [] }, MESSAGES)
    assert.deepEqual(withoutMsg, { ok: false, tracks: [], notice: MESSAGES.playFailedMessage, reason })
  }

  for (const bad of [null, undefined, 'invalid']) {
    assert.deepEqual(resolvePlayAllOutcome(bad, MESSAGES), {
      ok: false,
      tracks: [],
      notice: MESSAGES.playFailedMessage,
      reason: 'unavailable',
    })
  }
})

test('resolvePlayAllOutcome returns empty failure when reason is ok but no valid tracks exist', () => {
  assert.deepEqual(
    resolvePlayAllOutcome({ reason: 'ok', message: '', tracks: [] }, MESSAGES),
    { ok: false, tracks: [], notice: MESSAGES.emptyMessage, reason: 'empty' },
  )
  assert.deepEqual(
    resolvePlayAllOutcome({ reason: 'ok', message: '歌单为空', tracks: [null, { id: '' }] }, MESSAGES),
    { ok: false, tracks: [], notice: '歌单为空', reason: 'empty' },
  )
})

test('MusicPlaylistsView separates cover play button from playlist card open action', () => {
  const src = readSrc('src/views/MusicPlaylistsView.vue')

  assert.doesNotMatch(
    src,
    /<span\s+class="card-play"/,
    'cover play icon must be a real <button>, not a decorative <span>',
  )

  assert.doesNotMatch(
    src,
    /<button[^>]*class="playlist-card\b/,
    'playlist card must be a <div> with role="button" so it does not nest interactive buttons',
  )

  const cardMatch = src.match(/<div\b[^>]*class="playlist-card music-card"[^>]*>/)
  assert.ok(cardMatch, 'playlist card must be a <div class="playlist-card music-card">')
  const cardTag = cardMatch[0]
  assert.match(cardTag, /role="button"/, 'playlist card must expose role="button"')
  assert.match(cardTag, /tabindex="0"/, 'playlist card must be keyboard focusable')
  assert.match(cardTag, /@click="openPlaylist\(playlist\)"/, 'clicking card opens playlist detail')
  assert.match(cardTag, /@keydown\.enter\.self="openPlaylist\(playlist\)"/, 'Enter on card self opens playlist detail')
  assert.match(cardTag, /@keydown\.space\.self\.prevent="openPlaylist\(playlist\)"/, 'Space on card self opens playlist detail')

  const playBtnMatch = src.match(/<button\b[^>]*class="card-play"[^>]*>/)
  assert.ok(playBtnMatch, 'cover play icon must be a <button class="card-play">')
  const playBtnTag = playBtnMatch[0]
  assert.match(playBtnTag, /type="button"/, 'play button must declare type="button"')
  assert.match(playBtnTag, /@click\.stop="playPlaylistDirect\(playlist\)"/, 'play button must stop propagation and play directly')
  assert.match(
    playBtnTag,
    /:aria-label="t\('music\.playlists\.playAria',\s*\{\s*name:\s*playlist\.name\s*\}\)"/,
    'play button must have localized aria-label',
  )
  assert.doesNotMatch(
    playBtnTag,
    /:disabled=/,
    'play button must not bind native :disabled so rapid clicks still hit @click.stop and never leak to openPlaylist',
  )

  assert.match(src, /v-if="playNotice"/, 'list view must render a non-destructive playNotice banner on direct-play errors')
  assert.match(
    src,
    /needsMusicLogin\(playNoticeReason\)/,
    'list view playNotice banner must offer login recovery when auth is missing or expired',
  )
})
