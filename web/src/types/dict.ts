export type DictTypeCode =
  | 'subscription_vendor'
  | 'subscription_category'
  | 'payment_channel'
  | 'bill_category'

export interface DictTypeVO {
  type: DictTypeCode
  label: string
  description: string
  count: number
}

export interface DictItemVO {
  id: string
  dictType: DictTypeCode
  itemValue: string
  itemLabel: string
  color: string | null
  sort: number
  status: number
  isSystem: boolean
  remark: string | null
  createTime: string | null
}

export interface DictItemPayload {
  dictType: DictTypeCode
  itemValue?: string
  itemLabel: string
  color?: string | null
  sort?: number
  status?: number
  remark?: string
}
