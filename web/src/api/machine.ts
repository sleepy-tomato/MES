import request from '@/core/axios'

export interface Machine {
  id: number
  name: string
  model: string
  status: string
  remark: string
  created_at: string
  updated_at: string
}

export function getMachines(): Promise<{ data: Machine[] }> {
  return request.get('/machines')
}

export function createMachine(data: Partial<Machine>): Promise<{ data: Machine }> {
  return request.post('/machines', data)
}

export function updateMachine(id: number, data: Partial<Machine>): Promise<{ data: Machine }> {
  return request.put(`/machines/${id}`, data)
}

export function deleteMachine(id: number): Promise<any> {
  return request.delete(`/machines/${id}`)
}
