<template>
  <div class="app-shell" :class="{ 'is-mobile': isMobile }">
    <!-- ===== Desktop Sidebar ===== -->
    <AppSidebar v-if="!isMobile" ref="sidebarRef" />

    <!-- ===== Right side: Header + Content ===== -->
    <div class="main-area">
      <AppHeader @command="handleCommand" />

      <!-- Content -->
      <main class="main-content">
        <router-view v-slot="{ Component, route: r }">
          <transition name="page-fade" mode="out-in">
            <component :is="Component" :key="r.path" />
          </transition>
        </router-view>
      </main>
    </div>

    <!-- ===== Mobile Bottom Tab Bar ===== -->
    <MobileTabBar v-if="isMobile" />

    <!-- ===== Change Password Dialog ===== -->
    <el-dialog
      v-model="passwordDialogVisible"
      title="修改密码"
      :close-on-click-modal="false"
      class="password-dialog"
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
        <el-button @click="passwordDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="pwdChanging" @click="handleChangePassword">
          确定修改
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/pinia/user'
import { useDevice } from '@/composables/useDevice'
import request from '@/core/axios'
import AppSidebar from './AppSidebar.vue'
import AppHeader from './AppHeader.vue'
import MobileTabBar from './MobileTabBar.vue'

const router = useRouter()
const userStore = useUserStore()
const { isMobile } = useDevice()

const sidebarRef = ref()

// ── Change Password ──
const passwordDialogVisible = ref(false)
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
    passwordDialogVisible.value = false
    passwordForm.oldPassword = ''
    passwordForm.newPassword = ''
    passwordForm.confirmPassword = ''
  } catch {
    // handled by interceptor
  } finally {
    pwdChanging.value = false
  }
}

function handleCommand(cmd: string) {
  if (cmd === 'logout') {
    userStore.logout()
    router.push('/login')
  } else if (cmd === 'password') {
    passwordDialogVisible.value = true
  }
}
</script>

<style scoped>
.app-shell {
  display: flex;
  height: 100%;
}

/* ── Mobile: vertical flex layout ── */
.app-shell.is-mobile {
  flex-direction: column;
  height: 100%;
  height: 100dvh;
}

.main-area {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  background: var(--color-bg-page);
}

.app-shell.is-mobile .main-area {
  min-height: 0;
}

.main-content {
  flex: 1;
  overflow-y: auto;
  padding: var(--spacing-lg);
}

@media (max-width: 768px) {
  .main-content {
    padding: var(--spacing-md) var(--spacing-sm);
  }
}

/* ── Page fade transition ── */
.page-fade-enter-active,
.page-fade-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.page-fade-enter-from {
  opacity: 0;
  transform: translateY(6px);
}

.page-fade-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

/* ── Password dialog ── */
.password-dialog :deep(.el-dialog) {
  max-width: 420px;
  border-radius: var(--radius-xl);
}

@media (max-width: 768px) {
  .password-dialog :deep(.el-dialog) {
    max-width: none;
  }
}
</style>
