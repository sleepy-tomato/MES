<template>
  <div class="order-chart">
    <div class="chart-header">
      <h4 class="chart-title">近 30 天订单趋势</h4>
    </div>
    <div class="chart-body" ref="chartRef">
      <VueECharts
        v-if="hasData"
        :option="option"
        :style="{ height: '280px', width: '100%' }"
        autoresize
      />
      <div v-else class="chart-empty">暂无数据</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import VueECharts from 'vue-echarts'
import type { EChartsOption } from 'echarts'

const props = defineProps<{
  data: { date: string; count: number }[]
}>()

const hasData = computed(() => props.data && props.data.length > 0)

const option = computed<EChartsOption>(() => ({
  tooltip: {
    trigger: 'axis',
    backgroundColor: '#fff',
    borderColor: '#e2e8f0',
    borderWidth: 1,
    textStyle: { color: '#0f172a', fontSize: 13 },
    boxShadow: '0 4px 12px rgba(0,0,0,0.08)',
    padding: [12, 16],
    extraCssText: 'border-radius: 10px;',
  },
  grid: {
    left: 16,
    right: 24,
    top: 16,
    bottom: 16,
  },
  xAxis: {
    type: 'category',
    data: props.data.map(d => d.date.slice(5)),
    axisLine: { lineStyle: { color: '#e2e8f0' } },
    axisTick: { show: false },
    axisLabel: { color: '#94a3b8', fontSize: 11 },
  },
  yAxis: {
    type: 'value',
    splitLine: { lineStyle: { color: '#f1f5f9', type: 'dashed' } },
    axisLabel: { color: '#94a3b8', fontSize: 11 },
  },
  series: [
    {
      type: 'line',
      data: props.data.map(d => d.count),
      smooth: true,
      symbol: 'circle',
      symbolSize: 6,
      lineStyle: {
        width: 3,
        color: '#0e7490',
      },
      itemStyle: {
        color: '#0e7490',
        borderColor: '#fff',
        borderWidth: 2,
      },
      areaStyle: {
        color: {
          type: 'linear',
          x: 0, y: 0, x2: 0, y2: 1,
          colorStops: [
            { offset: 0, color: 'rgba(14,116,144,0.14)' },
            { offset: 1, color: 'rgba(14,116,144,0.01)' },
          ],
        },
      },
    },
  ],
}))
</script>

<style scoped>
.order-chart {
  background: var(--color-bg-card);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-card);
  overflow: hidden;
}

.chart-header {
  padding: var(--spacing-lg) var(--spacing-xl) 0;
}

.chart-title {
  font-size: var(--font-size-base);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
  margin: 0;
}

.chart-body {
  padding: var(--spacing-md);
}

.chart-empty {
  height: 280px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--color-text-tertiary);
  font-size: var(--font-size-sm);
}
</style>
