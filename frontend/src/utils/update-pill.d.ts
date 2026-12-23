import type { UpdateStatus } from '@/types/update'

export type UpdatePillMode =
  | 'available'
  | 'downloading'
  | 'downloaded'
  | 'manual-install'
  | 'installing'
  | 'retry'

export type UpdatePillTone = 'primary' | 'ready' | 'warning'

export interface UpdatePillView {
  mode: UpdatePillMode
  version: string
  percent: number
  busy: boolean
  tone: UpdatePillTone
}

export function formatVersionTag(raw: unknown): string

export function resolveUpdatePill(status: Partial<UpdateStatus> | null | undefined): UpdatePillView | null
