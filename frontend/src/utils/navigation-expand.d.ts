import type { MenuNode } from '@/types/baili-desk'

export function reconcileExpandedKeys(
  nodes: MenuNode[],
  prevExpanded: string[],
  initialized: boolean,
): string[]
