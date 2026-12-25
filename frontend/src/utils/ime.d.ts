export function isImeComposing(event: { isComposing?: boolean; keyCode?: number } | null | undefined): boolean
export function isPlainEnter(
  event:
    | {
        key?: string
        shiftKey?: boolean
        ctrlKey?: boolean
        metaKey?: boolean
        altKey?: boolean
        isComposing?: boolean
        keyCode?: number
      }
    | null
    | undefined,
): boolean
export function normalizeSingleLineText(text: string | null | undefined): string
export function revealInputCaretAtEnd(
  el:
    | {
        tagName?: string
        type?: string
        value?: string
        selectionStart?: number | null
        selectionEnd?: number | null
        scrollWidth: number
        clientWidth: number
        scrollLeft: number
      }
    | null
    | undefined,
): boolean
export function installImeInputScrollGuard(
  target?: Pick<Document, 'addEventListener' | 'removeEventListener'> | null,
): () => void
export function syncAutoGrowTextarea(el: HTMLTextAreaElement | null | undefined): void
