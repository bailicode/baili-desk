/** Escapes HTML special characters (`& < > " '`). */
export function escapeHtml(value: unknown): string

/** Returns true only for valid absolute http:// or https:// URLs. */
export function isSafeHttpUrl(raw: unknown): boolean

/**
 * Strict Markdown link validator allowing only http(s) URLs and,
 * when enabled, managed note asset references (`assets/<32hex>.<ext>`).
 */
export function isAllowedMarkdownLink(raw: unknown, allowRelativeAssets?: boolean): boolean
