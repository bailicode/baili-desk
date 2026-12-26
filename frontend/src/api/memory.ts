/**
 * 前后端内存回收联动边界：
 * - 非 Wails 浏览器预览模式下全部为空操作；
 * - Wails 桌面运行时通知 Go 侧 TelemetryHub / HealthService / L1 缓存 / 监控归档联动释放。
 */
import { isWailsRuntime } from '@/api/backend'
import {
  ConsumePendingWakeActions,
  RecycleRenderer,
  ReleaseModuleMemory,
  SetActiveView,
  SetTraySleepState,
  TriggerMemoryTrim,
} from '../../wailsjs/go/app/App'

export type MemoryReleaseReason = 'close' | 'hibernate'
export type RendererRecycleMode = 'reset' | 'sleep'

export interface WakeActionsPayload {
  navigateView: string
  theme: string
}

export function setActiveViewBackend(viewKey: string, windowVisible: boolean): void {
  if (!isWailsRuntime()) return
  void SetActiveView(viewKey, windowVisible).catch(() => {
    // 忽略启动早期或销毁阶段 IPC 错误
  })
}

export function releaseModuleMemory(viewKeys: string[], reason: MemoryReleaseReason): void {
  if (!isWailsRuntime()) return
  const uniq = [...new Set(viewKeys.filter(Boolean))]
  if (uniq.length === 0) return
  void ReleaseModuleMemory(uniq, reason).catch(() => {
    // 忽略启动早期或销毁阶段 IPC 错误
  })
}

export function triggerMemoryTrim(deep: boolean): void {
  if (!isWailsRuntime()) return
  void TriggerMemoryTrim(deep).catch(() => {
    // 忽略启动早期或销毁阶段 IPC 错误
  })
}

export async function recycleRenderer(
  mode: RendererRecycleMode,
  theme: 'dark' | 'light',
): Promise<boolean> {
  if (!isWailsRuntime()) return false
  try {
    return await RecycleRenderer(mode, theme)
  } catch {
    return false
  }
}

export function setTraySleepState(eligible: boolean, theme: 'dark' | 'light'): void {
  if (!isWailsRuntime()) return
  void SetTraySleepState(eligible, theme).catch(() => {
    // 忽略启动早期或销毁阶段 IPC 错误
  })
}

export async function consumePendingWakeActions(): Promise<WakeActionsPayload> {
  if (!isWailsRuntime()) return { navigateView: '', theme: '' }
  try {
    const res = await ConsumePendingWakeActions()
    return {
      navigateView: res?.navigateView ?? '',
      theme: res?.theme ?? '',
    }
  } catch {
    return { navigateView: '', theme: '' }
  }
}
