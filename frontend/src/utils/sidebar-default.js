/**
 * 侧栏首启折叠态纯函数（无 Vue/DOM 硬依赖，供 node:test 直接引用）。
 *
 * - 用户手动展开/收起过（localStorage '0' / '1'）：严格以用户选择为准；
 * - 首次打开无历史偏好：采用 DEFAULT_SIDEBAR_COLLAPSED（true，收起为 56px 图标轨）；
 * - 读取异常（隐私模式/禁用存储）：安全回退到后端偏好或首启默认。
 */
export const SIDEBAR_COLLAPSED_KEY = 'wb-sidebar-collapsed'
export const DEFAULT_SIDEBAR_COLLAPSED = true

export function readSavedCollapsed(storage = globalThis.localStorage) {
  try {
    const raw = storage?.getItem(SIDEBAR_COLLAPSED_KEY)
    if (raw === '1') return true
    if (raw === '0') return false
    return null
  } catch {
    return null
  }
}

export function resolveSidebarCollapsed(
  backendCollapsed = DEFAULT_SIDEBAR_COLLAPSED,
  storage = globalThis.localStorage,
) {
  return readSavedCollapsed(storage) ?? Boolean(backendCollapsed)
}
