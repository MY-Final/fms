import { api } from './http'
import type { PageResult } from '@/types/api'
import type {
  CheckinLeaderboardItemVO,
  RelayRechargePayload,
  RelayRechargeQuery,
  RelayRechargeStatsVO,
  RelayRechargeVO,
  RelaySettlePayload,
  SiteCheckinDetailVO,
  SiteCheckinPayload,
  SiteCheckinQuery,
  SiteCheckinStatsVO,
  SiteCheckinVO,
  SiteOperatingCostPayload,
  SiteOperatingCostQuery,
  SiteOperatingCostStatsVO,
  SiteOperatingCostVO,
  SiteRevenuePayload,
  SiteRevenueQuery,
  SiteRevenueStatsVO,
  SiteRevenueVO,
  CustomerPageVO,
  CustomerProfilePayload,
  CustomerProfileVO,
  CampaignListVO,
  CustomerQuery,
  ProfitVO,
} from '@/types/relay'

export const fetchRelayRechargePage = (query: RelayRechargeQuery) =>
  api.get<PageResult<RelayRechargeVO>>('/relay/recharges', { params: query })

export const fetchRelayRechargeStats = () =>
  api.get<RelayRechargeStatsVO>('/relay/recharges/stats')

export const fetchRelayPlatforms = () =>
  api.get<string[]>('/relay/recharges/platforms')

export const createRelayRecharge = (payload: RelayRechargePayload) =>
  api.post<string>('/relay/recharges', payload)

export const updateRelayRecharge = (id: string, payload: RelayRechargePayload) =>
  api.put<void>(`/relay/recharges/${id}`, payload)

export const deleteRelayRecharge = (id: string) =>
  api.delete<void>(`/relay/recharges/${id}`)

export const settleRelayRecharges = (payload: RelaySettlePayload) =>
  api.post<{ settledCount: number }>('/relay/recharges/settle', payload)

export const fetchSiteRevenuePage = (query: SiteRevenueQuery) =>
  api.get<PageResult<SiteRevenueVO>>('/relay/revenues', { params: query })

export const fetchSiteRevenueStats = () =>
  api.get<SiteRevenueStatsVO>('/relay/revenues/stats')

export const fetchSiteRevenueSites = () =>
  api.get<string[]>('/relay/revenues/sites')

export const createSiteRevenue = (payload: SiteRevenuePayload) =>
  api.post<string>('/relay/revenues', payload)

export const updateSiteRevenue = (id: string, payload: SiteRevenuePayload) =>
  api.put<void>(`/relay/revenues/${id}`, payload)

export const deleteSiteRevenue = (id: string) =>
  api.delete<void>(`/relay/revenues/${id}`)

export const settleSiteRevenue = (id: string, settled: boolean) =>
  api.put<void>(`/relay/revenues/${id}/settle`, { settled })

export const fetchSiteCheckinPage = (query: SiteCheckinQuery) =>
  api.get<PageResult<SiteCheckinVO>>('/relay/checkins', { params: query })

export const fetchSiteCheckinStats = () =>
  api.get<SiteCheckinStatsVO>('/relay/checkins/stats')

export const fetchSiteCheckinSites = () =>
  api.get<string[]>('/relay/checkins/sites')

export const fetchSiteCheckinDetails = (params: { siteName?: string; date?: string; keyword?: string }) =>
  api.get<SiteCheckinDetailVO[]>('/relay/checkins/details', { params })

export const fetchSiteCheckinLeaderboard = (params: {
  siteName?: string
  fromDate?: string
  toDate?: string
  keyword?: string
}) => api.get<CheckinLeaderboardItemVO[]>('/relay/checkins/leaderboard', { params })

export const createSiteCheckin = (payload: SiteCheckinPayload) =>
  api.post<string>('/relay/checkins', payload)

export const updateSiteCheckin = (id: string, payload: SiteCheckinPayload) =>
  api.put<void>(`/relay/checkins/${id}`, payload)

export const deleteSiteCheckin = (id: string) =>
  api.delete<void>(`/relay/checkins/${id}`)

export const fetchSiteCostPage = (query: SiteOperatingCostQuery) =>
  api.get<PageResult<SiteOperatingCostVO>>('/relay/costs', { params: query })

export const fetchSiteCostStats = () =>
  api.get<SiteOperatingCostStatsVO>('/relay/costs/stats')

export const fetchSiteCostProviders = () =>
  api.get<string[]>('/relay/costs/providers')

export const createSiteCost = (payload: SiteOperatingCostPayload) =>
  api.post<string>('/relay/costs', payload)

export const updateSiteCost = (id: string, payload: SiteOperatingCostPayload) =>
  api.put<void>(`/relay/costs/${id}`, payload)

export const deleteSiteCost = (id: string) =>
  api.delete<void>(`/relay/costs/${id}`)

export const fetchSyncConfig = () =>
  api.get<import("@/types/relay").SyncConfigVO>("/system/sync")

export const updateSyncConfig = (payload: import("@/types/relay").SyncConfigPayload) =>
  api.put<void>("/system/sync", payload)

export const testSyncConfig = (payload: { baseUrl?: string; accessToken?: string; apiUserId?: string }) =>
  api.post<import("@/types/relay").SyncTestVO>("/system/sync/test", payload)

export const syncSiteRevenues = () =>
  api.post<import("@/types/relay").RevenueSyncResultVO>("/relay/revenues/sync")

export const syncSiteCheckins = () =>
  api.post<import("@/types/relay").CheckinSyncResultVO>("/relay/checkins/sync")

export const syncRelayAll = () =>
  api.post<import("@/types/relay").AllSyncResultVO>("/relay/sync")

export const fetchRelayInventory = () =>
  api.get<import("@/types/relay").InventoryOverviewVO>("/relay/inventory")

export const upsertRelayInventory = (payload: import("@/types/relay").InventoryUpsertPayload) =>
  api.put<void>("/relay/inventory", payload)
export const fetchRelayCustomers = (query: CustomerQuery) =>
  api.get<CustomerPageVO>('/relay/revenues/customers', { params: query })

export const fetchCustomerProfiles = () =>
  api.get<CustomerProfileVO[]>('/relay/revenues/customers/profiles')

export const createCustomerProfile = (payload: CustomerProfilePayload) =>
  api.post<string>('/relay/revenues/customers/profiles', payload)

export const updateCustomerProfile = (id: string, payload: CustomerProfilePayload) =>
  api.put<string>(`/relay/revenues/customers/profiles/${id}`, payload)

export const deleteCustomerProfile = (id: string) =>
  api.delete<void>(`/relay/revenues/customers/profiles/${id}`)

export const fetchRelayProfit = (params?: { fromDate?: string; toDate?: string }) =>
  api.get<ProfitVO>('/relay/revenues/profit', { params })

export const fetchRelayCampaigns = () =>
  api.get<CampaignListVO>('/relay/revenues/campaigns')
