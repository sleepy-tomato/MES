<template>
  <div class="status-flow-bar">
    <div
      v-for="(step, idx) in steps"
      :key="step.key"
      class="flow-step"
      :class="{
        'is-done': stepIndex(step.key) < currentIndex,
        'is-active': step.key === current,
        'is-future': stepIndex(step.key) > currentIndex,
      }"
    >
      <div class="flow-dot" />
      <div class="flow-label">{{ step.name }}</div>
      <div v-if="idx < steps.length - 1" class="flow-line"
        :class="{ 'is-done': stepIndex(step.key) < currentIndex }"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

interface FlowStep {
  key: string
  name: string
}

const props = defineProps<{
  steps: FlowStep[]
  current: string
}>()

const currentIndex = computed(() => {
  const idx = props.steps.findIndex(s => s.key === props.current)
  return idx >= 0 ? idx : 0
})

function stepIndex(key: string): number {
  return props.steps.findIndex(s => s.key === key)
}
</script>

<style scoped>
.status-flow-bar {
  display: flex;
  align-items: flex-start;
  overflow-x: auto;
  padding: 20px 8px 12px;
  gap: 0;
}

.flow-step {
  display: flex;
  flex-direction: column;
  align-items: center;
  position: relative;
  flex-shrink: 0;
  min-width: 60px;
}

.flow-dot {
  width: 14px;
  height: 14px;
  border-radius: 50%;
  background: var(--color-border);
  z-index: 1;
  transition: all var(--transition-base);
}

.is-done .flow-dot {
  background: var(--color-success);
  box-shadow: 0 0 0 3px rgba(34, 197, 94, 0.15);
}

.is-active .flow-dot {
  background: var(--color-primary);
  box-shadow: 0 0 0 5px rgba(14, 116, 144, 0.18);
  animation: pulse-dot 2s infinite;
}

@keyframes pulse-dot {
  0%, 100% { box-shadow: 0 0 0 4px rgba(14, 116, 144, 0.18); }
  50% { box-shadow: 0 0 0 8px rgba(14, 116, 144, 0.09); }
}

.flow-label {
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
  margin-top: 6px;
  text-align: center;
  max-width: 72px;
  word-break: break-all;
  line-height: 1.3;
  transition: color var(--transition-base);
}

.is-done .flow-label { color: var(--color-success); }
.is-active .flow-label { color: var(--color-primary); font-weight: var(--font-weight-semibold); }

.flow-line {
  position: absolute;
  top: 7px;
  left: 50%;
  width: 100%;
  height: 2px;
  background: var(--color-border);
  z-index: 0;
  transition: background var(--transition-base);
}

.flow-line.is-done { background: var(--color-success); }

@media (max-width: 768px) {
  .flow-step { min-width: 52px; }
  .flow-label { font-size: 10px; max-width: 54px; }
}
</style>
