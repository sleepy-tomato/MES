<template>
  <div class="recent-orders">
    <div class="table-header">
      <h4 class="table-title">最近订单</h4>
      <el-button type="primary" link @click="$router.push('/orders')">
        查看全部
        <el-icon style="margin-left:2px"><ArrowRight /></el-icon>
      </el-button>
    </div>

    <el-table
      :data="orders"
      style="width: 100%"
      :show-header="true"
      row-class-name="order-row"
      @row-click="(row: any) => $router.push(`/orders/${row.id}`)"
    >
      <el-table-column prop="order_no" label="订单号" width="150">
        <template #default="{ row }">
          <span class="order-no">{{ row.order_no }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="product_name" label="产品名称" show-overflow-tooltip />
      <el-table-column label="客户" width="140">
        <template #default="{ row }">{{ row.customer?.name || '-' }}</template>
      </el-table-column>
      <el-table-column label="类型" width="90">
        <template #default="{ row }">
          <el-tag size="small" :type="row.print_type === 'digital' ? 'primary' : 'warning'" effect="light">
            {{ row.print_type === 'digital' ? '数码' : '丝印' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="110">
        <template #default="{ row }">
          <el-tag
            size="small"
            effect="light"
            :style="{ color: statusColor(row.current_status), borderColor: statusColor(row.current_status) }"
          >
            {{ ORDER_STATUS[row.current_status] || row.current_status }}
          </el-tag>
        </template>
      </el-table-column>
    </el-table>

    <div v-if="!orders || orders.length === 0" class="table-empty">
      暂无订单数据
    </div>
  </div>
</template>

<script setup lang="ts">
import { ORDER_STATUS } from '@/utils/constants'

defineProps<{
  orders: any[]
}>()

function statusColor(status: string): string {
  const map: Record<string, string> = {
    created: '#a3a8b0',
    line_draft_generated: '#47a5bf',
    line_draft_confirmed: '#0e7490',
    initial_sample: '#b45309',
    sample_confirmed: '#b45309',
    customer_review: '#ca8753',
    customer_approved: '#1b7f4b',
    mass_production: '#0e7490',
    production_done: '#5a6472',
    material_ready: '#47a5bf',
    material_not_arrived: '#a3a8b0',
    material_arrived: '#47a5bf',
    paper_printing: '#b45309',
    paper_ready: '#5a6472',
    transfer_print: '#0e7490',
    transfer_done: '#1b7f4b',
    separation_paper_ready: '#47a5bf',
    separation_completed: '#0e7490',
    cutting_completed: '#1b7f4b',
    quality_check: '#ca8753',
    quality_done: '#1b7f4b',
    shipped: '#1b7f4b',
  }
  return map[status] || '#94a3b8'
}
</script>

<style scoped>
.recent-orders {
  background: var(--color-bg-card);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-card);
  overflow: hidden;
}

.table-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: var(--spacing-lg) var(--spacing-xl);
}

.table-title {
  font-size: var(--font-size-base);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
  margin: 0;
}

.order-no {
  font-family: var(--font-family-mono);
  font-size: var(--font-size-sm);
  color: var(--color-text-primary);
  font-weight: var(--font-weight-medium);
}

.table-empty {
  padding: var(--spacing-4xl);
  text-align: center;
  color: var(--color-text-tertiary);
  font-size: var(--font-size-sm);
}

:deep(.order-row) {
  cursor: pointer;
}

:deep(.el-table th.el-table__cell) {
  background: var(--color-bg-page);
  color: var(--color-text-secondary);
  font-weight: var(--font-weight-medium);
  font-size: var(--font-size-xs);
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

:deep(.el-table .el-table__cell) {
  border-bottom: 1px solid var(--color-border-light);
}
</style>
