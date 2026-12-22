import type { TrendBoardBrief, TrendMeta } from '@/types/trendshift'

export type TrendEmptyKind =
  | 'syncing'
  | 'network_error'
  | 'initial_empty'
  | 'load_error'
  | 'board_empty'

export function normalizeTrendMeta(raw: unknown): TrendMeta
export function findActiveBoard(meta: TrendMeta | null | undefined, source: string): TrendBoardBrief | null
export function resolveTrendEmptyKind(
  meta: TrendMeta | null | undefined,
  listError: string,
  isSyncing: boolean,
): TrendEmptyKind
export function trendSyncErrorKeys(kind?: string): { titleKey: string; hintKey: string }
