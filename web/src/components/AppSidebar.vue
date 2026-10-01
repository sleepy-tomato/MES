<template>
  <el-aside :width="isCollapse ? '64px' : '240px'" class="app-sidebar">
    <!-- Logo -->
    <div class="sidebar-logo" :class="{ collapsed: isCollapse }">
      <div class="logo-icon">
        <svg width="28" height="28" viewBox="0 0 28 28" fill="none">
          <rect width="28" height="28" rx="8" fill="url(#logo-grad)"/>
          <path d="M6 10h16M6 14h12M6 18h14" stroke="#fff" stroke-width="2" stroke-linecap="round"/>
          <defs>
            <linearGradient id="logo-grad" x1="0" y1="0" x2="28" y2="28">
              <stop stop-color="#0e7490"/><stop offset="1" stop-color="#47a5bf"/>
            </linearGradient>
          </defs>
        </svg>
      </div>
      <transition name="fade">
        <span v-if="!isCollapse" class="logo-text">MES 印花管理</span>
      </transition>
    </div>

    <!-- Menu -->
    <el-menu
      :default-active="activeMenu"
      :collapse="isCollapse"
      :router="true"
      class="sidebar-menu"
      :class="{ collapsed: isCollapse }"
    >
      <el-menu-item index="/dashboard">
        <el-icon><Odometer /></el-icon>
        <span>生产看板</span>
      </el-menu-item>
      <el-menu-item v-if="has('boss', 'merchandiser')" index="/orders">
        <el-icon><Document /></el-icon>
        <span>订单管理</span>
      </el-menu-item>
      <el-menu-item index="/my-confirmations">
        <el-icon><Select /></el-icon>
        <span>我的确认</span>
      </el-menu-item>
      <el-sub-menu v-if="has('boss', 'merchandiser')" index="settings" popper-class="sidebar-popper">
        <template #title>
          <el-icon><Setting /></el-icon>
          <span>基础设置</span>
        </template>
        <el-menu-item index="/settings/customers">客户管理</el-menu-item>
        <el-menu-item v-if="has('boss')" index="/settings/users">人员管理</el-menu-item>
        <el-menu-item v-if="has('boss')" index="/settings/notifications">通知配置</el-menu-item>
        <el-menu-item index="/settings/machines">机器管理</el-menu-item>
        <el-menu-item index="/settings/materials">材料管理</el-menu-item>
      </el-sub-menu>
    </el-menu>

    <!-- Collapse button at bottom -->
    <div class="sidebar-footer" @click="isCollapse = !isCollapse">
      <el-icon :size="18" class="collapse-icon">
        <Fold v-if="!isCollapse" />
        <Expand v-else />
      </el-icon>
    </div>
  </el-aside>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import { useUserStore } from '@/pinia/user'

const route = useRoute()
const isCollapse = ref(false)
const activeMenu = computed(() => route.path)

const userStore = useUserStore()
const role = computed(() => userStore.userInfo?.role || '')
// 菜单按角色过滤，口径与路由 meta.roles / 后端 RequireRole 一致
function has(...rs: string[]) {
  return rs.includes(role.value)
}

defineExpose({ isCollapse })
</script>

<style scoped>
.app-sidebar {
  background: var(--color-bg-sidebar);
  border-right: 1px solid var(--shell-border);
  display: flex;
  flex-direction: column;
  transition: width var(--transition-base);
  overflow: hidden;
  height: 100%;
}

/* Logo */
.sidebar-logo {
  height: var(--header-height);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--spacing-sm);
  padding: 0 var(--spacing-lg);
  border-bottom: 1px solid var(--shell-border);
  flex-shrink: 0;
}

.sidebar-logo.collapsed {
  padding: 0;
}

.logo-icon {
  flex-shrink: 0;
  display: flex;
  align-items: center;
}

.logo-text {
  font-size: var(--font-size-lg);
  font-weight: var(--font-weight-bold);
  color: var(--shell-text-strong);
  white-space: nowrap;
  overflow: hidden;
}

/* Menu */
.sidebar-menu {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
  border-right: none;
  padding: var(--spacing-sm) 0;
}

.sidebar-menu:not(.collapsed) {
  padding: var(--spacing-sm) var(--spacing-sm);
}

/* Menu items */
.sidebar-menu .el-menu-item {
  margin: 2px 0;
  border-radius: var(--radius-md);
  height: var(--el-menu-item-height);
  line-height: var(--el-menu-item-height);
  transition: all var(--transition-fast);
}

.sidebar-menu .el-menu-item:hover {
  background: var(--shell-hover) !important;
  color: var(--shell-text-strong) !important;
}

.sidebar-menu .el-menu-item.is-active {
  background: var(--shell-active) !important;
  color: #ffffff !important;
  font-weight: var(--font-weight-semibold);
}

.sidebar-menu .el-menu-item.is-active::before {
  display: none;
}

/* Sub-menu */
.sidebar-menu .el-sub-menu .el-sub-menu__title {
  border-radius: var(--radius-md);
  height: var(--el-menu-sub-item-height);
  line-height: var(--el-menu-sub-item-height);
}

.sidebar-menu .el-sub-menu .el-sub-menu__title:hover {
  background: var(--shell-hover) !important;
}

.sidebar-menu .el-sub-menu.is-active .el-sub-menu__title {
  color: var(--shell-active-soft) !important;
}

.sidebar-menu .el-sub-menu .el-menu .el-menu-item {
  padding-left: 56px !important;
}

/* Collapsed mode */
.sidebar-menu.collapsed .el-menu-item,
.sidebar-menu.collapsed .el-sub-menu__title {
  justify-content: center;
  padding: 0 !important;
}

.sidebar-menu.collapsed .el-menu-item.is-active::before {
  display: none;
}

/* 折叠态激活项同钢青蓝 */
.sidebar-menu.collapsed .el-menu-item.is-active {
  background: var(--shell-active) !important;
  color: #ffffff !important;
}

/* Footer */
.sidebar-footer {
  height: 44px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-top: 1px solid var(--shell-border);
  cursor: pointer;
  flex-shrink: 0;
  transition: background var(--transition-fast);
  color: var(--shell-text);
}

.sidebar-footer:hover {
  background: var(--shell-hover);
  color: var(--shell-text-strong);
}

.collapse-icon {
  transition: transform var(--transition-base);
}

/* Fade transition */
.fade-enter-active,
.fade-leave-active {
  transition: opacity var(--transition-fast);
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
