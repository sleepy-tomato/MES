<template>
  <PageContainer>
    <PageHeader title="基础设置" subtitle="管理系统基础数据" />

    <div class="settings-grid">
      <!-- Customer Management -->
      <div class="settings-card" @click="$router.push('/settings/customers')">
        <div class="settings-icon" style="background: #e7f1f4; color: #0e7490;">
          <el-icon :size="24"><User /></el-icon>
        </div>
        <div class="settings-info">
          <h4 class="settings-title">客户管理</h4>
          <p class="settings-desc">管理客户信息与联系方式</p>
        </div>
        <el-icon :size="16" color="#cbd5e1"><ArrowRight /></el-icon>
      </div>

      <!-- User Management -->
      <div class="settings-card" @click="$router.push('/settings/users')">
        <div class="settings-icon" style="background: #fef2f2; color: #ef4444;">
          <el-icon :size="24"><Avatar /></el-icon>
        </div>
        <div class="settings-info">
          <h4 class="settings-title">人员管理</h4>
          <p class="settings-desc">管理用户账号与角色权限</p>
        </div>
        <el-icon :size="16" color="#cbd5e1"><ArrowRight /></el-icon>
      </div>

      <!-- Machine Management -->
      <div class="settings-card" @click="$router.push('/settings/machines')">
        <div class="settings-icon" style="background: #f0fdf4; color: #22c55e;">
          <el-icon :size="24"><Monitor /></el-icon>
        </div>
        <div class="settings-info">
          <h4 class="settings-title">机器管理</h4>
          <p class="settings-desc">管理数码打印机信息</p>
        </div>
        <el-icon :size="16" color="#cbd5e1"><ArrowRight /></el-icon>
      </div>

      <!-- Material Management -->
      <div class="settings-card" @click="$router.push('/settings/materials')">
        <div class="settings-icon" style="background: #fffbeb; color: #f59e0b;">
          <el-icon :size="24"><Goods /></el-icon>
        </div>
        <div class="settings-info">
          <h4 class="settings-title">材料管理</h4>
          <p class="settings-desc">管理产品材料信息</p>
        </div>
        <el-icon :size="16" color="#cbd5e1"><ArrowRight /></el-icon>
      </div>
    </div>
  </PageContainer>
</template>

<script setup lang="ts">
import { User, ArrowRight, Avatar, Monitor, Goods } from '@element-plus/icons-vue'
import PageContainer from '@/components/PageContainer.vue'
import PageHeader from '@/components/PageHeader.vue'
</script>

<style scoped>
.settings-grid {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-md);
}

.settings-card {
  display: flex;
  align-items: center;
  gap: var(--spacing-lg);
  background: var(--color-bg-card);
  border-radius: var(--radius-xl);
  padding: var(--spacing-lg);
  box-shadow: var(--shadow-card);
  cursor: pointer;
  transition: transform var(--transition-fast), box-shadow var(--transition-fast);
}

.settings-card:active {
  transform: scale(0.98);
}



.settings-icon {
  width: 48px;
  height: 48px;
  border-radius: var(--radius-lg);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.settings-info {
  flex: 1;
  min-width: 0;
}

.settings-title {
  font-size: var(--font-size-md);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
  margin: 0 0 2px;
}

.settings-desc {
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
  margin: 0;
}

@media (max-width: 768px) {
  .settings-card {
    padding: var(--spacing-md) var(--spacing-lg);
  }
}
</style>
