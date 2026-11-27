export type RelayRechargeStatus = 'PAID' | 'PENDING' | 'REFUNDED'

export interface RelayRechargeVO {
  id: string
  platform: string
  accountLabel: string | null
  amount: number
  creditAmount: number | null
  creditCurrency: string
  unitCost: number | null
  paidTime: string
  paymentChannel: string | null
  transactionNo: string | null
  status: RelayRechargeStatus
  remark: string | null
  createTime: string | null
  updateTime: string | null
}

export interface RelayRechargeStatsVO {
  totalAmount: number
  monthAmount: number
  pendingAmount: number
  pendingCount: number
  totalCount: number
  lastPaidTime: string | null
}

export interface RelayRechargePayload {
  platform: string
  accountLabel?: string
  amount: number
  creditAmount?: number | null
  creditCurrency?: string
  paidTime: string
  paymentChannel?: string
  transactionNo?: string
  status: RelayRechargeStatus
  remark?: string
}

export interface RelayRechargeQuery {
  current: number
  size: number
  keyword?: string
  status?: string
  platform?: string
  fromDate?: string
  toDate?: string
}
