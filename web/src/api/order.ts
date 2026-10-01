import request from '@/core/axios'

export interface ProductionOrder {
  id?: number
  order_no?: string
  customer_id: number
  customer?: any
  product_name: string
  product_code?: string
  quantity: number
  material?: string
  unit?: string
  unit_price?: number
  print_type: string
  order_type?: string
  production_method?: string
  machine_id?: number
  machine?: any
  archive_path?: string
  pressurized?: boolean
  temperature?: string
  speed?: string
  is_rush?: boolean
  need_cutting?: boolean
  artwork_urls?: string
  current_status?: string
  line_draft_file?: string
  material_ready?: boolean
  current_sample_version?: number
  created_at?: string
}

export function getOrderList(params?: any) {
  return request.get('/orders', { params })
}

export function getOrder(id: number) {
  return request.get(`/orders/${id}`)
}

export function createOrder(data: Partial<ProductionOrder>) {
  return request.post('/orders', data)
}

export function updateOrder(id: number, data: Partial<ProductionOrder>) {
  return request.put(`/orders/${id}`, data)
}

export function deleteOrder(id: number) {
  return request.delete(`/orders/${id}`)
}

// 流程退回上一步（纠错）
export function rollbackOrder(id: number) {
  return request.post(`/orders/${id}/rollback`)
}

export interface SampleParams {
  machine?: string
  temperature?: string
  speed?: string
  pressure?: boolean
  confirmImage?: string
}

export function confirmOrder(id: number, action?: string, remark?: string, sampleParams?: SampleParams) {
  const { confirmImage, ...rest } = sampleParams || {}
  return request.post(`/orders/${id}/confirm`, {
    action,
    remark,
    ...rest,
    ...(confirmImage ? { confirm_image: confirmImage } : {}),
  })
}

export function uploadLineDraft(id: number, file: File) {
  const formData = new FormData()
  formData.append('file', file)
  return request.post(`/orders/${id}/line-draft`, formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

export function uploadSampleImage(id: number, file: File) {
  const formData = new FormData()
  formData.append('file', file)
  return request.post(`/orders/${id}/sample-image`, formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}

export function getMyConfirmations(params?: any) {
  return request.get('/my-confirmations', { params })
}

export function getDashboardOverview() {
  return request.get('/dashboard/overview')
}
