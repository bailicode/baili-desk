<script setup lang="ts">
import { Check, Clock, Moon, Sunny } from '@element-plus/icons-vue'
import { computed, ref, type Component } from 'vue'

import { useI18n } from '@/i18n'
import { useThemeStore, type ThemeMode } from '@/stores/theme'

const themeStore = useThemeStore()
const { t } = useI18n()
const popoverVisible = ref(false)

const currentIcon = computed<Component>(() => {
  if (themeStore.mode === 'dark') return Moon
  if (themeStore.mode === 'light') return Sunny
  return Clock
})

const currentDisplayName = computed(() => {
  if (themeStore.mode === 'auto') {
    return `${t('theme.auto')} (${t(`theme.${themeStore.resolved}`)})`
  }
  return t(`theme.${themeStore.mode}`)
})

const themeOptions = computed<
  Array<{ value: ThemeMode; label: string; sub: string; icon: Component }>
>(() => [
  {
    value: 'dark',
    label: t('theme.dark'),
    sub: t('cmd.theme.darkSub'),
    icon: Moon,
  },
  {
    value: 'light',
    label: t('theme.light'),
    sub: t('cmd.theme.lightSub'),
    icon: Sunny,
  },
  {
    value: 'auto',
    label: t('theme.auto'),
    sub:
      themeStore.autoInfo?.sunrise && themeStore.autoInfo?.sunset
        ? t('theme.autoSunRange', {
            sunrise: themeStore.autoInfo.sunrise,
            sunset: themeStore.autoInfo.sunset,
          })
        : t('cmd.theme.autoSub'),
    icon: Clock,
  },
])

function selectMode(next: ThemeMode, event: MouseEvent): void {
  themeStore.setMode(next, event)
  popoverVisible.value = false
}
</script>

<template>
  <!-- 底部状态栏：紧凑 18px 主题切换图标与弹出菜单 -->
  <el-popover
    v-model:visible="popoverVisible"
    placement="top-end"
    :width="224"
    trigger="click"
    :show-after="40"
    popper-class="wb-theme-popover"
  >
    <template #reference>
      <button
        type="button"
        class="grid h-[18px] w-[18px] place-items-center rounded text-c-muted transition hover:bg-c-fill hover:text-c-strong"
        :title="t('theme.tooltip', { current: currentDisplayName })"
        :aria-label="t('theme.groupLabel')"
      >
        <el-icon :size="12"><component :is="currentIcon" /></el-icon>
      </button>
    </template>

    <div class="space-y-1">
      <div class="px-2 pb-1 text-[10.5px] font-semibold uppercase tracking-wider text-c-placeholder">
        {{ t('theme.groupLabel') }}
      </div>

      <button
        v-for="opt in themeOptions"
        :key="opt.value"
        type="button"
        class="wb-theme-opt"
        :class="{ 'is-active': themeStore.mode === opt.value }"
        @click="selectMode(opt.value, $event)"
      >
        <el-icon :size="14" class="shrink-0 opacity-85"><component :is="opt.icon" /></el-icon>
        <div class="min-w-0 flex-1 text-left">
          <div class="truncate text-xs font-medium">{{ opt.label }}</div>
          <div class="truncate text-[10.5px] text-c-placeholder">{{ opt.sub }}</div>
        </div>
        <el-icon v-if="themeStore.mode === opt.value" :size="13" class="shrink-0 text-brand-400">
          <Check />
        </el-icon>
      </button>
    </div>
  </el-popover>
</template>

<style scoped>
.wb-theme-opt {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 8px;
  border-radius: 6px;
  padding: 6px 8px;
  color: var(--c-text);
  transition: background-color 120ms ease, color 120ms ease;
}

.wb-theme-opt:hover {
  background: var(--c-hover);
  color: var(--c-strong);
}

.wb-theme-opt.is-active {
  background: rgb(var(--ac-brand-500) / 0.14);
  color: var(--c-strong);
}
</style>
