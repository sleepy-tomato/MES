<template>
  <div class="data-table-wrapper">
    <!-- Loading skeleton -->
    <template v-if="loading && skeleton">
      <SkeletonTable v-if="!isMobile" :rows="5" :cols="4" />
      <SkeletonCard v-else :count="3" />
    </template>

    <!-- Desktop table -->
    <div v-else-if="!isMobile" class="desktop-table">
      <el-table
        v-if="data.length > 0"
        :data="data"
        v-loading="loading && !skeleton"
        class="modern-table"
        @row-click="(row: any) => $emit('rowClick', row)"
      >
        <slot name="columns" />
      </el-table>

      <EmptyState v-else :text="emptyText" />
    </div>

    <!-- Mobile cards -->
    <div v-else class="mobile-cards">
      <template v-if="data.length > 0">
        <div v-for="row in data" :key="row.id" class="mobile-card-item" @click="$emit('rowClick', row)">
          <slot name="mobileCard" :row="row" />
        </div>
      </template>
      <EmptyState v-else :text="emptyText" />
    </div>

    <!-- Pagination -->
    <div v-if="pagination && total > 0" class="table-pagination">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="currentPageSize"
        :total="total"
        :page-sizes="[10, 20, 50]"
        :small="isMobile"
        layout="total, sizes, prev, pager, next"
        @change="$emit('pageChange')"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useDevice } from '@/composables/useDevice'
import SkeletonTable from './SkeletonTable.vue'
import SkeletonCard from './SkeletonCard.vue'
import EmptyState from './EmptyState.vue'

const { isMobile } = useDevice()

const props = withDefaults(defineProps<{
  data: any[]
  loading?: boolean
  emptyText?: string
  skeleton?: boolean
  pagination?: boolean
  total?: number
  page?: number
  pageSize?: number
}>(), {
  loading: false,
  emptyText: '暂无数据',
  skeleton: true,
  pagination: true,
  total: 0,
  page: 1,
  pageSize: 10,
})

const emit = defineEmits<{
  rowClick: [row: any]
  pageChange: []
  'update:page': [val: number]
  'update:pageSize': [val: number]
}>()

const currentPage = computed({
  get: () => props.page,
  set: (val: number) => emit('update:page', val),
})

const currentPageSize = computed({
  get: () => props.pageSize,
  set: (val: number) => emit('update:pageSize', val),
})
</script>

<style scoped>
.data-table-wrapper {
  background: var(--color-bg-card);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-card);
  overflow: hidden;
}

/* Desktop table */
.modern-table {
  width: 100%;
}

.modern-table :deep(.el-table__header th) {
  background: var(--color-bg-page);
  color: var(--color-text-secondary);
  font-weight: var(--font-weight-semibold);
  font-size: var(--font-size-xs);
  text-transform: uppercase;
  letter-spacing: 0.5px;
  border-bottom: 2px solid var(--color-border);
  padding: 12px 0;
}

.modern-table :deep(.el-table__body tr) {
  cursor: pointer;
  transition: background var(--transition-fast);
}

.modern-table :deep(.el-table__body tr:hover) {
  background: var(--color-bg-hover);
}

.modern-table :deep(.el-table__body td) {
  border-bottom: 1px solid var(--color-border-light);
  padding: 14px 0;
}

.modern-table :deep(.el-table__row:last-child td) {
  border-bottom: none;
}

/* Mobile cards */
.mobile-cards {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-md);
  padding: var(--spacing-md);
}

.mobile-card-item {
  background: var(--color-bg-card);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  padding: var(--spacing-lg);
  cursor: pointer;
  transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
}

.mobile-card-item:hover {
  border-color: var(--color-border);
  box-shadow: var(--shadow-sm);
}

.mobile-card-item:active {
  transform: scale(0.98);
}

/* Pagination */
.table-pagination {
  display: flex;
  justify-content: flex-end;
  padding: var(--spacing-md) var(--spacing-xl);
  border-top: 1px solid var(--color-border-light);
}

@media (max-width: 640px) {
  .mobile-card-item {
    padding: var(--spacing-md);
  }
  .table-pagination {
    padding: var(--spacing-sm);
    justify-content: center;
  }
}
</style>
