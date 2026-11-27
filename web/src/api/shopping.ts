import { api } from './http'
import type {
  ShoppingItemPayload,
  ShoppingItemQuery,
  ShoppingItemUpdatePayload,
  ShoppingItemVO,
  ShoppingSuggestionVO,
  ShoppingStatus,
} from '@/types/shopping'

export const fetchShoppingItems = (query?: ShoppingItemQuery) =>
  api.get<ShoppingItemVO[]>('/shopping/items', { params: query })

export const fetchShoppingSuggestions = () =>
  api.get<ShoppingSuggestionVO[]>('/shopping/items/suggestions')

export const createShoppingItem = (payload: ShoppingItemPayload) =>
  api.post<string>('/shopping/items', payload)

export const updateShoppingItem = (id: string, payload: ShoppingItemUpdatePayload) =>
  api.put<void>(`/shopping/items/${id}`, payload)

export const updateShoppingStatus = (id: string, status: ShoppingStatus) =>
  api.put<void>(`/shopping/items/${id}/status`, { status })

export const stockInShoppingItem = (id: string, payload: { quantity: number; unitPrice?: number }) =>
  api.post<void>(`/shopping/items/${id}/stock-in`, payload)

export const deleteShoppingItem = (id: string) => api.delete<void>(`/shopping/items/${id}`)
