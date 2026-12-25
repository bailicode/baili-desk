/**
 * 音乐歌单批量播放结果判定（纯函数，便于 node:test 直接断言）。
 */

/**
 * 统一解析 musicPlayAll 返回结果，避免列表直播与详情「播放全部」各自遗漏空数组或错误分支。
 * @param {any} res
 * @param {{ playFailedMessage: string, emptyMessage: string }} messages
 * @returns {{ ok: boolean, tracks: any[], notice: string, reason: string }}
 */
export function resolvePlayAllOutcome(res, messages) {
  const playFailedMessage = messages?.playFailedMessage ?? ''
  const emptyMessage = messages?.emptyMessage ?? ''

  if (!res || typeof res !== 'object') {
    return { ok: false, tracks: [], notice: playFailedMessage, reason: 'unavailable' }
  }

  const reason = typeof res.reason === 'string' ? res.reason : 'unavailable'
  const message = typeof res.message === 'string' ? res.message : ''
  const tracks = Array.isArray(res.tracks) ? res.tracks.filter((t) => t && t.id) : []

  if (reason !== 'ok') {
    return { ok: false, tracks: [], notice: message || playFailedMessage, reason }
  }

  if (!tracks.length) {
    return { ok: false, tracks: [], notice: message || emptyMessage, reason: 'empty' }
  }

  const firstReason = typeof res.first?.reason === 'string' ? res.first.reason : 'ok'
  return { ok: true, tracks, notice: firstReason !== 'ok' ? message : '', reason: firstReason }
}
