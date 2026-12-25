/**
 * Shared HTML escaping and strict URL validation helpers.
 * Pure JS + .d.ts so node --test can import the exact runtime logic directly.
 */

// @ts-check

const HTML_ESCAPE_MAP = {
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
  "'": '&#39;',
}

const SAFE_HTTP_URL_RE = /^https?:\/\//i
const SAFE_ASSET_LINK_RE = /^assets\/[0-9a-f]{32}\.(png|jpe?g|gif|webp|bmp)$/i

/**
 * Escapes HTML special characters to prevent XSS when building ECharts HTML tooltips
 * or controlled HTML fragments.
 * @param {unknown} value
 * @returns {string}
 */
export function escapeHtml(value) {
  if (value === null || value === undefined) return ''
  return String(value).replace(/[&<>"']/g, (ch) => HTML_ESCAPE_MAP[/** @type {keyof typeof HTML_ESCAPE_MAP} */ (ch)] || ch)
}

/**
 * Returns true only for absolute http:// or https:// URLs.
 * Rejects protocol-relative //host, javascript:, file:, data:, search-ms:, etc.
 * @param {unknown} raw
 * @returns {boolean}
 */
export function isSafeHttpUrl(raw) {
  if (typeof raw !== 'string') return false
  const trimmed = raw.trim()
  if (!SAFE_HTTP_URL_RE.test(trimmed)) return false
  try {
    const parsed = new URL(trimmed)
    return (parsed.protocol === 'http:' || parsed.protocol === 'https:') && Boolean(parsed.host)
  } catch {
    return false
  }
}

/**
 * Strict Markdown link validator.
 * Allows only absolute http(s) URLs, and optionally managed note image asset refs.
 * @param {unknown} raw
 * @param {boolean} [allowRelativeAssets=false]
 * @returns {boolean}
 */
export function isAllowedMarkdownLink(raw, allowRelativeAssets = false) {
  if (typeof raw !== 'string') return false
  const trimmed = raw.trim()
  if (!trimmed) return false
  if (allowRelativeAssets && SAFE_ASSET_LINK_RE.test(trimmed)) return true
  return isSafeHttpUrl(trimmed)
}
