export type RelayRechargeStatus = 'PAID' | 'PENDING' | 'REFUNDED'
export type RelaySettlementType = 'PREPAID' | 'CREDIT'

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
  settlementType: RelaySettlementType
  settlementMonth: string | null
  settledTime: string | null
  remark: string | null
  createTime: string | null
  updateTime: string | null
}

export interface PlatformPendingVO {
  platform: string
  amount: number
  creditAmount: number
  count: number
}

export interface RelayRechargeStatsVO {
  totalAmount: number
  monthAmount: number
  pendingAmount: number
  pendingCount: number
  creditPendingAmount: number
  creditPendingCount: number
  creditPendingByPlatform: PlatformPendingVO[]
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
  settlementType?: RelaySettlementType
  settlementMonth?: string
  remark?: string
}

export interface RelaySettlePayload {
  ids: string[]
  totalPaidAmount?: number
  settledTime?: string
  paymentChannel?: string
  transactionNo?: string
  remark?: string
}

export interface RelayRechargeQuery {
  current: number
  size: number
  keyword?: string
  status?: string
  platform?: string
  settlementType?: string
  settlementMonth?: string
  fromDate?: string
  toDate?: string
}

export type SiteRevenueStatus = 'PAID' | 'PENDING' | 'REFUNDED'
export type SiteRevenueSource = 'topup' | 'subscription' | 'redemption' | 'manual'

export interface SiteRevenueVO {
  id: string
  siteName: string
  source: SiteRevenueSource
  customerName: string | null
  amount: number
  quotaAmount: number | null
  quotaCurrency: string
  receivedTime: string
  paymentMethod: string | null
  tradeNo: string | null
  status: SiteRevenueStatus
  campaign: string | null
  settled: boolean
  settledTime: string | null
  remark: string | null
  createTime: string | null
  updateTime: string | null
}

export interface SiteRevenueStatsVO {
  totalAmount: number
  monthAmount: number
  pendingAmount: number
  pendingCount: number
  refundedAmount: number
  unsettledAmount: number
  unsettledCount: number
  totalCount: number
  lastReceivedTime: string | null
}

export interface SiteRevenuePayload {
  siteName: string
  source: SiteRevenueSource
  customerName?: string
  amount: number
  quotaAmount?: number | null
  quotaCurrency?: string
  receivedTime: string
  paymentMethod?: string
  tradeNo?: string
  status: SiteRevenueStatus
  campaign?: string
  remark?: string
}

export interface SiteRevenueQuery {
  current: number
  size: number
  keyword?: string
  status?: string
  source?: string
  siteName?: string
  customerName?: string
  campaign?: string
  paymentMethod?: string
  gift?: string
  settled?: string
  fromDate?: string
  toDate?: string
}

export interface SiteCheckinVO {
  id: string
  siteName: string
  checkinDate: string
  customerName: string | null
  checkinCount: number
  quotaAmount: number
  quotaCurrency: string
  rawQuota: number | null
  estimatedCost: number | null
  remark: string | null
  createTime: string | null
  updateTime: string | null
}

export interface SiteCheckinStatsVO {
  totalQuota: number
  monthQuota: number
  totalCost: number
  monthCost: number
  totalCheckins: number
  monthCheckins: number
  recordCount: number
  lastCheckinDate: string | null
}

export interface SiteCheckinDetailVO {
  id: string
  siteName: string
  checkinDate: string
  checkinTime: string | null
  username: string
  upstreamUserId: number | null
  quotaAmount: number
  quotaCurrency: string
  estimatedCost: number | null
}

export interface CheckinLeaderboardItemVO {
  rank: number
  username: string
  siteName: string
  checkinCount: number
  totalQuota: number
  totalEstimatedCost: number
  lastCheckinTime: string | null
  paidOrderCount: number
  paidAmount: number
}

export interface SiteCheckinPayload {
  siteName: string
  checkinDate: string
  customerName?: string
  checkinCount: number
  quotaAmount: number
  quotaCurrency?: string
  rawQuota?: number | null
  estimatedCost?: number | null
  remark?: string
}

export interface SiteCheckinQuery {
  current: number
  size: number
  keyword?: string
  siteName?: string
  fromDate?: string
  toDate?: string
}

export type SiteCostType = 'server' | 'domain' | 'ssl' | 'storage' | 'other'
export type SiteCostCycle = 'MONTHLY' | 'QUARTERLY' | 'YEARLY' | 'ONCE'
export type SiteCostStatus = 'ACTIVE' | 'EXPIRED' | 'CANCELLED'

export interface SiteOperatingCostVO {
  id: string
  costType: SiteCostType
  name: string
  provider: string | null
  billingCycle: SiteCostCycle
  amount: number
  currency: string
  cnyAmount: number
  paidDate: string
  expireDate: string | null
  status: SiteCostStatus
  remark: string | null
  createTime: string | null
  updateTime: string | null
}

export interface SiteOperatingCostStatsVO {
  totalCnyAmount: number
  monthCnyAmount: number
  monthlyRunRate: number
  serverCnyAmount: number
  domainCnyAmount: number
  expiringCount: number
  totalCount: number
}

export interface SiteOperatingCostPayload {
  costType: SiteCostType
  name: string
  provider?: string
  billingCycle: SiteCostCycle
  amount: number
  currency?: string
  cnyAmount?: number
  paidDate: string
  expireDate?: string | null
  status: SiteCostStatus
  remark?: string
}

export interface SiteOperatingCostQuery {
  current: number
  size: number
  keyword?: string
  costType?: string
  status?: string
  fromDate?: string
  toDate?: string
}

export interface SyncConfigVO {
  siteName: string
  provider: string
  baseUrl: string
  tokenMasked: string
  tokenConfigured: boolean
  apiUserId: string
  excludedUsers: string
  autoSyncEnabled: boolean
  lastSyncAt?: string | null
  lastSyncStatus?: string | null
  lastSyncMessage?: string | null
  updateTime: string
}

export interface SyncConfigPayload {
  siteName?: string
  baseUrl: string
  accessToken?: string
  clearToken?: boolean
  apiUserId?: string
  excludedUsers?: string
  autoSyncEnabled?: boolean
}

export interface SyncTestVO {
  connected: boolean
  userId: number
  username: string
  message: string
}

export interface RevenueSyncResultVO {
  siteName: string
  totalFetched: number
  inserted: number
  skippedDuplicate: number
  skippedExcluded: number
  repaired: number
}

export interface CheckinSyncResultVO {
  siteName: string
  totalLogs: number
  matchedLogs: number
  daysSynced: number
  totalQuota: number
}

export interface AllSyncResultVO {
  revenue: RevenueSyncResultVO
  checkin: CheckinSyncResultVO
}

export interface InventoryItemVO {
  platform: string
  creditCurrency: string
  purchasedCny: number
  purchasedCredit: number
  avgUnitCost?: number | null
  remainingCredit: number
  remainingCny: number
  consumedCny: number
  consumedRate: number
  lowThresholdCny: number
  isLowStock: boolean
  configured: boolean
  rechargeCount: number
  lastPaidTime?: string | null
  lastCheckedAt?: string | null
  remark?: string | null
}

export interface InventorySummaryVO {
  totalPurchasedCny: number
  totalRemainingCny: number
  totalConsumedCny: number
  consumedRate: number
  platformCount: number
  configuredCount: number
  lowStockCount: number
  dailyBurnCny: number
  daysLeft: number
  burnWindowDays: number
  burnEstimated: boolean
}

export interface InventoryOverviewVO {
  summary: InventorySummaryVO
  items: InventoryItemVO[]
}

export interface InventoryUpsertPayload {
  platform: string
  creditCurrency?: string
  remainingCredit: number
  remainingCny: number
  lowThresholdCny?: number
  remark?: string
}
/** 客户台账：按 customer_name 聚合 */
export interface CustomerVO {
  customerName: string
  aliases: string[]
  tags: string[]
  profileId: string | null
  siteNames: string[]
  revenueCount: number
  totalAmount: number
  avgAmount: number
  pendingAmount: number
  pendingCount: number
  checkinTimes: number
  checkinQuota: number
  checkinCurrency: string | null
  firstOrderAt: string | null
  lastOrderAt: string | null
  silentDays: number
}

export interface CustomerPageVO {
  customers: CustomerVO[]
  total: number
  current: number
  size: number
  customerCount: number
  activeCount: number
  silentCount: number
  totalRevenue: number
  totalPending: number
  tags: string[]
  newCustomers30d: number
  silent60d: number
  recentCustomers: number
  repeatRate: number
}

export interface CustomerProfileVO {
  id: string
  name: string
  aliases: string[]
  tags: string[]
  remark: string | null
  status: number
}

export interface CustomerProfilePayload {
  name: string
  aliases: string[]
  tags: string[]
  remark: string
}

export interface CustomerQuery {
  current?: number
  size?: number
  keyword?: string
  siteName?: string
  onlyWithPending?: boolean
  tag?: string
}

/** 利润口径：现金口径（按进出账）与消耗口径（按额度消耗） */
export interface ProfitCaliberVO {
  available: boolean
  unavailableReason: string | null
  revenue: number
  recharge: number
  opCost: number
  consumedCost: number
  profit: number
  margin: number
}

export interface ProfitVO {
  cash: ProfitCaliberVO
  consumption: ProfitCaliberVO
  inventory: { remainingCny: number }
  coverage: { revenueCount: number; rechargeCount: number }
}

export interface CampaignVO {
  campaign: string
  orders: number
  amount: number
  customers: number
  avgAmount: number
  firstAt: string | null
  lastAt: string | null
}

export interface CampaignListVO {
  items: CampaignVO[]
  totalAmount: number
  totalOrders: number
}
