/**
 * 共享仓库收藏状态（引用计数）：
 * 六大榜单 + 星图 + 收藏页共用同一份 favSet，避免多标签各拉一份副本；
 * 最后一个消费者卸载时立即清空释放内存。
 */
import { defineStore } from 'pinia'
import { ref, shallowRef } from 'vue'

import { addFavorite, listFavorites, removeFavorite } from '@/api/backend'
import type { Favorite, FavoriteInput } from '@/types/favorites'

export const useFavoritesStore = defineStore('favorites', () => {
  const favSet = shallowRef<Set<string>>(new Set())
  const records = shallowRef<Favorite[]>([])
  const loaded = ref(false)
  let refCount = 0
  let inflight: Promise<void> | null = null

  async function refresh(): Promise<void> {
    if (inflight) return inflight
    inflight = (async () => {
      try {
        const list = await listFavorites()
        records.value = list
        favSet.value = new Set(list.map((r) => r.repo))
        loaded.value = true
      } finally {
        inflight = null
      }
    })()
    return inflight
  }

  function acquire(): void {
    refCount++
    if (!loaded.value && !inflight) {
      void refresh()
    }
  }

  function release(): void {
    refCount = Math.max(0, refCount - 1)
    if (refCount === 0) {
      favSet.value = new Set()
      records.value = []
      loaded.value = false
    }
  }

  function has(repo: string): boolean {
    return favSet.value.has(repo)
  }

  async function add(input: FavoriteInput): Promise<void> {
    await addFavorite(input)
    const next = new Set(favSet.value)
    next.add(input.repo)
    favSet.value = next
    await refresh()
  }

  async function remove(repo: string): Promise<void> {
    await removeFavorite(repo)
    const next = new Set(favSet.value)
    next.delete(repo)
    favSet.value = next
    records.value = records.value.filter((r) => r.repo !== repo)
  }

  return {
    favSet,
    records,
    loaded,
    acquire,
    release,
    refresh,
    has,
    add,
    remove,
  }
})
