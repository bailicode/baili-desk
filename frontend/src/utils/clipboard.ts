/**
 * 往系统剪贴板写一段文本。
 *
 * 两条通道，按可靠性与副作用排序：
 *  1. 异步 Clipboard API —— WebView2 里应用跑在 localhost（安全上下文），可用；
 *     但它要求文档获得焦点，窗口失焦或被策略拦截时会抛 NotAllowedError；
 *  2. 临时 textarea + execCommand('copy') —— 老内核与失焦场景的兜底，
 *     在用户点击手势的同步调用栈里始终有效。
 *
 * 两条都失败才抛错，让调用方自己决定是提示还是静默。
 */
import { t } from '@/i18n'

export async function copyText(text: string): Promise<void> {
  if (!text) throw new Error(t('clipboard.empty'))

  const clip = navigator.clipboard
  if (clip?.writeText) {
    try {
      await clip.writeText(text)
      return
    } catch {
      // 落到下面的兜底通道，不在这里提示失败
    }
  }

  fallbackCopy(text)
}

/** 兜底：造一个不可见的 textarea 选中后复制，用完即删 */
function fallbackCopy(text: string): void {
  const ta = document.createElement('textarea')
  ta.value = text
  ta.setAttribute('readonly', '')
  // 固定定位 + 零不透明：插入瞬间不会让页面跳动，也不会闪出一帧输入框
  ta.style.position = 'fixed'
  ta.style.top = '0'
  ta.style.left = '0'
  ta.style.width = '1px'
  ta.style.height = '1px'
  ta.style.padding = '0'
  ta.style.border = 'none'
  ta.style.opacity = '0'
  ta.style.pointerEvents = 'none'
  document.body.appendChild(ta)

  // 记下用户原本的选区：复制不该顺手清掉他在别处选中的文字
  const sel = document.getSelection()
  const prev = sel && sel.rangeCount > 0 ? sel.getRangeAt(0).cloneRange() : null

  ta.select()
  ta.setSelectionRange(0, text.length)

  let ok = false
  try {
    ok = document.execCommand('copy')
  } catch {
    ok = false
  }

  ta.remove()
  if (prev && sel) {
    sel.removeAllRanges()
    sel.addRange(prev)
  }

  if (!ok) throw new Error(t('clipboard.denied'))
}

/**
 * 富文本剪贴板图片格式兼容性规整：
 * png / jpeg / gif 原样保留；webp / bmp 转码为 png，提升 Word / WPS / 飞书 / 微信粘贴兼容性。
 */
export async function normalizeDataUrlForRichClipboard(dataUrl: string): Promise<string> {
  if (!dataUrl || !/^data:image\/(webp|bmp);/i.test(dataUrl)) {
    return dataUrl
  }
  if (typeof Image === 'undefined' || typeof document === 'undefined') {
    return dataUrl
  }
  return new Promise<string>((resolve) => {
    const img = new Image()
    img.onload = () => {
      const canvas = document.createElement('canvas')
      try {
        const w = img.naturalWidth || img.width
        const h = img.naturalHeight || img.height
        if (!w || !h) {
          resolve(dataUrl)
          return
        }
        canvas.width = w
        canvas.height = h
        const ctx = canvas.getContext('2d')
        if (!ctx) {
          resolve(dataUrl)
          return
        }
        ctx.drawImage(img, 0, 0)
        resolve(canvas.toDataURL('image/png'))
      } catch {
        resolve(dataUrl)
      } finally {
        canvas.width = 0
        canvas.height = 0
      }
    }
    img.onerror = () => resolve(dataUrl)
    img.src = dataUrl
  })
}

export interface RichClipboardPayload {
  html: string
  plainText: string
}

/**
 * 同时将 HTML 富文本（含内嵌图片 data URL）与纯文本写入系统剪贴板。
 * 优先在用户手势同步栈内向 ClipboardItem 传入 Promise（保留激活态）；
 * 若引擎不支持或失败，再退回已解析的 ClipboardItem 或 copy 事件兜底。
 */
export async function copyRichContent(
  payload: RichClipboardPayload | Promise<RichClipboardPayload>,
): Promise<void> {
  const clip = navigator.clipboard
  const isPromise = payload instanceof Promise

  if (clip?.write && typeof ClipboardItem !== 'undefined') {
    if (isPromise) {
      try {
        const item = new ClipboardItem({
          'text/html': payload.then((p) => new Blob([p.html], { type: 'text/html' })),
          'text/plain': payload.then((p) => new Blob([p.plainText], { type: 'text/plain' })),
        })
        await clip.write([item])
        return
      } catch {
        // 引擎不支持 Promise 值 ClipboardItem 或被策略拦截，继续等待结果后重试
      }
    }

    const resolved = await payload
    if (!resolved.html && !resolved.plainText) {
      throw new Error(t('clipboard.empty'))
    }
    try {
      const item = new ClipboardItem({
        'text/html': new Blob([resolved.html], { type: 'text/html' }),
        'text/plain': new Blob([resolved.plainText], { type: 'text/plain' }),
      })
      await clip.write([item])
      return
    } catch {
      // 落入下方 copy 事件兜底
    }
    fallbackCopyRichHtml(resolved.html, resolved.plainText)
    return
  }

  const resolved = await payload
  if (!resolved.html && !resolved.plainText) {
    throw new Error(t('clipboard.empty'))
  }
  fallbackCopyRichHtml(resolved.html, resolved.plainText)
}

/** 兜底：通过一次性捕获阶段 copy 事件向 clipboardData 写入 text/html 与 text/plain。 */
function fallbackCopyRichHtml(html: string, plainText: string): void {
  const holder = document.createElement('div')
  holder.setAttribute('contenteditable', 'true')
  holder.style.position = 'fixed'
  holder.style.top = '0'
  holder.style.left = '-9999px'
  holder.style.width = '1px'
  holder.style.height = '1px'
  holder.style.opacity = '0'
  holder.style.pointerEvents = 'none'
  holder.textContent = plainText || ' '
  document.body.appendChild(holder)

  const sel = document.getSelection()
  const prev = sel && sel.rangeCount > 0 ? sel.getRangeAt(0).cloneRange() : null

  const range = document.createRange()
  range.selectNodeContents(holder)
  if (sel) {
    sel.removeAllRanges()
    sel.addRange(range)
  }

  let handled = false
  const onCopy = (event: ClipboardEvent): void => {
    if (!event.clipboardData) return
    event.preventDefault()
    event.clipboardData.setData('text/html', html)
    event.clipboardData.setData('text/plain', plainText)
    handled = true
  }

  document.addEventListener('copy', onCopy, true)
  let ok = false
  try {
    ok = document.execCommand('copy')
  } catch {
    ok = false
  } finally {
    document.removeEventListener('copy', onCopy, true)
  }

  holder.remove()
  if (prev && sel) {
    sel.removeAllRanges()
    sel.addRange(prev)
  }

  if (!ok && !handled) throw new Error(t('clipboard.denied'))
}
