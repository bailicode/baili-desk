/**
 * 工作台名称规则与随机名称池（纯函数，便于前后端一致与单测）。
 */

export const MAX_WORKSPACE_NAME_LENGTH = 32

export const DEFAULT_PERSONAL_WORKSPACE_NAMES = Object.freeze({
  'zh-CN': '我的工作台',
  en: 'My Workbench',
  ja: 'マイワークベンチ',
})

export const RANDOM_WORKSPACE_NAMES = Object.freeze({
  'zh-CN': Object.freeze([
    '云帆工作台',
    '星河书房',
    '拾光工作台',
    '清风工坊',
    '晨曦桌面',
    '松间工作台',
    '知行空间',
    '墨韵工作台',
    '远行者工坊',
    '竹影书斋',
    '青岚工作台',
    '微光工坊',
    '山海工作台',
    '浮光工作室',
    '静水工作台',
    '星火工坊',
  ]),
  en: Object.freeze([
    'Cloudsail Desk',
    'Starlight Studio',
    'Daybreak Hub',
    'Pinebrook Desk',
    'Breeze Workshop',
    'Quiet Harbor',
    'Inkstone Space',
    'Lantern Studio',
    'Summit Desk',
    'Amber Workspace',
    'Northstar Hub',
    'Stillwater Desk',
    'Solstice Studio',
    'Spark Workshop',
  ]),
  ja: Object.freeze([
    '雲帆ワークベンチ',
    '星河の書斎',
    '拾光デスク',
    '清風スタジオ',
    '朝焼けデスク',
    '松間ワークベンチ',
    '知行スペース',
    '墨韻デスク',
    '竹影の書斎',
    '青嵐スタジオ',
    '微光ワークベンチ',
    '山海デスク',
    '静水スタジオ',
    '星火アトリエ',
  ]),
})

function resolveLocaleKey(locale) {
  if (locale === 'en' || locale === 'ja' || locale === 'zh-CN') return locale
  return 'zh-CN'
}

/** 返回指定语言下的个人默认工作台名称 */
export function defaultPersonalWorkspaceName(locale) {
  return DEFAULT_PERSONAL_WORKSPACE_NAMES[resolveLocaleKey(locale)]
}

/** 规范化工作台名称：折叠连续空白并按 Unicode 字符截断至最多 32 个 */
export function sanitizeWorkspaceName(raw) {
  const collapsed = String(raw ?? '')
    .trim()
    .replace(/\s+/g, ' ')
  const chars = [...collapsed]
  if (chars.length > MAX_WORKSPACE_NAME_LENGTH) {
    return chars.slice(0, MAX_WORKSPACE_NAME_LENGTH).join('').trim()
  }
  return collapsed
}

/** 非空时返回规范化后的名称，否则回退为当前语言默认个人工作台名 */
export function resolveWorkspaceNameOrDefault(raw, locale) {
  const cleaned = sanitizeWorkspaceName(raw)
  return cleaned || defaultPersonalWorkspaceName(locale)
}

/** 判断是否为任一语言的个人默认工作台名称 */
export function isDefaultPersonalWorkspaceName(raw) {
  const cleaned = sanitizeWorkspaceName(raw)
  return (
    cleaned === DEFAULT_PERSONAL_WORKSPACE_NAMES['zh-CN'] ||
    cleaned === DEFAULT_PERSONAL_WORKSPACE_NAMES.en ||
    cleaned === DEFAULT_PERSONAL_WORKSPACE_NAMES.ja
  )
}

/** 从当前语言名称池随机抽取一个与 current 不同的名称 */
export function pickRandomWorkspaceName(locale, current = '', rng = Math.random) {
  const pool = RANDOM_WORKSPACE_NAMES[resolveLocaleKey(locale)]
  const cur = sanitizeWorkspaceName(current)
  const candidates = pool.filter((item) => item !== cur)
  const list = candidates.length > 0 ? candidates : pool
  const rawIdx = Math.floor(rng() * list.length)
  const idx = Math.max(0, Math.min(list.length - 1, Number.isFinite(rawIdx) ? rawIdx : 0))
  return list[idx]
}
