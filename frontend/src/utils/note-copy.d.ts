export interface RichTextBuildOptions {
  title?: string
  body?: string
  renderMarkdown: (md: string) => string
  assetDataUrls?: Record<string, string> | Map<string, string>
  calloutLabels?: {
    note?: string
    tip?: string
    important?: string
    warning?: string
  }
  assetPrefix?: string
}

export interface RichTextBuildResult {
  html: string
  plainText: string
  embeddedCount: number
  missingRefs: string[]
}

export interface InlineAssetsResult {
  html: string
  embeddedCount: number
  missingRefs: string[]
}

export function composeNoteMarkdown(title: string, body: string): string
export function normalizeLocalAssetRef(src: string, assetPrefix?: string): string | null
export function extractLocalAssetRefsFromHtml(html: string, assetPrefix?: string): string[]
export function inlineAssetDataUrlsInHtml(
  html: string,
  dataUrlByRef: Record<string, string> | Map<string, string>,
  assetPrefix?: string,
): InlineAssetsResult
export function buildRichTextHtml(options: RichTextBuildOptions): RichTextBuildResult
