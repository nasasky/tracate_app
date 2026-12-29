<template>
  <div ref="chartRef" style="width: 100%; height: 310px;"></div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as echarts from 'echarts'
import type { TelemetryPoint } from '../api'

const props = defineProps<{
  points: TelemetryPoint[]
}>()

const chartRef = ref<HTMLDivElement | null>(null)
let chart: echarts.ECharts | null = null

function formatTime(iso: string): string {
  const d = new Date(iso)
  return d.toLocaleTimeString('zh-CN', { hour12: false })
}

function render() {
  if (!chart) return
  const times = props.points.map((p) => formatTime(p.time))
  const lightPct = props.points.map((p) => p.light_pct ?? null)
  const aoVals = props.points.map((p) => p.ao ?? null)

  chart.setOption({
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'axis',
      backgroundColor: 'rgba(20, 24, 31, 0.92)',
      borderColor: 'rgba(255, 255, 255, 0.12)',
      borderWidth: 1,
      textStyle: { color: '#f8fafc', fontSize: 12 },
      padding: [10, 14]
    },
    legend: {
      top: 4,
      right: 10,
      itemWidth: 14,
      itemHeight: 8,
      textStyle: { color: '#6e6154', fontSize: 12 },
      data: ['光照度 (%)', 'AO 原始值']
    },
    grid: { left: 46, right: 54, top: 44, bottom: 26 },
    xAxis: {
      type: 'category',
      data: times,
      boundaryGap: false,
      axisLine: { lineStyle: { color: '#e6dccd' } },
      axisTick: { show: false },
      axisLabel: { color: '#8c7e70', fontSize: 11 }
    },
    yAxis: [
      {
        type: 'value',
        name: '%',
        min: 0,
        max: 100,
        nameTextStyle: { color: '#988b7c', fontSize: 11 },
        axisLabel: { color: '#8c7e70', fontSize: 11 },
        splitLine: { lineStyle: { color: '#f2ebe0', type: 'dashed' } }
      },
      {
        type: 'value',
        name: 'AO',
        min: 0,
        max: 4095,
        nameTextStyle: { color: '#988b7c', fontSize: 11 },
        axisLabel: { color: '#8c7e70', fontSize: 11 },
        splitLine: { show: false }
      }
    ],
    series: [
      {
        name: '光照度 (%)',
        type: 'line',
        smooth: 0.4,
        showSymbol: false,
        lineStyle: { width: 2.5, color: '#d9944a' },
        itemStyle: { color: '#d9944a' },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(217, 148, 74, 0.28)' },
            { offset: 1, color: 'rgba(217, 148, 74, 0.01)' }
          ])
        },
        data: lightPct,
        yAxisIndex: 0
      },
      {
        name: 'AO 原始值',
        type: 'line',
        smooth: 0.4,
        showSymbol: false,
        lineStyle: { width: 2, type: 'solid', color: '#5c7c8a' },
        itemStyle: { color: '#5c7c8a' },
        data: aoVals,
        yAxisIndex: 1
      }
    ]
  })
}

function handleResize() {
  chart?.resize()
}

onMounted(() => {
  if (chartRef.value) {
    chart = echarts.init(chartRef.value)
    render()
  }
  window.addEventListener('resize', handleResize)
})

watch(() => props.points, render, { deep: true })

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleResize)
  chart?.dispose()
  chart = null
})
</script>
