/**
 * 共享时钟：倒计时需要随时间自己走字，但所有卡片/节点共用一个定时器，
 * 避免每个组件各开一个 setInterval；窗口隐藏时自动暂停，切回立即校时。
 */
import { getCurrentScope, onScopeDispose, ref, type Ref } from 'vue'

const sharedNow = ref(Date.now())
let ticker: ReturnType<typeof setInterval> | null = null
let users = 0
let currentInterval = 30_000
let listeningVisibility = false

function startTimer(): void {
  if (ticker || users <= 0) return
  if (typeof document !== 'undefined' && document.visibilityState === 'hidden') return
  sharedNow.value = Date.now()
  ticker = setInterval(() => {
    sharedNow.value = Date.now()
  }, currentInterval)
}

function stopTimer(): void {
  if (ticker) {
    clearInterval(ticker)
    ticker = null
  }
}

function onVisibilityChange(): void {
  if (typeof document === 'undefined') return
  if (document.visibilityState === 'hidden') {
    stopTimer()
  } else if (users > 0) {
    startTimer()
  }
}

/**
 * 拿到每 30 秒（默认）跳一次的共享时间戳；组件卸载时自动退订，
 * 最后一个订阅者退出时清掉定时器与可见性监听。
 */
export function useNowTick(intervalMs = 30_000): Ref<number> {
  users++
  currentInterval = Math.min(currentInterval, intervalMs)
  if (!listeningVisibility && typeof document !== 'undefined') {
    document.addEventListener('visibilitychange', onVisibilityChange)
    listeningVisibility = true
  }
  startTimer()
  if (getCurrentScope()) {
    onScopeDispose(() => {
      users = Math.max(0, users - 1)
      if (users === 0) {
        stopTimer()
        if (listeningVisibility && typeof document !== 'undefined') {
          document.removeEventListener('visibilitychange', onVisibilityChange)
          listeningVisibility = false
        }
        currentInterval = 30_000
      }
    })
  }
  return sharedNow
}
