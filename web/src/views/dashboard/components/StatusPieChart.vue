<template>
  <div class="pie-chart">
    <div class="chart-header">
      <h4 class="chart-title">订单状态分布</h4>
    </div>
    <div class="chart-body">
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
import { computed } from 'vue'
import VueECharts from 'vue-echarts'
import type { EChartsOption } from 'echarts'
import { ORDER_STATUS } from '@/utils/constants'

const props = defineProps<{
  data: { status: string; count: number }[]
}>()

const hasData = computed(() => props.data && props.data.length > 0)

const colors = ['#0e7490', '#1b7f4b', '#b45309', '#b42318', '#5a6472', '#a3a8b0', '#47a5bf']

const option = computed<EChartsOption>(() => {
  const total = props.data.reduce((sum, d) => sum + d.count, 0)

  return {
    tooltip: {
      trigger: 'item',
      backgroundColor: '#fff',
      borderColor: '#e2e8f0',
      borderWidth: 1,
      textStyle: { color: '#0f172a', fontSize: 13 },
      formatter: (p: any) => `${p.marker} ${p.name}: <b>${p.value}</b> (${p.percent}%)`,
      boxShadow: '0 4px 12px rgba(0,0,0,0.08)',
      padding: [10, 14],
      extraCssText: 'border-radius: 10px;',
    },
    legend: {
      bottom: 0,
      textStyle: { color: '#64748b', fontSize: 11 },
      itemWidth: 8,
      itemHeight: 8,
      itemGap: 16,
    },
    series: [
      {
        type: 'pie',
        radius: ['55%', '78%'],
        center: ['50%', '45%'],
        avoidLabelOverlap: false,
        itemStyle: {
          borderRadius: 4,
          borderColor: '#fff',
          borderWidth: 3,
        },
        label: { show: false },
        emphasis: {
          label: {
            show: true,
            fontSize: 18,
            fontWeight: 'bold',
          },
          scaleSize: 8,
        },
        data: props.data.map((d, i) => ({
          name: ORDER_STATUS[d.status] || d.status,
          value: d.count,
          itemStyle: { color: colors[i % colors.length] },
        })),
      },
    ],
    graphic: total > 0 ? [
      {
        type: 'text',
        left: 'center',
        top: '40%',
        style: {
          text: total.toString(),
          textAlign: 'center',
          fill: '#0f172a',
          fontSize: 28,
          fontWeight: 'bold',
        },
      },
      {
        type: 'text',
        left: 'center',
        top: '52%',
        style: {
          text: '总订单',
          textAlign: 'center',
          fill: '#94a3b8',
          fontSize: 12,
        },
      },
    ] : [],
  }
})
</script>

<style scoped>
.pie-chart {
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
