/**
 * 前后端内存回收联动边界：
 * - 非 Wails 浏览器预览模式下全部为空操作；
 * - Wails 桌面运行时通知 Go 侧 TelemetryHub / HealthService / L1 缓存 / 监控归档联动释放。
 */
import { isWailsRuntime } from '@/api/backend'
import { ReleaseModuleMemory, SetActiveView, TriggerMemoryTrim } from '../../wailsjs/go/app/App'

export type MemoryReleaseReason = 'close' | 'hibernate'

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
