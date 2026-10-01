import request from '@/core/axios'

export interface Customer {
  id?: number
  name: string
  contact: string
  phone: string
  preferences?: string
  notes?: string
}

export function getCustomerList(params?: any) {
  return request.get('/customers', { params })
}

export function createCustomer(data: Customer) {
  return request.post('/customers', data)
}

export function updateCustomer(id: number, data: Customer) {
  return request.put(`/customers/${id}`, data)
}

export function deleteCustomer(id: number) {
  return request.delete(`/customers/${id}`)
}

// 全量客户轻量列表（筛选下拉用，不受分页截断）
export function getCustomerAll() {
  return request.get('/customers/all')
}
