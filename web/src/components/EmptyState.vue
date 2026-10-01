<template>
  <div class="empty-state">
    <div class="empty-icon">
      <slot name="icon">
        <svg width="64" height="64" viewBox="0 0 64 64" fill="none">
          <rect x="8" y="12" width="48" height="40" rx="4" stroke="#cbd5e1" stroke-width="2" fill="#f8fafc"/>
          <line x1="16" y1="24" x2="48" y2="24" stroke="#e2e8f0" stroke-width="2" stroke-linecap="round"/>
          <line x1="16" y1="32" x2="40" y2="32" stroke="#e2e8f0" stroke-width="2" stroke-linecap="round"/>
          <line x1="16" y1="40" x2="32" y2="40" stroke="#e2e8f0" stroke-width="2" stroke-linecap="round"/>
        </svg>
      </slot>
    </div>
    <p class="empty-text">{{ text }}</p>
    <p v-if="description" class="empty-desc">{{ description }}</p>
    <div v-if="$slots.action" class="empty-action">
      <slot name="action" />
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  text: string
  description?: string
}>()
</script>

<style scoped>
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: var(--spacing-5xl) var(--spacing-lg);
}

.empty-icon {
  margin-bottom: var(--spacing-lg);
  opacity: 0.6;
}

.empty-text {
  font-size: var(--font-size-base);
  color: var(--color-text-secondary);
  font-weight: var(--font-weight-medium);
  margin: 0 0 var(--spacing-xs);
}

.empty-desc {
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
  margin: 0 0 var(--spacing-lg);
}

.empty-action {
  margin-top: var(--spacing-md);
}
</style>
