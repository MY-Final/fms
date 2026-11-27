import { api } from './http'
import type {
  DictItemPayload,
  DictItemVO,
  DictTypeCode,
  DictTypeVO,
} from '@/types/dict'

export const fetchDictTypes = () => api.get<DictTypeVO[]>('/system/dict/types')

export const fetchDictItems = (
  dictType: DictTypeCode,
  options: { includeDisabled?: boolean; keyword?: string } = {},
) =>
  api.get<DictItemVO[]>('/system/dict/items', {
    params: { dictType, ...options },
  })

export const createDictItem = (payload: DictItemPayload) =>
  api.post<string>('/system/dict/items', payload)

export const updateDictItem = (
  id: string,
  payload: Omit<DictItemPayload, 'dictType' | 'itemValue'>,
) => api.put<void>(`/system/dict/items/${id}`, payload)

export const updateDictItemStatus = (id: string, status: number) =>
  api.put<void>(`/system/dict/items/${id}/status`, { status })

export const deleteDictItem = (id: string) => api.delete<void>(`/system/dict/items/${id}`)
