import api from './index'
import type { Product, CreateProductRequest, UpdateProductRequest, ApiResponse } from '../types'

export const productApi = {
  getAll(): Promise<{ products: Product[] }> {
    return api.get<{ products: Product[] }>('/products')
  },

  create(data: CreateProductRequest): Promise<Product> {
    return api.post<Product>('/products', data)
  },

  update(id: string, data: UpdateProductRequest): Promise<Product> {
    return api.put<Product>(`/products/${id}`, data)
  },

  delete(id: string): Promise<ApiResponse> {
    return api.delete<ApiResponse>(`/products/${id}`)
  }
}
