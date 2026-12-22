/**
 * TODO 数据层：统一封装「Wails 运行时走后端 / 浏览器预览按需动态加载 preview-todo」两条路径。
 */
import {
  TodoAdd,
  TodoAddWithPriority as GoTodoAddWithPriority,
  TodoDelete,
  TodoExtendFocus as GoTodoExtendFocus,
  TodoFailFocus as GoTodoFailFocus,
  TodoList,
  TodoReorder,
  TodoRestore as GoTodoRestore,
  TodoSearch,
  TodoSetDueAt,
  TodoSetNote as GoTodoSetNote,
  TodoSetPriority as GoTodoSetPriority,
  TodoSetStatus as GoTodoSetStatus,
  TodoSetTitle,
  TodoStartFocus as GoTodoStartFocus,
  TodoStats as GoTodoStats,
  TodoStopFocus as GoTodoStopFocus,
  TodoToggleDone,
} from '../../wailsjs/go/app/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { isWailsRuntime } from '@/api/backend'
import { sortTodoTree } from '@/utils/todo-sort'
import { normalizeTodoStats } from '@/utils/todo-stats'
import type {
  TodoPriority,
  TodoReorderItem,
  TodoReminder,
  TodoSort,
  TodoStats,
  TodoStatus,
  TodoTask,
  TodoTaskNode,
} from '@/types/todo'

export interface TodoEventHandlers {
  onUpdated?: () => void
  onRemind?: (reminder: TodoReminder) => void
}

const previewHandlers = new Set<TodoEventHandlers>()

async function loadPreview() {
  return (await import('@/api/preview-todo')).previewTodoService
}

/** 预览模式没有 Wails 事件，写操作后手动广播一次 */
function emitLocalIfPreview(): void {
  if (isWailsRuntime()) return
  previewHandlers.forEach((h) => h.onUpdated?.())
}

/** 订阅后端事件；返回解绑函数（组件卸载时调用）。 */
export function subscribeTodoEvents(handlers: TodoEventHandlers): () => void {
  if (isWailsRuntime()) {
    const offUpdated = EventsOn('todo:updated', () => handlers.onUpdated?.())
    const offRemind = EventsOn('todo:remind', (payload: unknown) => {
      handlers.onRemind?.(payload as TodoReminder)
    })
    return () => {
      offUpdated()
      offRemind()
    }
  }
  previewHandlers.add(handlers)
  return () => {
    previewHandlers.delete(handlers)
  }
}

/** 拉取全部任务（扁平列表，前端再组装成树） */
export async function loadTasks(): Promise<TodoTask[]> {
  if (isWailsRuntime()) {
    return (await TodoList()) as unknown as TodoTask[]
  }
  return (await loadPreview()).list()
}

/** 带条件的搜索（后端 ListOptions），返回扁平匹配结果 */
export async function searchTasks(keyword: string): Promise<TodoTask[]> {
  if (isWailsRuntime()) {
    return (await TodoSearch(keyword, false)) as unknown as TodoTask[]
  }
  return (await loadPreview()).search(keyword)
}

/** 新增任务；parentId<=0 表示根任务，dueAt<=0 表示无截止日期（默认优先级：次要） */
export async function addTask(title: string, parentId = 0, dueAt = 0): Promise<TodoTask> {
  if (isWailsRuntime()) {
    return (await TodoAdd(title, parentId, dueAt)) as unknown as TodoTask
  }
  const t = (await loadPreview()).add(title, parentId, dueAt)
  emitLocalIfPreview()
  return t
}

/** 在指定优先级下新增任务（看板按列新增），一次写库，避免建完再改的二次刷新 */
export async function addTaskWithPriority(
  title: string,
  priority: TodoPriority,
  parentId = 0,
  dueAt = 0,
): Promise<TodoTask> {
  if (isWailsRuntime()) {
    return (await GoTodoAddWithPriority(title, parentId, priority, dueAt)) as unknown as TodoTask
  }
  const t = (await loadPreview()).addWithPriority(title, priority, parentId, dueAt)
  emitLocalIfPreview()
  return t
}

/** 设置任务优先级 */
export async function setTaskPriority(id: number, priority: TodoPriority): Promise<void> {
  if (isWailsRuntime()) {
    await GoTodoSetPriority(id, priority)
    return
  }
  ;(await loadPreview()).setPriority(id, priority)
  emitLocalIfPreview()
}

/** 切换完成状态（后端会级联子孙） */
export async function toggleTask(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await TodoToggleDone(id)
    return
  }
  ;(await loadPreview()).toggle(id)
  emitLocalIfPreview()
}

/** 删除任务及其全部子孙 */
export async function deleteTask(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await TodoDelete(id)
    return
  }
  ;(await loadPreview()).remove(id)
  emitLocalIfPreview()
}

/** 切换任务状态（todo / done / dropped / frozen），后端会按约定级联子孙 */
export async function setTaskStatus(id: number, status: TodoStatus): Promise<void> {
  if (isWailsRuntime()) {
    await GoTodoSetStatus(id, status)
    return
  }
  ;(await loadPreview()).setStatus(id, status)
  emitLocalIfPreview()
}

/** 把已放弃 / 已冻结的任务恢复为待办（同状态的子任务一并恢复） */
export async function restoreTask(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await GoTodoRestore(id)
    return
  }
  ;(await loadPreview()).restore(id)
  emitLocalIfPreview()
}

/** 更新任务备注（最多 32K 字） */
export async function setTaskNote(id: number, note: string): Promise<void> {
  if (isWailsRuntime()) {
    await GoTodoSetNote(id, note)
    return
  }
  ;(await loadPreview()).setNote(id, note)
  emitLocalIfPreview()
}

/** 重命名任务 */
export async function setTaskTitle(id: number, title: string): Promise<void> {
  if (isWailsRuntime()) {
    await TodoSetTitle(id, title)
    return
  }
  ;(await loadPreview()).setTitle(id, title)
  emitLocalIfPreview()
}

/** 设置 / 清除截止时刻（0 表示清除） */
export async function setTaskDue(id: number, dueAt: number): Promise<void> {
  if (isWailsRuntime()) {
    await TodoSetDueAt(id, dueAt)
    return
  }
  ;(await loadPreview()).setDue(id, dueAt)
  emitLocalIfPreview()
}

/** 批量提交拖拽后的位置 */
export async function reorderTasks(items: TodoReorderItem[]): Promise<void> {
  if (isWailsRuntime()) {
    await TodoReorder(items)
    return
  }
  ;(await loadPreview()).reorder(items)
  emitLocalIfPreview()
}

// ---------------------------------------------------------------------------
// 进行中（任务计时）
// ---------------------------------------------------------------------------

/**
 * 开始任务计时。返回本次计划总时长（秒）：后端按「到截止的剩余时间」算，
 * 没设截止或已逾期则退回默认 25 分钟，前端据此提示用户按什么节奏倒计时。
 */
export async function startTaskFocus(id: number): Promise<number> {
  if (isWailsRuntime()) {
    return await GoTodoStartFocus(id)
  }
  const span = (await loadPreview()).startFocus(id)
  emitLocalIfPreview()
  return span
}

/** 暂停计时（任务回到普通待办，进度清零） */
export async function stopTaskFocus(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await GoTodoStopFocus(id)
    return
  }
  ;(await loadPreview()).stopFocus(id)
  emitLocalIfPreview()
}

/** 追加倒计时（秒），到点确认弹窗里的「追加 10 / 30 分钟」走这里 */
export async function extendTaskFocus(id: number, addSec: number): Promise<void> {
  if (isWailsRuntime()) {
    await GoTodoExtendFocus(id, addSec)
    return
  }
  ;(await loadPreview()).extendFocus(id, addSec)
  emitLocalIfPreview()
}

/** 到点仍未完成、用户判定失败：状态转为 failed（不计入完成度，可恢复） */
export async function failTaskFocus(id: number): Promise<void> {
  if (isWailsRuntime()) {
    await GoTodoFailFocus(id)
    return
  }
  ;(await loadPreview()).failFocus(id)
  emitLocalIfPreview()
}

/** 拉取统计 */
export async function loadStats(): Promise<TodoStats> {
  if (isWailsRuntime()) {
    return normalizeTodoStats(await GoTodoStats())
  }
  return normalizeTodoStats((await loadPreview()).stats())
}

/** 把扁平任务列表组装成树，并按指定方式排序 */
export function buildTree(tasks: TodoTask[], sort: TodoSort = 'manual'): TodoTaskNode[] {
  const map = new Map<number, TodoTaskNode>()
  tasks.forEach((t) => map.set(t.id, { ...t, children: [] }))

  const roots: TodoTaskNode[] = []
  map.forEach((node) => {
    if (node.parentId && map.has(node.parentId)) {
      map.get(node.parentId)!.children.push(node)
    } else {
      roots.push(node)
    }
  })

  return sortTodoTree(roots, sort)
}

/** 把整棵树展平成后端 Reorder 接口需要的结构 */
export function flattenReorderItems(roots: TodoTaskNode[]): TodoReorderItem[] {
  const out: TodoReorderItem[] = []
  const walk = (nodes: TodoTaskNode[]): void => {
    for (const n of nodes) {
      out.push({ id: n.id, parent_id: n.parentId, order_no: n.orderNo })
      walk(n.children)
    }
  }
  walk(roots)
  return out
}
