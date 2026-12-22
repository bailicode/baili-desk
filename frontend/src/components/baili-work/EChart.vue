<script setup lang="ts">
/**
 * ECharts 通用封装（按需注册 + 活跃态自动销毁释放 GPU 纹理 + 可选可视区懒加载）：
 * - KeepAlive 后台标签失活 1.2s 后自动 dispose() 释放 Canvas/ZRender 显存；切回后按最新 option 重建。
 * - 可通过 lazy 属性配合 IntersectionObserver 延后离屏图表初始化（如 TodoStatsView 10 图页）。
 */
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { init, use } from 'echarts/core'
import type { EChartsCoreOption } from 'echarts/core'
import {
  BarChart,
  CandlestickChart,
  GaugeChart,
  GraphChart,
  HeatmapChart,
  LineChart,
  PieChart,
  TreemapChart,
} from 'echarts/charts'
import {
  AxisPointerComponent,
  CalendarComponent,
  DataZoomComponent,
  GridComponent,
  LegendComponent,
  LegendScrollComponent,
  MarkLineComponent,
  MarkPointComponent,
  TitleComponent,
  TooltipComponent,
  VisualMapComponent,
} from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'

import { useTabActive } from '@/composables/useTabActive'

use([
  BarChart,
  CandlestickChart,
  LineChart,
  PieChart,
  GaugeChart,
  HeatmapChart,
  GraphChart,
  TreemapChart,
  GridComponent,
  TooltipComponent,
  AxisPointerComponent,
  DataZoomComponent,
  MarkPointComponent,
  MarkLineComponent,
  LegendComponent,
  LegendScrollComponent,
  TitleComponent,
  CalendarComponent,
  VisualMapComponent,
  CanvasRenderer,
])

const DEACTIVATE_DISPOSE_MS = 600

const props = defineProps<{
  option: EChartsCoreOption | null
  merge?: boolean
  lazy?: boolean
}>()

const emit = defineEmits<{
  chartClick: [params: unknown]
}>()

const el = ref<HTMLDivElement | null>(null)
let chart: ReturnType<typeof init> | null = null
let observer: ResizeObserver | null = null
let io: IntersectionObserver | null = null
let rafId: number | null = null
let disposeTimer: number | null = null
let dirty = false
let inViewport = true

function cancelDisposeTimer(): void {
  if (disposeTimer !== null) {
    window.clearTimeout(disposeTimer)
    disposeTimer = null
  }
}

function disposeChart(): void {
  cancelDisposeTimer()
  if (!chart) return
  chart.off('click', onChartClick)
  const canvases = el.value?.querySelectorAll('canvas')
  if (canvases) {
    for (const c of canvases) {
      c.width = 0
      c.height = 0
    }
  }
  chart.dispose()
  chart = null
  dirty = true
}

function scheduleDispose(): void {
  cancelDisposeTimer()
  if (!chart) return
  disposeTimer = window.setTimeout(() => {
    disposeTimer = null
    if (!tabActive.value || (props.lazy && !inViewport)) {
      disposeChart()
    }
  }, DEACTIVATE_DISPOSE_MS)
}

const tabActive = useTabActive((active) => {
  if (!active) {
    scheduleDispose()
    return
  }
  cancelDisposeTimer()
  if (props.lazy && !inViewport) return
  ensure()
  if (dirty && chart) {
    dirty = false
    render()
  }
})

function onChartClick(params: unknown): void {
  emit('chartClick', params)
}

function render(): void {
  if (!chart || !props.option) return
  if (!tabActive.value || (props.lazy && !inViewport)) {
    dirty = true
    return
  }
  dirty = false
  chart.setOption(props.option, { notMerge: !props.merge, lazyUpdate: false })
}

function ensure(): void {
  if (!tabActive.value || (props.lazy && !inViewport)) return
  const node = el.value
  if (!node) return
  if (node.clientWidth === 0 || node.clientHeight === 0) return
  if (!chart) {
    chart = init(node, undefined, { renderer: 'canvas' })
    chart.on('click', onChartClick)
    render()
  } else {
    chart.resize()
  }
}

function scheduleEnsure(): void {
  if (rafId !== null) return
  rafId = window.requestAnimationFrame(() => {
    rafId = null
    ensure()
  })
}

onMounted(() => {
  if (props.lazy && typeof IntersectionObserver !== 'undefined' && el.value) {
    inViewport = false
    io = new IntersectionObserver(
      (entries) => {
        const hit = entries.some((e) => e.isIntersecting)
        inViewport = hit
        if (hit) {
          cancelDisposeTimer()
          scheduleEnsure()
        } else if (chart) {
          scheduleDispose()
        }
      },
      { rootMargin: '160px' },
    )
    io.observe(el.value)
  } else {
    inViewport = true
    ensure()
  }

  if (typeof ResizeObserver !== 'undefined' && el.value) {
    observer = new ResizeObserver(scheduleEnsure)
    observer.observe(el.value)
  } else {
    window.addEventListener('resize', scheduleEnsure)
  }
})

watch(
  () => props.option,
  () => {
    if (!tabActive.value || (props.lazy && !inViewport)) {
      dirty = true
      return
    }
    if (chart) render()
    else ensure()
  },
  { flush: 'post' },
)

onBeforeUnmount(() => {
  cancelDisposeTimer()
  if (rafId !== null) window.cancelAnimationFrame(rafId)
  rafId = null
  io?.disconnect()
  io = null
  observer?.disconnect()
  observer = null
  window.removeEventListener('resize', scheduleEnsure)
  disposeChart()
})
</script>

<template>
  <div ref="el" class="h-full w-full" />
</template>
