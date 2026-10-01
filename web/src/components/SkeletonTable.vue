<template>
  <div class="skeleton-table">
    <div v-for="i in rows" :key="i" class="skeleton-row">
      <div
        v-for="j in cols"
        :key="j"
        class="skeleton-cell skeleton-shimmer"
        :style="{ width: randomWidth(i, j) }"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
withDefaults(defineProps<{
  rows?: number
  cols?: number
}>(), {
  rows: 5,
  cols: 4,
})

function randomWidth(row: number, col: number): string {
  const widths = ['60%', '80%', '40%', '70%', '55%', '90%', '45%', '65%']
  return widths[(row * col) % widths.length]
}
</script>

<style scoped>
.skeleton-table {
  background: var(--color-bg-card);
  border-radius: var(--radius-xl);
  padding: var(--spacing-lg);
  box-shadow: var(--shadow-card);
}

.skeleton-row {
  display: flex;
  gap: var(--spacing-lg);
  padding: var(--spacing-md) 0;
  border-bottom: 1px solid var(--color-border-light);
}

.skeleton-row:last-child {
  border-bottom: none;
}

.skeleton-cell {
  height: 14px;
  border-radius: var(--radius-xs);
}
</style>
