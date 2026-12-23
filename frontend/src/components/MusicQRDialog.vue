<script setup lang="ts">
/**
 * 全局音乐扫码登录弹窗：由各音乐入口与仪表盘「正在播放卡」共用。
 *
 * 原地弹出官方二维码并在扫码成功后递增 authRevision，触发当前页面立即刷新；
 * 同时明确提示二维码来自官方接口、登录凭证仅加密保存在本机，消除用户扫码顾虑。
 */
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Loading, Lock, Refresh, WarningFilled } from '@element-plus/icons-vue'

import { musicQRCheck, musicQRStart } from '@/api/backend'
import { useI18n } from '@/i18n'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import { MUSIC_QR_STATUS, type MusicQRSession } from '@/types/music'

const { t } = useI18n()
const player = useMusicPlayerStore()

const loadingQR = ref(false)
const startError = ref('')
const session = ref<MusicQRSession | null>(null)
const statusText = ref('')
const countdown = ref(0)

let pollTimer: ReturnType<typeof setInterval> | null = null
let tickTimer: ReturnType<typeof setInterval> | null = null
let requestSeq = 0
let unmounted = false

const visible = computed({
  get: () => player.qrDialogOpen,
  set: (v: boolean) => {
    if (!v) player.closeLoginDialog()
  },
})

function stopTimers(): void {
  if (pollTimer !== null) {
    clearInterval(pollTimer)
    pollTimer = null
  }
  if (tickTimer !== null) {
    clearInterval(tickTimer)
    tickTimer = null
  }
}

function errText(err: unknown): string {
  return err instanceof Error ? err.message : String(err)
}

async function poll(seq: number): Promise<void> {
  const current = session.value
  if (!current || seq !== requestSeq || unmounted) return
  try {
    const progress = await musicQRCheck(current.key)
    if (seq !== requestSeq || unmounted) return
    statusText.value = progress.message
    if (progress.status === MUSIC_QR_STATUS.SUCCESS) {
      stopTimers()
      player.notifyAuthChanged()
      player.closeLoginDialog()
      ElMessage.success(t('music.login.success'))
      return
    }
    if (progress.status === MUSIC_QR_STATUS.EXPIRED) {
      stopTimers()
      statusText.value = t('music.login.qrExpired')
    }
  } catch (err) {
    if (seq !== requestSeq || unmounted) return
    stopTimers()
    statusText.value = t('music.login.pollFailed', { error: errText(err) })
  }
}

async function startLogin(): Promise<void> {
  stopTimers()
  const seq = ++requestSeq
  loadingQR.value = true
  startError.value = ''
  session.value = null
  countdown.value = 0
  statusText.value = t('music.login.generating')
  try {
    const res = await musicQRStart()
    if (seq !== requestSeq || unmounted) return
    session.value = res
    statusText.value = res.message
    countdown.value = res.expires_in
    pollTimer = setInterval(() => {
      void poll(seq)
    }, 2000)
    tickTimer = setInterval(() => {
      if (seq !== requestSeq || unmounted) return
      if (countdown.value > 0) {
        countdown.value -= 1
      }
      if (countdown.value <= 0) {
        stopTimers()
        statusText.value = t('music.login.qrExpired')
      }
    }, 1000)
  } catch (err) {
    if (seq !== requestSeq || unmounted) return
    const msg = t('music.login.startFailed', { error: errText(err) })
    startError.value = msg
    statusText.value = msg
  } finally {
    if (seq === requestSeq && !unmounted) {
      loadingQR.value = false
    }
  }
}

onMounted(() => {
  void startLogin()
})

onUnmounted(() => {
  unmounted = true
  requestSeq += 1
  stopTimers()
})
</script>

<template>
  <el-dialog
    v-model="visible"
    :title="t('music.login.dialogTitle')"
    width="400px"
    align-center
    destroy-on-close
  >
    <div class="qr-dialog-body">
      <div class="qr-frame" :aria-busy="loadingQR">
        <div v-if="loadingQR" class="qr-placeholder">
          <el-icon :size="26" class="is-loading text-c-muted"><Loading /></el-icon>
        </div>
        <img
          v-else-if="session?.qr_image"
          :src="session.qr_image"
          :alt="t('music.login.qrAlt')"
          class="qr-img"
        />
        <div v-else-if="startError" class="qr-placeholder">
          <el-icon :size="28" class="text-c-warning"><WarningFilled /></el-icon>
        </div>
      </div>

      <p
        class="qr-status"
        :class="{ 'is-error': Boolean(startError) }"
        :role="startError ? 'alert' : 'status'"
        aria-live="polite"
      >
        {{ statusText }}
      </p>
      <p v-if="session && !startError" class="qr-countdown">
        {{ t('music.login.countdown', { sec: countdown }) }}
      </p>

      <el-button size="small" :icon="Refresh" :loading="loadingQR" @click="startLogin">
        {{ t('music.login.regenerate') }}
      </el-button>

      <div class="privacy-note" role="note">
        <el-icon :size="15" class="privacy-icon"><Lock /></el-icon>
        <div class="privacy-text">
          <p class="privacy-title">{{ t('music.login.privacyTitle') }}</p>
          <p class="privacy-desc">{{ t('music.login.privacyNote') }}</p>
        </div>
      </div>
    </div>
  </el-dialog>
</template>

<style scoped>
.qr-dialog-body {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
}
.qr-frame {
  display: flex;
  width: 212px;
  height: 212px;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--c-border-soft);
  border-radius: 12px;
  background: #ffffff;
  padding: 10px;
}
.qr-img {
  width: 192px;
  height: 192px;
  object-fit: contain;
}
.qr-placeholder {
  display: flex;
  width: 100%;
  height: 100%;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  background: var(--c-surface-3);
}
.qr-status {
  max-width: 320px;
  color: var(--c-strong);
  font-size: 12.5px;
  line-height: 1.5;
  text-align: center;
}
.qr-status.is-error {
  color: var(--c-warning);
}
.qr-countdown {
  color: var(--c-muted);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.privacy-note {
  display: flex;
  width: 100%;
  align-items: flex-start;
  gap: 9px;
  margin-top: 4px;
  padding: 10px 12px;
  border: 1px solid rgb(var(--ac-emerald-500) / 0.28);
  border-radius: 10px;
  background: rgb(var(--ac-emerald-500) / 0.08);
  text-align: left;
}
.privacy-icon {
  margin-top: 1px;
  flex-shrink: 0;
  color: rgb(var(--ac-emerald-500));
}
.privacy-text {
  min-width: 0;
}
.privacy-title {
  color: var(--c-strong);
  font-size: 12px;
  font-weight: 600;
  line-height: 1.4;
}
.privacy-desc {
  margin-top: 3px;
  color: var(--c-secondary);
  font-size: 11.5px;
  line-height: 1.55;
}
</style>
