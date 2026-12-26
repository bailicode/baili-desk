<script setup lang="ts">
import {
  computed,
  defineComponent,
  h,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
  type Component,
  type PropType,
} from 'vue'

import {
  recycleRenderer,
  releaseModuleMemory,
  setActiveViewBackend,
  setTraySleepState,
  triggerMemoryTrim,
} from '@/api/memory'
import { useDraftsStore } from '@/stores/drafts'
import { useHealthStore } from '@/stores/health'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { useTabsStore } from '@/stores/tabs'
import { useThemeStore } from '@/stores/theme'
import type { TabItem } from '@/types/tab'
import { shouldTriggerTraySleep } from '@/utils/memory-recycle'
import {
  DEFAULT_IDLE_TTL_MS,
  DEFAULT_KEEP_ALIVE_BUDGET,
  TRAY_HIDE_HIBERNATE_MS,
  evictBackgroundTabs,
  evictIdleTabs,
  pruneWeightedTabCache,
  touchWeightedTabCache,
} from '@/utils/tab-cache'
import { resolveView } from '@/views/registry'
import EmptyWorkspace from '@/views/EmptyWorkspace.vue'

/**
 * 内容区容器（加权 LRU <KeepAlive> + 3 分钟空闲休眠 + 30 秒托盘隐藏深度休眠）：
 * - 按 tab.key 命名轻量宿主包装组件，隔离同组件多实例（如六大榜单）；
 * - 重型页权重 2、普通页权重 1，预算为 2，压住 WebView2 GPU/JS 常驻工作集；
 * - 后台标签超过 3 分钟未访问自动卸载释放内存（脏页草稿受保护）；
 * - 窗口隐藏 30 秒后自动休眠所有非活跃标签并联动 Go 侧深度回收内存。
 */
const IDLE_SWEEP_MS = 30_000

const tabsStore = useTabsStore()
const playerStore = useMusicPlayerStore()
const healthStore = useHealthStore()
const draftsStore = useDraftsStore()
const themeStore = useThemeStore()
const cachedKeys = ref<string[]>([])

watch(
  () => [
    playerStore.isPlaying,
    playerStore.dlnaCasting,
    !!healthStore.activeLock,
    tabsStore.dirtyKeys.length,
    !!draftsStore.noteDraft?.dirty,
    themeStore.resolved,
  ] as const,
  ([playing, casting, locked, dirtyCount, noteDirty, resolved]) => {
    const eligible = shouldTriggerTraySleep({
      isPlayingAudio: playing || casting,
      hasActiveHealthLock: locked,
      dirtyKeysCount: dirtyCount,
      hasUnsavedNoteDraft: noteDirty,
    })
    setTraySleepState(eligible, resolved === 'light' ? 'light' : 'dark')
  },
  { immediate: true },
)
const hostCache = new Map<string, Component>()

let idleTimer: ReturnType<typeof setInterval> | null = null
let hideTimer: ReturnType<typeof setTimeout> | null = null

function viewKeyOf(tabKey: string): string {
  return tabsStore.tabs.find((t) => t.key === tabKey)?.viewKey ?? tabKey
}

function getHost(tab: TabItem): Component {
  const id = `${tab.key}::${tab.viewKey}`
  let comp = hostCache.get(id)
  if (!comp) {
    const ViewComp = resolveView(tab.viewKey)
    comp = defineComponent({
      name: tab.key,
      props: {
        tab: { type: Object as PropType<TabItem>, required: true },
      },
      setup(props) {
        return () =>
          h('div', { class: 'h-full w-full overflow-auto' }, [h(ViewComp, { tab: props.tab })])
      },
    })
    hostCache.set(id, comp)
  }
  return comp
}

function syncCachedKeys(next: string[]): void {
  cachedKeys.value = next
  tabsStore.setCachedKeys(next)
}

function notifyHibernated(evictedKeys: string[]): void {
  if (evictedKeys.length === 0) return
  const keptViews = new Set(cachedKeys.value.map(viewKeyOf))
  const evictedViews = [...new Set(evictedKeys.map(viewKeyOf).filter((vk) => !keptViews.has(vk)))]
  const hadTrend = evictedKeys.some((k) => viewKeyOf(k).startsWith('trend-'))
  const hasTrendKept = [...keptViews].some((vk) => vk.startsWith('trend-'))
  if (hadTrend && !hasTrendKept) {
    evictedViews.push('trend-all-inactive')
  }
  if (evictedViews.length > 0) {
    releaseModuleMemory(evictedViews, 'hibernate')
  }
}

function runIdleSweep(): void {
  if (document.visibilityState === 'hidden') return
  const { next, evicted } = evictIdleTabs(
    cachedKeys.value,
    tabsStore.lastActiveAt,
    tabsStore.activeKey,
    tabsStore.dirtyKeys,
    Date.now(),
    DEFAULT_IDLE_TTL_MS,
  )
  if (evicted.length > 0) {
    syncCachedKeys(next)
    notifyHibernated(evicted)
  }
}

function startIdleTimer(): void {
  if (idleTimer !== null) return
  idleTimer = setInterval(runIdleSweep, IDLE_SWEEP_MS)
}

function stopIdleTimer(): void {
  if (idleTimer !== null) {
    clearInterval(idleTimer)
    idleTimer = null
  }
}

function onVisibilityChange(): void {
  const activeView = tabsStore.activeTab?.viewKey ?? ''
  if (document.visibilityState === 'hidden') {
    stopIdleTimer()
    setActiveViewBackend(activeView, false)
    if (hideTimer !== null) clearTimeout(hideTimer)
    hideTimer = setTimeout(() => {
      hideTimer = null
      const { next, evicted } = evictBackgroundTabs(
        cachedKeys.value,
        tabsStore.activeKey,
        tabsStore.dirtyKeys,
      )
      if (evicted.length > 0) {
        syncCachedKeys(next)
        notifyHibernated(evicted)
      }
      const player = useMusicPlayerStore()
      const health = useHealthStore()
      const drafts = useDraftsStore()
      if (
        shouldTriggerTraySleep({
          isPlayingAudio: player.isPlaying || player.dlnaCasting,
          hasActiveHealthLock: !!health.activeLock,
          dirtyKeysCount: tabsStore.dirtyKeys.length,
          hasUnsavedNoteDraft: !!drafts.noteDraft?.dirty,
        })
      ) {
        const theme = document.documentElement.classList.contains('dark') ? 'dark' : 'light'
        void recycleRenderer('sleep', theme)
      } else {
        triggerMemoryTrim(true)
      }
    }, TRAY_HIDE_HIBERNATE_MS)
  } else {
    if (hideTimer !== null) {
      clearTimeout(hideTimer)
      hideTimer = null
    }
    if (tabsStore.activeKey) {
      tabsStore.touchActiveTimestamp(tabsStore.activeKey)
    }
    setActiveViewBackend(activeView, true)
    startIdleTimer()
  }
}

watch(
  () => tabsStore.activeKey,
  (key) => {
    if (!key) return
    tabsStore.touchActiveTimestamp(key)
    const { next, evicted } = touchWeightedTabCache(
      cachedKeys.value,
      key,
      viewKeyOf,
      DEFAULT_KEEP_ALIVE_BUDGET,
    )
    syncCachedKeys(next)
    if (evicted.length > 0) {
      notifyHibernated(evicted)
    }
    setActiveViewBackend(viewKeyOf(key), document.visibilityState !== 'hidden')
  },
  { immediate: true },
)

watch(
  () => tabsStore.tabs.map((t) => t.key),
  (openKeys) => {
    const openSet = new Set(openKeys)
    const { next, evicted } = pruneWeightedTabCache(
      cachedKeys.value,
      openKeys,
      tabsStore.activeKey,
      viewKeyOf,
      DEFAULT_KEEP_ALIVE_BUDGET,
    )
    syncCachedKeys(next)
    for (const id of hostCache.keys()) {
      const tabKey = id.split('::')[0] ?? ''
      if (!openSet.has(tabKey)) {
        hostCache.delete(id)
      }
    }
    if (evicted.length > 0) {
      notifyHibernated(evicted)
    }
  },
  { immediate: true },
)

onMounted(() => {
  document.addEventListener('visibilitychange', onVisibilityChange)
  if (document.visibilityState !== 'hidden') {
    startIdleTimer()
  }
})

onBeforeUnmount(() => {
  document.removeEventListener('visibilitychange', onVisibilityChange)
  stopIdleTimer()
  if (hideTimer !== null) {
    clearTimeout(hideTimer)
    hideTimer = null
  }
})

const activeTab = computed(() => tabsStore.activeTab)
const activeHost = computed(() => (activeTab.value ? getHost(activeTab.value) : null))
const showEmpty = computed(() => tabsStore.tabs.length === 0)
</script>

<template>
  <main class="wb-app-bg relative min-h-0 flex-1 overflow-hidden">
    <KeepAlive :include="cachedKeys" :max="DEFAULT_KEEP_ALIVE_BUDGET">
      <component
        :is="activeHost"
        v-if="activeTab && activeHost"
        :key="activeTab.key"
        :tab="activeTab"
      />
    </KeepAlive>

    <EmptyWorkspace v-if="showEmpty" />
  </main>
</template>
