import { api } from './http'
import type { PageResult } from '@/types/api'
import type {
  SubscriptionItemPayload,
  SubscriptionItemQuery,
  SubscriptionItemVO,
  SubscriptionPaymentPayload,
  SubscriptionPaymentQuery,
  SubscriptionPaymentVO,
  SubscriptionStatsVO,
} from '@/types/subscription'

export const fetchSubscriptionPage = (query: SubscriptionItemQuery) =>
  api.get<PageResult<SubscriptionItemVO>>('/subscription/items', { params: query })

export const fetchSubscriptionStats = () =>
  api.get<SubscriptionStatsVO>('/subscription/items/stats')

export const fetchSubscriptionDetail = (id: string) =>
  api.get<SubscriptionItemVO>(`/subscription/items/${id}`)

export const createSubscription = (payload: SubscriptionItemPayload) =>
  api.post<string>('/subscription/items', payload)

export const updateSubscription = (id: string, payload: SubscriptionItemPayload) =>
  api.put<void>(`/subscription/items/${id}`, payload)

export const updateSubscriptionStatus = (id: string, status: string) =>
  api.put<void>(`/subscription/items/${id}/status`, { status })

export const renewSubscription = (
  id: string,
  payload: {
    amount?: number
    currency?: string
    exchangeRate?: number
    fee?: number
    paidDate?: string
    paymentChannel?: string
    remark?: string
  },
) => api.post<void>(`/subscription/items/${id}/renew`, payload)

export const deleteSubscription = (id: string) => api.delete<void>(`/subscription/items/${id}`)

export const fetchSubscriptionPayments = (id: string) =>
  api.get<SubscriptionPaymentVO[]>(`/subscription/items/${id}/payments`)

export const fetchPaymentPage = (query: SubscriptionPaymentQuery) =>
  api.get<PageResult<SubscriptionPaymentVO>>('/subscription/payments', { params: query })

export const createPayment = (payload: SubscriptionPaymentPayload) =>
  api.post<string>('/subscription/payments', payload)

export const updatePayment = (id: string, payload: SubscriptionPaymentPayload) =>
  api.put<void>(`/subscription/payments/${id}`, payload)

export const deletePayment = (id: string) => api.delete<void>(`/subscription/payments/${id}`)
