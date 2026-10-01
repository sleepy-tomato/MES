<template>
  <div class="login-page">
    <!-- Background decoration -->
    <div class="bg-decoration">
      <div class="bg-circle bg-circle-1" />
      <div class="bg-circle bg-circle-2" />
      <div class="bg-circle bg-circle-3" />
    </div>

    <!-- Card -->
    <div class="login-card">
      <!-- Brand -->
      <div class="login-brand">
        <div class="brand-icon">
          <svg width="40" height="40" viewBox="0 0 40 40" fill="none">
            <rect width="40" height="40" rx="12" fill="url(#brand-grad)"/>
            <path d="M8 15h24M8 21h18M8 27h20" stroke="#fff" stroke-width="2.5" stroke-linecap="round"/>
            <defs>
              <linearGradient id="brand-grad" x1="0" y1="0" x2="40" y2="40">
                <stop stop-color="#16181d"/><stop offset="1" stop-color="#3d434b"/>
              </linearGradient>
            </defs>
          </svg>
        </div>
        <h1 class="brand-title">MES 印花管理</h1>
        <p class="brand-subtitle">纺织品生产制造执行系统</p>
      </div>

      <!-- Form -->
      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-width="0"
        size="large"
        class="login-form"
        @keyup.enter="handleLogin"
      >
        <el-form-item prop="username">
          <el-input
            v-model="form.username"
            placeholder="用户名"
            :prefix-icon="User"
            class="login-input"
          />
        </el-form-item>
        <el-form-item prop="password">
          <el-input
            v-model="form.password"
            type="password"
            placeholder="密码"
            :prefix-icon="Lock"
            show-password
            class="login-input"
          />
        </el-form-item>
        <el-form-item>
          <el-button
            type="primary"
            :loading="loading"
            class="login-btn"
            @click="handleLogin"
          >
            {{ loading ? '登录中...' : '登 录' }}
          </el-button>
        </el-form-item>
      </el-form>

      <p class="login-footer">MES 印花生产管理系统 v1.0</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { User, Lock } from '@element-plus/icons-vue'
import { useUserStore } from '@/pinia/user'

const router = useRouter()
const userStore = useUserStore()

const formRef = ref()
const loading = ref(false)

const form = reactive({
  username: '',
  password: '',
})

const rules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

async function handleLogin() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    await userStore.login(form.username, form.password)
    ElMessage.success('登录成功')
    router.push('/dashboard')
  } catch {
    // handled by interceptor
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  justify-content: center;
  align-items: center;
  background: #f6f7f8;
  position: relative;
  overflow: hidden;
  padding: var(--spacing-lg);
}

/* ── Background decoration ── */
/* 工业蓝图网格：细线 + 十字点，替代彩色光斑 */
.login-page {
  background-image:
    linear-gradient(rgba(22, 24, 28, 0.028) 1px, transparent 1px),
    linear-gradient(90deg, rgba(22, 24, 28, 0.028) 1px, transparent 1px);
  background-size: 36px 36px;
}

.bg-decoration {
  display: none;
}

/* ── Card ── */
.login-card {
  position: relative;
  width: 100%;
  max-width: 400px;
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-2xl);
  box-shadow: var(--shadow-lg);
  padding: var(--spacing-4xl) var(--spacing-3xl);
  animation: card-enter 0.4s cubic-bezier(0.16, 1, 0.3, 1);
}

@keyframes card-enter {
  from {
    opacity: 0;
    transform: translateY(20px) scale(0.97);
  }
  to {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

/* ── Brand ── */
.login-brand {
  text-align: center;
  margin-bottom: var(--spacing-3xl);
}

.brand-icon {
  display: inline-flex;
  margin-bottom: var(--spacing-lg);
}

.brand-title {
  font-size: var(--font-size-3xl);
  font-weight: var(--font-weight-bold);
  color: var(--color-text-primary);
  margin: 0 0 var(--spacing-xs);
  letter-spacing: -0.5px;
}

.brand-subtitle {
  font-size: var(--font-size-sm);
  color: var(--color-text-tertiary);
  margin: 0;
}

/* ── Form ── */
.login-form {
  margin-bottom: var(--spacing-lg);
}

.login-input :deep(.el-input__wrapper) {
  border-radius: var(--radius-md);
  box-shadow: 0 0 0 1px var(--color-border);
  transition: all var(--transition-base);
}

.login-input :deep(.el-input__wrapper:hover) {
  box-shadow: 0 0 0 1px var(--color-border-hover);
}

.login-input :deep(.el-input__wrapper.is-focus) {
  box-shadow: 0 0 0 2px var(--color-primary-200);
}

.login-btn {
  width: 100%;
  height: 44px;
  font-size: var(--font-size-md);
  font-weight: var(--font-weight-semibold);
  border-radius: var(--radius-md);
  letter-spacing: 2px;
  transition: all var(--transition-base);
}

.login-btn:not(.is-loading):hover {
  box-shadow: 0 2px 8px rgba(14, 116, 144, 0.25);
}

/* ── Footer ── */
.login-footer {
  text-align: center;
  font-size: var(--font-size-xs);
  color: var(--color-text-tertiary);
  margin: 0;
}

/* ── Mobile ── */
@media (max-width: 768px) {
  .login-card {
    padding: var(--spacing-3xl) var(--spacing-xl);
    border-radius: var(--radius-xl);
  }

  .brand-title {
    font-size: var(--font-size-2xl);
  }
}
</style>
