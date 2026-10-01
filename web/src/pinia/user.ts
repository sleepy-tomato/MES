import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import request from '@/core/axios'

interface UserInfo {
  user_id: number
  username: string
  real_name: string
  role: string
  phone: string
}

export const useUserStore = defineStore('user', () => {
  const token = ref<string>(localStorage.getItem('token') || '')
  const userInfo = ref<UserInfo | null>(null)

  const isLoggedIn = computed(() => !!token.value)

  async function login(username: string, password: string) {
    const res = await request.post('/auth/login', { username, password })
    token.value = res.data.token
    userInfo.value = {
      user_id: res.data.user_id,
      username: res.data.username,
      real_name: res.data.real_name,
      role: res.data.role,
      phone: res.data.phone || '',
    }
    localStorage.setItem('token', res.data.token)
    return res
  }

  async function fetchUserInfo() {
    const res = await request.get('/auth/me')
    userInfo.value = res.data
  }

  function logout() {
    token.value = ''
    userInfo.value = null
    localStorage.removeItem('token')
  }

  return {
    token,
    userInfo,
    isLoggedIn,
    login,
    fetchUserInfo,
    logout,
  }
})
