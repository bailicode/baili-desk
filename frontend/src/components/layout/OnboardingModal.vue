<script setup lang="ts">
/**
 * 新用户首次引导向导（3 步轻快流程）：
 *   1. 为自己的工作台命名（支持随机生成，留空默认「我的工作台」）；
 *   2. 欢迎亮点 + 顺手切换界面语言 / 主题（立即生效）；
 *   3. 选择角色预设（5 档）+ 8 个可插拔模块自由微调，遵守 ADR-0009。
 *
 * 由 MainLayout 异步懒加载挂载；遵循内存门禁：el-dialog 开启 destroy-on-close，
 * 且不使用 backdrop-filter: blur。
 */
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import {
  ArrowLeft,
  ArrowRight,
  Check,
  Coffee,
  Cpu,
  Grid,
  Lock,
  MagicStick,
  Monitor,
  Moon,
  Refresh,
  Sunny,
  Timer,
  TrendCharts,
} from '@element-plus/icons-vue'

import { completeOnboarding, getSettings } from '@/api/backend'
import { useI18n } from '@/i18n'
import { useAppStore } from '@/stores/app'
import { useLocaleStore } from '@/stores/locale'
import { useNavigationStore } from '@/stores/navigation'
import { useTabsStore } from '@/stores/tabs'
import { useThemeStore, type ThemeMode } from '@/stores/theme'
import { MODULE_ITEMS, defaultModules, type ModuleSettings } from '@/types/settings'
import { isImeComposing } from '@/utils/ime'
import type { LocaleMode } from '@/utils/locale'
import {
  MODULE_KEYS,
  MODULE_PRESETS,
  countEnabledModules,
  detectMatchingPreset,
  presetModulesById,
  type ModulePresetId,
} from '@/utils/module-presets'
import {
  MAX_WORKSPACE_NAME_LENGTH,
  defaultPersonalWorkspaceName,
  pickRandomWorkspaceName,
  sanitizeWorkspaceName,
} from '@/utils/workspace-name'

const { t, locale } = useI18n()
const appStore = useAppStore()
const localeStore = useLocaleStore()
const themeStore = useThemeStore()
const navStore = useNavigationStore()
const tabsStore = useTabsStore()

const visible = ref(true)
const step = ref<1 | 2 | 3>(1)
const saving = ref(false)
const reopen = computed(() => appStore.onboardingReopen)

const draftWorkspaceName = ref('')
const defaultPersonalName = computed(() => defaultPersonalWorkspaceName(locale.value))
const trimmedDraftName = computed(() => sanitizeWorkspaceName(draftWorkspaceName.value))
const effectiveDraftName = computed(() => trimmedDraftName.value || defaultPersonalName.value)

const draftModules = reactive<ModuleSettings>(defaultModules())
const activePreset = computed(() => detectMatchingPreset(draftModules))
const totalModuleCount = MODULE_KEYS.length
const enabledCount = computed(() => countEnabledModules(draftModules))

const presetIcons = {
  Cpu,
  Coffee,
  TrendCharts,
  Timer,
  Grid,
} as const

const localeOptions = computed<Array<{ value: LocaleMode; label: string }>>(() => [
  { value: 'auto', label: t('locale.autoShort') },
  { value: 'zh-CN', label: '简体中文' },
  { value: 'en', label: 'English' },
  { value: 'ja', label: '日本語' },
])

const themeOptions = computed<Array<{ value: ThemeMode; label: string; icon: typeof Monitor }>>(() => [
  { value: 'auto', label: t('theme.auto'), icon: Monitor },
  { value: 'light', label: t('theme.light'), icon: Sunny },
  { value: 'dark', label: t('theme.dark'), icon: Moon },
])

const localizedModules = computed(() =>
  MODULE_ITEMS.map((item) => ({
    key: item.key,
    label: t(`settings.mod.${item.key}.label`),
    description: t(`settings.mod.${item.key}.desc`),
  })),
)

const presets = computed(() =>
  MODULE_PRESETS.map((preset) => ({
    ...preset,
    iconComp: presetIcons[preset.icon as keyof typeof presetIcons] ?? Grid,
    name: t(`onboarding.preset.${preset.id}.name`),
    desc: t(`onboarding.preset.${preset.id}.desc`),
    count: countEnabledModules(preset.modules),
  })),
)

function onPickRandomName(): void {
  draftWorkspaceName.value = pickRandomWorkspaceName(locale.value, draftWorkspaceName.value)
}

function onNameEnter(event: Event): void {
  if (event instanceof KeyboardEvent && isImeComposing(event)) return
  step.value = 2
}

function selectPreset(id: ModulePresetId): void {
  Object.assign(draftModules, presetModulesById(id))
}

function setTheme(mode: ThemeMode, event: MouseEvent): void {
  themeStore.setMode(mode, { x: event.clientX, y: event.clientY })
}

async function applyAndClose(mods: ModuleSettings, workspaceName: string): Promise<void> {
  saving.value = true
  try {
    await completeOnboarding(mods, sanitizeWorkspaceName(workspaceName))
    await appStore.refreshBootstrap()

    // 已打开但现已隐藏的模块标签同步关闭，避免残留入口。
    const visibleViewKeys = new Set<string>()
    for (const node of navStore.flatNodes) {
      if (node.viewKey) visibleViewKeys.add(node.viewKey)
    }
    tabsStore.closeWhere((tab) => !visibleViewKeys.has(tab.viewKey))

    ElMessage.success(t('onboarding.savedToast'))
    visible.value = false
  } catch (err) {
    ElMessage.error(
      t('onboarding.saveFailed', { error: err instanceof Error ? err.message : String(err) }),
    )
  } finally {
    saving.value = false
  }
}

async function onSkipAllOn(): Promise<void> {
  await applyAndClose(defaultModules(), draftWorkspaceName.value)
}

async function onConfirm(): Promise<void> {
  await applyAndClose({ ...draftModules }, draftWorkspaceName.value)
}

function onCancel(): void {
  visible.value = false
}

function onClosed(): void {
  appStore.closeOnboarding()
}

onMounted(async () => {
  if (reopen.value) {
    try {
      const s = await getSettings()
      Object.assign(draftModules, defaultModules(), s.modules ?? {})
      draftWorkspaceName.value = s.workspaceName ?? ''
    } catch {
      Object.assign(draftModules, defaultModules())
    }
  } else {
    // 首次安装默认全开预填，避免用户误点直接关掉未了解的模块；推荐角色徽章引导一键切换。
    Object.assign(draftModules, presetModulesById('all'))
  }
})
</script>

<template>
  <el-dialog
    v-model="visible"
    destroy-on-close
    align-center
    width="680px"
    :close-on-click-modal="reopen"
    :close-on-press-escape="reopen"
    :show-close="reopen"
    class="wb-onboarding-dialog"
    @closed="onClosed"
  >
    <template #header>
      <div class="flex flex-wrap items-center justify-between gap-2.5 pr-4">
        <div class="flex min-w-0 items-center gap-2.5">
          <div
            class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-brand-400/15 text-brand-400"
          >
            <el-icon :size="15"><MagicStick /></el-icon>
          </div>
          <span class="truncate font-display text-[15px] font-semibold text-c-strong">
            {{ t('onboarding.title') }}
          </span>
        </div>

        <div class="flex shrink-0 items-center gap-1 text-[11px]">
          <span
            class="rounded-full px-2 py-0.5 font-medium transition-colors"
            :class="step === 1 ? 'bg-brand-400/20 text-brand-300' : 'bg-c-fill-faint text-c-muted'"
          >
            {{ t('onboarding.step1Label') }}
          </span>
          <el-icon :size="10" class="text-c-placeholder"><ArrowRight /></el-icon>
          <span
            class="rounded-full px-2 py-0.5 font-medium transition-colors"
            :class="step === 2 ? 'bg-brand-400/20 text-brand-300' : 'bg-c-fill-faint text-c-muted'"
          >
            {{ t('onboarding.step2Label') }}
          </span>
          <el-icon :size="10" class="text-c-placeholder"><ArrowRight /></el-icon>
          <span
            class="rounded-full px-2 py-0.5 font-medium transition-colors"
            :class="step === 3 ? 'bg-brand-400/20 text-brand-300' : 'bg-c-fill-faint text-c-muted'"
          >
            {{ t('onboarding.step3Label') }}
          </span>
        </div>
      </div>
    </template>

    <!-- 第 1 步：专注命名工作台 -->
    <div v-if="step === 1" class="space-y-4 py-2">
      <div class="rounded-xl border border-c-border-soft bg-c-bg/60 px-6 py-6">
        <h2 class="font-display text-[19px] font-semibold tracking-tight text-c-strong">
          {{ t('onboarding.nameStepTitle') }}
        </h2>
        <p class="mt-1.5 text-[12.5px] leading-relaxed text-c-muted">
          {{ t('onboarding.nameStepDesc') }}
        </p>

        <div class="mt-5 flex flex-col gap-2.5 sm:flex-row sm:items-center">
          <el-input
            v-model="draftWorkspaceName"
            size="large"
            class="flex-1"
            :maxlength="MAX_WORKSPACE_NAME_LENGTH"
            show-word-limit
            clearable
            :placeholder="t('onboarding.namePlaceholder')"
            @keydown.enter="onNameEnter"
          />
          <el-button
            size="large"
            plain
            :icon="Refresh"
            class="shrink-0"
            @click="onPickRandomName"
          >
            {{ t('onboarding.randomNameBtn') }}
          </el-button>
        </div>

        <p class="mt-3 text-[12px] text-c-placeholder">
          <template v-if="trimmedDraftName">
            {{ t('onboarding.namePreviewHint', { name: trimmedDraftName }) }}
          </template>
          <template v-else>
            {{ t('onboarding.nameEmptyHint', { defaultName: defaultPersonalName }) }}
          </template>
        </p>
      </div>
    </div>

    <!-- 第 2 步：欢迎亮点 + 顺手切换语言与主题 -->
    <div v-else-if="step === 2" class="space-y-5 py-1">
      <div class="rounded-xl border border-c-border-soft bg-c-bg/60 px-5 py-4">
        <h2 class="font-display text-[18px] font-semibold tracking-tight text-c-strong">
          {{ t('onboarding.heroWelcomeNamed', { name: effectiveDraftName }) }}
        </h2>
        <p class="mt-1.5 text-[12.5px] leading-relaxed text-c-muted">
          {{ t('onboarding.heroDesc') }}
        </p>

        <div class="mt-4 grid gap-3 sm:grid-cols-3">
          <div class="rounded-lg border border-c-border-soft bg-c-surface-2 p-3">
            <div class="flex items-center gap-1.5 text-[12.5px] font-semibold text-c-strong">
              <el-icon :size="14" class="text-emerald-400"><Lock /></el-icon>
              <span>{{ t('onboarding.feat.localTitle') }}</span>
            </div>
            <p class="mt-1 text-[11px] leading-relaxed text-c-placeholder">
              {{ t('onboarding.feat.localDesc') }}
            </p>
          </div>
          <div class="rounded-lg border border-c-border-soft bg-c-surface-2 p-3">
            <div class="flex items-center gap-1.5 text-[12.5px] font-semibold text-c-strong">
              <el-icon :size="14" class="text-brand-400"><MagicStick /></el-icon>
              <span>{{ t('onboarding.feat.allInOneTitle') }}</span>
            </div>
            <p class="mt-1 text-[11px] leading-relaxed text-c-placeholder">
              {{ t('onboarding.feat.allInOneDesc') }}
            </p>
          </div>
          <div class="rounded-lg border border-c-border-soft bg-c-surface-2 p-3">
            <div class="flex items-center gap-1.5 text-[12.5px] font-semibold text-c-strong">
              <el-icon :size="14" class="text-sky-400"><Grid /></el-icon>
              <span>{{ t('onboarding.feat.modularTitle') }}</span>
            </div>
            <p class="mt-1 text-[11px] leading-relaxed text-c-placeholder">
              {{ t('onboarding.feat.modularDesc') }}
            </p>
          </div>
        </div>
      </div>

      <!-- 快捷偏好：语言与主题 -->
      <div class="grid gap-3 sm:grid-cols-2">
        <div class="rounded-lg border border-c-border-soft bg-c-surface-2 p-3.5">
          <div class="text-[11.5px] font-medium text-c-secondary">{{ t('onboarding.prefLocale') }}</div>
          <div class="mt-2 flex flex-wrap gap-1.5">
            <button
              v-for="opt in localeOptions"
              :key="opt.value"
              type="button"
              class="ob-chip"
              :class="localeStore.mode === opt.value ? 'is-on' : ''"
              @click="localeStore.setMode(opt.value)"
            >
              {{ opt.label }}
            </button>
          </div>
        </div>

        <div class="rounded-lg border border-c-border-soft bg-c-surface-2 p-3.5">
          <div class="text-[11.5px] font-medium text-c-secondary">{{ t('onboarding.prefTheme') }}</div>
          <div class="mt-2 flex flex-wrap gap-1.5">
            <button
              v-for="opt in themeOptions"
              :key="opt.value"
              type="button"
              class="ob-chip"
              :class="themeStore.mode === opt.value ? 'is-on' : ''"
              @click="setTheme(opt.value, $event)"
            >
              <el-icon :size="12"><component :is="opt.icon" /></el-icon>
              <span>{{ opt.label }}</span>
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- 第 3 步：5 档角色预设 + 8 个模块自由微调 -->
    <div v-else class="space-y-4 py-1">
      <div>
        <div class="flex items-baseline justify-between gap-2">
          <h3 class="text-[13.5px] font-semibold text-c-strong">{{ t('onboarding.roleTitle') }}</h3>
          <span
            v-if="activePreset === null"
            class="rounded-full bg-amber-400/15 px-2 py-0.5 text-[10.5px] font-medium text-amber-300"
          >
            {{ t('settings.modules.customTag') }}
          </span>
        </div>
        <p class="mt-0.5 text-[11.5px] text-c-placeholder">{{ t('onboarding.roleDesc') }}</p>

        <div class="mt-2.5 grid gap-2 sm:grid-cols-3">
          <button
            v-for="preset in presets"
            :key="preset.id"
            type="button"
            class="ob-role-card"
            :class="activePreset === preset.id ? 'is-on' : ''"
            @click="selectPreset(preset.id)"
          >
            <div class="flex items-center justify-between gap-1.5">
              <div class="flex min-w-0 items-center gap-1.5">
                <el-icon :size="14" class="shrink-0"><component :is="preset.iconComp" /></el-icon>
                <span class="truncate text-[12.5px] font-semibold text-c-strong">{{ preset.name }}</span>
              </div>
              <span
                v-if="activePreset === preset.id"
                class="flex h-4 w-4 shrink-0 items-center justify-center rounded-full bg-brand-400 text-[#1a1206]"
              >
                <el-icon :size="10"><Check /></el-icon>
              </span>
              <span
                v-else-if="preset.recommended"
                class="shrink-0 rounded-full bg-brand-400/15 px-1.5 py-px text-[9.5px] font-medium text-brand-300"
              >
                {{ t('onboarding.recommendedTag') }}
              </span>
            </div>
            <p class="mt-1 line-clamp-2 text-[10.5px] leading-snug text-c-placeholder">
              {{ preset.desc }}
            </p>
            <div class="mt-1.5 font-mono text-[10px] tabular-nums text-c-muted">
              {{ t('onboarding.moduleCount', { count: preset.count, total: totalModuleCount }) }}
            </div>
          </button>
        </div>
      </div>

      <!-- 8 模块逐项微调 -->
      <div class="rounded-lg border border-c-border-soft bg-c-bg/60 p-3.5">
        <div class="flex items-center justify-between gap-2">
          <span class="text-[12px] font-semibold text-c-strong">{{ t('onboarding.modulesFineTune') }}</span>
          <span class="font-mono text-[10.5px] tabular-nums text-c-muted">
            {{ t('onboarding.moduleCount', { count: enabledCount, total: totalModuleCount }) }}
          </span>
        </div>

        <div class="mt-2.5 grid gap-x-6 gap-y-2.5 sm:grid-cols-2">
          <div
            v-for="item in localizedModules"
            :key="item.key"
            class="flex items-start justify-between gap-2.5"
          >
            <div class="min-w-0">
              <div class="text-[12px] font-medium text-c-text">{{ item.label }}</div>
              <div class="truncate text-[10.5px] text-c-placeholder" :title="item.description">
                {{ item.description }}
              </div>
            </div>
            <el-switch v-model="draftModules[item.key]" size="small" />
          </div>
        </div>
      </div>

      <p class="text-[11px] leading-relaxed text-c-placeholder">
        {{ t('onboarding.adrNote') }}
      </p>
    </div>

    <template #footer>
      <div class="flex items-center justify-between gap-3">
        <div>
          <el-button v-if="step === 1 && !reopen" text size="small" :loading="saving" @click="onSkipAllOn">
            {{ t('onboarding.skipAllOn') }}
          </el-button>
          <el-button v-else-if="step === 1 && reopen" size="small" @click="onCancel">
            {{ t('common.cancel') }}
          </el-button>
          <el-button v-else-if="step === 2" size="small" :disabled="saving" @click="step = 1">
            <el-icon class="mr-1" :size="12"><ArrowLeft /></el-icon>
            {{ t('onboarding.prevStep') }}
          </el-button>
          <el-button v-else size="small" :disabled="saving" @click="step = 2">
            <el-icon class="mr-1" :size="12"><ArrowLeft /></el-icon>
            {{ t('onboarding.prevStep') }}
          </el-button>
        </div>

        <div>
          <el-button v-if="step === 1" type="primary" size="small" @click="step = 2">
            {{ t('onboarding.nextToWelcome') }}
            <el-icon class="ml-1" :size="12"><ArrowRight /></el-icon>
          </el-button>
          <el-button v-else-if="step === 2" type="primary" size="small" @click="step = 3">
            {{ t('onboarding.nextStep') }}
            <el-icon class="ml-1" :size="12"><ArrowRight /></el-icon>
          </el-button>
          <el-button v-else type="primary" size="small" :loading="saving" @click="onConfirm">
            {{ reopen ? t('onboarding.applyBtn') : t('onboarding.finishBtn') }}
          </el-button>
        </div>
      </div>
    </template>
  </el-dialog>
</template>

<style scoped>
.ob-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border-radius: 6px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface);
  padding: 4px 10px;
  font-size: 11.5px;
  color: var(--c-secondary);
  transition:
    border-color 140ms ease,
    background-color 140ms ease,
    color 140ms ease;
}
.ob-chip:hover {
  border-color: var(--c-border);
  color: var(--c-strong);
}
.ob-chip.is-on {
  border-color: rgb(var(--ac-brand-400) / 0.6);
  background: rgb(var(--ac-brand-400) / 0.14);
  color: rgb(var(--ac-brand-300));
  font-weight: 500;
}

.ob-role-card {
  display: flex;
  flex-direction: column;
  border-radius: 9px;
  border: 1px solid var(--c-border-soft);
  background: var(--c-surface-2);
  padding: 10px 11px;
  text-align: left;
  transition:
    border-color 150ms ease,
    background-color 150ms ease,
    box-shadow 150ms ease;
}
.ob-role-card:hover {
  border-color: var(--c-border);
  background: var(--c-fill-faint);
}
.ob-role-card.is-on {
  border-color: rgb(var(--ac-brand-400) / 0.7);
  background: rgb(var(--ac-brand-400) / 0.08);
  box-shadow: inset 0 0 0 1px rgb(var(--ac-brand-400) / 0.2);
}
</style>
