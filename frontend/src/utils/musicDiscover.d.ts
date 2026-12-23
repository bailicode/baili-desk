import type { MusicDiscoveryResult } from '@/types/music'

export type DiscoverViewState =
  | 'loading'
  | 'logged-out'
  | 'credential-invalid'
  | 'unavailable'
  | 'empty'
  | 'ready'

export function normalizeMusicDiscoveryResult(raw: unknown): MusicDiscoveryResult

export function resolveDiscoverViewState(
  result: { reason?: string } | null | undefined,
  loading: boolean,
): DiscoverViewState
