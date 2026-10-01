<template>
  <div class="dashboard">
    <!-- Stat Cards Row -->
    <div class="stats-grid">
      <StatCard
        label="总订单"
        :value="overview.total_orders || 0"
        :icon="Document"
        accent="#0e7490"
      />
      <StatCard
        label="活跃订单"
        :value="overview.active_orders || 0"
        :icon="View"
        accent="#22c55e"
      />
      <StatCard
        label="数码印刷"
        :value="digitalCount"
        :icon="Printer"
        accent="#b45309"
      />
    </div>

    <!-- Charts Row -->
    <div class="charts-grid">
      <OrderChart :data="dailyData" />
      <StatusPieChart :data="statusData" />
    </div>

    <!-- Recent Orders -->
    <RecentOrdersTable :orders="overview.recent_orders || []" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { Document, View, Printer } from '@element-plus/icons-vue'
import { getDashboardOverview } from '@/api/order'
import '@/plugin/echarts'
import StatCard from './components/StatCard.vue'
import OrderChart from './components/OrderChart.vue'
import StatusPieChart from './components/StatusPieChart.vue'
import RecentOrdersTable from './components/RecentOrdersTable.vue'

const loading = ref(false)
const overview = ref<any>({})

const digitalCount = computed(() => {
  const item = (overview.value.type_counts || []).find((t: any) => t.print_type === 'digital')
  return item?.count || 0
})

// Chart data — use real data from API or generate placeholder
const dailyData = computed(() => {
  const raw = overview.value.daily_stats || []
  if (raw.length > 0) return raw
  // Placeholder: generate empty days so chart renders gracefully
  return []
})

const statusData = computed(() => {
  const raw = overview.value.status_counts || []
  if (raw.length > 0) return raw
  return []
})

async function fetchOverview() {
  loading.value = true
  try {
    const res = await getDashboardOverview()
    overview.value = res.data || {}
  } finally {
    loading.value = false
  }
}

onMounted(fetchOverview)
</script>

<style scoped>
.dashboard {
  max-width: var(--max-content-width);
  margin: 0 auto;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: var(--spacing-lg);
  margin-bottom: var(--spacing-xl);
}

@media (max-width: 1024px) {
  .stats-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

@media (max-width: 480px) {
  .stats-grid {
    grid-template-columns: 1fr;
  }
  :deep(.stat-value) {
    font-size: var(--font-size-2xl);
  }
}

.charts-grid {
  display: grid;
  grid-template-columns: 1.5fr 1fr;
  gap: var(--spacing-lg);
  margin-bottom: var(--spacing-xl);
}

@media (max-width: 768px) {
  .charts-grid {
    grid-template-columns: 1fr;
  }
  .dashboard {
    padding: 0;
  }
}
</style>
