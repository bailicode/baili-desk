import MarkdownIt from 'markdown-it'

import { isAllowedMarkdownLink, isSafeHttpUrl } from '@/utils/html'

type MarkdownItInstance = InstanceType<typeof MarkdownIt>

export interface SafeMarkdownOptions {
  /** Allow Markdown image syntax (`![]()`). Disabled by default for AI/untrusted reports. */
  allowImages?: boolean
  /** Allow local managed note asset references (`assets/<32hex>.<ext>`). */
  allowAssetLinks?: boolean
}

/**
 * Creates a hardened MarkdownIt instance:
 * - html: false (no raw HTML injection)
 * - validateLink restricted to http(s) (and optional managed note assets)
 * - image syntax disabled by default to block tracking pixels / local-port SSRF
 */
export function createSafeMarkdown(options: SafeMarkdownOptions = {}): MarkdownItInstance {
  const md = new MarkdownIt({ html: false, linkify: true, breaks: true })
  const allowAssets = Boolean(options.allowAssetLinks)
  md.validateLink = (url: string) => isAllowedMarkdownLink(url, allowAssets)
  if (!options.allowImages) {
    md.disable('image')
  }
  return md
}

/**
 * Fail-closed click handler for rendered Markdown `v-html` containers.
 * Always calls `event.preventDefault()` on any `a[href]` click so non-http(s)
 * schemes can never navigate the Wails WebView or launch OS URI handlers.
 */
export function handleSafeMarkdownClick(
  event: MouseEvent,
  openUrl: (url: string) => void | Promise<void>,
): boolean {
  const target = event.target as HTMLElement | null
  const anchor = target?.closest('a[href]') as HTMLAnchorElement | null
  if (!anchor) return false
  event.preventDefault()
  const href = (anchor.getAttribute('href') || '').trim()
  if (isSafeHttpUrl(href)) {
    void openUrl(href)
  }
  return true
}
