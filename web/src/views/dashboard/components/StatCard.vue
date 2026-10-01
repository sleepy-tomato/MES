<template>
  <div class="stat-card" :style="{ '--accent': accent }" @click="$emit('click')">
    <div class="stat-accent" />
    <div class="stat-body">
      <div class="stat-icon" :style="{ background: iconBg, color: accent }">
        <el-icon :size="20"><component :is="icon" /></el-icon>
      </div>
      <div class="stat-info">
        <div class="stat-value">
          <span v-if="animating">{{ displayValue }}</span>
          <span v-else>{{ value }}</span>
        </div>
        <div class="stat-label">{{ label }}</div>
      </div>
      <div v-if="trend !== undefined" class="stat-trend" :class="trend >= 0 ? 'up' : 'down'">
        <el-icon :size="14"><component :is="trend >= 0 ? 'Top' : 'Bottom'" /></el-icon>
        <span>{{ Math.abs(trend) }}%</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useCountUp } from '@/composables/useCountUp'

const props = defineProps<{
  label: string
  value: number
  icon: any
  accent: string
  trend?: number
  animate?: boolean
}>()

defineEmits(['click'])

const animating = ref(false)
const { value: animatedValue, startCount } = useCountUp(props.value)

const displayValue = computed(() => Math.round(animatedValue.value).toLocaleString())

const iconBg = computed(() => {
  // Generate a light version of the accent color
  return `${props.accent}15`
})

onMounted(() => {
  if (props.animate !== false) {
    setTimeout(() => {
      animating.value = true
      startCount()
    }, 200)
  }
})

watch(() => props.value, (newVal) => {
  animating.value = true
  startCount(newVal)
  // Reset start value
  animatedValue.value = 0
})
</script>

<style scoped>
.stat-card {
  background: var(--color-bg-card);
  border-radius: var(--radius-xl);
  padding: var(--spacing-xl);
  box-shadow: var(--shadow-card);
  cursor: pointer;
  transition: transform var(--transition-base), box-shadow var(--transition-base);
  position: relative;
  overflow: hidden;
}

.stat-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-card-hover);
}

.stat-accent {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 3px;
  background: var(--accent);
  border-radius: 3px 3px 0 0;
}

.stat-body {
  display: flex;
  align-items: flex-start;
  gap: var(--spacing-lg);
}

.stat-icon {
  width: 44px;
  height: 44px;
  border-radius: var(--radius-lg);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.stat-info {
  flex: 1;
  min-width: 0;
}

.stat-value {
  font-size: var(--font-size-4xl);
  font-weight: var(--font-weight-bold);
  color: var(--color-text-primary);
  line-height: 1.2;
  letter-spacing: -1px;
}

.stat-label {
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
  margin-top: var(--spacing-xs);
  font-weight: var(--font-weight-medium);
}

.stat-trend {
  display: flex;
  align-items: center;
  gap: 2px;
  font-size: var(--font-size-xs);
  font-weight: var(--font-weight-semibold);
  padding: 2px 8px;
  border-radius: var(--radius-full);
  flex-shrink: 0;
}

.stat-trend.up {
  color: var(--color-success);
  background: var(--color-success-bg);
}

.stat-trend.down {
  color: var(--color-danger);
  background: var(--color-danger-bg);
}
</style>
