import MarkdownIt from 'markdown-it'

import { isAllowedMarkdownLink } from '@/utils/html'

type MarkdownItInstance = InstanceType<typeof MarkdownIt>

let sharedMd: MarkdownItInstance | null = null
let sharedRichMd: MarkdownItInstance | null = null
let activeCopyLabel = 'Copy'

/**
 * 返回跨挂载复用的 MarkdownIt 单例，避免每次重新打开或从休眠恢复笔记标签时重复构建解析器。
 */
export function getNotesMarkdown(copyLabel: string): MarkdownItInstance {
  activeCopyLabel = copyLabel
  if (!sharedMd) {
    const md = new MarkdownIt({ html: false, linkify: true, breaks: true })
    md.validateLink = (url: string) => isAllowedMarkdownLink(url, true)

    md.renderer.rules.heading_open = (tokens, idx, options, _env, self) => {
      const token = tokens[idx]
      const line = token.map?.[0] ?? 0
      token.attrSet('id', `note-h-${line}`)
      return self.renderToken(tokens, idx, options)
    }

    md.renderer.rules.list_item_open = (tokens, idx, options, _env, self) => {
      const token = tokens[idx]
      if (token.map && token.map.length > 0) {
        token.attrSet('data-source-line', String(token.map[0]))
      }
      return self.renderToken(tokens, idx, options)
    }

    md.renderer.rules.fence = (tokens, idx) => {
      const token = tokens[idx]
      const lang = (token.info || '').trim().split(/\s+/)[0] || ''
      const escapedCode = md.utils.escapeHtml(token.content)
      const escapedLang = md.utils.escapeHtml(lang || 'text')
      const label = md.utils.escapeHtml(activeCopyLabel)
      return (
        `<div class="notion-code">` +
        `<div class="notion-code__head">` +
        `<span class="notion-code__lang">${escapedLang}</span>` +
        `<button type="button" class="notion-code__copy" data-code-copy="1">${label}</button>` +
        `</div>` +
        `<pre><code>${escapedCode}</code></pre>` +
        `</div>`
      )
    }

    sharedMd = md
  }
  return sharedMd
}

/**
 * 返回用于剪贴板富文本导出的纯净 MarkdownIt 单例：
 * 不注入交互式复制按钮、data-source-line 或标题锚点 ID。
 */
export function getNotesRichMarkdown(): MarkdownItInstance {
  if (!sharedRichMd) {
    const md = new MarkdownIt({ html: false, linkify: true, breaks: true })

    md.renderer.rules.fence = (tokens, idx) => {
      const token = tokens[idx]
      const lang = (token.info || '').trim().split(/\s+/)[0] || ''
      const escapedCode = md.utils.escapeHtml(token.content)
      const langAttr = lang ? ` class="language-${md.utils.escapeHtml(lang)}"` : ''
      return `<pre><code${langAttr}>${escapedCode}</code></pre>\n`
    }

    sharedRichMd = md
  }
  return sharedRichMd
}

/**
 * Releases cached MarkdownIt instances when the Notes tab closes so parser
 * state does not remain pinned for the rest of the session.
 */
export function releaseNotesMarkdown(): void {
  sharedMd = null
  sharedRichMd = null
}
