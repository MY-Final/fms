export type AssetKindCode = 'DURABLE' | 'CONSUMABLE'

export type AssetStatusCode =
  | 'IN_USE'
  | 'IDLE'
  | 'LENT'
  | 'REPAIRING'
  | 'SOLD'
  | 'SCRAPPED'
  | 'LOST'
  | 'DEPLETED'

export interface CategoryVO {
  id: string
  parentId: string
  name: string
  code: string | null
  level: number
  path: string
  icon: string | null
  sort: number
  remark: string | null
  children: CategoryVO[]
}

export interface LocationVO {
  id: string
  parentId: string
  name: string
  level: number
  path: string
  sort: number
  remark: string | null
  children: LocationVO[]
}

export interface AssetItemVO {
  id: string
  assetCode: string | null
  kind: AssetKindCode
  categoryId: string
  categoryName: string | null
  locationId: string
  locationName: string | null
  name: string
  brand: string | null
  model: string | null
  spec: string | null
  barcode: string | null
  sn: string | null
  unit: string
  quantity: number
  warnQuantity: number | null
  purchasePrice: number | null
  currentValue: number | null
  currency: string
  purchaseChannel: string | null
  purchaseDate: string | null
  warrantyEnd: string | null
  expireDate: string | null
  status: AssetStatusCode
  tags: string | null
  remark: string | null
  createTime: string | null
}

export interface AssetStatsVO {
  totalCount: number
  totalValue: number
  expiringCount: number
  lentCount: number
}

export interface StockLogVO {
  id: string
  bizType: string
  changeQuantity: number
  beforeQuantity: number
  afterQuantity: number
  beforeStatus: string | null
  afterStatus: string | null
  operUserId: string | null
  operTime: string
  remark: string | null
}

export interface AssetItemPayload {
  name: string
  kind?: AssetKindCode
  categoryId?: string | null
  locationId?: string | null
  brand?: string
  model?: string
  spec?: string
  barcode?: string
  sn?: string
  unit?: string
  quantity?: number | null
  warnQuantity?: number | null
  purchaseDate?: string | null
  purchasePrice?: number | null
  currentValue?: number | null
  currency?: string
  purchaseChannel?: string
  warrantyEnd?: string | null
  expireDate?: string | null
  status?: AssetStatusCode
  tags?: string
  remark?: string
}

export interface AssetQuery {
  current: number
  size: number
  keyword?: string
  categoryId?: string
  locationId?: string
  kind?: string
  status?: string
  fromDate?: string
  toDate?: string
  sortBy?: string
  sortOrder?: 'asc' | 'desc'
}
