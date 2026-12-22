import type { MenuNode } from '@/types/baili-desk'
import type { ModuleSettings } from '@/types/settings'

export type ModulePresetId = 'developer' | 'general' | 'investor' | 'minimal' | 'all'

export interface ModulePresetDef {
  readonly id: ModulePresetId
  readonly recommended: boolean
  readonly icon: string
  readonly modules: Readonly<ModuleSettings>
}

export const MODULE_KEYS: ReadonlyArray<keyof ModuleSettings>
export const MODULE_PRESETS: ReadonlyArray<ModulePresetDef>

export function presetModulesById(id: ModulePresetId | string): ModuleSettings
export function detectMatchingPreset(mods: Partial<ModuleSettings> | null | undefined): ModulePresetId | null
export function countEnabledModules(mods: Partial<ModuleSettings> | null | undefined): number
export function filterMenuByModules(menu: MenuNode[], mods: Partial<ModuleSettings> | null | undefined): MenuNode[]
