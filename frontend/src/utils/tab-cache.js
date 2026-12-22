/**
 * 多标签 LRU 缓存与休眠策略管理器（驱动 ViewContainer 的加权 <KeepAlive>）。
 * - 兼容旧版按条数 LRU 接口（touchTabCache / pruneTabCache）。
 * - 新增按权重预算（budget = 4，重型页权重 2、普通页权重 1）、
 *   3 分钟空闲休眠与托盘隐藏 60 秒深度休眠策略。
 */

export const DEFAULT_KEEP_ALIVE_MAX = 6
export const DEFAULT_KEEP_ALIVE_BUDGET = 2
export const DEFAULT_IDLE_TTL_MS = 180_000
export const TRAY_HIDE_HIBERNATE_MS = 30_000

export const HEAVY_VIEW_KEYS = new Set([
  'invest-market',
  'invest-ledger',
  'todo-stats',
  'trend-atlas',
  'system-processes',
  'system-gpu',
  'system-traffic',
  'home',
])

export function viewWeight(viewKey) {
  return HEAVY_VIEW_KEYS.has(viewKey) ? 2 : 1
}

export function touchTabCache(cacheKeys, key, max = DEFAULT_KEEP_ALIVE_MAX) {
  if (!key) return cacheKeys.slice()
  const next = cacheKeys.filter((k) => k !== key)
  next.push(key)
  if (next.length > max) {
    return next.slice(next.length - max)
  }
  return next
}

export function pruneTabCache(cacheKeys, openKeys, activeKey = '', max = DEFAULT_KEEP_ALIVE_MAX) {
  const openSet = new Set(openKeys)
  let next = cacheKeys.filter((k) => openSet.has(k))
  if (activeKey && openSet.has(activeKey)) {
    next = touchTabCache(next, activeKey, max)
  }
  return next
}

function enforceBudget(keys, activeKey, viewKeyOf, budget) {
  const next = keys.slice()
  const evicted = []
  const totalWeight = (list) => list.reduce((sum, k) => sum + viewWeight(viewKeyOf(k)), 0)
  while (next.length > 1 && totalWeight(next) > budget) {
    const idx = next.findIndex((k) => k !== activeKey)
    if (idx < 0) break
    evicted.push(next.splice(idx, 1)[0])
  }
  return { next, evicted }
}

/**
 * 将 key 移至最近使用末尾，并按加权预算淘汰最久未用页（始终保留 activeKey）。
 */
export function touchWeightedTabCache(
  cacheKeys,
  key,
  viewKeyOf = (k) => k,
  budget = DEFAULT_KEEP_ALIVE_BUDGET,
) {
  if (!key) return { next: cacheKeys.slice(), evicted: [] }
  const ordered = cacheKeys.filter((k) => k !== key)
  ordered.push(key)
  return enforceBudget(ordered, key, viewKeyOf, budget)
}

/**
 * 移除已关闭标签，确保活跃页在缓存内，并维持加权预算。
 */
export function pruneWeightedTabCache(
  cacheKeys,
  openKeys,
  activeKey = '',
  viewKeyOf = (k) => k,
  budget = DEFAULT_KEEP_ALIVE_BUDGET,
) {
  const openSet = new Set(openKeys)
  const kept = cacheKeys.filter((k) => openSet.has(k))
  if (activeKey && openSet.has(activeKey)) {
    return touchWeightedTabCache(kept, activeKey, viewKeyOf, budget)
  }
  return enforceBudget(kept, activeKey, viewKeyOf, budget)
}

/**
 * 淘汰超过空闲 TTL（默认 3 分钟）的后台标签；活跃页与存在未保存草稿的脏页受保护。
 */
export function evictIdleTabs(
  cacheKeys,
  lastActiveAt,
  activeKey,
  dirtyKeys = [],
  now = Date.now(),
  ttlMs = DEFAULT_IDLE_TTL_MS,
) {
  const dirtySet = dirtyKeys instanceof Set ? dirtyKeys : new Set(dirtyKeys)
  const next = []
  const evicted = []
  for (const k of cacheKeys) {
    if (k === activeKey || dirtySet.has(k)) {
      next.push(k)
      continue
    }
    const last = Number(lastActiveAt?.[k] ?? 0)
    if (last > 0 && now - last >= ttlMs) {
      evicted.push(k)
    } else {
      next.push(k)
    }
  }
  return { next, evicted }
}

/**
 * 窗口隐藏到托盘超时后，淘汰所有非活跃且无未保存草稿的后台标签。
 */
export function evictBackgroundTabs(cacheKeys, activeKey, dirtyKeys = []) {
  const dirtySet = dirtyKeys instanceof Set ? dirtyKeys : new Set(dirtyKeys)
  const next = []
  const evicted = []
  for (const k of cacheKeys) {
    if (k === activeKey || dirtySet.has(k)) {
      next.push(k)
    } else {
      evicted.push(k)
    }
  }
  return { next, evicted }
}

export function clampSidebarWidth(width, min = 180, max = 320) {
  const n = Number(width)
  if (!Number.isFinite(n)) return 224
  return Math.round(Math.min(max, Math.max(min, n)))
}
