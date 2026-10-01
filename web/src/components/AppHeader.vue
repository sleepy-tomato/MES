<template>
  <el-header :height="headerHeight + 'px'" class="app-header">
    <div class="header-left">
      <!-- Mobile: back button on detail pages -->
      <el-icon v-if="isMobile && showBack" class="header-icon-btn" :size="20" @click="goBack">
        <ArrowLeft />
      </el-icon>

      <!-- Mobile: page title -->
      <span v-if="isMobile" class="header-title">{{ pageTitle }}</span>

      <!-- Desktop: breadcrumbs -->
      <AppBreadcrumb v-if="!isMobile" />
    </div>

    <div class="header-right">
      <!-- Notification bell -->
      <el-badge :value="unreadCount" :hidden="unreadCount === 0" :max="99" class="header-badge">
        <el-icon class="header-icon-btn" :size="18" @click="$emit('openNotifications')">
          <Bell />
        </el-icon>
      </el-badge>

      <!-- User dropdown -->
      <el-dropdown trigger="click" @command="$emit('command', $event)" popper-class="user-dropdown-popper">
        <div class="user-trigger">
          <div class="user-avatar">
            {{ userInitial }}
          </div>
          <span class="user-name" v-if="!isMobile">{{ userName }}</span>
          <el-icon class="dropdown-arrow" :size="14"><ArrowDown /></el-icon>
        </div>
        <template #dropdown>
          <el-dropdown-menu>
            <div class="dropdown-user-info">
              <div class="dropdown-avatar">{{ userInitial }}</div>
              <div>
                <div class="dropdown-name">{{ userName }}</div>
                <div class="dropdown-role">{{ userRole }}</div>
              </div>
            </div>
            <el-dropdown-item command="password" divided>
              <el-icon><Lock /></el-icon>修改密码
            </el-dropdown-item>
            <el-dropdown-item command="logout">
              <el-icon><SwitchButton /></el-icon>退出登录
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </div>
  </el-header>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/pinia/user'
import { useDevice } from '@/composables/useDevice'
import AppBreadcrumb from './AppBreadcrumb.vue'

defineEmits<{
  openNotifications: []
  command: [cmd: string]
}>()

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const { isMobile } = useDevice()

const headerHeight = computed(() => (isMobile.value ? 48 : 56))

const userName = computed(() => userStore.userInfo?.real_name || userStore.userInfo?.username || '用户')
const userRole = computed(() => {
  const roleMap: Record<string, string> = {
    boss: '管理员',
    merchandiser: '跟单员',
    worker: '工人',
  }
  return roleMap[userStore.userInfo?.role || ''] || '用户'
})
const userInitial = computed(() => {
  const name = userName.value
  return name ? name.charAt(0).toUpperCase() : 'U'
})

// ── Mobile: page title from route meta ──
const pageTitle = computed(() => {
  return (route.meta?.title as string) || ''
})

// ── Mobile: back button visibility ──
const tabRoots = ['/dashboard', '/orders', '/my-confirmations', '/profile', '/settings']
const showBack = computed(() => {
  if (!isMobile.value) return false
  return !tabRoots.includes(route.path)
})

function goBack() {
  router.back()
}

// TODO: connect to real notification API
const unreadCount = ref(0)
</script>

<style scoped>
.app-header {
  background: var(--color-bg-header);
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid var(--shell-border);
  padding: 0 var(--spacing-lg);
  flex-shrink: 0;
  z-index: var(--z-header);
}

.header-left {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  min-width: 0;
  flex: 1;
}

.header-right {
  display: flex;
  align-items: center;
  gap: var(--spacing-md);
  flex-shrink: 0;
}

/* Icon buttons */
.header-icon-btn {
  cursor: pointer;
  padding: var(--spacing-xs);
  border-radius: var(--radius-sm);
  color: var(--shell-text);
  transition: all var(--transition-fast);
}

.header-icon-btn:hover {
  background: var(--shell-hover);
  color: var(--shell-text-strong);
}

.header-badge {
  display: flex;
  align-items: center;
}

/* User trigger */
.user-trigger {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  cursor: pointer;
  padding: var(--spacing-xs) var(--spacing-sm);
  border-radius: var(--radius-md);
  transition: background var(--transition-fast);
}

.user-trigger:hover {
  background: var(--shell-hover);
}

.user-avatar {
  width: 32px;
  height: 32px;
  border-radius: var(--radius-full);
  background: linear-gradient(135deg, var(--color-primary-500), var(--color-primary-400));
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  font-weight: var(--font-weight-semibold);
  flex-shrink: 0;
}

.user-name {
  font-size: var(--font-size-sm);
  color: var(--shell-text-strong);
  font-weight: var(--font-weight-medium);
}

.dropdown-arrow {
  color: var(--shell-text);
}

/* ── Mobile: page title ── */
.header-title {
  font-size: var(--font-size-md);
  font-weight: var(--font-weight-semibold);
  color: var(--shell-text-strong);
  flex: 1;
  text-align: center;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* ── Mobile: back button offset ── */
.header-icon-btn + .header-title {
  text-align: left;
}

/* Mobile */
@media (max-width: 768px) {
  .app-header {
    padding: 0 var(--spacing-md);
  }

  .user-avatar {
    width: 28px;
    height: 28px;
    font-size: 11px;
  }
}
</style>

<style>
/* Dropdown popper styles (unscoped for teleported content) */
.user-dropdown-popper {
  border-radius: var(--radius-lg) !important;
  box-shadow: var(--shadow-lg) !important;
  border: 1px solid var(--color-border) !important;
  min-width: 200px !important;
}

.user-dropdown-popper .dropdown-user-info {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
}

.user-dropdown-popper .dropdown-avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: #16181d;
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 16px;
  font-weight: 600;
}

.user-dropdown-popper .dropdown-name {
  font-size: 14px;
  font-weight: 600;
  color: #0f172a;
}

.user-dropdown-popper .dropdown-role {
  font-size: 12px;
  color: #64748b;
  margin-top: 2px;
}

.user-dropdown-popper .el-dropdown-menu__item {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
}
</style>
