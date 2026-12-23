/**
 * 发现音乐结果归一化与视图状态判断（纯函数，便于 node:test 直接断言）。
 *
 * Go 侧历史 nil 切片会被序列化为 JSON null；在边界归一化为空数组，
 * 避免渲染层读取 .length 时抛出 TypeError 导致页面白屏。
 */

/**
 * 归一化发现音乐结果，保证四个集合字段始终为数组。
 * @param {any} raw
 */
export function normalizeMusicDiscoveryResult(raw) {
  const src = raw && typeof raw === 'object' ? raw : {}
  return {
    hot_playlists: Array.isArray(src.hot_playlists) ? src.hot_playlists : [],
    personal_playlists: Array.isArray(src.personal_playlists) ? src.personal_playlists : [],
    daily_tracks: Array.isArray(src.daily_tracks) ? src.daily_tracks : [],
    charts: Array.isArray(src.charts) ? src.charts : [],
    reason: typeof src.reason === 'string' ? src.reason : '',
    message: typeof src.message === 'string' ? src.message : '',
  }
}

/**
 * 解析发现音乐主区域的互斥展示状态。
 * @param {{ reason?: string } | null | undefined} result
 * @param {boolean} loading
 * @returns {'loading' | 'logged-out' | 'credential-invalid' | 'unavailable' | 'empty' | 'ready'}
 */
export function resolveDiscoverViewState(result, loading) {
  if (loading) return 'loading'
  const reason = result && typeof result.reason === 'string' ? result.reason : ''
  if (reason === 'logged_out') return 'logged-out'
  if (reason === 'credential_invalid') return 'credential-invalid'
  if (reason === 'unavailable' || reason === 'playlist_unavailable') return 'unavailable'
  if (reason === 'empty') return 'empty'
  return 'ready'
}
