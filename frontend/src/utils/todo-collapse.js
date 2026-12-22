/**
 * TODO 任务树收缩/展开纯函数层。
 *
 * 与 Vue 响应式层解耦，便于直接通过 node --test 覆盖边界条件：
 *   - 仅把含在办或已完成直接子节点的任务视为可收缩节点（封存子节点不在主树内渲染）；
 *   - localStorage 序列化/反序列化对非法数据零抛错；
 *   - 搜索 / 标签筛选时强制展开命中子孙的祖先链，避免结果藏在折叠区里；
 *   - 新增子任务 / 拖入成为子任务时可一次性展开目标节点及其祖先链。
 */

/** 判断某节点是否拥有可渲染的直接子节点（todo / done） */
export function hasCollapsibleChildren(node) {
  if (!node || !Array.isArray(node.children)) return false
  return node.children.some((c) => c && (c.status === 'todo' || c.status === 'done'))
}

/** 递归收集所有可收缩节点的 ID（保持树遍历顺序） */
export function collectExpandableIds(nodes) {
  const out = []
  const walk = (arr) => {
    if (!Array.isArray(arr)) return
    for (const node of arr) {
      if (!node || typeof node !== 'object') continue
      if (hasCollapsibleChildren(node)) {
        out.push(node.id)
      }
      if (Array.isArray(node.children) && node.children.length > 0) {
        walk(node.children)
      }
    }
  }
  walk(nodes)
  return out
}

/** 从 localStorage 原始字符串安全解析已收缩节点 ID 集合 */
export function parseCollapsedIds(raw) {
  const set = new Set()
  if (typeof raw !== 'string' || !raw.trim()) return set
  try {
    const parsed = JSON.parse(raw)
    if (!Array.isArray(parsed)) return set
    for (const item of parsed) {
      if (typeof item === 'number' && Number.isSafeInteger(item) && item > 0) {
        set.add(item)
      }
    }
  } catch {
    return new Set()
  }
  return set
}

/** 将已收缩节点 ID 集合稳定序列化为 JSON 数组字符串 */
export function serializeCollapsedIds(ids) {
  const unique = new Set()
  if (ids && typeof ids[Symbol.iterator] === 'function') {
    for (const item of ids) {
      if (typeof item === 'number' && Number.isSafeInteger(item) && item > 0) {
        unique.add(item)
      }
    }
  }
  const sorted = [...unique].sort((a, b) => a - b)
  return JSON.stringify(sorted)
}

/** 清理已不存在于当前任务全集的过期折叠 ID */
export function pruneCollapsedIds(collapsedSet, validIds) {
  const next = new Set()
  if (!validIds || validIds.size === 0) return next
  for (const id of collapsedSet) {
    if (validIds.has(id)) next.add(id)
  }
  return next
}

/**
 * 收集所有「子树中包含命中节点」的祖先 ID。
 * 祖先自身不必在 matchedIds 中，只要其任一子孙命中即强制展开该祖先。
 */
export function collectAncestorIdsOfMatches(nodes, matchedIds) {
  const ancestors = new Set()
  if (!matchedIds || matchedIds.size === 0 || !Array.isArray(nodes)) return ancestors

  const walk = (node) => {
    if (!node || typeof node !== 'object') return false
    let hasDescendantMatch = false
    if (Array.isArray(node.children)) {
      for (const child of node.children) {
        if (walk(child)) hasDescendantMatch = true
      }
    }
    if (hasDescendantMatch) {
      ancestors.add(node.id)
    }
    return matchedIds.has(node.id) || hasDescendantMatch
  }

  for (const root of nodes) walk(root)
  return ancestors
}

/**
 * 查找 targetId 在树中的所有祖先 ID（不含 targetId 自身，从根到直接父级顺序）。
 * 未找到目标节点时返回空数组。
 */
export function collectAncestorIdsOfId(nodes, targetId) {
  const path = []
  const walk = (arr) => {
    if (!Array.isArray(arr)) return false
    for (const node of arr) {
      if (!node || typeof node !== 'object') continue
      if (node.id === targetId) return true
      path.push(node.id)
      if (Array.isArray(node.children) && walk(node.children)) return true
      path.pop()
    }
    return false
  }
  return walk(nodes) ? path : []
}

/** 判断节点当前是否处于收缩态（强制展开优先于持久化收缩集合） */
export function isNodeCollapsed(id, collapsedSet, forcedExpandedSet) {
  if (forcedExpandedSet && forcedExpandedSet.has(id)) return false
  return collapsedSet.has(id)
}

/** 当前视图内所有可收缩节点是否均已收起 */
export function areAllCollapsed(expandableIds, collapsedSet) {
  if (!Array.isArray(expandableIds) || expandableIds.length === 0) return false
  return expandableIds.every((id) => collapsedSet.has(id))
}
