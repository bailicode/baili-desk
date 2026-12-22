/**
 * TODO 任务树排序纯函数层。
 *
 * 规则：
 *   - 父任务的「有效创建时刻」取自身与整棵子树最新 createdAt 的最大值；
 *     因此给老任务添加子任务后，父任务会自动按子任务添加时间上浮，
 *     而没有子节点的子任务仍严格保持自身 createdAt / orderNo 顺序。
 *   - manual 排序以 orderNo 降序为主键（兼容手动拖拽与后端祖先权重上浮），
 *     同权重时用有效创建时刻降序、再以 id 降序保证稳定顺序。
 */

/** 递归计算节点及其子树中最新的创建时刻（unix 秒） */
export function effectiveCreatedAt(node) {
  if (!node || typeof node !== 'object') return 0
  let latest = Number(node.createdAt) || 0
  if (Array.isArray(node.children)) {
    for (const child of node.children) {
      const c = effectiveCreatedAt(child)
      if (c > latest) latest = c
    }
  }
  return latest
}

/** 按指定排序模式返回节点比较器 */
export function compareTodoNodes(sort = 'manual') {
  switch (sort) {
    case 'due':
      return (a, b) => {
        if (!a.dueAt && !b.dueAt) {
          return effectiveCreatedAt(b) - effectiveCreatedAt(a) || (b.id || 0) - (a.id || 0)
        }
        if (!a.dueAt) return 1
        if (!b.dueAt) return -1
        return (
          a.dueAt - b.dueAt ||
          effectiveCreatedAt(b) - effectiveCreatedAt(a) ||
          (b.id || 0) - (a.id || 0)
        )
      }
    case 'created':
      return (a, b) => effectiveCreatedAt(b) - effectiveCreatedAt(a) || (b.id || 0) - (a.id || 0)
    case 'title':
      return (a, b) =>
        String(a.title || '').localeCompare(String(b.title || ''), 'zh-CN') ||
        (b.id || 0) - (a.id || 0)
    default:
      return (a, b) =>
        (Number(b.orderNo) || 0) - (Number(a.orderNo) || 0) ||
        effectiveCreatedAt(b) - effectiveCreatedAt(a) ||
        (b.id || 0) - (a.id || 0)
  }
}

/** 就地递归排序任务树并返回根节点数组 */
export function sortTodoTree(roots, sort = 'manual') {
  if (!Array.isArray(roots)) return []
  const cmp = compareTodoNodes(sort)
  const sortRec = (arr) => {
    arr.sort(cmp)
    for (const node of arr) {
      if (node && Array.isArray(node.children) && node.children.length > 0) {
        sortRec(node.children)
      }
    }
  }
  sortRec(roots)
  return roots
}
