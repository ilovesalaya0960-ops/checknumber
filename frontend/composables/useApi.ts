import axios from 'axios'
import type { Subscription, ApiResponse, ExportOptions } from '~/types'

export const useApi = () => {
  const config = useRuntimeConfig()
  const apiBase = config.public.apiBase

  const api = axios.create({
    baseURL: apiBase,
    headers: {
      'Content-Type': 'application/json'
    }
  })

  // Subscriptions
  const getSubscriptions = async (params?: {
    category?: string
    carrier?: string
    page?: number
    limit?: number
  }): Promise<ApiResponse<Subscription[]>> => {
    const response = await api.get('/subscriptions', { params })
    return response.data
  }

  const getSubscription = async (id: string): Promise<Subscription> => {
    const response = await api.get(`/subscriptions/${id}`)
    return response.data
  }

  const createSubscription = async (subscription: Subscription): Promise<Subscription> => {
    const response = await api.post('/subscriptions', subscription)
    return response.data
  }

  const updateSubscription = async (id: string, subscription: Partial<Subscription>): Promise<void> => {
    await api.put(`/subscriptions/${id}`, subscription)
  }

  const deleteSubscription = async (id: string): Promise<void> => {
    await api.delete(`/subscriptions/${id}`)
  }

  const getExpiringSoon = async (days?: number): Promise<Subscription[]> => {
    const response = await api.get('/subscriptions/expiring', {
      params: { days }
    })
    return response.data
  }

  const exportSubscriptions = async (options: ExportOptions): Promise<Blob> => {
    const response = await api.get('/subscriptions/export', {
      params: options,
      responseType: 'blob'
    })
    return response.data
  }

  // Categories and Carriers
  const getCategories = async (): Promise<string[]> => {
    const response = await api.get('/categories')
    return response.data
  }

  const getCarriers = async (): Promise<string[]> => {
    const response = await api.get('/carriers')
    return response.data
  }

  return {
    getSubscriptions,
    getSubscription,
    createSubscription,
    updateSubscription,
    deleteSubscription,
    getExpiringSoon,
    exportSubscriptions,
    getCategories,
    getCarriers
  }
}