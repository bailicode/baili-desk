import type { SupportedLocale } from './locale'

export const MAX_WORKSPACE_NAME_LENGTH: number

export const DEFAULT_PERSONAL_WORKSPACE_NAMES: Readonly<Record<SupportedLocale, string>>

export const RANDOM_WORKSPACE_NAMES: Readonly<Record<SupportedLocale, ReadonlyArray<string>>>

export function defaultPersonalWorkspaceName(locale?: SupportedLocale | string): string

export function sanitizeWorkspaceName(raw?: string | null): string

export function resolveWorkspaceNameOrDefault(
  raw?: string | null,
  locale?: SupportedLocale | string,
): string

export function isDefaultPersonalWorkspaceName(raw?: string | null): boolean

export function pickRandomWorkspaceName(
  locale?: SupportedLocale | string,
  current?: string,
  rng?: () => number,
): string
