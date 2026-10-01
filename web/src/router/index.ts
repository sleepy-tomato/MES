import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import { useUserStore } from '@/pinia/user'

// 公开路由
const publicRoutes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { title: '登录' },
  },
]

// 需要登录的路由
const privateRoutes: RouteRecordRaw[] = [
  {
    path: '/',
    component: () => import('@/components/AppLayout.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/Dashboard.vue'),
        meta: { title: '生产看板', icon: 'Odometer' },
      },
      {
        path: 'orders',
        name: 'OrderList',
        component: () => import('@/views/order/OrderList.vue'),
        meta: { title: '订单管理', icon: 'Document', roles: ['boss', 'merchandiser'] },
      },
      {
        path: 'orders/new',
        name: 'OrderCreate',
        component: () => import('@/views/order/OrderForm.vue'),
        meta: { title: '新建订单', hidden: true, roles: ['boss', 'merchandiser'] },
      },
      {
        path: 'orders/:id',
        name: 'OrderDetail',
        component: () => import('@/views/order/OrderDetail.vue'),
        meta: { title: '订单详情', hidden: true },
      },
      {
        path: 'orders/:id/edit',
        name: 'OrderEdit',
        component: () => import('@/views/order/OrderForm.vue'),
        meta: { title: '编辑订单', hidden: true, roles: ['boss', 'merchandiser'] },
      },
      {
        path: 'my-confirmations',
        name: 'MyConfirmations',
        component: () => import('@/views/worker/WorkerTasks.vue'),
        meta: { title: '我的确认', icon: 'Select' },
      },
      {
        path: 'profile',
        name: 'Profile',
        component: () => import('@/views/profile/ProfilePage.vue'),
        meta: { title: '我的', icon: 'User', hidden: true },
      },
      {
        path: 'settings',
        name: 'Settings',
        component: () => import('@/views/settings/SettingsPage.vue'),
        meta: { title: '基础设置', icon: 'Setting', hidden: true, roles: ['boss', 'merchandiser'] },
      },
      {
        path: 'settings/customers',
        name: 'Customers',
        component: () => import('@/views/setting/CustomerList.vue'),
        meta: { title: '客户管理', icon: 'User', hidden: true, roles: ['boss', 'merchandiser'] },
      },
      {
        path: 'settings/users',
        name: 'Users',
        component: () => import('@/views/setting/UserList.vue'),
        meta: { title: '人员管理', icon: 'Avatar', hidden: true, roles: ['boss'] },
      },
      {
        path: 'settings/notifications',
        name: 'NotificationConfig',
        component: () => import('@/views/setting/NotificationConfig.vue'),
        meta: { title: '通知配置', icon: 'Bell', hidden: true, roles: ['boss'] },
      },
      {
        path: 'settings/machines',
        name: 'Machines',
        component: () => import('@/views/setting/MachineList.vue'),
        meta: { title: '机器管理', icon: 'Monitor', hidden: true, roles: ['boss', 'merchandiser'] },
      },
      {
        path: 'settings/materials',
        name: 'Materials',
        component: () => import('@/views/setting/MaterialList.vue'),
        meta: { title: '材料管理', icon: 'Goods', hidden: true, roles: ['boss', 'merchandiser'] },
      },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes: [
    ...publicRoutes,
    ...privateRoutes,
    // 兜底：旧链接（如 /scan、/qr-print）或未知路径回工作台
    { path: '/:pathMatch(.*)*', redirect: '/dashboard' },
  ],
})

// 路由守卫
router.beforeEach(async (to, _from, next) => {
  const userStore = useUserStore()

  if (to.path === '/login') {
    next()
    return
  }

  if (!userStore.token) {
    next('/login')
    return
  }

  // 刷新页面后重新获取用户信息（token 在 localStorage 但 userInfo 丢失）
  if (!userStore.userInfo) {
    try {
      await userStore.fetchUserInfo()
    } catch {
      userStore.logout()
      next('/login')
      return
    }
  }

  // 角色校验：roles 口径与后端 RequireRole 一致，无权限重定向到工作台
  const roles = to.meta.roles as string[] | undefined
  if (roles?.length) {
    const role = userStore.userInfo?.role || ''
    if (!roles.includes(role)) {
      next('/dashboard')
      return
    }
  }

  next()
})

export default router
