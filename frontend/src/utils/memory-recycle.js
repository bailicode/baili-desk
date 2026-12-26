/**
 * Pure decision helpers for cross-origin WebView2 Renderer recycle (B1).
 *
 * Shared by tabs.ts (foreground closeAll / last-tab close), ViewContainer.vue
 * (30s tray-hide sleep), and Node unit tests.
 */
export const DEFAULT_RECYCLE_VIEW_THRESHOLD = 6

/**
 * Returns true when closing tabs down to at most one tab (e.g. dashboard only)
 * should trigger a theme-matched cross-origin /__reset recycle to release
 * accumulated V8 ModuleMap/JIT, CSSOM, and PartitionAlloc high-water marks.
 */
export function shouldTriggerForegroundRecycle(state) {
  if (!state || typeof state !== 'object') return false
  const threshold = Number.isFinite(state.threshold)
    ? state.threshold
    : DEFAULT_RECYCLE_VIEW_THRESHOLD
  return (
    state.remainingTabCount <= 1 &&
    state.visitedViewCount >= threshold &&
    !state.isPlayingAudio &&
    !state.hasActiveHealthLock &&
    state.dirtyKeysCount === 0 &&
    !state.hasUnsavedNoteDraft
  )
}

/**
 * Returns true when a hidden-in-tray window may safely park on /__sleep
 * (destroying the heavy renderer PID until the window is restored).
 */
export function shouldTriggerTraySleep(state) {
  if (!state || typeof state !== 'object') return false
  return (
    !state.isPlayingAudio &&
    !state.hasActiveHealthLock &&
    state.dirtyKeysCount === 0 &&
    !state.hasUnsavedNoteDraft
  )
}
