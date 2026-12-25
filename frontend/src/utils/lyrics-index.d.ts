import type { MusicLyricLine, MusicLyricWord } from '@/types/music'

export interface PreparedLyricLine {
  line: MusicLyricLine
  words: MusicLyricWord[]
  plainText: string
  startMs: number
}

export function normalizeLyricLines(lines: MusicLyricLine[] | null | undefined): PreparedLyricLine[]
export function findActiveLineIndex(preparedLines: PreparedLyricLine[], positionMs: number): number
export function findActiveWordIndex(words: MusicLyricWord[], positionMs: number): number
