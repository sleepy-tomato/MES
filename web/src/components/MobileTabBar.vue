<template>
  <div v-if="visibleTabs.length > 0" class="mobile-tab-bar-wrapper">
    <nav class="mobile-tab-bar">
      <button
        v-for="tab in visibleTabs"
        :key="tab.route"
        class="tab-item"
        :class="{ active: isTabActive(tab) }"
        @click="navigate(tab)"
      >
        <el-icon :size="22">
          <component :is="tab.icon" />
        </el-icon>
        <span v-show="isTabActive(tab)" class="tab-label">{{ tab.label }}</span>
      </button>
    </nav>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/pinia/user'
import {
  Odometer, Document, User, Select, Setting,
} from '@element-plus/icons-vue'
import type { Component } from 'vue'

interface MobileTab {
  label: string
  icon: Component
  route: string
  matchPath: (path: string) => boolean
  roles: string[]
}

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

// ── All possible tabs ──
const allTabs: MobileTab[] = [
  {
    label: '看板',
    icon: Odometer,
    route: '/dashboard',
    matchPath: (p) => p === '/dashboard',
    roles: ['boss', 'merchandiser', 'worker'],
  },
  {
    label: '工单',
    icon: Select,
    route: '/my-confirmations',
    matchPath: (p) => p === '/my-confirmations',
    roles: ['worker'],
  },
  {
    label: '订单',
    icon: Document,
    route: '/orders',
    matchPath: (p) => p === '/orders' || p.startsWith('/orders/'),
    roles: ['boss', 'merchandiser'],
  },
  {
    label: '设置',
    icon: Setting,
    route: '/settings',
    matchPath: (p) => p.startsWith('/settings'),
    roles: ['boss'],
  },
  {
    label: '我的',
    icon: User,
    route: '/profile',
    matchPath: (p) => p === '/profile',
    roles: ['boss', 'merchandiser', 'worker'],
  },
]

// ── Visible tabs filtered by role ──
const visibleTabs = computed(() => {
  const role = userStore.userInfo?.role || 'worker'
  return allTabs.filter((t) => t.roles.includes(role))
})

// ── Active detection ──
function isTabActive(tab: MobileTab): boolean {
  return tab.matchPath(route.path)
}

// ── Navigate ──
function navigate(tab: MobileTab) {
  if (route.path !== tab.route) {
    router.push(tab.route)
  }
}
</script>

<style scoped>
.mobile-tab-bar-wrapper {
  flex-shrink: 0;
  width: 100%;
  padding: 0 var(--spacing-md);
  padding-bottom: calc(env(safe-area-inset-bottom, 8px) + 6px);
  z-index: var(--z-overlay);
}

.mobile-tab-bar {
  display: flex;
  align-items: center;
  justify-content: space-around;
  background: rgba(15, 23, 42, 0.94);
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
  border-radius: var(--radius-3xl);
  padding: 4px 6px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.18), 0 1px 3px rgba(0, 0, 0, 0.1);
  margin: 0 auto;
  max-width: 480px;
  height: var(--mobile-tab-bar-height);
}

.tab-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 1px;
  padding: 4px 6px;
  min-height: 44px;
  border: none;
  background: transparent;
  color: rgba(255, 255, 255, 0.5);
  cursor: pointer;
  border-radius: var(--radius-lg);
  transition: color var(--transition-fast), background var(--transition-fast);
  -webkit-tap-highlight-color: transparent;
  user-select: none;
  position: relative;
}

.tab-item:active {
  background: rgba(255, 255, 255, 0.06);
}

.tab-item.active {
  color: #ffffff;
}

.tab-item.active::before {
  content: '';
  position: absolute;
  inset: 2px 4px;
  background: rgba(14, 116, 144, 0.35);
  border-radius: var(--radius-md);
  z-index: -1;
}

.tab-label {
  font-size: 10px;
  font-weight: 600;
  white-space: nowrap;
  line-height: 1.2;
  letter-spacing: 0.3px;
}
</style>
