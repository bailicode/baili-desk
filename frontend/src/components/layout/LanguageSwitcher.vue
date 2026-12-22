<script setup lang="ts">
import { Check } from '@element-plus/icons-vue'
import { computed, ref } from 'vue'

import { useI18n } from '@/i18n'
import { useLocaleStore } from '@/stores/locale'
import type { LocaleMode, SupportedLocale } from '@/utils/locale'

const localeStore = useLocaleStore()
const { t } = useI18n()
const popoverVisible = ref(false)

const systemLangName = computed(() => t(`locale.${localeStore.systemLocale}`))

const currentBadge = computed(() => t(`locale.badge.${localeStore.locale}`))

const currentDisplayName = computed(() => {
  const name = t(`locale.${localeStore.locale}`)
  return localeStore.mode === 'auto' ? `${t('locale.auto')} (${name})` : name
})

const menuLanguages: Array<{ value: SupportedLocale; native: string; code: string }> = [
  { value: 'zh-CN', native: '简体中文', code: 'ZH' },
  { value: 'en', native: 'English', code: 'EN' },
  { value: 'ja', native: '日本語', code: 'JA' },
]

function selectMode(next: LocaleMode): void {
  localeStore.setMode(next)
  popoverVisible.value = false
}
</script>

<template>
  <!-- 底部状态栏：弹出式语言选择菜单 -->
  <el-popover
    v-model:visible="popoverVisible"
    placement="top-end"
    :width="224"
    trigger="click"
    :show-after="40"
    popper-class="wb-lang-popover"
  >
    <template #reference>
      <button
        type="button"
        class="wb-sb-lang-btn flex h-4 items-center gap-1 rounded px-1 text-[11px] text-c-muted transition hover:bg-c-fill hover:text-c-strong"
        :title="t('locale.tooltip', { current: currentDisplayName })"
        :aria-label="t('locale.switchLabel')"
      >
        <svg viewBox="0 0 24 24" class="h-3 w-3 shrink-0" fill="none" aria-hidden="true">
          <circle cx="12" cy="12" r="9" stroke="currentColor" stroke-width="1.8" />
          <path
            d="M3.6 9h16.8M3.6 15h16.8M12 3a13.5 13.5 0 0 1 0 18M12 3a13.5 13.5 0 0 0 0 18"
            stroke="currentColor"
            stroke-width="1.5"
          />
        </svg>
        <span class="font-medium leading-none">{{ currentBadge }}</span>
      </button>
    </template>

    <div class="space-y-1">
      <div class="px-2 pb-1 text-[10.5px] font-semibold uppercase tracking-wider text-c-placeholder">
        {{ t('locale.switchLabel') }}
      </div>

      <!-- 跟随系统 -->
      <button
        type="button"
        class="wb-lang-opt"
        :class="{ 'is-active': localeStore.mode === 'auto' }"
        @click="selectMode('auto')"
      >
        <div class="min-w-0 flex-1 text-left">
          <div class="truncate text-xs font-medium">{{ t('locale.auto') }}</div>
          <div class="truncate text-[10.5px] text-c-placeholder">
            {{ t('locale.systemDetected', { lang: systemLangName }) }}
          </div>
        </div>
        <el-icon v-if="localeStore.mode === 'auto'" :size="13" class="shrink-0 text-brand-400">
          <Check />
        </el-icon>
      </button>

      <div class="my-1 h-px bg-c-border-soft" />

      <!-- 手动指定：中 / 英 / 日 -->
      <button
        v-for="item in menuLanguages"
        :key="item.value"
        type="button"
        class="wb-lang-opt"
        :class="{ 'is-active': localeStore.mode === item.value }"
        @click="selectMode(item.value)"
      >
        <span class="w-6 shrink-0 font-mono text-[10.5px] text-c-placeholder">{{ item.code }}</span>
        <span class="min-w-0 flex-1 truncate text-left text-xs">{{ item.native }}</span>
        <el-icon v-if="localeStore.mode === item.value" :size="13" class="shrink-0 text-brand-400">
          <Check />
        </el-icon>
      </button>
    </div>
  </el-popover>
</template>

<style scoped>
.wb-lang-opt {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 8px;
  border-radius: 6px;
  padding: 6px 8px;
  color: var(--c-text);
  transition: background-color 120ms ease, color 120ms ease;
}

.wb-lang-opt:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}

.wb-lang-opt.is-active {
  background: rgb(var(--ac-brand-500) / 0.14);
  color: var(--c-strong);
}
</style>
