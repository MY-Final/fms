import { api } from "./http"
import type { PageResult } from "@/types/api"

export interface RecycleItemVO {
  module: string
  moduleLabel: string
  id: string
  title: string
  subtitle: string
  deletedAt: string
  deletedBy: string
}

export interface RecycleModuleVO {
  module: string
  label: string
  count: number
}

export interface RecycleItemRef {
  module: string
  id: string
}

export const fetchRecyclePage = (params?: {
  current?: number
  size?: number
  module?: string
  keyword?: string
  fromDate?: string
  toDate?: string
}) => api.get<PageResult<RecycleItemVO>>("/system/recycle", { params })

export const fetchRecycleModules = () =>
  api.get<RecycleModuleVO[]>("/system/recycle/modules")

export const restoreRecycleItems = (items: RecycleItemRef[]) =>
  api.post<{ restoredCount: number }>("/system/recycle/restore", { items })

export const purgeRecycleItems = (items: RecycleItemRef[]) =>
  api.delete<{ deletedCount: number }>("/system/recycle", { data: { items } })
