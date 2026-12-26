/**
 * 从专辑封面提取音乐模块的局部强调色（带 32 条 LRU 缓存 + 复用离屏 24×24 canvas + 64px 缩略图）。
 */
import { musicCoverThumb } from '@/utils/music-cover'

const MAX_ACCENT_CACHE = 32
const accentCache = new Map<string, string | null>()
let sharedCanvas: HTMLCanvasElement | null = null

function getSharedCanvas(): HTMLCanvasElement {
  if (!sharedCanvas) {
    sharedCanvas = document.createElement('canvas')
    sharedCanvas.width = 24
    sharedCanvas.height = 24
  }
  return sharedCanvas
}

function cacheSet(key: string, value: string | null): void {
  if (accentCache.has(key)) accentCache.delete(key)
  accentCache.set(key, value)
  if (accentCache.size > MAX_ACCENT_CACHE) {
    const oldest = accentCache.keys().next().value
    if (oldest !== undefined) accentCache.delete(oldest)
  }
}

export async function extractCoverAccent(url: string, dark = true): Promise<string | null> {
  if (!url) return null
  const thumbUrl = musicCoverThumb(url, 64)
  const key = `${dark ? 'd' : 'l'}:${thumbUrl}`
  if (accentCache.has(key)) {
    const val = accentCache.get(key) ?? null
    accentCache.delete(key)
    accentCache.set(key, val)
    return val
  }

  return new Promise((resolve) => {
    const img = new Image()
    img.crossOrigin = 'anonymous'
    img.onload = () => {
      try {
        const canvas = getSharedCanvas()
        const ctx = canvas.getContext('2d', { willReadFrequently: true })
        if (!ctx) return resolve(null)
        ctx.clearRect(0, 0, 24, 24)
        ctx.drawImage(img, 0, 0, 24, 24)
        const data = ctx.getImageData(0, 0, 24, 24).data
        let r = 0
        let g = 0
        let b = 0
        let n = 0
        for (let i = 0; i < data.length; i += 4) {
          if (data[i + 3] < 128) continue
          r += data[i]
          g += data[i + 1]
          b += data[i + 2]
          n++
        }
        if (n === 0) {
          cacheSet(key, null)
          return resolve(null)
        }
        const [h] = rgbToHsl(r / n, g / n, b / n)
        const [rr, gg, bb] = hslToRgb(h, 0.68, dark ? 0.6 : 0.45)
        const color = `rgb(${rr}, ${gg}, ${bb})`
        cacheSet(key, color)
        resolve(color)
      } catch {
        // 跨域图片会污染 canvas，getImageData 抛错时静默回退品牌色。
        cacheSet(key, null)
        resolve(null)
      }
    }
    img.onerror = () => {
      cacheSet(key, null)
      resolve(null)
    }
    img.src = thumbUrl
  })
}

function rgbToHsl(r: number, g: number, b: number): [number, number, number] {
  r /= 255
  g /= 255
  b /= 255
  const max = Math.max(r, g, b)
  const min = Math.min(r, g, b)
  const l = (max + min) / 2
  if (max === min) return [0, 0, l]
  const d = max - min
  const s = l > 0.5 ? d / (2 - max - min) : d / (max + min)
  let h = 0
  if (max === r) h = ((g - b) / d + (g < b ? 6 : 0)) / 6
  else if (max === g) h = ((b - r) / d + 2) / 6
  else h = ((r - g) / d + 4) / 6
  return [h, s, l]
}

function hslToRgb(h: number, s: number, l: number): [number, number, number] {
  if (s === 0) {
    const v = Math.round(l * 255)
    return [v, v, v]
  }
  const q = l < 0.5 ? l * (1 + s) : l + s - l * s
  const p = 2 * l - q
  const channel = (t: number): number => {
    let x = t
    if (x < 0) x += 1
    if (x > 1) x -= 1
    if (x < 1 / 6) return p + (q - p) * 6 * x
    if (x < 1 / 2) return q
    if (x < 2 / 3) return p + (q - p) * (2 / 3 - x) * 6
    return p
  }
  return [
    Math.round(channel(h + 1 / 3) * 255),
    Math.round(channel(h) * 255),
    Math.round(channel(h - 1 / 3) * 255),
  ]
}

/**
 * Releases the LRU accent cache and shared offscreen canvas when all Music
 * tabs close and playback is idle.
 */
export function clearMusicAccentCache(): void {
  accentCache.clear()
  if (sharedCanvas) {
    sharedCanvas.width = 0
    sharedCanvas.height = 0
    sharedCanvas = null
  }
}
