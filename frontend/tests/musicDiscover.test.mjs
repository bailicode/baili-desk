import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

import { normalizeMusicDiscoveryResult, resolveDiscoverViewState } from '../src/utils/musicDiscover.js'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const readSrc = (rel) => readFileSync(resolve(ROOT, rel), 'utf8')

test('normalizeMusicDiscoveryResult converts legacy Go null slices into empty arrays', () => {
  const legacyLoggedOut = {
    hot_playlists: null,
    personal_playlists: null,
    daily_tracks: null,
    charts: null,
    reason: 'logged_out',
    message: '尚未登录音乐模块',
  }
  const normalized = normalizeMusicDiscoveryResult(legacyLoggedOut)
  assert.deepEqual(normalized.hot_playlists, [])
  assert.deepEqual(normalized.personal_playlists, [])
  assert.deepEqual(normalized.daily_tracks, [])
  assert.deepEqual(normalized.charts, [])
  assert.equal(normalized.reason, 'logged_out')
  assert.equal(normalized.message, '尚未登录音乐模块')
})

test('normalizeMusicDiscoveryResult handles null/undefined and preserves populated arrays', () => {
  for (const input of [null, undefined, 'invalid']) {
    const res = normalizeMusicDiscoveryResult(input)
    assert.deepEqual(res, {
      hot_playlists: [],
      personal_playlists: [],
      daily_tracks: [],
      charts: [],
      reason: '',
      message: '',
    })
  }

  const hot = [{ id: '1', name: 'Hot', cover_url: '', track_count: 10, play_count: 99, update_frequency: '', description: '' }]
  const populated = normalizeMusicDiscoveryResult({
    hot_playlists: hot,
    personal_playlists: null,
    daily_tracks: [],
    charts: undefined,
    reason: 'ok',
    message: 'ok',
  })
  assert.deepEqual(populated.hot_playlists, hot)
  assert.deepEqual(populated.personal_playlists, [])
  assert.deepEqual(populated.daily_tracks, [])
  assert.deepEqual(populated.charts, [])
})

test('resolveDiscoverViewState distinguishes loading, logged-out, credential-invalid, unavailable, empty, and ready', () => {
  assert.equal(resolveDiscoverViewState({ reason: 'logged_out' }, true), 'loading')
  assert.equal(resolveDiscoverViewState({ reason: 'logged_out' }, false), 'logged-out')
  assert.equal(resolveDiscoverViewState({ reason: 'credential_invalid' }, false), 'credential-invalid')
  assert.equal(resolveDiscoverViewState({ reason: 'unavailable' }, false), 'unavailable')
  assert.equal(resolveDiscoverViewState({ reason: 'playlist_unavailable' }, false), 'unavailable')
  assert.equal(resolveDiscoverViewState({ reason: 'empty' }, false), 'empty')
  assert.equal(resolveDiscoverViewState({ reason: 'ok' }, false), 'ready')
  assert.equal(resolveDiscoverViewState(null, false), 'ready')
})

test('MusicDiscoverView and all music entry points use shared in-place QR dialog with privacy assurance', () => {
  const discover = readSrc('src/views/MusicDiscoverView.vue')
  const loggedOutIdx = discover.indexOf("viewState === 'logged-out'")
  const hotSectionIdx = discover.indexOf("t('music.discover.hotTitle')")
  assert.ok(loggedOutIdx > 0, 'MusicDiscoverView must render a dedicated logged-out state')
  assert.ok(hotSectionIdx > loggedOutIdx, 'logged-out state must be handled before discovery sections')
  assert.match(discover, /openLoginDialog\(\)/, 'MusicDiscoverView must open QR dialog directly in place')
  assert.match(discover, /useTabActive\(/, 'MusicDiscoverView must handle KeepAlive activation')
  assert.match(discover, /authRevision/, 'MusicDiscoverView must refresh when music auth state changes')
  assert.match(discover, /normalizeMusicDiscoveryResult/, 'MusicDiscoverView must normalize discovery payloads')

  const qrDialog = readSrc('src/components/MusicQRDialog.vue')
  assert.match(qrDialog, /destroy-on-close/, 'MusicQRDialog must specify destroy-on-close')
  assert.match(qrDialog, /music\.login\.privacyNote/, 'MusicQRDialog must show official/local privacy notice')
  assert.match(qrDialog, /notifyAuthChanged\(\)/, 'MusicQRDialog must broadcast auth changes on login success')

  const mainLayout = readSrc('src/layouts/MainLayout.vue')
  assert.match(mainLayout, /defineAsyncComponent\([\s\S]*?MusicQRDialog\.vue/, 'MainLayout must lazy-load MusicQRDialog')
  assert.match(mainLayout, /<MusicQRDialog\s+v-if="player\.qrDialogOpen"\s*\/>/, 'MainLayout must mount MusicQRDialog when open')

  for (const rel of [
    'src/views/MusicPlaylistsView.vue',
    'src/views/MusicSearchView.vue',
    'src/views/MusicPlayerView.vue',
    'src/components/NowPlayingCard.vue',
    'src/components/MusicLoginPanel.vue',
  ]) {
    assert.match(readSrc(rel), /openLoginDialog\(\)/, `${rel} must trigger shared QR login dialog`)
  }

  const settings = readSrc('src/views/SettingsView.vue')
  assert.match(settings, /takePendingSettingsTab\(\)/, 'SettingsView must consume pending settings tab handoff')
})
