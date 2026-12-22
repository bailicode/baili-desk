import type { TodoSort, TodoTaskNode } from '@/types/todo'

export function effectiveCreatedAt(node: TodoTaskNode | null | undefined): number
export function compareTodoNodes(sort?: TodoSort): (a: TodoTaskNode, b: TodoTaskNode) => number
export function sortTodoTree(roots: TodoTaskNode[], sort?: TodoSort): TodoTaskNode[]
