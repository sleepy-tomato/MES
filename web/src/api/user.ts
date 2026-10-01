import request from '@/core/axios'

export interface User {
  id?: number
  username: string
  password?: string
  real_name: string
  role: string
  phone: string
  is_active: boolean
}

export function getUserList(params?: any) {
  return request.get('/users', { params })
}

export function createUser(data: User) {
  return request.post('/users', data)
}

export function updateUser(id: number, data: Partial<User>) {
  return request.put(`/users/${id}`, data)
}

export function deleteUser(id: number) {
  return request.delete(`/users/${id}`)
}

export function forceDeleteUser(id: number) {
  return request.delete(`/users/${id}/force`)
}
