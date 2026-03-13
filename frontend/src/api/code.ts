import api from './index'
import type { Code, GenerateCodesRequest, UpdateCodeRequest, ApiResponse } from '../types'

export const codeApi = {
  getAll(productId?: string, lastId?: string, limit: number = 20): Promise<{ codes: Code[]; has_more: boolean; limit: number }> {
    const params: any = productId ? { product_id: productId, limit } : { limit }
    if (lastId) {
      params.last_id = lastId
    }
    return api.get<{ codes: Code[]; has_more: boolean; limit: number }>('/codes', { params })
  },

  generate(productId: string, count: number, isWhitelist: boolean): Promise<{ codes: Code[]; count: number }> {
    const data: GenerateCodesRequest = {
      product_id: productId,
      count,
      is_whitelist: isWhitelist
    }
    return api.post<{ codes: Code[]; count: number }>('/codes/generate', data)
  },

  update(id: string, data: UpdateCodeRequest): Promise<Code> {
    return api.put<Code>(`/codes/${id}`, data)
  },

  delete(id: string): Promise<ApiResponse> {
    return api.delete<ApiResponse>(`/codes/${id}`)
  },

  getUsageStats(days?: number): Promise<{ stats: Array<{ time: string; products: Record<string, number> }> }> {
    const params = days ? { days } : {}
    return api.get<{ stats: Array<{ time: string; products: Record<string, number> }> }>('/codes/usage', { params })
  }
}
