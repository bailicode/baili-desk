export const DEFAULT_KEEP_ALIVE_MAX: number
export const DEFAULT_KEEP_ALIVE_BUDGET: number
export const DEFAULT_IDLE_TTL_MS: number
export const TRAY_HIDE_HIBERNATE_MS: number
export const HEAVY_VIEW_KEYS: Set<string>

export interface TabCacheResult {
  next: string[]
  evicted: string[]
}

export function viewWeight(viewKey: string): number
export function touchTabCache(cacheKeys: string[], key: string, max?: number): string[]
export function pruneTabCache(cacheKeys: string[], openKeys: string[], activeKey?: string, max?: number): string[]
export function touchWeightedTabCache(
  cacheKeys: string[],
  key: string,
  viewKeyOf?: (k: string) => string,
  budget?: number,
): TabCacheResult
export function pruneWeightedTabCache(
  cacheKeys: string[],
  openKeys: string[],
  activeKey?: string,
  viewKeyOf?: (k: string) => string,
  budget?: number,
): TabCacheResult
export function evictIdleTabs(
  cacheKeys: string[],
  lastActiveAt: Record<string, number>,
  activeKey: string,
  dirtyKeys?: string[] | Set<string>,
  now?: number,
  ttlMs?: number,
): TabCacheResult
export function evictBackgroundTabs(
  cacheKeys: string[],
  activeKey: string,
  dirtyKeys?: string[] | Set<string>,
): TabCacheResult
export function clampSidebarWidth(width: number, min?: number, max?: number): number
