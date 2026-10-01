import request from '@/core/axios'

export interface Material {
  id: number
  name: string
  spec: string
  remark: string
  created_at: string
  updated_at: string
}

export function getMaterialList(): Promise<{ data: Material[] }> {
  return request.get('/materials')
}

export function createMaterial(data: Partial<Material>): Promise<{ data: Material }> {
  return request.post('/materials', data)
}

export function updateMaterial(id: number, data: Partial<Material>): Promise<{ data: Material }> {
  return request.put(`/materials/${id}`, data)
}

export function deleteMaterial(id: number): Promise<any> {
  return request.delete(`/materials/${id}`)
}
