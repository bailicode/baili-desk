<script setup lang="ts">
/**
 * 顶部标签栏常驻更新胶囊按钮：仅在有新版本、下载中、待重启安装或需重试时显示，
 * 平时完全隐藏不占空间。点击「更新」直接下载当前平台对应安装包并校验 SHA256，
 * 下载完成后变为「重启以更新 →」。
 */
import { computed } from 'vue'
import { ArrowRight, Download, Loading, WarningFilled } from '@element-plus/icons-vue'

import { openWorkbenchView } from '@/api/workbench'
import { useI18n } from '@/i18n'
import { useUpdateStore } from '@/stores/update'
import { resolveUpdatePill } from '@/utils/update-pill'
import { formatBytesHuman } from '@/utils/workbench-handoff'

const { t } = useI18n()
const updateStore = useUpdateStore()

const pill = computed(() => resolveUpdatePill(updateStore.status))

const assetSummary = computed(() => {
  const s = updateStore.status
  const name = s.assetName || pill.value?.version || '-'
  return s.assetSize > 0 ? `${name} · ${formatBytesHuman(s.assetSize)}` : name
})

const label = computed(() => {
  const p = pill.value
  if (!p) return ''
  switch (p.mode) {
    case 'available':
      return p.version
        ? t('update.pill.available', { version: p.version })
        : t('update.pill.availablePlain')
    case 'downloading':
      return t('update.pill.downloading', { percent: p.percent })
    case 'downloaded':
      return t('update.pill.restart')
    case 'manual-install':
      return t('update.pill.openInstaller')
    case 'installing':
      return t('update.pill.installing')
    case 'retry':
      return t('update.pill.retry')
  }
})

const showTrailingArrow = computed(() => {
  const m = pill.value?.mode
  return m === 'available' || m === 'downloaded' || m === 'manual-install'
})

const tooltipText = computed(() => {
  const p = pill.value
  if (!p) return ''
  switch (p.mode) {
    case 'available':
      return t('update.pill.tipAvailable', { version: p.version || '-', asset: assetSummary.value })
    case 'downloading':
      return t('update.pill.tipDownloading', { asset: assetSummary.value, percent: p.percent })
    case 'downloaded':
      return t('update.pill.tipRestart', { version: p.version || '-' })
    case 'manual-install':
      return t('update.pill.tipManual')
    case 'installing':
      return t('update.pill.installing')
    case 'retry':
      return t('update.pill.tipRetry', { error: updateStore.status.message || '-' })
  }
})

function onClick(): void {
  const p = pill.value
  if (!p) return
  if (p.mode === 'available' || p.mode === 'retry') {
    void updateStore.download()
  } else if (p.mode === 'downloading') {
    openWorkbenchView('about')
  } else if (p.mode === 'downloaded') {
    void updateStore.install()
  } else if (p.mode === 'manual-install') {
    void updateStore.openAsset()
  }
}
</script>

<template>
  <el-tooltip v-if="pill" :content="tooltipText" placement="bottom" :show-after="220">
    <button
      type="button"
      class="wb-update-pill"
      :class="`is-${pill.tone} is-${pill.mode}`"
      :aria-label="tooltipText"
      :disabled="pill.mode === 'installing'"
      @click="onClick"
    >
      <span
        v-if="pill.mode === 'downloading'"
        class="wb-update-pill__progress"
        :style="{ width: `${pill.percent}%` }"
        aria-hidden="true"
      />
      <el-icon v-if="pill.mode === 'downloading' || pill.mode === 'installing'" :size="12" class="wb-update-pill__icon is-loading">
        <Loading />
      </el-icon>
      <el-icon v-else-if="pill.mode === 'available'" :size="12" class="wb-update-pill__icon">
        <Download />
      </el-icon>
      <el-icon v-else-if="pill.mode === 'retry'" :size="12" class="wb-update-pill__icon">
        <WarningFilled />
      </el-icon>
      <span class="wb-update-pill__label">{{ label }}</span>
      <el-icon v-if="showTrailingArrow" :size="12" class="wb-update-pill__arrow">
        <ArrowRight />
      </el-icon>
    </button>
  </el-tooltip>
</template>

<style scoped>
.wb-update-pill {
  position: relative;
  display: inline-flex;
  height: 24px;
  flex-shrink: 0;
  align-items: center;
  gap: 5px;
  overflow: hidden;
  border: 0;
  border-radius: 999px;
  padding: 0 11px;
  background: #2563eb;
  color: #ffffff;
  font-size: 11.5px;
  font-weight: 600;
  line-height: 1;
  white-space: nowrap;
  cursor: pointer;
  font-variant-numeric: tabular-nums;
  transition: background-color 140ms ease, transform 120ms ease, opacity 140ms ease;
}

.wb-update-pill:hover:not(:disabled) {
  background: #1d4ed8;
}

.wb-update-pill:active:not(:disabled) {
  transform: scale(0.97);
}

.wb-update-pill:focus-visible {
  outline: 2px solid #60a5fa;
  outline-offset: 2px;
}

.wb-update-pill:disabled {
  cursor: default;
  opacity: 0.85;
}

.wb-update-pill.is-downloading {
  background: #1e3a8a;
}

.wb-update-pill.is-warning {
  background: #d97706;
}

.wb-update-pill.is-warning:hover:not(:disabled) {
  background: #b45309;
}

.wb-update-pill__progress {
  position: absolute;
  inset: 0 auto 0 0;
  background: #2563eb;
  pointer-events: none;
  transition: width 220ms linear;
}

.wb-update-pill__icon,
.wb-update-pill__label,
.wb-update-pill__arrow {
  position: relative;
  z-index: 1;
}

.wb-update-pill__arrow {
  transition: transform 140ms ease;
}

.wb-update-pill:hover:not(:disabled) .wb-update-pill__arrow {
  transform: translateX(1.5px);
}

@media (prefers-reduced-motion: reduce) {
  .wb-update-pill,
  .wb-update-pill__progress,
  .wb-update-pill__arrow {
    transition: none;
  }
}
</style>
