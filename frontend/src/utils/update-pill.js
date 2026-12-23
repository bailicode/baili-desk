/**
 * 顶部更新胶囊按钮状态映射（纯函数，便于 node:test 直接断言）。
 *
 * 将自更新状态机映射为顶部栏右侧胶囊按钮的展示模式；
 * 仅在发现新版本、下载中、已下载待安装、安装中、或有目标版本的失败重试态时显示，
 * 其余状态（未检查/检查中/已是最新/无目标版本的错误）返回 null 保持零干扰。
 */

/**
 * 规范化版本号展示文本：保留单个前导 v，空串返回空串。
 * @param {unknown} raw
 * @returns {string}
 */
export function formatVersionTag(raw) {
  const s = typeof raw === 'string' ? raw.trim() : ''
  if (!s) return ''
  return s.startsWith('v') || s.startsWith('V') ? `v${s.slice(1)}` : `v${s}`
}

/**
 * 计算更新胶囊按钮视图模型。
 * @param {any} status
 * @returns {{ mode: 'available' | 'downloading' | 'downloaded' | 'manual-install' | 'installing' | 'retry', version: string, percent: number, busy: boolean, tone: 'primary' | 'ready' | 'warning' } | null}
 */
export function resolveUpdatePill(status) {
  if (!status || typeof status !== 'object') return null
  const state = typeof status.state === 'string' ? status.state : 'idle'
  const version = formatVersionTag(status.latestVersion)

  if (state === 'available') {
    return { mode: 'available', version, percent: 0, busy: false, tone: 'primary' }
  }
  if (state === 'downloading') {
    const rawPct = typeof status.percent === 'number' && Number.isFinite(status.percent) ? status.percent : 0
    const percent = Math.max(0, Math.min(100, Math.round(rawPct)))
    return { mode: 'downloading', version, percent, busy: true, tone: 'primary' }
  }
  if (state === 'downloaded' && Boolean(status.downloadPath)) {
    return {
      mode: status.manualInstall ? 'manual-install' : 'downloaded',
      version,
      percent: 100,
      busy: false,
      tone: 'ready',
    }
  }
  if (state === 'installing') {
    return { mode: 'installing', version, percent: 100, busy: true, tone: 'ready' }
  }
  if (state === 'error' && Boolean(status.latestVersion)) {
    return { mode: 'retry', version, percent: 0, busy: false, tone: 'warning' }
  }
  return null
}
