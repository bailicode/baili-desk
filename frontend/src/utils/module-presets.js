/**
 * 可插拔模块角色预设与菜单过滤纯函数层。
 *
 * 作为新用户首次引导（OnboardingModal.vue）与设置页（SettingsView.vue）
 * 的单一真相源，同时为浏览器预览模式提供与 Go modules.FilterTree 一致的过滤。
 */

/** 8 个可插拔模块 ID，与 Go 侧 internal/modules/config.go 保持一一对应 */
export const MODULE_KEYS = Object.freeze([
  'todo',
  'invest',
  'music',
  'notes',
  'trendshift',
  'ainews',
  'health',
  'tools',
])

/** 导航分组节点 ID → 模块 ID，与 Go 侧 groupToModule 对齐 */
const GROUP_TO_MODULE = Object.freeze({
  'group.demo': 'todo',
  'group.invest': 'invest',
  'group.music': 'music',
  'group.notes': 'notes',
  'group.trendshift': 'trendshift',
  'group.ainews': 'ainews',
  'group.health': 'health',
  'group.tools': 'tools',
})

/**
 * 内置 5 档角色预设。
 * 仪表盘与系统管理始终保留，不参与插拔。
 */
export const MODULE_PRESETS = Object.freeze([
  Object.freeze({
    id: 'developer',
    recommended: true,
    icon: 'Cpu',
    modules: Object.freeze({
      todo: true,
      invest: false,
      music: false,
      notes: true,
      trendshift: true,
      ainews: true,
      health: true,
      tools: true,
    }),
  }),
  Object.freeze({
    id: 'general',
    recommended: true,
    icon: 'Coffee',
    modules: Object.freeze({
      todo: true,
      invest: false,
      music: true,
      notes: true,
      trendshift: false,
      ainews: false,
      health: true,
      tools: false,
    }),
  }),
  Object.freeze({
    id: 'investor',
    recommended: false,
    icon: 'TrendCharts',
    modules: Object.freeze({
      todo: true,
      invest: true,
      music: false,
      notes: true,
      trendshift: false,
      ainews: true,
      health: true,
      tools: false,
    }),
  }),
  Object.freeze({
    id: 'minimal',
    recommended: false,
    icon: 'Timer',
    modules: Object.freeze({
      todo: true,
      invest: false,
      music: false,
      notes: true,
      trendshift: false,
      ainews: false,
      health: true,
      tools: false,
    }),
  }),
  Object.freeze({
    id: 'all',
    recommended: false,
    icon: 'Grid',
    modules: Object.freeze({
      todo: true,
      invest: true,
      music: true,
      notes: true,
      trendshift: true,
      ainews: true,
      health: true,
      tools: true,
    }),
  }),
])

/** 返回某角色预设的独立可变模块开关副本；未知 ID 回退全开 */
export function presetModulesById(id) {
  const hit = MODULE_PRESETS.find((p) => p.id === id) ?? MODULE_PRESETS[MODULE_PRESETS.length - 1]
  return { ...hit.modules }
}

/** 判定当前模块开关是否恰好匹配某个内置角色预设，未匹配时返回 null（自定义组合） */
export function detectMatchingPreset(mods) {
  if (!mods || typeof mods !== 'object') return null
  for (const preset of MODULE_PRESETS) {
    if (MODULE_KEYS.every((k) => Boolean(mods[k]) === preset.modules[k])) {
      return preset.id
    }
  }
  return null
}

/** 统计当前启用的可插拔模块数量（0–8） */
export function countEnabledModules(mods) {
  if (!mods || typeof mods !== 'object') return MODULE_KEYS.length
  let count = 0
  for (const k of MODULE_KEYS) {
    if (mods[k]) count += 1
  }
  return count
}

/** 浏览器预览模式下按模块开关过滤菜单树（仪表盘与系统管理恒可见） */
export function filterMenuByModules(menu, mods) {
  if (!Array.isArray(menu)) return []
  if (!mods || typeof mods !== 'object') return menu.slice()
  return menu.filter((node) => {
    if (!node || typeof node !== 'object') return false
    const modKey = GROUP_TO_MODULE[node.id]
    if (!modKey) return true
    return mods[modKey] !== false
  })
}
