/**
 * Pure helpers for precomputing lyric lines and binary-searching active line/word indices.
 */

export function normalizeLyricLines(lines) {
  if (!Array.isArray(lines) || lines.length === 0) return []
  return lines.map((line) => {
    const words =
      Array.isArray(line.words) && line.words.length > 0
        ? line.words
        : [{ text: line.text || '', start_ms: line.start_ms, end_ms: line.end_ms }]
    const plainText = line.text || words.map((w) => w.text || '').join('')
    return {
      line,
      words,
      plainText,
      startMs: Number(line.start_ms ?? 0),
    }
  })
}

/**
 * Returns the largest index i where preparedLines[i].startMs <= positionMs, or -1.
 */
export function findActiveLineIndex(preparedLines, positionMs) {
  const n = preparedLines.length
  if (n === 0 || positionMs < preparedLines[0].startMs) return -1
  let lo = 0
  let hi = n - 1
  let ans = 0
  while (lo <= hi) {
    const mid = (lo + hi) >>> 1
    if (preparedLines[mid].startMs <= positionMs) {
      ans = mid
      lo = mid + 1
    } else {
      hi = mid - 1
    }
  }
  return ans
}

/**
 * Returns the largest index i where words[i].start_ms <= positionMs, or -1.
 */
export function findActiveWordIndex(words, positionMs) {
  const n = words.length
  if (n === 0 || positionMs < Number(words[0].start_ms ?? 0)) return -1
  let lo = 0
  let hi = n - 1
  let ans = 0
  while (lo <= hi) {
    const mid = (lo + hi) >>> 1
    if (Number(words[mid].start_ms ?? 0) <= positionMs) {
      ans = mid
      lo = mid + 1
    } else {
      hi = mid - 1
    }
  }
  return ans
}
