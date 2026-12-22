import type { TodoTaskNode } from '@/types/todo'

export function hasCollapsibleChildren(node: TodoTaskNode | null | undefined): boolean
export function collectExpandableIds(nodes: ReadonlyArray<TodoTaskNode>): number[]
export function parseCollapsedIds(raw: string | null | undefined): Set<number>
export function serializeCollapsedIds(ids: Iterable<number>): string
export function pruneCollapsedIds(collapsedSet: ReadonlySet<number>, validIds: ReadonlySet<number>): Set<number>
export function collectAncestorIdsOfMatches(
  nodes: ReadonlyArray<TodoTaskNode>,
  matchedIds: ReadonlySet<number> | null | undefined,
): Set<number>
export function collectAncestorIdsOfId(
  nodes: ReadonlyArray<TodoTaskNode>,
  targetId: number,
): number[]
export function isNodeCollapsed(
  id: number,
  collapsedSet: ReadonlySet<number>,
  forcedExpandedSet?: ReadonlySet<number> | null,
): boolean
export function areAllCollapsed(
  expandableIds: ReadonlyArray<number>,
  collapsedSet: ReadonlySet<number>,
): boolean
