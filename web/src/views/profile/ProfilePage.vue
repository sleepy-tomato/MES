<template>
  <PageContainer>
    <!-- Profile Header -->
    <div class="profile-header">
      <div class="profile-avatar-lg">{{ userInitial }}</div>
      <h2 class="profile-name">{{ userName }}</h2>
      <el-tag size="small" effect="light" :type="roleTagType">{{ userRole }}</el-tag>
      <div v-if="phone" class="profile-phone">{{ phone }}</div>
    </div>

    <!-- Menu Items -->
    <div class="profile-menu">
      <div class="menu-item" @click="showPasswordDialog = true">
        <div class="menu-item-left">
          <el-icon :size="18"><Lock /></el-icon>
          <span>修改密码</span>
        </div>
        <el-icon :size="14" color="#cbd5e1"><ArrowRight /></el-icon>
      </div>

      <div class="menu-item" @click="showAbout = true">
        <div class="menu-item-left">
          <el-icon :size="18"><InfoFilled /></el-icon>
          <span>关于系统</span>
        </div>
        <el-icon :size="14" color="#cbd5e1"><ArrowRight /></el-icon>
      </div>
    </div>

    <!-- Logout -->
    <el-button class="logout-btn" type="danger" plain @click="handleLogout">
      退出登录
    </el-button>

    <!-- Password Dialog -->
    <el-dialog
      v-model="showPasswordDialog"
      title="修改密码"
      :close-on-click-modal="false"
    >
      <el-form ref="pwdFormRef" :model="passwordForm" :rules="passwordRules" label-width="80px">
        <el-form-item label="原密码" prop="oldPassword">
          <el-input v-model="passwordForm.oldPassword" type="password" show-password />
        </el-form-item>
        <el-form-item label="新密码" prop="newPassword">
          <el-input v-model="passwordForm.newPassword" type="password" show-password />
        </el-form-item>
        <el-form-item label="确认密码" prop="confirmPassword">
          <el-input v-model="passwordForm.confirmPassword" type="password" show-password />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showPasswordDialog = false">取消</el-button>
        <el-button type="primary" :loading="pwdChanging" @click="handleChangePassword">
          确定修改
        </el-button>
      </template>
    </el-dialog>

    <!-- About Dialog -->
    <el-dialog v-model="showAbout" title="关于系统" :close-on-click-modal="false">
      <div class="about-content">
        <div class="about-row">
          <span class="about-label">系统名称</span>
          <span>MES 印花生产管理系统</span>
        </div>
        <div class="about-row">
          <span class="about-label">版本号</span>
          <span>v2.0.0</span>
        </div>
        <div class="about-row">
          <span class="about-label">技术栈</span>
          <span>Go + Vue 3 + PostgreSQL</span>
        </div>
      </div>
      <template #footer>
        <el-button @click="showAbout = false">关闭</el-button>
      </template>
    </el-dialog>
  </PageContainer>
</template>

<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Lock, ArrowRight, InfoFilled } from '@element-plus/icons-vue'
import { useUserStore } from '@/pinia/user'
import request from '@/core/axios'
import PageContainer from '@/components/PageContainer.vue'

const router = useRouter()
const userStore = useUserStore()

const userName = computed(() => userStore.userInfo?.real_name || userStore.userInfo?.username || '用户')
const userRole = computed(() => {
  const roleMap: Record<string, string> = {
    boss: '管理员',
    merchandiser: '跟单员',
    worker: '工人',
  }
  return roleMap[userStore.userInfo?.role || ''] || '用户'
})
const phone = computed(() => userStore.userInfo?.phone || '')
const userInitial = computed(() => {
  const name = userName.value
  return name ? name.charAt(0).toUpperCase() : 'U'
})
const roleTagType = computed(() => {
  const role = userStore.userInfo?.role
  if (role === 'boss') return 'danger'
  if (role === 'worker') return ''
  return 'warning'
})

const showPasswordDialog = ref(false)
const showAbout = ref(false)
const pwdFormRef = ref()
const pwdChanging = ref(false)
const passwordForm = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: '',
})

const validateConfirm = (_rule: any, value: string, callback: any) => {
  if (value !== passwordForm.newPassword) {
    callback(new Error('两次输入的新密码不一致'))
  } else {
    callback()
  }
}

const passwordRules = {
  oldPassword: [{ required: true, message: '请输入原密码', trigger: 'blur' }],
  newPassword: [{ required: true, min: 6, message: '新密码至少6位', trigger: 'blur' }],
  confirmPassword: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    { validator: validateConfirm, trigger: 'blur' },
  ],
}

async function handleChangePassword() {
  const valid = await pwdFormRef.value?.validate().catch(() => false)
  if (!valid) return
  pwdChanging.value = true
  try {
    await request.post('/auth/change-password', {
      old_password: passwordForm.oldPassword,
      new_password: passwordForm.newPassword,
    })
    ElMessage.success('密码修改成功')
    showPasswordDialog.value = false
    passwordForm.oldPassword = ''
    passwordForm.newPassword = ''
    passwordForm.confirmPassword = ''
  } catch { /* handled by interceptor */ }
  finally { pwdChanging.value = false }
}

function handleLogout() {
  userStore.logout()
  router.push('/login')
}
</script>

<style scoped>
.profile-header {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: var(--spacing-3xl) var(--spacing-lg) var(--spacing-xl);
  background: var(--color-bg-card);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-card);
  margin-bottom: var(--spacing-lg);
}

.profile-avatar-lg {
  width: 72px;
  height: 72px;
  border-radius: var(--radius-full);
  background: linear-gradient(135deg, var(--color-primary-500), var(--color-primary-400));
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28px;
  font-weight: var(--font-weight-bold);
  margin-bottom: var(--spacing-md);
}

.profile-name {
  font-size: var(--font-size-xl);
  font-weight: var(--font-weight-bold);
  color: var(--color-text-primary);
  margin: 0 0 var(--spacing-sm);
}

.profile-phone {
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
  margin-top: var(--spacing-sm);
}

.profile-menu {
  background: var(--color-bg-card);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-card);
  margin-bottom: var(--spacing-lg);
  overflow: hidden;
}

.menu-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--spacing-lg);
  cursor: pointer;
  transition: background var(--transition-fast);
  border-bottom: 1px solid var(--color-border-light);
}

.menu-item:last-child {
  border-bottom: none;
}

.menu-item:active {
  background: var(--color-bg-hover);
}

.menu-item-left {
  display: flex;
  align-items: center;
  gap: var(--spacing-md);
  font-size: var(--font-size-md);
  color: var(--color-text-primary);
}

.logout-btn {
  width: 100%;
  min-height: 44px;
  font-size: var(--font-size-md);
}

.about-content {
  padding: var(--spacing-sm) 0;
}

.about-row {
  display: flex;
  justify-content: space-between;
  padding: var(--spacing-sm) 0;
  font-size: var(--font-size-sm);
}

.about-label {
  color: var(--color-text-tertiary);
}
</style>
