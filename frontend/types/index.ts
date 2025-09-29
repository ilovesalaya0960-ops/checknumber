export interface Subscription {
  id?: string
  phone_number: string
  category: string
  carrier: string
  promotion: string
  price: number
  start_date: string
  expiry_date: string
  sim_expiry_date: string
  created_at?: string
}

export interface ApiResponse<T> {
  data: T
  total?: number
  page?: number
  limit?: number
}

export interface ExportOptions {
  format: 'json' | 'csv'
  category?: string
  start_date?: string
  end_date?: string
}