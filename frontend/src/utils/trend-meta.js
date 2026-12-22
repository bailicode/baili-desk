/**
 * TrendShift meta normalization and empty/error state helpers.
 * Pure JS so node --test can import directly without a TS loader.
 */

export function normalizeTrendMeta(raw) {
  const src = raw && typeof raw === 'object' ? raw : {}
  return {
    snapshot_path: typeof src.snapshot_path === 'string' ? src.snapshot_path : '',
    generated_at: typeof src.generated_at === 'string' ? src.generated_at : '',
    latest_date: typeof src.latest_date === 'string' ? src.latest_date : '',
    oldest_date: typeof src.oldest_date === 'string' ? src.oldest_date : '',
    snapshot_days: Number(src.snapshot_days ?? 0),
    stale_days: Number(src.stale_days ?? 0),
    is_stale: Boolean(src.is_stale),
    has_history: Boolean(src.has_history),
    total_repos: Number(src.total_repos ?? 0),
    total_rows: Number(src.total_rows ?? 0),
    profiled_zh: Number(src.profiled_zh ?? 0),
    load_error: typeof src.load_error === 'string' ? src.load_error : '',
    empty: Boolean(src.empty),
    updating: Boolean(src.updating),
    last_sync_error: typeof src.last_sync_error === 'string' ? src.last_sync_error : '',
    last_sync_error_kind: typeof src.last_sync_error_kind === 'string' ? src.last_sync_error_kind : '',
    refresh_at: typeof src.refresh_at === 'string' ? src.refresh_at : '',
    boards: Array.isArray(src.boards) ? src.boards : [],
    ...(src.autoInterpret ? { autoInterpret: src.autoInterpret } : {}),
  }
}

export function findActiveBoard(meta, source) {
  if (!meta || !Array.isArray(meta.boards) || !source) return null
  return meta.boards.find((b) => b && b.source === source) ?? null
}

export function resolveTrendEmptyKind(meta, listError, isSyncing) {
  if (isSyncing || meta?.updating) return 'syncing'
  if (meta?.last_sync_error && (!meta.total_repos || meta.empty)) return 'network_error'
  if (meta?.load_error && !meta.empty) return 'load_error'
  if (meta?.empty) return 'initial_empty'
  if (listError) return 'load_error'
  return 'board_empty'
}

export function trendSyncErrorKeys(kind) {
  switch (String(kind || '').toLowerCase()) {
    case 'network':
      return { titleKey: 'trend.netErr.networkTitle', hintKey: 'trend.netErr.networkHint' }
    case 'timeout':
      return { titleKey: 'trend.netErr.timeoutTitle', hintKey: 'trend.netErr.timeoutHint' }
    case 'http':
      return { titleKey: 'trend.netErr.httpTitle', hintKey: 'trend.netErr.httpHint' }
    case 'parse':
      return { titleKey: 'trend.netErr.parseTitle', hintKey: 'trend.netErr.parseHint' }
    default:
      return { titleKey: 'trend.netErr.genericTitle', hintKey: 'trend.netErr.genericHint' }
  }
}
