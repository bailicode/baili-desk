/**
 * 导航树展开态协调纯函数（无 Vue/DOM 依赖，供 node:test 直接引用）。
 *
 * - 首次启动（initialized = false）：默认展开全部分组；
 * - 后续刷新（initialized = true，如基础设置保存）：严格保留用户当前已展开的分组，
 *   仅裁剪已被关闭/移除的分组 ID，不展开任何已折叠或新增的分组。
 *
 * @param {Array<{id: string, kind: string}>} nodes
 * @param {string[]} prevExpanded
 * @param {boolean} initialized
 * @returns {string[]}
 */
export function reconcileExpandedKeys(nodes, prevExpanded, initialized) {
  const groupIds = (Array.isArray(nodes) ? nodes : [])
    .filter((n) => n && n.kind === 'group' && typeof n.id === 'string')
    .map((n) => n.id)

  if (!initialized) {
    return groupIds
  }

  const valid = new Set(groupIds)
  const out = []
  const seen = new Set()
  for (const id of Array.isArray(prevExpanded) ? prevExpanded : []) {
    if (typeof id === 'string' && valid.has(id) && !seen.has(id)) {
      seen.add(id)
      out.push(id)
    }
  }
  return out
}
