export declare const SIDEBAR_COLLAPSED_KEY: 'wb-sidebar-collapsed'
export declare const DEFAULT_SIDEBAR_COLLAPSED: true
export declare function readSavedCollapsed(
  storage?: Pick<Storage, 'getItem'> | undefined,
): boolean | null
export declare function resolveSidebarCollapsed(
  backendCollapsed?: boolean,
  storage?: Pick<Storage, 'getItem'> | undefined,
): boolean
