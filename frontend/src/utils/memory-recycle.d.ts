export const DEFAULT_RECYCLE_VIEW_THRESHOLD: number

export interface ForegroundRecycleState {
  remainingTabCount: number
  visitedViewCount: number
  threshold?: number
  isPlayingAudio: boolean
  hasActiveHealthLock: boolean
  dirtyKeysCount: number
  hasUnsavedNoteDraft: boolean
}

export interface TraySleepState {
  isPlayingAudio: boolean
  hasActiveHealthLock: boolean
  dirtyKeysCount: number
  hasUnsavedNoteDraft: boolean
}

export function shouldTriggerForegroundRecycle(state: ForegroundRecycleState): boolean
export function shouldTriggerTraySleep(state: TraySleepState): boolean
