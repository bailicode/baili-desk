/**
 * 笔记复制纯 Markdown 与富文本（内嵌图片 data URL）的纯函数层。
 *
 * 使用 .js + .d.ts 以支持 node:test 直接引用并断言。
 * 不依赖 Vue 或 DOM。
 */

// @ts-check

/**
 * 去掉标题行内标记，用于与正文首行 H1 去重比较。
 * @param {string} raw
 */
function stripInlineForCompare(raw) {
  return String(raw || '')
    .replace(/!\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/[*_`~]/g, '')
    .trim()
}

/**
 * 拼装可复制的完整 Markdown：
 * - 若有标题，默认作为一级标题拼在最前；
 * - 若正文首个非空行已是同名 `# 标题`，则自动去重避免重复 H1。
 * @param {string} title
 * @param {string} body
 * @returns {string}
 */
export function composeNoteMarkdown(title, body) {
  const normalizedBody = typeof body === 'string' ? body.replace(/\r\n?/g, '\n') : ''
  const cleanTitle = typeof title === 'string' ? title.trim() : ''
  if (!cleanTitle) return normalizedBody

  const lines = normalizedBody.split('\n')
  const firstNonEmpty = lines.find((l) => l.trim().length > 0) ?? ''
  const h1Match = /^#\s+(.+?)\s*#*\s*$/.exec(firstNonEmpty.trim())
  if (h1Match && stripInlineForCompare(h1Match[1]) === cleanTitle) {
    return normalizedBody
  }

  return normalizedBody.trim() ? `# ${cleanTitle}\n\n${normalizedBody}` : `# ${cleanTitle}`
}

/**
 * 将本地图片 src 规范化为 `assets/<filename>` 形式；非本地图片或非法路径返回 null。
 * @param {string} src
 * @param {string} [assetPrefix]
 * @returns {string | null}
 */
export function normalizeLocalAssetRef(src, assetPrefix = '/__notes_assets/') {
  if (typeof src !== 'string') return null
  const raw = src.trim()
  if (!raw) return null
  if (/^(https?:|data:|blob:|mailto:|file:)/i.test(raw)) return null
  if (raw.includes('?') || raw.includes('#') || raw.includes('\\')) return null

  const prefix = String(assetPrefix || '/__notes_assets/').replace(/\/$/, '') + '/'
  let name = ''
  if (raw.startsWith('assets/')) {
    name = raw.slice('assets/'.length)
  } else if (raw.startsWith(prefix)) {
    name = raw.slice(prefix.length)
  } else {
    return null
  }

  if (!name || name.includes('/') || name.includes('..') || name.startsWith('.')) {
    return null
  }
  return `assets/${name}`
}

/**
 * 从渲染后的 HTML 中提取全部去重的本地图片规范引用（assets/<filename>）。
 * @param {string} html
 * @param {string} [assetPrefix]
 * @returns {string[]}
 */
export function extractLocalAssetRefsFromHtml(html, assetPrefix = '/__notes_assets/') {
  if (typeof html !== 'string' || !html) return []
  const out = []
  const imgRe = /<img\b[^>]*\bsrc=(["'])([^"']+)\1[^>]*>/gi
  let m
  while ((m = imgRe.exec(html)) !== null) {
    const ref = normalizeLocalAssetRef(m[2], assetPrefix)
    if (ref && !out.includes(ref)) out.push(ref)
  }
  return out
}

/**
 * 从 Record 或 Map 中读取 data URL。
 * @param {Record<string, string> | Map<string, string> | undefined} store
 * @param {string} key
 * @returns {string}
 */
function lookupDataUrl(store, key) {
  if (!store) return ''
  if (store instanceof Map) return store.get(key) || ''
  return typeof store[key] === 'string' ? store[key] : ''
}

/**
 * 将 HTML 中所有本地图片路径替换为内嵌的 `data:image/...;base64,...`。
 * @param {string} html
 * @param {Record<string, string> | Map<string, string>} dataUrlByRef
 * @param {string} [assetPrefix]
 * @returns {{ html: string, embeddedCount: number, missingRefs: string[] }}
 */
export function inlineAssetDataUrlsInHtml(html, dataUrlByRef, assetPrefix = '/__notes_assets/') {
  if (typeof html !== 'string' || !html) {
    return { html: '', embeddedCount: 0, missingRefs: [] }
  }
  let embeddedCount = 0
  const missingRefs = []

  const nextHtml = html.replace(
    /(<img\b[^>]*\bsrc=)(["'])([^"']+)\2([^>]*>)/gi,
    (full, pre, quote, src, post) => {
      const ref = normalizeLocalAssetRef(src, assetPrefix)
      if (!ref) return full
      const dataUrl = lookupDataUrl(dataUrlByRef, ref)
      if (dataUrl && /^data:image\//i.test(dataUrl)) {
        embeddedCount += 1
        return `${pre}${quote}${dataUrl}${quote}${post}`
      }
      if (!missingRefs.includes(ref)) missingRefs.push(ref)
      return full
    },
  )

  return { html: nextHtml, embeddedCount, missingRefs }
}

/**
 * 向指定 HTML 开始标签安全追加内联 style 属性（不包含暗色 CSS 变量）。
 * @param {string} html
 * @param {string} tag
 * @param {string} style
 */
function applyTagStyle(html, tag, style) {
  const re = new RegExp(`<${tag}(\\s[^>]*)?>`, 'gi')
  return html.replace(re, (_, attrs = '') => {
    if (/\bstyle\s*=/i.test(attrs)) {
      return `<${tag}${attrs.replace(/\bstyle=(["'])([\s\S]*?)\1/i, (_m, q, cur) => {
        const sep = cur.trim() && !style.trim().endsWith(';') ? ';' : ''
        return `style=${q}${style}${sep}${cur}${q}`
      })}>`
    }
    return `<${tag}${attrs} style="${style}">`
  })
}

/**
 * 从拼装后的 Markdown 生成适合剪贴板 `text/plain` 的可读纯文本。
 * @param {string} markdown
 * @returns {string}
 */
function markdownToPlainText(markdown) {
  if (typeof markdown !== 'string' || !markdown) return ''
  return markdown
    .replace(/\r\n?/g, '\n')
    .replace(/^#{1,6}\s+/gm, '')
    .replace(/^>\s*\[!(NOTE|TIP|IMPORTANT|WARNING)\]\s*/gim, '')
    .replace(/^>\s?/gm, '')
    .replace(/!\[([^\]]*)\]\([^)]*\)/g, (_, alt) => (alt ? `[${alt}]` : '[图片]'))
    .replace(/\[([^\]]+)\]\(([^)]+)\)/g, '$1 ($2)')
    .replace(/`{3}[^\n]*\n([\s\S]*?)\n?`{3}/g, '$1')
    .replace(/`([^`]+)`/g, '$1')
    .replace(/\*\*([^*]+)\*\*/g, '$1')
    .replace(/~~([^~]+)~~/g, '$1')
    .trim()
}

/**
 * 生成自包含、浅色主题安全的富文本 HTML 与配套纯文本，并内嵌全部本地图片。
 *
 * 产出原则：
 *   - 零 `var(--...)` CSS 变量，兼容 Word / WPS / 飞书 / Notion / 微信公众号 / 邮件客户端；
 *   - 零交互按钮（如 `.notion-code__copy` 或 `<button>` 复选框）；
 *   - 全部本地图片转为 `data:image/...;base64,...`。
 *
 * @param {{
 *   title?: string,
 *   body?: string,
 *   renderMarkdown: (md: string) => string,
 *   assetDataUrls?: Record<string, string> | Map<string, string>,
 *   calloutLabels?: { note?: string, tip?: string, important?: string, warning?: string },
 *   assetPrefix?: string,
 * }} options
 * @returns {{ html: string, plainText: string, embeddedCount: number, missingRefs: string[] }}
 */
export function buildRichTextHtml(options) {
  const {
    title = '',
    body = '',
    renderMarkdown,
    assetDataUrls = {},
    calloutLabels = {},
    assetPrefix = '/__notes_assets/',
  } = options

  const fullMd = composeNoteMarkdown(title, body)
  let html = renderMarkdown(fullMd)

  // 1. 清理可能残留的交互式代码块包装（以防调用方传入带头部的 HTML）
  html = html.replace(
    /<div class="notion-code">[\s\S]*?(<pre><code>[\s\S]*?<\/code><\/pre>)[\s\S]*?<\/div>/gi,
    '$1',
  )

  // 2. 待办清单转为纯净静态符号列表（无 <button>）
  html = html.replace(
    /<li([^>]*)>(\s*(?:<p>)?)\s*\[([ xX])\]\s+([\s\S]*?)(<\/p>|<ul|<ol|<\/li>)/g,
    (_, attrs, pOpen, mark, text, tail) => {
      const checked = mark.toLowerCase() === 'x'
      const glyph = checked ? '☑' : '☐'
      const textStyle = checked
        ? 'color:#6e7781;text-decoration:line-through;'
        : 'color:#1f2328;'
      return `<li${attrs} style="list-style:none;margin:4px 0 4px -18px;">${pOpen}<span style="display:inline-block;width:18px;color:${checked ? '#1a7f37' : '#57606a'};">${glyph}</span><span style="${textStyle}">${text}</span>${tail}`
    },
  )

  // 3. Notion Callout 提示框转为浅色安全内联样式卡片
  const labels = {
    NOTE: calloutLabels.note || '提示',
    TIP: calloutLabels.tip || '建议',
    IMPORTANT: calloutLabels.important || '重点',
    WARNING: calloutLabels.warning || '注意',
  }
  const palette = {
    NOTE: { icon: '💡', border: '#0969da', bg: '#ddf4ff', title: '#0550ae' },
    TIP: { icon: '✨', border: '#1a7f37', bg: '#dafbe1', title: '#116329' },
    IMPORTANT: { icon: '📌', border: '#8250df', bg: '#fbefff', title: '#6639ba' },
    WARNING: { icon: '⚠️', border: '#9a6700', bg: '#fff8c5', title: '#7d4e00' },
  }
  html = html.replace(
    /<blockquote>\s*<p>\[!(NOTE|TIP|IMPORTANT|WARNING)\](?:(?:<br\s*\/?>|\s+)([\s\S]*?)|(<\/p>[\s\S]*?))<\/blockquote>/gi,
    (_, rawType, restWithText, restEmpty) => {
      const type = /** @type {keyof typeof palette} */ (String(rawType).toUpperCase())
      const tone = palette[type] || palette.NOTE
      const label = labels[type] || type
      const bodyHtml =
        restWithText !== undefined
          ? `<p style="margin:2px 0 0;color:#24292f;">${restWithText}`
          : (restEmpty || '').replace(/^<\/p>/, '')
      return `<div style="margin:12px 0;padding:10px 14px;border-left:4px solid ${tone.border};background:${tone.bg};border-radius:6px;color:#1f2328;"><div style="font-size:13px;font-weight:600;color:${tone.title};margin-bottom:4px;">${tone.icon} ${label}</div>${bodyHtml}</div>`
    },
  )

  // 4. 统一施加浅色主题安全内联样式
  html = applyTagStyle(html, 'h1', 'margin:18px 0 10px;padding-bottom:6px;border-bottom:1px solid #d0d7de;font-size:22px;font-weight:700;line-height:1.35;color:#1f2328;')
  html = applyTagStyle(html, 'h2', 'margin:18px 0 8px;font-size:18px;font-weight:600;line-height:1.4;color:#1f2328;')
  html = applyTagStyle(html, 'h3', 'margin:14px 0 6px;font-size:15px;font-weight:600;line-height:1.45;color:#1f2328;')
  html = applyTagStyle(html, 'p', 'margin:8px 0;line-height:1.75;color:#1f2328;')
  html = applyTagStyle(html, 'ul', 'margin:8px 0;padding-left:24px;color:#1f2328;')
  html = applyTagStyle(html, 'ol', 'margin:8px 0;padding-left:24px;color:#1f2328;')
  html = applyTagStyle(html, 'li', 'margin:3px 0;line-height:1.7;')
  html = applyTagStyle(html, 'blockquote', 'margin:10px 0;padding:4px 14px;border-left:3px solid #d0d7de;color:#57606a;background:#f6f8fa;')
  html = applyTagStyle(html, 'pre', 'margin:12px 0;padding:12px 14px;background:#f6f8fa;border:1px solid #d0d7de;border-radius:6px;overflow-x:auto;font-family:Consolas,Menlo,Monaco,monospace;font-size:13px;line-height:1.6;color:#1f2328;')
  // 行内 code 单独着色，避免覆盖 pre > code 的透明背景
  html = html.replace(/<code(\s[^>]*)?>/gi, (match, attrs = '', offset) => {
    const before = html.slice(Math.max(0, offset - 8), offset).toLowerCase()
    if (before.endsWith('>')) {
      const prevChunk = html.slice(Math.max(0, offset - 400), offset)
      const lastPre = prevChunk.lastIndexOf('<pre')
      const lastClosePre = prevChunk.lastIndexOf('</pre>')
      if (lastPre > lastClosePre) {
        return `<code${attrs} style="background:transparent;padding:0;color:#1f2328;font-family:Consolas,Menlo,Monaco,monospace;font-size:13px;">`
      }
    }
    return `<code${attrs} style="background:#eff1f3;padding:2px 5px;border-radius:4px;font-family:Consolas,Menlo,Monaco,monospace;font-size:13px;color:#cf222e;">`
  })
  html = applyTagStyle(html, 'table', 'width:100%;margin:12px 0;border-collapse:collapse;font-size:13px;color:#1f2328;')
  html = applyTagStyle(html, 'th', 'border:1px solid #d0d7de;padding:6px 10px;background:#f6f8fa;font-weight:600;text-align:left;')
  html = applyTagStyle(html, 'td', 'border:1px solid #d0d7de;padding:6px 10px;text-align:left;')
  html = applyTagStyle(html, 'hr', 'margin:16px 0;border:0;border-top:1px solid #d0d7de;')
  html = applyTagStyle(html, 'a', 'color:#0969da;text-decoration:underline;')
  html = applyTagStyle(html, 'img', 'max-width:100%;height:auto;margin:10px 0;border-radius:6px;border:1px solid #d0d7de;')

  // 5. 内嵌本地图片 data URL
  const inlined = inlineAssetDataUrlsInHtml(html, assetDataUrls, assetPrefix)

  const wrapped = `<div style="font-family:-apple-system,BlinkMacSystemFont,'Segoe UI','PingFang SC','Microsoft YaHei',sans-serif;font-size:14px;line-height:1.75;color:#1f2328;">${inlined.html}</div>`
  return {
    html: wrapped,
    plainText: markdownToPlainText(fullMd),
    embeddedCount: inlined.embeddedCount,
    missingRefs: inlined.missingRefs,
  }
}
