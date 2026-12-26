/**
 * 健康管理数据访问层：
 * - Wails 运行时全部经由 Go 绑定调用 internal/health；
 * - 浏览器独立预览模拟器已拆至 preview-health.ts 并按需动态加载，不进入桌面端启动包。
 */
import {
  HealthCompleteActiveLock,
  HealthDeleteTask,
  HealthEmergencyUnlock,
  HealthGetSnapshot,
  HealthPauseTask,
  HealthPickBgImage,
  HealthPickSoundFile,
  HealthPreviewSound,
  HealthResetAll,
  HealthResetTask,
  HealthRestoreDefaultTasks,
  HealthResumeTask,
  HealthSaveTask,
  HealthSetPaused,
  HealthSnoozeActiveLock,
  HealthTriggerNow,
  HealthUpdateSettings,
} from '../../wailsjs/go/app/App'
import type { health as GoHealthModels } from '../../wailsjs/go/models'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { isWailsRuntime } from '@/api/backend'
import type {
  HealthActiveLock,
  HealthDynamicAdjustEvent,
  HealthIdleResetEvent,
  HealthPreNotifyEvent,
  HealthSettings,
  HealthSnapshot,
  HealthSoundPresetId,
  HealthTaskConfig,
} from '@/types/health'

export interface HealthTickDelta {
  runtimes: HealthSnapshot['runtimes']
  paused: boolean
  systemLocked: boolean
  isIdle: boolean
  idleSeconds: number
  activeLock: HealthActiveLock | null
  dynamicSchedule: HealthSnapshot['dynamicSchedule']
}

export interface HealthEventHandlers {
  onState?: (snap: HealthSnapshot) => void
  onTick?: (delta: HealthTickDelta) => void
  onPreNotify?: (ev: HealthPreNotifyEvent) => void
  onLockStart?: (lock: HealthActiveLock) => void
  onLockTick?: (lock: HealthActiveLock) => void
  onLockEnd?: () => void
  onDynamicAdjust?: (ev: HealthDynamicAdjustEvent) => void
  onIdleReset?: (ev: HealthIdleResetEvent) => void
  onPauseLocalMedia?: (mode: string) => void
}

async function loadPreview() {
  return import('./preview-health')
}

export async function fetchHealthSnapshot(): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) return (await loadPreview()).previewFetchHealthSnapshot()
  const raw = await HealthGetSnapshot()
  return raw as unknown as HealthSnapshot
}

export async function updateHealthSettings(settings: HealthSettings): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) return (await loadPreview()).previewUpdateHealthSettings(settings)
  const payload = settings as unknown as GoHealthModels.Settings
  const raw = await HealthUpdateSettings(payload)
  return raw as unknown as HealthSnapshot
}

export async function saveHealthTask(task: HealthTaskConfig): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) return (await loadPreview()).previewSaveHealthTask(task)
  const payload = task as unknown as GoHealthModels.TaskConfig
  const raw = await HealthSaveTask(payload)
  return raw as unknown as HealthSnapshot
}

export async function deleteHealthTask(taskId: string): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) return (await loadPreview()).previewDeleteHealthTask(taskId)
  const raw = await HealthDeleteTask(taskId)
  return raw as unknown as HealthSnapshot
}

export async function setHealthPaused(paused: boolean): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) return (await loadPreview()).previewSetHealthPaused(paused)
  const raw = await HealthSetPaused(paused)
  return raw as unknown as HealthSnapshot
}

export async function pauseHealthTask(taskId: string): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) return (await loadPreview()).previewPauseHealthTask(taskId)
  const raw = await HealthPauseTask(taskId)
  return raw as unknown as HealthSnapshot
}

export async function resumeHealthTask(taskId: string): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) return (await loadPreview()).previewResumeHealthTask(taskId)
  const raw = await HealthResumeTask(taskId)
  return raw as unknown as HealthSnapshot
}

export async function resetHealthTask(taskId: string): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) return (await loadPreview()).previewResetHealthTask(taskId)
  const raw = await HealthResetTask(taskId)
  return raw as unknown as HealthSnapshot
}

export async function resetAllHealthTasks(): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) return (await loadPreview()).previewResetAllHealthTasks()
  const raw = await HealthResetAll()
  return raw as unknown as HealthSnapshot
}

export async function restoreDefaultHealthTasks(): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) return (await loadPreview()).previewRestoreDefaultHealthTasks()
  const raw = await HealthRestoreDefaultTasks()
  return raw as unknown as HealthSnapshot
}

export async function triggerHealthNow(
  taskId = '',
  testMode = false,
  overrideDurationSec = 0,
): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) return (await loadPreview()).previewTriggerHealthNow(taskId, testMode, overrideDurationSec)
  const raw = await HealthTriggerNow(taskId, testMode, overrideDurationSec)
  return raw as unknown as HealthSnapshot
}

export async function snoozeHealthLock(): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) return (await loadPreview()).previewSnoozeHealthLock()
  const raw = await HealthSnoozeActiveLock()
  return raw as unknown as HealthSnapshot
}

export async function completeHealthLock(): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) return (await loadPreview()).previewCompleteHealthLock()
  const raw = await HealthCompleteActiveLock()
  return raw as unknown as HealthSnapshot
}

export async function emergencyUnlockHealthLock(): Promise<HealthSnapshot> {
  if (!isWailsRuntime()) return (await loadPreview()).previewEmergencyUnlockHealthLock()
  const raw = await HealthEmergencyUnlock()
  return raw as unknown as HealthSnapshot
}

export async function previewHealthSound(
  preset: HealthSoundPresetId,
  customPath = '',
  volume = 80,
): Promise<void> {
  if (!isWailsRuntime()) {
    ;(await loadPreview()).previewHealthSoundDemo(preset, volume)
    return
  }
  await HealthPreviewSound(preset, customPath, volume)
}

export async function pickHealthSoundFile(): Promise<string> {
  if (!isWailsRuntime()) return ''
  return (await HealthPickSoundFile()) ?? ''
}

export async function pickHealthBgImage(): Promise<string> {
  if (!isWailsRuntime()) return ''
  return (await HealthPickBgImage()) ?? ''
}

export function subscribeHealthEvents(handlers: HealthEventHandlers): () => void {
  if (!isWailsRuntime()) {
    let disposed = false
    let cleanup: (() => void) | null = null
    void loadPreview().then((mod) => {
      if (disposed) return
      cleanup = mod.subscribePreviewHealthEvents(handlers)
    })
    return () => {
      disposed = true
      cleanup?.()
    }
  }
  const offs: Array<() => void> = []
  if (handlers.onState) {
    offs.push(EventsOn('health:state', (snap: HealthSnapshot) => handlers.onState?.(snap)))
  }
  if (handlers.onTick) {
    offs.push(EventsOn('health:tick', (delta: HealthTickDelta) => handlers.onTick?.(delta)))
  }
  if (handlers.onPreNotify) {
    offs.push(EventsOn('health:pre-notify', (ev: HealthPreNotifyEvent) => handlers.onPreNotify?.(ev)))
  }
  if (handlers.onLockStart) {
    offs.push(EventsOn('health:lock-start', (lock: HealthActiveLock) => handlers.onLockStart?.(lock)))
  }
  if (handlers.onLockTick) {
    offs.push(EventsOn('health:lock-tick', (lock: HealthActiveLock) => handlers.onLockTick?.(lock)))
  }
  if (handlers.onLockEnd) {
    offs.push(EventsOn('health:lock-end', () => handlers.onLockEnd?.()))
  }
  if (handlers.onDynamicAdjust) {
    offs.push(EventsOn('health:dynamic-adjust', (ev: HealthDynamicAdjustEvent) => handlers.onDynamicAdjust?.(ev)))
  }
  if (handlers.onIdleReset) {
    offs.push(EventsOn('health:idle-reset', (ev: HealthIdleResetEvent) => handlers.onIdleReset?.(ev)))
  }
  if (handlers.onPauseLocalMedia) {
    offs.push(EventsOn('health:pause-local-media', (mode: string) => handlers.onPauseLocalMedia?.(mode)))
  }
  return () => {
    for (const off of offs) off()
  }
}
