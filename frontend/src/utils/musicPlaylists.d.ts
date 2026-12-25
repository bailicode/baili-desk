import type { MusicPlayAllResult, MusicTrack } from '@/types/music'

export interface PlayAllOutcome {
  ok: boolean
  tracks: MusicTrack[]
  notice: string
  reason: string
}

export function resolvePlayAllOutcome(
  res: MusicPlayAllResult | null | undefined,
  messages: { playFailedMessage: string; emptyMessage: string },
): PlayAllOutcome
