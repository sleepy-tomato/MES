<template>
  <div class="skeleton-cards">
    <div v-for="i in count" :key="i" class="skeleton-card-item">
      <div class="skeleton-card-top">
        <div class="skeleton-shimmer" style="width:60px; height:22px; border-radius:4px" />
        <div class="skeleton-shimmer" style="width:100px; height:14px; border-radius:4px" />
      </div>
      <div class="skeleton-shimmer" style="width:80%; height:16px; border-radius:4px; margin:8px 0" />
      <div class="skeleton-card-row">
        <div class="skeleton-shimmer" style="width:40%; height:12px; border-radius:4px" />
        <div class="skeleton-shimmer" style="width:30%; height:12px; border-radius:4px" />
      </div>
      <div class="skeleton-card-actions">
        <div class="skeleton-shimmer" style="width:50px; height:28px; border-radius:6px" />
        <div class="skeleton-shimmer" style="width:50px; height:28px; border-radius:6px" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
withDefaults(defineProps<{ count?: number }>(), { count: 4 })
</script>

<style scoped>
.skeleton-cards {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-md);
}

.skeleton-card-item {
  background: var(--color-bg-card);
  border-radius: var(--radius-xl);
  padding: var(--spacing-lg);
  box-shadow: var(--shadow-card);
}

.skeleton-card-top {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  margin-bottom: var(--spacing-sm);
}

.skeleton-card-row {
  display: flex;
  justify-content: space-between;
  margin-bottom: var(--spacing-sm);
}

.skeleton-card-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--spacing-sm);
  margin-top: var(--spacing-sm);
  padding-top: var(--spacing-sm);
  border-top: 1px solid var(--color-border-light);
}
</style>
