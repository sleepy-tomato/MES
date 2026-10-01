<template>
  <Teleport to="body">
    <button
      v-if="visible"
      class="fab animate-fab-enter"
      :style="fabStyle"
      @click="$emit('click')"
    >
      <slot>
        <el-icon :size="24"><Plus /></el-icon>
      </slot>
    </button>
  </Teleport>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { useDevice } from '@/composables/useDevice'

withDefaults(defineProps<{
  visible?: boolean
}>(), {
  visible: true,
})

defineEmits<{
  click: []
}>()

const { isMobile } = useDevice()

const fabStyle = computed(() => {
  if (!isMobile.value) {
    // Desktop: lower-right corner
    return {
      bottom: '24px',
      right: '24px',
    }
  }
  // Mobile: above the tab bar
  return {
    bottom: 'calc(var(--mobile-tab-bar-height) + 20px + env(safe-area-inset-bottom, 8px))',
    right: 'var(--mobile-fab-margin)',
  }
})
</script>

<style scoped>
.fab {
  position: fixed;
  width: var(--mobile-fab-size);
  height: var(--mobile-fab-size);
  border-radius: var(--radius-full);
  background: linear-gradient(135deg, var(--color-primary-500), var(--color-primary-600));
  color: #fff;
  border: none;
  box-shadow: 0 4px 16px rgba(14, 116, 144, 0.35), 0 1px 3px rgba(0, 0, 0, 0.1);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  z-index: var(--z-overlay);
  transition: transform var(--transition-fast), box-shadow var(--transition-fast);
  -webkit-tap-highlight-color: transparent;
  user-select: none;
}

.fab:active {
  transform: scale(0.9);
  box-shadow: 0 2px 8px rgba(14, 116, 144, 0.28);
}

@media (hover: hover) {
  .fab:hover {
    transform: translateY(-2px);
    box-shadow: 0 6px 24px rgba(14, 116, 144, 0.4);
  }
}
</style>
