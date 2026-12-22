/**
 * 音乐封面缩略图 URL 归一化：
 * 网易云 CDN（music.126.net）默认返回 1000–2000px 原图，按展示尺寸追加
 * `?param=SIZEySIZE` 可显著降低 WebView2 图片解码位图内存与网络开销。
 */

const NETEASE_HOST_RE = /^https?:\/\/[^/]*music\.126\.net\//i

export function musicCoverThumb(url, size = 120) {
  if (!url || typeof url !== 'string') return ''
  if (!NETEASE_HOST_RE.test(url)) return url
  if (/[?&]param=\d+y\d+/i.test(url)) return url
  const px = Math.max(32, Math.round(Number(size) || 120))
  const sep = url.includes('?') ? '&' : '?'
  return `${url}${sep}param=${px}y${px}`
}
