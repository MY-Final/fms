import { api } from './http'
import type { PageResult } from '@/types/api'
import type {
  RelayRechargePayload,
  RelayRechargeQuery,
  RelayRechargeStatsVO,
  RelayRechargeVO,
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
