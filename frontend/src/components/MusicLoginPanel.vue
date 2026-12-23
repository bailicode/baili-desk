<script setup lang="ts">
/**
 * 音乐凭证登录面板（设置页内的登录状态与退出入口）。
 *
 * 扫码弹窗已抽为全局共享的 MusicQRDialog，点击「扫码登录 / 重新扫码」直接原地弹出；
 * 登录成功或退出后通过 player.authRevision 同步刷新本面板状态。
 */
import { onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Loading, SuccessFilled, WarningFilled } from '@element-plus/icons-vue'

import { musicLoginState, musicClearCredential } from '@/api/backend'
import { useI18n } from '@/i18n'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import {
  MUSIC_REASON,
  isMusicProblemReason,
  needsMusicLogin,
  type MusicCredentialState,
} from '@/types/music'

const { t } = useI18n()
const player = useMusicPlayerStore()

const state = ref<MusicCredentialState>({
  logged_in: false,
  reason: MUSIC_REASON.LOGGED_OUT,
  message: '',
  nickname: '',
  user_id: '',
})
const loadingState = ref(false)

function errText(err: unknown): string {
  return err instanceof Error ? err.message : String(err)
}

async function refreshState(): Promise<void> {
  loadingState.value = true
  try {
    state.value = await musicLoginState()
  } catch (err) {
    state.value = {
      logged_in: false,
      reason: MUSIC_REASON.UNAVAILABLE,
      message: t('music.login.readStateFailed', { error: errText(err) }),
      nickname: '',
      user_id: '',
    }
  } finally {
    loadingState.value = false
  }
}

function startLogin(): void {
  player.openLoginDialog()
}

async function logout(): Promise<void> {
  loadingState.value = true
  try {
    await musicClearCredential()
    await refreshState()
    player.notifyAuthChanged()
    ElMessage.success(t('music.login.logoutSuccess'))
  } catch (err) {
    ElMessage.error(t('music.login.logoutFailed', { error: errText(err) }))
  } finally {
    loadingState.value = false
  }
}

watch(
  () => player.authRevision,
  () => {
    void refreshState()
  },
)

onMounted(() => {
  void refreshState()
})
</script>

<template>
  <section class="wb-card p-5" :aria-label="t('music.login.sectionAria')">
    <div class="flex items-start justify-between gap-3">
      <div>
        <h2 class="text-sm font-semibold text-c-strong">{{ t('music.login.title') }}</h2>
        <p class="mt-1 text-xs text-c-muted">
          {{ t('music.login.desc') }}
        </p>
      </div>
      <el-button
        v-if="state.logged_in"
        size="small"
        :loading="loadingState"
        @click="logout"
      >{{ t('music.login.logout') }}</el-button>
      <el-button
        v-else
        type="primary"
        size="small"
        :loading="loadingState"
        @click="startLogin"
      >{{ t('music.login.scanLogin') }}</el-button>
    </div>

    <div class="mt-3 flex flex-wrap items-center gap-2 text-xs" role="status" aria-live="polite">
      <el-icon v-if="state.logged_in"><SuccessFilled /></el-icon>
      <el-icon v-else-if="isMusicProblemReason(state.reason)">
        <WarningFilled />
      </el-icon>
      <el-icon v-else><Loading /></el-icon>
      <span class="text-c-strong">
        {{
          state.logged_in
            ? t('music.login.loggedInAs', { name: state.nickname || state.user_id })
            : state.message || t('music.login.loggedOutDefault')
        }}
      </span>
      <el-button
        v-if="needsMusicLogin(state.reason)"
        link
        type="primary"
        size="small"
        @click="startLogin"
      >{{ t('music.common.rescan') }}</el-button>
    </div>
  </section>
</template>
