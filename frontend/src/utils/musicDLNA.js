/**
 * Pure DLNA transport state reconciliation and progress interpolation helpers.
 * Kept in plain JS so node --test can execute unit tests directly without transpilation.
 */

const SEEK_GRACE_MS = 3000

/**
 * Returns true when the renderer is actively playing or buffering.
 */
export function isDLNAActiveTransport(state) {
  const s = typeof state === 'string' ? state.trim().toUpperCase() : ''
  return s === 'PLAYING' || s === 'TRANSITIONING'
}

/**
 * Returns true when the renderer reports stopped or empty media.
 */
export function isDLNAStoppedTransport(state) {
  const s = typeof state === 'string' ? state.trim().toUpperCase() : ''
  return s === 'STOPPED' || s === 'NO_MEDIA_PRESENT'
}

/**
 * Reconciles a polled MusicDLNAStatus snapshot against previous client state.
 */
export function reconcileDLNAStatus(prev, status, nowMs) {
  const transportState =
    typeof status?.transport_state === 'string' && status.transport_state.trim() !== ''
      ? status.transport_state.trim().toUpperCase()
      : prev.transportState || ''
  const transportStatus =
    typeof status?.transport_status === 'string' ? status.transport_status.trim().toUpperCase() : ''

  let duration = prev.duration || 0
  if (
    typeof status?.duration_sec === 'number' &&
    Number.isFinite(status.duration_sec) &&
    status.duration_sec > 0 &&
    duration <= 0
  ) {
    duration = status.duration_sec
  }

  const inSeekGrace = prev.lastSeekAtMs > 0 && nowMs - prev.lastSeekAtMs < SEEK_GRACE_MS

  let currentTime = prev.currentTime || 0
  if (typeof status?.position_sec === 'number' && Number.isFinite(status.position_sec) && status.position_sec >= 0) {
    if (inSeekGrace && prev.lastSeekTarget >= 0 && Math.abs(status.position_sec - prev.lastSeekTarget) > 3) {
      currentTime = prev.currentTime
    } else {
      currentTime = duration > 0 ? Math.min(status.position_sec, duration) : status.position_sec
    }
  }

  let hasProgressed = Boolean(prev.hasProgressed)
  if (transportState === 'PLAYING' || (typeof status?.position_sec === 'number' && status.position_sec > 0)) {
    hasProgressed = true
  }

  let stoppedAtZeroPolls = prev.stoppedAtZeroPolls || 0
  let isPlaying = isDLNAActiveTransport(transportState)
  let event = 'none'

  if (transportStatus === 'ERROR_OCCURRED') {
    isPlaying = false
    event = 'stalled'
    stoppedAtZeroPolls = 0
  } else if (isDLNAStoppedTransport(transportState)) {
    isPlaying = false
    const nearEnd = duration > 0 && currentTime >= Math.max(0, duration - 5)
    if (hasProgressed && (prev.currentTime >= 3 || currentTime >= 3 || nearEnd)) {
      event = 'ended'
      stoppedAtZeroPolls = 0
    } else if (!hasProgressed && currentTime === 0) {
      stoppedAtZeroPolls += 1
      if (stoppedAtZeroPolls >= 2) {
        event = 'stalled'
      }
    } else {
      stoppedAtZeroPolls = 0
    }
  } else {
    stoppedAtZeroPolls = 0
  }

  return {
    currentTime,
    duration,
    isPlaying,
    transportState,
    hasProgressed,
    stoppedAtZeroPolls,
    event,
  }
}

/**
 * Smoothly advances DLNA playback progress only while actively PLAYING.
 */
export function tickDLNAProgress(currentTime, duration, elapsedSec, isPlaying, transportState) {
  const base = Number.isFinite(currentTime) && currentTime >= 0 ? currentTime : 0
  const state = typeof transportState === 'string' ? transportState.trim().toUpperCase() : ''
  if (!isPlaying || state !== 'PLAYING') return base
  const step = Number.isFinite(elapsedSec) && elapsedSec > 0 ? elapsedSec : 0
  const next = base + step
  if (Number.isFinite(duration) && duration > 0) {
    return Math.min(next, duration)
  }
  return next
}
