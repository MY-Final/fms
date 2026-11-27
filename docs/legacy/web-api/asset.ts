import { api } from './http'
import type {
  AssetItemPayload,
  AssetItemVO,
  AssetQuery,
  AssetStatsVO,
  AssetStatusCode,
  CategoryVO,
  LocationVO,
  StockLogVO,
} from '@/types/asset'
import type { PageResult } from '@/types/api'

export const fetchCategoryTree = () => api.get<CategoryVO[]>('/asset/categories/tree')

export const createCategory = (payload: {
  name: string
  parentId?: string | null
  code?: string
  icon?: string
  sort?: number
  remark?: string
}) => api.post<string>('/asset/categories', payload)

export const updateCategory = (
  id: string,
  payload: { name: string; code?: string | null; icon?: string | null; sort?: number; remark?: string | null },
) => api.put<void>(`/asset/categories/${id}`, payload)

export const deleteCategory = (id: string) => api.delete<void>(`/asset/categories/${id}`)

export const fetchLocationTree = () => api.get<LocationVO[]>('/asset/locations/tree')

export const createLocation = (payload: {
  name: string
  parentId?: string | null
  sort?: number
  remark?: string
}) => api.post<string>('/asset/locations', payload)

export const updateLocation = (
  id: string,
  payload: { name: string; sort?: number; remark?: string | null },
) => api.put<void>(`/asset/locations/${id}`, payload)

export const deleteLocation = (id: string) => api.delete<void>(`/asset/locations/${id}`)

export const fetchAssetPage = (query: AssetQuery) =>
  api.get<PageResult<AssetItemVO>>('/asset/items', { params: query })

export const fetchAssetStats = () => api.get<AssetStatsVO>('/asset/items/stats')

export const fetchAssetDetail = (id: string) => api.get<AssetItemVO>(`/asset/items/${id}`)

export const createAsset = (payload: AssetItemPayload) => api.post<string>('/asset/items', payload)

export const updateAsset = (id: string, payload: AssetItemPayload) =>
  api.put<void>(`/asset/items/${id}`, payload)

export const updateAssetStatus = (id: string, status: AssetStatusCode, remark?: string) =>
  api.put<void>(`/asset/items/${id}/status`, { status, remark })

export const deleteAsset = (id: string) => api.delete<void>(`/asset/items/${id}`)

export const fetchAssetLogs = (id: string) => api.get<StockLogVO[]>(`/asset/items/${id}/logs`)
