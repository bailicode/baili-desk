/**
 * IME 输入法组合态守卫工具（遵循 Modern Web Guidance `ime-safe-enter-submit`）。
 *
 * 在中文 / 日文 / 韩文输入法拼写阶段按 Enter 确认候选词时，Chromium / Edge 会报告
 * `isComposing === true` 或 `keyCode === 229`。所有自定义 Enter 监听必须用此守卫，
 * 避免选词确认误触发提交或跳转。
 */

export function isImeComposing(event) {
  if (!event) return false
  return Boolean(event.isComposing || event.keyCode === 229)
}

export function isPlainEnter(event) {
  if (!event) return false
  if (event.key !== 'Enter') return false
  if (event.shiftKey || event.ctrlKey || event.metaKey || event.altKey) return false
  return !isImeComposing(event)
}

const SINGLE_LINE_INPUT_TYPES = new Set(['', 'text', 'search', 'url', 'tel', 'email', 'password'])

/** 将换行符折叠为单个空格，保证任务标题等单段字段不混入多行回车。 */
export function normalizeSingleLineText(text) {
  if (!text) return ''
  return String(text).replace(/[\r\n]+/g, ' ')
}

function isScrollableTextInput(el) {
  if (!el || String(el.tagName).toUpperCase() !== 'INPUT') return false
  const rawType = typeof el.type === 'string' ? el.type.toLowerCase() : ''
  return SINGLE_LINE_INPUT_TYPES.has(rawType)
}

/**
 * 修复 Chromium / Edge WebView2 单行 `<input>` 在横向溢出后经中文 IME 上屏时，
 * 不自动推进 `scrollLeft` 导致末字被裁切的问题。
 * 仅当光标折叠在末尾且已横向溢出时推进滚动，避免打断中间位置编辑。
 */
export function revealInputCaretAtEnd(el) {
  if (!isScrollableTextInput(el)) return false
  const len = typeof el.value === 'string' ? el.value.length : 0
  if (typeof el.selectionStart !== 'number' || typeof el.selectionEnd !== 'number') return false
  if (el.selectionStart !== len || el.selectionEnd !== len) return false
  if (!(el.scrollWidth > el.clientWidth)) return false
  el.scrollLeft = el.scrollWidth
  return true
}

/** 在文档捕获阶段安装单行 `<input>` IME 上屏末字滚显兜底，返回清理函数。 */
export function installImeInputScrollGuard(target = typeof document !== 'undefined' ? document : null) {
  if (!target || typeof target.addEventListener !== 'function') return () => {}

  const onCompositionEnd = (event) => {
    const el = event?.target
    if (!isScrollableTextInput(el)) return
    revealInputCaretAtEnd(el)
    const win = el.ownerDocument?.defaultView ?? (typeof window !== 'undefined' ? window : null)
    const schedule =
      typeof win?.requestAnimationFrame === 'function'
        ? win.requestAnimationFrame.bind(win)
        : typeof requestAnimationFrame === 'function'
          ? requestAnimationFrame
          : null
    if (schedule) {
      schedule(() => {
        const doc = el.ownerDocument ?? (typeof document !== 'undefined' ? document : null)
        if (!doc || doc.activeElement === el) revealInputCaretAtEnd(el)
      })
    }
  }

  target.addEventListener('compositionend', onCompositionEnd, true)
  return () => {
    if (typeof target.removeEventListener === 'function') {
      target.removeEventListener('compositionend', onCompositionEnd, true)
    }
  }
}

/**
 * 同步自适应 `<textarea rows="1">` 高度：短内容保持单行，超长折行，
 * 超过 CSS `max-height` 后切为纵向滚动并确保末尾光标行可见。
 */
export function syncAutoGrowTextarea(el) {
  if (!el || !el.style) return
  el.style.height = 'auto'
  const view = el.ownerDocument?.defaultView ?? (typeof window !== 'undefined' ? window : null)
  const cs = typeof view?.getComputedStyle === 'function' ? view.getComputedStyle(el) : null
  const borderY =
    cs && cs.boxSizing === 'border-box'
      ? (parseFloat(cs.borderTopWidth) || 0) + (parseFloat(cs.borderBottomWidth) || 0)
      : 0
  const parsedMax = cs ? parseFloat(cs.maxHeight) : NaN
  const maxHeight = Number.isFinite(parsedMax) && parsedMax > 0 ? parsedMax : Infinity
  const contentHeight = (el.scrollHeight || 0) + borderY
  const nextHeight = Math.min(contentHeight, maxHeight)
  el.style.height = `${Math.ceil(nextHeight)}px`
  el.style.overflowY = contentHeight > maxHeight ? 'auto' : 'hidden'

  const len = typeof el.value === 'string' ? el.value.length : 0
  if (
    typeof el.selectionStart === 'number' &&
    typeof el.selectionEnd === 'number' &&
    el.selectionStart === len &&
    el.selectionEnd === len &&
    el.scrollHeight > el.clientHeight
  ) {
    el.scrollTop = el.scrollHeight
  }
}
