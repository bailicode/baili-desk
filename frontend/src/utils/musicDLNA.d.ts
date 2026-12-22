export interface DLNAReconcilePrev {
  currentTime: number
  duration: number
  transportState: string
  hasProgressed: boolean
  stoppedAtZeroPolls: number
  lastSeekAtMs: number
  lastSeekTarget: number
}

export interface DLNAStatusLike {
  transport_state?: string
  transport_status?: string
  position_sec?: number
  duration_sec?: number
}

export interface DLNAReconcileResult {
  currentTime: number
  duration: number
  isPlaying: boolean
  transportState: string
  hasProgressed: boolean
  stoppedAtZeroPolls: number
  event: 'none' | 'ended' | 'stalled'
}

export function isDLNAActiveTransport(state: string): boolean
export function isDLNAStoppedTransport(state: string): boolean
export function reconcileDLNAStatus(
  prev: DLNAReconcilePrev,
  status: DLNAStatusLike,
  nowMs: number,
): DLNAReconcileResult
export function tickDLNAProgress(
  currentTime: number,
  duration: number,
  elapsedSec: number,
  isPlaying: boolean,
  transportState: string,
): number
