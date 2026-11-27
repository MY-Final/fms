// 分类由字典维护，保留别名方便组件使用
export type SubscriptionCategoryCode = string

export type BillingCycleCode =
  | 'MONTHLY'
  | 'QUARTERLY'
  | 'HALF_YEARLY'
  | 'YEARLY'
  | 'LIFETIME'

export type SubscriptionStatusCode = 'ACTIVE' | 'PAUSED' | 'CANCELLED'

export type EffectiveStatus = 'ACTIVE' | 'EXPIRING' | 'EXPIRED' | 'PAUSED' | 'CANCELLED'

export interface SubscriptionItemVO {
  id: string
  name: string
  vendor: string
  category: SubscriptionCategoryCode
  plan: string | null
  accountLabel: string | null
  ownerName: string | null
  billingCycle: BillingCycleCode
  price: number
  currency: string
  exchangeRate: number
  fee: number
  monthlyCostCny: number
  yearlyCostCny: number
  startDate: string
  endDate: string | null
  daysLeft: number | null
  autoRenew: boolean
  status: SubscriptionStatusCode
  effectiveStatus: EffectiveStatus
  paymentChannel: string | null
  remindDays: number
  seats: number
  website: string | null
  tags: string | null
  remark: string | null
  createTime: string | null
  updateTime: string | null
}

export interface CategorySpendVO {
  category: SubscriptionCategoryCode
  count: number
  monthlyCostCny: number
}

export interface UpcomingRenewalVO {
  id: string
  name: string
  vendor: string
  endDate: string
  daysLeft: number
  price: number
  currency: string
  autoRenew: boolean
  remindDays: number
}

export interface SubscriptionStatsVO {
  totalCount: number
  activeCount: number
  pausedCount: number
  cancelledCount: number
  expiringCount: number
  upcomingCount: number
  monthlyCostCny: number
  yearlyCostCny: number
  thisYearPaidCny: number
  totalPaidCny: number
  paymentCount: number
  categorySpend: CategorySpendVO[]
  upcoming: UpcomingRenewalVO[]
}

export interface SubscriptionPaymentVO {
  id: string
  subscriptionId: string
  subscriptionName: string | null
  subscriptionVendor: string | null
  amount: number
  currency: string
  exchangeRate: number
  fee: number
  amountCny: number
  paidDate: string
  periodStart: string | null
  periodEnd: string | null
  paymentChannel: string | null
  transactionNo: string | null
  remark: string | null
  createTime: string | null
}

export interface SubscriptionItemPayload {
  name: string
  vendor: string
  category: SubscriptionCategoryCode
  plan?: string
  accountLabel?: string
  ownerName?: string
  billingCycle: BillingCycleCode
  price: number
  currency: string
  exchangeRate: number
  fee?: number
  startDate: string
  endDate?: string | null
  autoRenew: boolean
  status: SubscriptionStatusCode
  paymentChannel?: string
  remindDays: number
  seats: number
  website: string
  tags: string
  remark: string
  recordPayment?: boolean
}

export interface SubscriptionItemQuery {
  current: number
  size: number
  keyword?: string
  category?: string
  status?: string
  billingCycle?: string
  autoRenew?: boolean
  sortBy?: string
  sortOrder?: 'asc' | 'desc'
}

export interface SubscriptionPaymentPayload {
  subscriptionId?: string
  amount: number
  currency: string
  exchangeRate: number
  fee?: number
  paidDate: string
  periodStart?: string | null
  periodEnd?: string | null
  paymentChannel?: string
  transactionNo?: string
  remark?: string
}

export interface SubscriptionPaymentQuery {
  current: number
  size: number
  keyword?: string
  subscriptionId?: string
  fromDate?: string
  toDate?: string
  sortBy?: string
  sortOrder?: 'asc' | 'desc'
}
