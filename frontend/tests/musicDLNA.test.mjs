import assert from 'node:assert/strict'
import test from 'node:test'

import {
  isDLNAActiveTransport,
  isDLNAStoppedTransport,
  reconcileDLNAStatus,
  tickDLNAProgress,
} from '../src/utils/musicDLNA.js'

const basePrev = {
  currentTime: 0,
  duration: 200,
  transportState: 'TRANSITIONING',
  hasProgressed: false,
  stoppedAtZeroPolls: 0,
  lastSeekAtMs: 0,
  lastSeekTarget: -1,
}

test('active and stopped transport helpers normalize case', () => {
  assert.equal(isDLNAActiveTransport('PLAYING'), true)
  assert.equal(isDLNAActiveTransport('transitioning'), true)
  assert.equal(isDLNAActiveTransport('PAUSED_PLAYBACK'), false)
  assert.equal(isDLNAStoppedTransport('STOPPED'), true)
  assert.equal(isDLNAStoppedTransport('no_media_present'), true)
  assert.equal(isDLNAStoppedTransport('PLAYING'), false)
})

test('reconcileDLNAStatus keeps TRANSITIONING playing and backfills duration', () => {
  const next = reconcileDLNAStatus(
    { ...basePrev, duration: 0 },
    { transport_state: 'TRANSITIONING', position_sec: 0, duration_sec: 185 },
    1000,
  )
  assert.equal(next.isPlaying, true)
  assert.equal(next.duration, 185)
  assert.equal(next.event, 'none')
  assert.equal(next.hasProgressed, false)
})

test('reconcileDLNAStatus honors seek grace window', () => {
  const next = reconcileDLNAStatus(
    {
      ...basePrev,
      currentTime: 90,
      transportState: 'PLAYING',
      hasProgressed: true,
      lastSeekAtMs: 10000,
      lastSeekTarget: 90,
    },
    { transport_state: 'PLAYING', position_sec: 12 },
    11500,
  )
  assert.equal(next.currentTime, 90)
  assert.equal(next.event, 'none')

  const afterGrace = reconcileDLNAStatus(
    {
      ...basePrev,
      currentTime: 90,
      transportState: 'PLAYING',
      hasProgressed: true,
      lastSeekAtMs: 10000,
      lastSeekTarget: 90,
    },
    { transport_state: 'PLAYING', position_sec: 92 },
    14000,
  )
  assert.equal(afterGrace.currentTime, 92)
})

test('reconcileDLNAStatus detects track end after playback progressed', () => {
  const next = reconcileDLNAStatus(
    {
      ...basePrev,
      currentTime: 198,
      duration: 200,
      transportState: 'PLAYING',
      hasProgressed: true,
    },
    { transport_state: 'STOPPED', position_sec: 0 },
    20000,
  )
  assert.equal(next.isPlaying, false)
  assert.equal(next.event, 'ended')
})

test('reconcileDLNAStatus detects startup stall after two STOPPED polls at 0s or ERROR_OCCURRED', () => {
  const poll1 = reconcileDLNAStatus(
    basePrev,
    { transport_state: 'STOPPED', position_sec: 0 },
    2000,
  )
  assert.equal(poll1.event, 'none')
  assert.equal(poll1.stoppedAtZeroPolls, 1)

  const poll2 = reconcileDLNAStatus(
    { ...basePrev, stoppedAtZeroPolls: poll1.stoppedAtZeroPolls, transportState: poll1.transportState },
    { transport_state: 'STOPPED', position_sec: 0 },
    4000,
  )
  assert.equal(poll2.event, 'stalled')
  assert.equal(poll2.isPlaying, false)

  const errPoll = reconcileDLNAStatus(
    { ...basePrev, hasProgressed: true, currentTime: 15 },
    { transport_state: 'PLAYING', transport_status: 'ERROR_OCCURRED', position_sec: 15 },
    6000,
  )
  assert.equal(errPoll.event, 'stalled')
  assert.equal(errPoll.isPlaying, false)
})

test('tickDLNAProgress advances only while PLAYING and clamps to duration', () => {
  assert.equal(tickDLNAProgress(10, 200, 1, true, 'PLAYING'), 11)
  assert.equal(tickDLNAProgress(199.5, 200, 1, true, 'PLAYING'), 200)
  assert.equal(tickDLNAProgress(10, 200, 1, true, 'TRANSITIONING'), 10)
  assert.equal(tickDLNAProgress(10, 200, 1, false, 'PAUSED_PLAYBACK'), 10)
})
