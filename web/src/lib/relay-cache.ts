import type { QueryClient } from "@tanstack/react-query"

const relayQueryKeys = [
  "relay",
  "relay-stats",
  "relay-analytics",
  "relay-platforms",
  "relay-inventory",
  "relay-revenues",
  "relay-revenue-stats",
  "relay-revenue-analytics",
  "relay-revenue-sites",
  "relay-campaigns",
  "relay-customers",
  "relay-customer-revenues",
  "customer-profiles",
  "relay-profit",
  "relay-checkins",
  "relay-checkin-stats",
  "relay-checkin-analytics",
  "relay-checkin-sites",
  "relay-checkin-details",
  "relay-checkin-leaderboard",
  "relay-checkin-range",
  "relay-costs",
  "relay-cost-stats",
  "relay-cost-analytics",
  "relay-cost-providers",
  "overview",
] as const

/** 中转业务数据联动刷新：同步、充值或收入变更后统一失效，避免页面各维护一份 key 清单。 */
export function invalidateRelayData(queryClient: QueryClient) {
  return Promise.all(
    relayQueryKeys.map((queryKey) => queryClient.invalidateQueries({ queryKey: [queryKey] })),
  )
}
