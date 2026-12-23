import { defineStore } from 'pinia'
import { ref } from 'vue'
import { ElMessage } from 'element-plus'

import {
  checkForUpdate,
  downloadUpdate,
  fetchUpdateStatus,
  installUpdate,
  isWailsRuntime,
  openUpdateAsset,
  subscribeAppUpdateStatus,
} from '@/api/backend'
import { emptyUpdateStatus, type UpdateStatus } from '@/types/update'

/**
 * 全局应用自更新状态 store。
 *
 * 作为单一真相源同时驱动顶部栏更新胶囊按钮、主布局新版本通知与「关于」页，
 * 避免多个页面各自订阅与重复维护下载/安装状态。
 */
export const useUpdateStore = defineStore('update', () => {
  const status = ref<UpdateStatus>(emptyUpdateStatus())
  let unsubscribe: (() => void) | null = null
  let initialized = false

  function errText(err: unknown): string {
    return err instanceof Error ? err.message : String(err)
  }

  function applyDevPreviewFromQuery(): void {
    if (!import.meta.env.DEV || isWailsRuntime()) return
    const params = new URLSearchParams(window.location.search)
    const mode = params.get('update')
    if (!mode) return
    const base: UpdateStatus = {
      ...emptyUpdateStatus('0.1.0'),
      latestVersion: '0.2.0',
      assetName: 'BailiDesk-windows-amd64-Setup.exe',
      assetSize: 30_720_000,
    }
    if (mode === 'available') {
      status.value = { ...base, state: 'available', message: '发现新版本 v0.2.0' }
    } else if (mode === 'downloading') {
      status.value = { ...base, state: 'downloading', percent: 48, downloadedBytes: 14_745_600, message: '正在下载更新包' }
    } else if (mode === 'downloaded') {
      status.value = {
        ...base,
        state: 'downloaded',
        percent: 100,
        downloadedBytes: 30_720_000,
        downloadPath: 'C:/Users/demo/.bailidesk/updates/BailiDesk-windows-amd64-Setup.exe',
        message: '更新包已下载并通过校验',
      }
    } else if (mode === 'retry') {
      status.value = { ...base, state: 'error', message: '网络超时，请重试' }
    }
  }

  function init(onAvailableNotify?: (ev: UpdateStatus) => void): void {
    if (!initialized) {
      initialized = true
      unsubscribe = subscribeAppUpdateStatus((ev) => {
        status.value = ev
        if (ev.state === 'available' && ev.notify) {
          onAvailableNotify?.(ev)
        }
      })
      if (isWailsRuntime()) {
        void syncStatus()
      } else {
        applyDevPreviewFromQuery()
      }
    }
  }

  async function syncStatus(): Promise<void> {
    if (!isWailsRuntime()) return
    try {
      status.value = await fetchUpdateStatus()
    } catch {
      // 更新状态属于附加信息，取不到时保留当前状态，不打扰用户。
    }
  }

  async function check(): Promise<void> {
    try {
      status.value = await checkForUpdate()
    } catch (err) {
      ElMessage.error(errText(err))
    }
  }

  async function download(): Promise<void> {
    if (status.value.state === 'downloading' || status.value.state === 'installing') return
    try {
      const next = await downloadUpdate()
      status.value = next
      if (next.state === 'error' && next.message) {
        ElMessage.error(next.message)
      }
    } catch (err) {
      ElMessage.error(errText(err))
    }
  }

  async function install(): Promise<void> {
    if (status.value.state === 'installing') return
    try {
      const result = await installUpdate()
      if (result.message) {
        if (result.manualInstall) ElMessage.warning(result.message)
        else ElMessage.success(result.message)
      }
      if (result.manualInstall || !result.restarting) {
        await syncStatus()
      }
    } catch (err) {
      ElMessage.error(errText(err))
      await syncStatus()
    }
  }

  async function openAsset(): Promise<void> {
    try {
      await openUpdateAsset()
    } catch (err) {
      ElMessage.error(errText(err))
    }
  }

  function dispose(): void {
    unsubscribe?.()
    unsubscribe = null
    initialized = false
  }

  return {
    status,
    init,
    syncStatus,
    check,
    download,
    install,
    openAsset,
    dispose,
  }
})
