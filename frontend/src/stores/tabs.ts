import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

import { releaseModuleMemory, recycleRenderer } from '@/api/memory'
import { useDraftsStore } from '@/stores/drafts'
import { useHealthStore } from '@/stores/health'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useNavigationStore } from '@/stores/navigation'
import type { TabItem } from '@/types/tab'
import type { MenuNode } from '@/types/baili-desk'
import { shouldTriggerForegroundRecycle } from '@/utils/memory-recycle'
import { clearMusicAccentCache } from '@/utils/musicAccent'
import { releaseNotesMarkdown } from '@/utils/notes-markdown'

/**
 * 选项卡（工作区）状态。
 *
 * 行为对齐浏览器：
 *   - 关闭当前选项卡后，优先激活右侧邻居，没有则激活左侧邻居；
 *   - 固定选项卡（首页）不可关闭，也不参与「关闭其他/所有/左侧/右侧」的批量清理；
 *   - 支持拖拽排序（固定选项卡不可拖动，也不能被跨过）。
 */
export const useTabsStore = defineStore('tabs', () => {
  const tabs = ref<TabItem[]>([])
  const activeKey = ref('')

  /** 固定不可关闭的视图键（来源于后端配置的 homeViewKey） */
  const pinnedViewKeys = ref<string[]>(['home'])

  /** 内存引擎元数据：当前 KeepAlive 缓存键、未保存草稿脏页键、各标签最近激活时间 */
  const cachedKeys = ref<string[]>([])
  const dirtyKeys = ref<string[]>([])
  const lastActiveAt = ref<Record<string, number>>({})
  /** 本会话曾打开过的独立视图集合（用于判定是否值得在关闭全部标签后执行跨源回收） */
  const visitedViews = new Set<string>()

  const activeTab = computed<TabItem | null>(
    () => tabs.value.find((t) => t.key === activeKey.value) ?? null,
  )
  const activeIndex = computed(() => tabs.value.findIndex((t) => t.key === activeKey.value))
  const isEmpty = computed(() => tabs.value.length === 0)

  const closableCount = computed(() => tabs.value.filter((t) => t.closable).length)

  function setCachedKeys(keys: string[]): void {
    cachedKeys.value = keys
  }

  function touchActiveTimestamp(key: string, ts = Date.now()): void {
    if (!key) return
    lastActiveAt.value = { ...lastActiveAt.value, [key]: ts }
  }

  function markTabDirty(key: string, dirty: boolean): void {
    if (!key) return
    const has = dirtyKeys.value.includes(key)
    if (dirty && !has) {
      dirtyKeys.value = [...dirtyKeys.value, key]
    } else if (!dirty && has) {
      dirtyKeys.value = dirtyKeys.value.filter((k) => k !== key)
    }
  }

  function isHibernated(key: string): boolean {
    if (!key || key === activeKey.value) return false
    return tabs.value.some((t) => t.key === key) && !cachedKeys.value.includes(key)
  }

  function notifyClosedTabs(removed: TabItem[]): void {
    if (removed.length === 0) return
    const remainingKeys = new Set(tabs.value.map((t) => t.key))
    const remainingViews = new Set(tabs.value.map((t) => t.viewKey))

    const nextActiveMap = { ...lastActiveAt.value }
    for (const t of removed) {
      if (!remainingKeys.has(t.key)) {
        delete nextActiveMap[t.key]
      }
    }
    lastActiveAt.value = nextActiveMap
    dirtyKeys.value = dirtyKeys.value.filter((k) => remainingKeys.has(k))

    const releasedViews = [...new Set(removed.map((t) => t.viewKey).filter((vk) => !remainingViews.has(vk)))]
    const hadTrend = removed.some((t) => t.viewKey.startsWith('trend-'))
    const stillHasTrend = [...remainingViews].some((vk) => vk.startsWith('trend-'))
    if (hadTrend && !stillHasTrend) {
      releasedViews.push('trend-all-inactive')
    }
    const hadMusic = removed.some((t) => t.viewKey.startsWith('music-'))
    const stillHasMusic = [...remainingViews].some((vk) => vk.startsWith('music-'))
    const player = useMusicPlayerStore()
    if (hadMusic && !stillHasMusic && !player.isPlaying && !player.dlnaCasting) {
      clearMusicAccentCache()
      releasedViews.push('music-all-inactive')
    }
    const hadNotes = removed.some((t) => t.viewKey === 'notes')
    const stillHasNotes = remainingViews.has('notes')
    const drafts = useDraftsStore()
    if (hadNotes && !stillHasNotes) {
      releaseNotesMarkdown()
      if (drafts.noteDraft && !drafts.noteDraft.dirty) {
        drafts.saveNoteDraft(null)
      }
    }
    if (releasedViews.length > 0) {
      releaseModuleMemory(releasedViews, 'close')
    }

    const health = useHealthStore()
    if (
      shouldTriggerForegroundRecycle({
        remainingTabCount: tabs.value.length,
        visitedViewCount: visitedViews.size,
        isPlayingAudio: player.isPlaying || player.dlnaCasting,
        hasActiveHealthLock: !!health.activeLock,
        dirtyKeysCount: dirtyKeys.value.length,
        hasUnsavedNoteDraft: !!drafts.noteDraft?.dirty,
      })
    ) {
      visitedViews.clear()
      const theme =
        typeof document !== 'undefined' && document.documentElement.classList.contains('dark')
          ? 'dark'
          : 'light'
      void recycleRenderer('reset', theme)
    }
  }

  function isPinnedView(viewKey: string): boolean {
    return pinnedViewKeys.value.includes(viewKey)
  }

  function setPinnedViewKeys(keys: string[]): void {
    pinnedViewKeys.value = keys.filter(Boolean)
  }

  /** 打开（或激活）一个选项卡 */
  function open(tab: Omit<TabItem, 'closable' | 'pinned'> & Partial<Pick<TabItem, 'closable' | 'pinned'>>): void {
    // 模块插拔守卫：只放行当前导航树中存在的页面。
    // 后端下发导航树时已按模块开关移除被禁用父项，因此任何硬编码入口也无法打开隐藏模块。
    // 树尚未加载时（启动早期 / 单测）跳过校验，保持兼容。
    const navStore = useNavigationStore()
    if (navStore.tree.length > 0 && !navStore.findByViewKey(tab.viewKey)) return

    if (tab.viewKey) visitedViews.add(tab.viewKey)

    const pinned = tab.pinned ?? isPinnedView(tab.viewKey)
    const existing = tabs.value.find((t) => t.key === tab.key)
    if (existing) {
      // 已存在则只更新元信息，避免刷新掉组件内部状态
      existing.title = tab.title
      existing.icon = tab.icon
      existing.groupLabel = tab.groupLabel
      existing.description = tab.description
      activeKey.value = existing.key
      return
    }

    const item: TabItem = {
      ...tab,
      pinned,
      closable: tab.closable ?? !pinned,
    }

    // 固定选项卡始终排在最前
    if (item.pinned) {
      const lastPinned = tabs.value.filter((t) => t.pinned).length
      tabs.value.splice(lastPinned, 0, item)
    } else {
      tabs.value.push(item)
    }
    activeKey.value = item.key
  }

  /** 由导航树节点打开选项卡 */
  function openFromNode(node: MenuNode, groupLabel?: string): void {
    if (node.kind !== 'page' || !node.viewKey) return
    open({
      key: node.viewKey,
      viewKey: node.viewKey,
      title: node.label,
      icon: node.icon,
      groupLabel,
      description: node.description,
    })
  }

  function activate(key: string): void {
    if (tabs.value.some((t) => t.key === key)) {
      activeKey.value = key
    }
  }

  /** 关闭指定选项卡 */
  function close(key: string): void {
    const index = tabs.value.findIndex((t) => t.key === key)
    if (index < 0) return
    const tab = tabs.value[index]!
    if (!tab.closable) return

    const wasActive = activeKey.value === key
    tabs.value.splice(index, 1)

    if (wasActive) {
      const next = tabs.value[index] ?? tabs.value[index - 1] ?? null
      activeKey.value = next?.key ?? ''
    }
    notifyClosedTabs([tab])
  }

  function closeActive(): void {
    if (activeKey.value) close(activeKey.value)
  }

  /** 关闭所有符合谓词的标签（模块被禁用后清理已打开的页面；固定页保留） */
  function closeWhere(predicate: (tab: TabItem) => boolean): void {
    const removed = tabs.value.filter((t) => !t.pinned && predicate(t))
    if (removed.length === 0) return
    const removedKeys = new Set(removed.map((t) => t.key))
    tabs.value = tabs.value.filter((t) => !removedKeys.has(t.key))
    if (removedKeys.has(activeKey.value)) {
      activeKey.value = tabs.value[0]?.key ?? ''
    }
    notifyClosedTabs(removed)
  }

  /** 关闭其他：保留固定选项卡与目标选项卡 */
  function closeOthers(key: string): void {
    const removed = tabs.value.filter((t) => !t.pinned && t.key !== key)
    tabs.value = tabs.value.filter((t) => t.pinned || t.key === key)
    if (tabs.value.some((t) => t.key === key)) {
      activeKey.value = key
    }
    notifyClosedTabs(removed)
  }

  /** 关闭所有：仅保留固定选项卡 */
  function closeAll(): void {
    const removed = tabs.value.filter((t) => !t.pinned)
    tabs.value = tabs.value.filter((t) => t.pinned)
    activeKey.value = tabs.value[0]?.key ?? ''
    notifyClosedTabs(removed)
  }

  /** 关闭左侧 */
  function closeLeft(key: string): void {
    const index = tabs.value.findIndex((t) => t.key === key)
    if (index <= 0) return
    const removed = tabs.value.slice(0, index).filter((t) => !t.pinned)
    tabs.value = tabs.value.filter((t, i) => i >= index || t.pinned)
    if (removed.some((t) => t.key === activeKey.value && t.closable)) {
      activeKey.value = key
    }
    notifyClosedTabs(removed)
  }

  /** 关闭右侧 */
  function closeRight(key: string): void {
    const index = tabs.value.findIndex((t) => t.key === key)
    if (index < 0) return
    const removed = tabs.value.slice(index + 1).filter((t) => !t.pinned)
    tabs.value = tabs.value.filter((t, i) => i <= index || t.pinned)
    if (removed.some((t) => t.key === activeKey.value && t.closable)) {
      activeKey.value = key
    }
    notifyClosedTabs(removed)
  }

  /** 拖拽排序 */
  function moveTab(fromKey: string, toKey: string): void {
    if (fromKey === toKey) return
    const fromIndex = tabs.value.findIndex((t) => t.key === fromKey)
    const toIndex = tabs.value.findIndex((t) => t.key === toKey)
    if (fromIndex < 0 || toIndex < 0) return

    const from = tabs.value[fromIndex]!
    const to = tabs.value[toIndex]!
    // 固定选项卡不可移动，也不能被跨过
    if (from.pinned || to.pinned) return

    const next = [...tabs.value]
    next.splice(fromIndex, 1)
    next.splice(toIndex, 0, from)
    tabs.value = next
  }

  // --- 右键菜单可用性判断 ------------------------------------------------

  function canCloseLeft(key: string): boolean {
    const index = tabs.value.findIndex((t) => t.key === key)
    return index > 0 && tabs.value.slice(0, index).some((t) => t.closable)
  }

  function canCloseRight(key: string): boolean {
    const index = tabs.value.findIndex((t) => t.key === key)
    return index >= 0 && tabs.value.slice(index + 1).some((t) => t.closable)
  }

  function canCloseOthers(key: string): boolean {
    return tabs.value.some((t) => t.key !== key && t.closable)
  }

  function canCloseAll(): boolean {
    return closableCount.value > 0
  }

  return {
    tabs,
    activeKey,
    activeTab,
    activeIndex,
    isEmpty,
    closableCount,
    pinnedViewKeys,
    cachedKeys,
    dirtyKeys,
    lastActiveAt,
    setCachedKeys,
    touchActiveTimestamp,
    markTabDirty,
    isHibernated,
    setPinnedViewKeys,
    isPinnedView,
    open,
    openFromNode,
    activate,
    close,
    closeActive,
    closeWhere,
    closeOthers,
    closeAll,
    closeLeft,
    closeRight,
    moveTab,
    canCloseLeft,
    canCloseRight,
    canCloseOthers,
    canCloseAll,
  }
})
