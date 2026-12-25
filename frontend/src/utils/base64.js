const CHUNK_SIZE = 0x8000

/**
 * Converts a Uint8Array to a base64 string using 32 KiB chunks to avoid
 * O(N^2) byte-by-byte string concatenation on large images.
 */
export function bytesToBase64(bytes) {
  if (!bytes || bytes.length === 0) return ''
  const parts = []
  for (let i = 0; i < bytes.length; i += CHUNK_SIZE) {
    const slice = bytes.subarray(i, Math.min(i + CHUNK_SIZE, bytes.length))
    parts.push(String.fromCharCode.apply(null, slice))
  }
  return btoa(parts.join(''))
}
