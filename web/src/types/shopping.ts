export type ShoppingStatus = 'TODO' | 'DONE'
export type ShoppingSource = 'MANUAL' | 'LOW_STOCK' | 'EXPIRING'

export interface ShoppingItemVO {
  id: string
  name: string
  categoryId: string
  categoryName: string | null
  quantity: number
  unit: string
  status: ShoppingStatus
  source: ShoppingSource
  assetId: string | null
  stockedIn: boolean
  purchasedAt: string | null
  remark: string | null
  createTime: string | null
  updateTime: string | null
}

export interface ShoppingSuggestionVO {
  assetId: string
  name: string
  categoryId: string
  categoryName: string | null
  quantity: number
  warnQuantity: number | null
  unit: string
  expireDate: string | null
  lowStock: boolean
  expiring: boolean
}

export interface ShoppingItemQuery {
  status?: ShoppingStatus
  keyword?: string
  categoryId?: string
  fromDate?: string
  toDate?: string
}

export interface ShoppingItemPayload {
  name: string
  categoryId?: string | null
  quantity?: number
  unit?: string
  assetId?: string | null
  source?: ShoppingSource
  remark?: string
}

export interface ShoppingItemUpdatePayload {
  name: string
  categoryId?: string | null
  quantity?: number
  unit?: string
  remark?: string
}
