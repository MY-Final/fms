import { api } from './http'
import type {
  BillItemPayload,
  BillItemVO,
  BillPayPayload,
  BillPaymentVO,
  BillStatus,
} from '@/types/bill'

export const fetchBills = (query?: { status?: BillStatus; keyword?: string; fromDate?: string; toDate?: string }) =>
  api.get<BillItemVO[]>('/bill/items', { params: query })

export const createBill = (payload: BillItemPayload) =>
  api.post<string>('/bill/items', payload)

export const updateBill = (id: string, payload: BillItemPayload) =>
  api.put<void>(`/bill/items/${id}`, payload)

export const updateBillStatus = (id: string, status: BillStatus) =>
  api.put<void>(`/bill/items/${id}/status`, { status })

export const payBill = (id: string, payload: BillPayPayload) =>
  api.post<void>(`/bill/items/${id}/pay`, payload)

export const deleteBill = (id: string) => api.delete<void>(`/bill/items/${id}`)

export const fetchBillPayments = (query?: { billId?: string; keyword?: string; fromDate?: string; toDate?: string }) =>
  api.get<BillPaymentVO[]>('/bill/payments', { params: query })
