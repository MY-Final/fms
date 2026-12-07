import { useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  ArrowRight,
  BarChart3,
  Boxes,
  CircleDollarSign,
  Coins,
  Gift,
  RefreshCw,
  Server,
} from "lucide-react"
import { useNavigate } from "react-router-dom"
import {
  Area,
  AreaChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts"
import { toast } from "sonner"

import {
  fetchRelayInventory,
  fetchRelayRechargePage,
  fetchRelayProfit,
  fetchRelayRechargeStats,
  fetchSiteCheckinPage,
  fetchSiteCheckinStats,
  fetchSiteCostPage,
  fetchSiteCostStats,
  fetchSiteRevenuePage,
  fetchSiteRevenueStats,
  syncRelayAll,
} from "@/api/relay"
import {
  DateRangePicker,
  resolvePresetRange,
  type DateRangeValue,
} from "@/components/shared/date-range-picker"
import { PageHeader } from "@/components/shared/page-header"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { useAuth } from "@/lib/auth"
import { permissionCodes, revenueSourceLabels } from "@/lib/constants"
import { formatDate, formatMoney } from "@/lib/format"
import { invalidateRelayData } from "@/lib/relay-cache"
import { cn } from "@/lib/utils"
import type { PageResult } from "@/types/api"

async function fetchAllPages<T, Q extends { current: number; size: number }>(
  fetchPage: (query: Q) => Promise<PageResult<T>>,
  query: Omit<Q, "current" | "size">,
): Promise<PageResult<T>> {
  const first = await fetchPage({ ...query, current: 1, size: 200 } as Q)
  if (first.pages <= 1) return first
  const rest = await Promise.all(
    Array.from({ length: first.pages - 1 }, (_, i) =>
      fetchPage({ ...query, current: i + 2, size: 200 } as Q),
    ),
  )
  return {
    ...first,
    records: [first, ...rest].flatMap((page) => page.records),
  }
}

function MoneyValue({
  value,
  tone = "default",
  prefix,
}: {
  value: number
  tone?: "default" | "positive" | "negative"
  prefix?: string
}) {
  const abs = Math.abs(value)
  const formatted = new Intl.NumberFormat("zh-CN", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(Number.isFinite(abs) ? abs : 0)

  const sign = prefix ?? (value < 0 ? "-" : "")

  return (
    <div
      className={cn(
        "num mt-2 text-2xl font-semibold tracking-tight",
        tone === "positive" && "text-emerald-700 dark:text-emerald-400",
        tone === "negative" && "text-destructive",
        tone === "default" && "text-zinc-900 dark:text-foreground",
      )}
    >
      {sign && <span className="mr-0.5">{sign}</span>}
      <span className="mr-0.5 text-base font-medium text-zinc-400 dark:text-muted-foreground">¥</span>
      {formatted}
    </div>
  )
}

export function BusinessDashboardPage() {
  const { hasPermission } = useAuth()
  const navigate = useNavigate()
  const [dateRange, setDateRange] = useState<DateRangeValue>(() => {
    const r = resolvePresetRange("month")
    return { preset: "month", from: r.from, to: r.to }
  })
  const [rangeMode, setRangeMode] = useState<"month" | "7d" | "30d" | "monthly">("month")

  const canRecharge = hasPermission(permissionCodes.relayQuery)
  const canRevenue = hasPermission(permissionCodes.revenueQuery)
  const canCost = hasPermission(permissionCodes.costQuery)
  const canCheckin = hasPermission(permissionCodes.checkinQuery)

  const profitQuery = useQuery({
    queryKey: ["relay-profit"],
    queryFn: () => fetchRelayProfit(),
  })

  const rechargeStatsQ = useQuery({
    queryKey: ["relay-stats"],
    queryFn: fetchRelayRechargeStats,
    enabled: canRecharge,
  })
  const rechargeListQ = useQuery({
    queryKey: ["relay-analytics"],
    queryFn: () => fetchAllPages(fetchRelayRechargePage, {}),
    enabled: canRecharge,
    staleTime: 60_000,
  })

  const revenueStatsQ = useQuery({
    queryKey: ["relay-revenue-stats"],
    queryFn: fetchSiteRevenueStats,
    enabled: canRevenue,
  })
  const revenueListQ = useQuery({
    queryKey: ["relay-revenue-analytics"],
    queryFn: () => fetchAllPages(fetchSiteRevenuePage, {}),
    enabled: canRevenue,
    staleTime: 60_000,
  })

  const costStatsQ = useQuery({
    queryKey: ["relay-cost-stats"],
    queryFn: fetchSiteCostStats,
    enabled: canCost,
  })
  const costListQ = useQuery({
    queryKey: ["relay-cost-analytics"],
    queryFn: () => fetchAllPages(fetchSiteCostPage, {}),
    enabled: canCost,
    staleTime: 60_000,
  })

  const checkinStatsQ = useQuery({
    queryKey: ["relay-checkin-stats"],
    queryFn: fetchSiteCheckinStats,
    enabled: canCheckin,
  })

  const todayIso = useMemo(() => {
    const now = new Date()
    const offset = now.getTimezoneOffset() * 60_000
    return new Date(now.getTime() - offset).toISOString().slice(0, 10)
  }, [])

  const checkinRangeQ = useQuery({
    queryKey: ["relay-checkin-range", dateRange.from, dateRange.to],
    queryFn: () =>
      fetchAllPages(fetchSiteCheckinPage, {
        fromDate: dateRange.from || undefined,
        toDate: dateRange.to || undefined,
      }),
    enabled:
      canCheckin &&
      dateRange.preset !== "all" &&
      dateRange.preset !== "month" &&
      Boolean(dateRange.from || dateRange.to),
  })

  const inventoryQ = useQuery({
    queryKey: ["relay-inventory"],
    queryFn: fetchRelayInventory,
    enabled: canRecharge,
  })

  const totalRevenue = Number(revenueStatsQ.data?.totalAmount ?? 0)
  const monthRevenue = Number(revenueStatsQ.data?.monthAmount ?? 0)
  const totalRecharge = Number(rechargeStatsQ.data?.totalAmount ?? 0)
  const monthRecharge = Number(rechargeStatsQ.data?.monthAmount ?? 0)
  const pendingRecharge = Number(rechargeStatsQ.data?.pendingAmount ?? 0)
  const pendingRechargeCount = Number(rechargeStatsQ.data?.pendingCount ?? 0)
  const pendingByPlatform = rechargeStatsQ.data?.creditPendingByPlatform ?? []
  const totalOpCost = Number(costStatsQ.data?.totalCnyAmount ?? 0)
  const monthOpCost = Number(costStatsQ.data?.monthCnyAmount ?? 0)

  const totalOutflow = totalRecharge + totalOpCost
  const netProfit = totalRevenue - totalOutflow
  const monthProfit = monthRevenue - (monthRecharge + monthOpCost)
  const marginPct = totalRevenue > 0 ? Math.round((netProfit / totalRevenue) * 1000) / 10 : 0
  const invSummary = inventoryQ.data?.summary
  const remainingInventory = Number(invSummary?.totalRemainingCny ?? 0)
  const accrualProfit = netProfit + remainingInventory

  const recharges = rechargeListQ.data?.records ?? []
  const revenues = revenueListQ.data?.records ?? []
  const costs = costListQ.data?.records ?? []

  const rangeSummary = useMemo(() => {
    const inRange = (dateStr: string) => {
      const d = dateStr.slice(0, 10)
      if (dateRange.from && d < dateRange.from) return false
      if (dateRange.to && d > dateRange.to) return false
      return true
    }
    let rev = 0
    let revCount = 0
    for (const item of revenues) {
      if (item.status !== "PAID") continue
      if (inRange(item.receivedTime)) {
        rev += Number(item.amount) || 0
        revCount += 1
      }
    }
    let recharge = 0
    for (const item of recharges) {
      if (item.status !== "PAID") continue
      if (inRange(item.paidTime)) {
        recharge += Number(item.amount) || 0
      }
    }
    let opCost = 0
    for (const item of costs) {
      if (inRange(item.paidDate)) {
        opCost += Number(item.cnyAmount) || 0
      }
    }
    let checkinQuota = 0
    let checkinTimes = 0
    for (const item of checkinRangeQ.data?.records ?? []) {
      checkinQuota += Number(item.quotaAmount) || 0
      checkinTimes += Number(item.checkinCount) || 0
    }
    const outflow = recharge + opCost
    const profit = rev - outflow
    const margin = rev > 0 ? Math.round((profit / rev) * 1000) / 10 : 0
    return { rev, revCount, recharge, opCost, outflow, profit, margin, checkinQuota, checkinTimes }
  }, [revenues, recharges, costs, checkinRangeQ.data?.records, dateRange.from, dateRange.to])

  const monthSummary = useMemo(() => {
    const monthPrefix = todayIso.slice(0, 7)
    let revCount = 0
    for (const item of revenues) {
      if (item.status === "PAID" && item.receivedTime.slice(0, 7) === monthPrefix) {
        revCount += 1
      }
    }
    const outflow = monthRecharge + monthOpCost
    const margin = monthRevenue > 0 ? Math.round((monthProfit / monthRevenue) * 1000) / 10 : 0
    return {
      rev: monthRevenue,
      revCount,
      recharge: monthRecharge,
      opCost: monthOpCost,
      outflow,
      profit: monthProfit,
      margin,
      checkinQuota: Number(checkinStatsQ.data?.monthQuota ?? 0),
      checkinTimes: Number(checkinStatsQ.data?.monthCheckins ?? 0),
    }
  }, [revenues, todayIso, monthRevenue, monthRecharge, monthOpCost, monthProfit, checkinStatsQ.data])

  const activeKpi = useMemo(() => {
    if (dateRange.preset === "all") {
      return {
        isAll: true,
        periodLabel: "全部",
        profitLabel: "累计净利润",
        revenueLabel: "站点实收",
        outflowLabel: "现金总支出",
        checkinLabel: "签到营销补贴",
        profit: netProfit,
        margin: marginPct,
        rev: totalRevenue,
        revCount: revenueStatsQ.data?.totalCount ?? 0,
        recharge: totalRecharge,
        opCost: totalOpCost,
        outflow: totalOutflow,
        checkinQuota: Number(checkinStatsQ.data?.totalQuota ?? 0),
        checkinTimes: Number(checkinStatsQ.data?.totalCheckins ?? 0),
      }
    }
    if (dateRange.preset === "month") {
      return {
        isAll: false,
        periodLabel: "本月",
        profitLabel: "本月净利润",
        revenueLabel: "本月实收",
        outflowLabel: "本月支出",
        checkinLabel: "本月签到补贴",
        profit: monthSummary.profit,
        margin: monthSummary.margin,
        rev: monthSummary.rev,
        revCount: monthSummary.revCount,
        recharge: monthSummary.recharge,
        opCost: monthSummary.opCost,
        outflow: monthSummary.outflow,
        checkinQuota: monthSummary.checkinQuota,
        checkinTimes: monthSummary.checkinTimes,
      }
    }
    const presetNames: Record<string, string> = {
      today: "今日",
      "7d": "近 7 天",
      week: "本周",
      "30d": "近 30 天",
    }
    const label = presetNames[dateRange.preset] ?? "区间"
    return {
      isAll: false,
      periodLabel: label,
      profitLabel: `${label}净利润`,
      revenueLabel: `${label}实收`,
      outflowLabel: `${label}支出`,
      checkinLabel: `${label}签到补贴`,
      profit: rangeSummary.profit,
      margin: rangeSummary.margin,
      rev: rangeSummary.rev,
      revCount: rangeSummary.revCount,
      recharge: rangeSummary.recharge,
      opCost: rangeSummary.opCost,
      outflow: rangeSummary.outflow,
      checkinQuota: rangeSummary.checkinQuota,
      checkinTimes: rangeSummary.checkinTimes,
    }
  }, [
    dateRange.preset,
    rangeSummary,
    monthSummary,
    netProfit,
    marginPct,
    totalRevenue,
    revenueStatsQ.data?.totalCount,
    totalRecharge,
    totalOpCost,
    totalOutflow,
    checkinStatsQ.data,
  ])

  const trendData = useMemo(() => {
    const revMap = new Map<string, number>()
    const costMap = new Map<string, number>()

    const sliceLen = rangeMode === "monthly" ? 7 : 10

    for (const item of revenues) {
      if (item.status !== "PAID") continue
      const key = item.receivedTime.slice(0, sliceLen)
      revMap.set(key, (revMap.get(key) ?? 0) + (Number(item.amount) || 0))
    }
    for (const item of recharges) {
      if (item.status !== "PAID") continue
      const key = item.paidTime.slice(0, sliceLen)
      costMap.set(key, (costMap.get(key) ?? 0) + (Number(item.amount) || 0))
    }
    for (const item of costs) {
      const key = item.paidDate.slice(0, sliceLen)
      costMap.set(key, (costMap.get(key) ?? 0) + (Number(item.cnyAmount) || 0))
    }

    if (rangeMode === "monthly") {
      const keys = Array.from(new Set([...revMap.keys(), ...costMap.keys()])).sort()
      return keys.map((k) => {
        const rev = Number((revMap.get(k) ?? 0).toFixed(2))
        const out = Number((costMap.get(k) ?? 0).toFixed(2))
        return { label: k, revenue: rev, expense: out }
      })
    }

    if (rangeMode === "month") {
      const now = new Date()
      const year = now.getFullYear()
      const month = now.getMonth()
      const daysInMonth = now.getDate()
      const out: { label: string; revenue: number; expense: number }[] = []
      for (let day = 1; day <= daysInMonth; day += 1) {
        const iso = `${year}-${String(month + 1).padStart(2, "0")}-${String(day).padStart(2, "0")}`
        out.push({
          label: iso.slice(5),
          revenue: Number((revMap.get(iso) ?? 0).toFixed(2)),
          expense: Number((costMap.get(iso) ?? 0).toFixed(2)),
        })
      }
      return out
    }

    const days = rangeMode === "7d" ? 7 : 30
    const now = new Date()
    const out: { label: string; revenue: number; expense: number }[] = []
    for (let i = days - 1; i >= 0; i -= 1) {
      const d = new Date(now)
      d.setDate(now.getDate() - i)
      const offset = d.getTimezoneOffset() * 60_000
      const iso = new Date(d.getTime() - offset).toISOString().slice(0, 10)
      out.push({
        label: iso.slice(5),
        revenue: Number((revMap.get(iso) ?? 0).toFixed(2)),
        expense: Number((costMap.get(iso) ?? 0).toFixed(2)),
      })
    }
    return out
  }, [revenues, recharges, costs, rangeMode])

  const revenueBySource = useMemo(() => {
    const map = new Map<string, number>()
    for (const item of revenues) {
      if (item.status !== "PAID") continue
      map.set(item.source, (map.get(item.source) ?? 0) + (Number(item.amount) || 0))
    }
    const sum = [...map.values()].reduce((a, b) => a + b, 0)
    return [...map.entries()]
      .sort((a, b) => b[1] - a[1])
      .map(([key, val]) => ({
        key,
        label: revenueSourceLabels[key] ?? key,
        amount: val,
        pct: sum > 0 ? Math.round((val / sum) * 100) : 0,
      }))
  }, [revenues])

  const recentFeed = useMemo(() => {
    type FeedItem = {
      id: string
      kind: "revenue" | "recharge" | "cost"
      title: string
      subtitle: string
      amount: number
      date: string
      to: string
    }
    const list: FeedItem[] = []
    for (const item of revenues.slice(0, 6)) {
      if (item.status !== "PAID") continue
      list.push({
        id: `rev-${item.id}`,
        kind: "revenue",
        title: `${item.siteName} · ${revenueSourceLabels[item.source] ?? item.source}`,
        subtitle: item.customerName || "匿名用户",
        amount: Number(item.amount) || 0,
        date: item.receivedTime.slice(0, 16).replace("T", " "),
        to: "/relay/revenues",
      })
    }
    for (const item of recharges.slice(0, 6)) {
      if (item.status !== "PAID") continue
      list.push({
        id: `rec-${item.id}`,
        kind: "recharge",
        title: `上游充值 · ${item.platform}`,
        subtitle: item.accountLabel || "上游采购",
        amount: -(Number(item.amount) || 0),
        date: item.paidTime.slice(0, 16).replace("T", " "),
        to: "/relay/recharges",
      })
    }
    for (const item of costs.slice(0, 6)) {
      list.push({
        id: `cost-${item.id}`,
        kind: "cost",
        title: `运营支出 · ${item.name}`,
        subtitle: item.provider || "基础设施",
        amount: -(Number(item.cnyAmount) || 0),
        date: `${item.paidDate} 00:00`,
        to: "/relay/costs",
      })
    }
    return list.sort((a, b) => b.date.localeCompare(a.date)).slice(0, 7)
  }, [revenues, recharges, costs])

  const statsLoading =
    (canRevenue && revenueStatsQ.isLoading) ||
    (canRecharge && rechargeStatsQ.isLoading) ||
    (canCost && costStatsQ.isLoading)

  const cardClass =
    "rounded-xl border border-zinc-200/80 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.03)] dark:border-border dark:bg-card"
  const pillClass =
    "num inline-flex items-center gap-0.5 rounded-md bg-zinc-100 px-2 py-0.5 text-[11px] font-medium text-zinc-600 dark:bg-muted dark:text-muted-foreground"

  const canSync = hasPermission(permissionCodes.relaySync)
  const queryClient = useQueryClient()

  const syncMutation = useMutation({
    mutationFn: syncRelayAll,
    onSuccess: (res) => {
      const repaired = res.revenue.repaired > 0 ? `，修复 ${res.revenue.repaired} 条` : ""
      toast.success(
        `同步完成：收入新增 ${res.revenue.inserted} 条${repaired}，签到汇总 ${res.checkin.daysSynced} 天`
      )
      void invalidateRelayData(queryClient)
    },
  })

  return (
    <div className="grid gap-5">
      <PageHeader
        title="经营看板"
        actions={
          <div className="flex flex-wrap items-center gap-2">
            <DateRangePicker value={dateRange} onChange={setDateRange} />
            {canSync && (
              <Button
                size="sm"
                variant="outline"
                disabled={syncMutation.isPending}
                onClick={() => syncMutation.mutate()}
              >
                <RefreshCw className={cn("size-3.5", syncMutation.isPending && "animate-spin")} />
                {syncMutation.isPending ? "同步中…" : "同步站点数据"}
              </Button>
            )}
          </div>
        }
      />

      {(profitQuery.isError ||
        rechargeStatsQ.isError ||
        rechargeListQ.isError ||
        revenueStatsQ.isError ||
        revenueListQ.isError ||
        costStatsQ.isError ||
        costListQ.isError ||
        checkinStatsQ.isError ||
        checkinRangeQ.isError ||
        inventoryQ.isError) && (
        <QueryErrorState
          compact
          title="部分经营数据加载失败"
          description="当前卡片可能不完整，请重试刷新数据。"
          onRetry={() => void queryClient.invalidateQueries()}
        />
      )}

      {statsLoading ? (
        <section className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
          {Array.from({ length: 4 }).map((_, i) => (
            <div key={i} className={cardClass}>
              <Skeleton className="h-3.5 w-20" />
              <Skeleton className="mt-3 h-7 w-28" />
              <Skeleton className="mt-2 h-3 w-32" />
            </div>
          ))}
        </section>
      ) : (
        <section className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4 animate-content-enter">
          <div className={cardClass}>
            <div className="flex items-center justify-between gap-2">
              <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
                {activeKpi.profitLabel}
              </span>
              <span className={pillClass}>净利率 {activeKpi.margin}%</span>
            </div>
            <MoneyValue
              value={activeKpi.profit}
              tone={activeKpi.profit > 0 ? "positive" : activeKpi.profit < 0 ? "negative" : "default"}
              prefix={activeKpi.profit > 0 ? "+" : activeKpi.profit < 0 ? "-" : ""}
            />
            <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
              {activeKpi.isAll && (invSummary?.configuredCount ?? 0) > 0 ? (
                <>
                  实际毛利{" "}
                  <span className="num font-medium text-emerald-600 dark:text-emerald-400">
                    {accrualProfit >= 0 ? "+" : ""}
                    {formatMoney(accrualProfit)}
                  </span>{" "}
                  (含库存 {formatMoney(remainingInventory)})
                </>
              ) : (
                <>
                  {activeKpi.isAll ? "本月" : activeKpi.periodLabel}净现金流{" "}
                  {(activeKpi.isAll ? monthProfit : activeKpi.profit) >= 0 ? "+" : ""}
                  {formatMoney(activeKpi.isAll ? monthProfit : activeKpi.profit)}
                </>
              )}
            </div>
          </div>

          <div className={cardClass}>
            <div className="flex items-center justify-between gap-2">
              <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
                {activeKpi.revenueLabel}
              </span>
              <span className={pillClass}>
                {activeKpi.isAll ? `本月 ${formatMoney(monthRevenue)}` : `${activeKpi.revCount} 笔`}
              </span>
            </div>
            <MoneyValue value={activeKpi.rev} />
            <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
              {activeKpi.revCount} 笔已收款订单
            </div>
          </div>

          <div className={cardClass}>
            <div className="flex items-center justify-between gap-2">
              <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
                {activeKpi.outflowLabel}
              </span>
              <span className={pillClass}>
                {activeKpi.isAll ? `本月 ${formatMoney(monthRecharge + monthOpCost)}` : activeKpi.periodLabel}
              </span>
            </div>
            <MoneyValue value={activeKpi.outflow} />
            <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
              上游 {formatMoney(activeKpi.recharge)}
              {activeKpi.isAll && pendingRecharge > 0 ? ` + 待结 ${formatMoney(pendingRecharge)}` : ""}
              {activeKpi.isAll && remainingInventory > 0 ? ` (剩 ${formatMoney(remainingInventory)})` : ""} · 运维{" "}
              {formatMoney(activeKpi.opCost)}
            </div>
          </div>

          <div className={cardClass}>
            <div className="flex items-center justify-between gap-2">
              <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
                {activeKpi.checkinLabel}
              </span>
              <span className={pillClass}>{activeKpi.checkinTimes} 人次</span>
            </div>
            <div className="num mt-2 text-2xl font-semibold tracking-tight text-zinc-900 dark:text-foreground">
              {activeKpi.checkinQuota.toFixed(2)}
              <span className="ml-1 text-sm font-normal text-zinc-400">🥚</span>
            </div>
            <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
              独立统计，不计入现金支出
            </div>
          </div>
        </section>
      )}

      {profitQuery.data && (
        <section className="grid gap-3 rounded-2xl border border-zinc-200 bg-white p-4 dark:border-white/10 dark:bg-zinc-950">
          <div className="flex items-center justify-between gap-2">
            <h3 className="text-[13px] font-semibold text-zinc-900 dark:text-foreground">利润口径</h3>
            <span className="text-[11px] text-muted-foreground">全部区间 · 两种算法对比</span>
          </div>
          <div className="grid gap-3 sm:grid-cols-2">
            <div className="rounded-xl border border-zinc-200/80 p-3 dark:border-white/10">
              <div className="text-[12px] font-medium">现金口径</div>
              <div className="mt-0.5 text-[10px] text-muted-foreground">收入 − 充值现金 − 运营成本</div>
              <div className="num mt-2 text-xl font-semibold">{formatMoney(profitQuery.data.cash.profit)}</div>
              <div className="mt-1 text-[10px] text-muted-foreground">
                收入 {formatMoney(profitQuery.data.cash.revenue)} · 充值 {formatMoney(profitQuery.data.cash.recharge)} · 成本{" "}
                {formatMoney(profitQuery.data.cash.opCost)} · 利润率 {profitQuery.data.cash.margin}%
              </div>
            </div>
            <div className="rounded-xl border border-zinc-200/80 p-3 dark:border-white/10">
              <div className="text-[12px] font-medium">消耗口径</div>
              <div className="mt-0.5 text-[10px] text-muted-foreground">收入 − 运营成本 − 已消耗额度成本</div>
              {profitQuery.data.consumption.available ? (
                <>
                  <div className="num mt-2 text-xl font-semibold">
                    {formatMoney(profitQuery.data.consumption.profit)}
                  </div>
                  <div className="mt-1 text-[10px] text-muted-foreground">
                    已消耗 {formatMoney(profitQuery.data.consumption.consumedCost)} · 成本{" "}
                    {formatMoney(profitQuery.data.consumption.opCost)} · 利润率{" "}
                    {profitQuery.data.consumption.margin}%
                  </div>
                </>
              ) : (
                <div className="mt-2 text-[11px] text-amber-600 dark:text-amber-400">
                  {profitQuery.data.consumption.unavailableReason}
                </div>
              )}
            </div>
          </div>
          <div className="text-[10px] leading-relaxed text-muted-foreground">
            库存结存 {formatMoney(profitQuery.data.inventory.remainingCny)}（只统计已支付充值）。消耗口径按「累计充值 − 当前库存」估算，
            假设期初库存为 0；两个口径的差额就是还压在平台里的额度。
          </div>
        </section>
      )}

      {pendingRechargeCount > 0 && (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-amber-500/30 bg-amber-500/5 px-4 py-3 text-[12px]">
          <div className="flex flex-wrap items-center gap-2">
            <span className="font-medium text-amber-700 dark:text-amber-300">
              待结供应商垫资：{formatMoney(pendingRecharge)}（{pendingRechargeCount} 笔）
            </span>
            <span className="text-muted-foreground">
              扣除待结后净利 {formatMoney(netProfit - pendingRecharge)}
            </span>
            {pendingByPlatform.map((item) => (
              <span
                key={item.platform}
                className="rounded-md border border-amber-500/30 bg-background px-2 py-0.5 text-[11px]"
              >
                {item.platform}：{formatMoney(item.amount)}（{item.count} 笔）
              </span>
            ))}
          </div>
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => navigate("/relay/recharges?status=PENDING")}
          >
            去结算
          </Button>
        </div>
      )}

      <div className="grid gap-4 lg:grid-cols-12">
        <Card className="gap-0 overflow-hidden py-0 lg:col-span-7">
          <div className="flex items-center justify-between border-b border-border/80 px-4 py-3">
            <div className="flex items-center gap-2 text-[13px] font-medium text-foreground">
              <BarChart3 className="size-4 text-primary" />
              <span>收支趋势对比</span>
            </div>
            <div className="inline-flex rounded-md border border-border bg-muted/40 p-0.5">
              {(
                [
                  { id: "month", label: "本月" },
                  { id: "7d", label: "近 7 天" },
                  { id: "30d", label: "近 30 天" },
                  { id: "monthly", label: "按月" },
                ] as const
              ).map((opt) => (
                <button
                  key={opt.id}
                  type="button"
                  onClick={() => setRangeMode(opt.id)}
                  className={cn(
                    "rounded px-2 py-0.5 text-[11px] font-medium transition-colors",
                    rangeMode === opt.id
                      ? "bg-card text-foreground shadow-xs"
                      : "text-muted-foreground hover:text-foreground",
                  )}
                >
                  {opt.label}
                </button>
              ))}
            </div>
          </div>
          <div className="p-4">
            <div className="mb-2 flex items-center gap-4 text-[11px] text-muted-foreground">
              <span className="inline-flex items-center gap-1.5">
                <span className="size-2 rounded-full bg-teal-600" /> 站点实收
              </span>
              <span className="inline-flex items-center gap-1.5">
                <span className="size-2 rounded-full bg-indigo-500" /> 现金支出（采购+运维）
              </span>
            </div>
            <div className="h-[200px] w-full">
              {revenueListQ.isLoading || rechargeListQ.isLoading ? (
                <Skeleton className="h-full w-full rounded-lg" />
              ) : (
                <ResponsiveContainer width="100%" height="100%">
                  <AreaChart data={trendData} margin={{ top: 6, right: 6, left: -16, bottom: 0 }}>
                    <defs>
                      <linearGradient id="bizRevFill" x1="0" y1="0" x2="0" y2="1">
                        <stop offset="5%" stopColor="#0d9488" stopOpacity={0.22} />
                        <stop offset="95%" stopColor="#0d9488" stopOpacity={0} />
                      </linearGradient>
                      <linearGradient id="bizExpFill" x1="0" y1="0" x2="0" y2="1">
                        <stop offset="5%" stopColor="#6366f1" stopOpacity={0.18} />
                        <stop offset="95%" stopColor="#6366f1" stopOpacity={0} />
                      </linearGradient>
                    </defs>
                    <XAxis
                      dataKey="label"
                      tickLine={false}
                      axisLine={false}
                      tick={{ fontSize: 10, fill: "var(--muted-foreground)" }}
                      interval={rangeMode === "30d" || rangeMode === "month" ? 4 : 0}
                    />
                    <YAxis
                      tickLine={false}
                      axisLine={false}
                      tick={{ fontSize: 10, fill: "var(--muted-foreground)" }}
                      tickFormatter={(v) => `¥${v}`}
                    />
                    <Tooltip
                      contentStyle={{
                        background: "var(--popover)",
                        border: "1px solid var(--border)",
                        borderRadius: "8px",
                        fontSize: "12px",
                      }}
                      formatter={(val, name) => [
                        formatMoney(Number(val)),
                        name === "revenue" ? "站点实收" : "现金支出",
                      ]}
                    />
                    <Area
                      type="monotone"
                      dataKey="revenue"
                      stroke="#0d9488"
                      strokeWidth={1.75}
                      fill="url(#bizRevFill)"
                    />
                    <Area
                      type="monotone"
                      dataKey="expense"
                      stroke="#6366f1"
                      strokeWidth={1.75}
                      fill="url(#bizExpFill)"
                    />
                  </AreaChart>
                </ResponsiveContainer>
              )}
            </div>
          </div>
        </Card>

        <Card className="gap-0 py-0 lg:col-span-5">
          <div className="border-b border-border/80 px-4 py-3 text-[13px] font-medium text-foreground">
            收支结构拆解
          </div>
          <div className="grid gap-5 p-4">
            <div>
              <div className="mb-2 flex items-center justify-between text-[11px] text-muted-foreground">
                <span>收入来源构成</span>
                <span className="num font-medium text-foreground">{formatMoney(totalRevenue)}</span>
              </div>
              <div className="space-y-2">
                {revenueBySource.map((src) => (
                  <div key={src.key} className="space-y-1">
                    <div className="flex items-center justify-between text-[12px]">
                      <span className="text-foreground">{src.label}</span>
                      <span className="num text-muted-foreground">
                        {formatMoney(src.amount)} · {src.pct}%
                      </span>
                    </div>
                    <div className="h-1.5 overflow-hidden rounded-full bg-muted">
                      <div
                        className="h-full rounded-full bg-teal-600/80"
                        style={{ width: `${Math.max(src.pct, 2)}%` }}
                      />
                    </div>
                  </div>
                ))}
              </div>
            </div>

            <div className="border-t border-border/70 pt-4">
              <div className="mb-2 flex items-center justify-between text-[11px] text-muted-foreground">
                <span>现金支出构成</span>
                <span className="num font-medium text-foreground">{formatMoney(totalOutflow)}</span>
              </div>
              <div className="space-y-2">
                {[
                  {
                    label: "上游算力采购",
                    amount: totalRecharge,
                    pct: totalOutflow > 0 ? Math.round((totalRecharge / totalOutflow) * 100) : 0,
                    color: "bg-indigo-500/85",
                  },
                  {
                    label: "服务器开销",
                    amount: Number(costStatsQ.data?.serverCnyAmount ?? 0),
                    pct:
                      totalOutflow > 0
                        ? Math.round((Number(costStatsQ.data?.serverCnyAmount ?? 0) / totalOutflow) * 100)
                        : 0,
                    color: "bg-violet-500/80",
                  },
                  {
                    label: "域名 / 基础设施",
                    amount: totalOpCost - Number(costStatsQ.data?.serverCnyAmount ?? 0),
                    pct:
                      totalOutflow > 0
                        ? Math.round(
                            ((totalOpCost - Number(costStatsQ.data?.serverCnyAmount ?? 0)) / totalOutflow) * 100,
                          )
                        : 0,
                    color: "bg-slate-500/80",
                  },
                ].map((row) => (
                  <div key={row.label} className="space-y-1">
                    <div className="flex items-center justify-between text-[12px]">
                      <span className="text-foreground">{row.label}</span>
                      <span className="num text-muted-foreground">
                        {formatMoney(row.amount)} · {row.pct}%
                      </span>
                    </div>
                    <div className="h-1.5 overflow-hidden rounded-full bg-muted">
                      <div
                        className={cn("h-full rounded-full", row.color)}
                        style={{ width: `${Math.max(row.pct, row.amount > 0 ? 2 : 0)}%` }}
                      />
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>
        </Card>
      </div>

      {canRecharge && (inventoryQ.data?.items.length ?? 0) > 0 && (
        <Card className={cardClass}>
          <div className="flex flex-wrap items-center justify-between gap-2 pb-3">
            <div className="flex flex-wrap items-center gap-2">
              <Boxes className="size-4 text-indigo-500" />
              <span className="text-[13px] font-semibold text-foreground">上游库存视角</span>
              <span className={pillClass}>
                剩余库存 {formatMoney(remainingInventory)} · 已消耗{" "}
                {formatMoney(Number(invSummary?.totalConsumedCny ?? 0))}
              </span>
              {(invSummary?.lowStockCount ?? 0) > 0 && (
                <span className="rounded-md bg-amber-50 px-2 py-0.5 text-[11px] font-medium text-amber-700 dark:bg-amber-950/50 dark:text-amber-300">
                  {invSummary?.lowStockCount} 个低库存预警
                </span>
              )}
              {(invSummary?.daysLeft ?? 0) > 0 && (
                <span
                  className={`num rounded-md px-2 py-0.5 text-[11px] font-medium ${
                    (invSummary?.daysLeft ?? 0) <= 7
                      ? "bg-red-50 text-red-700 dark:bg-red-950/50 dark:text-red-300"
                      : "bg-emerald-50 text-emerald-700 dark:bg-emerald-950/50 dark:text-emerald-300"
                  }`}
                >
                  按日耗 {(invSummary?.dailyBurnCny ?? 0) > 0 ? formatMoney(Number(invSummary?.dailyBurnCny ?? 0)) : "—"} 可支撑{" "}
                  {invSummary?.daysLeft?.toFixed(1)} 天
                  {invSummary?.burnEstimated ? "（估算）" : ""}
                </span>
              )}
            </div>
            <Button
              size="sm"
              variant="ghost"
              className="h-7 gap-1 text-[12px]"
              onClick={() => navigate("/relay/recharges")}
            >
              去盘点 <ArrowRight className="size-3.5" />
            </Button>
          </div>
          <div className="grid grid-cols-1 gap-x-6 gap-y-2.5 sm:grid-cols-2 lg:grid-cols-3">
            {(inventoryQ.data?.items ?? []).slice(0, 9).map((item) => (
              <div key={item.platform} className="space-y-1">
                <div className="flex items-center justify-between gap-2 text-[12px]">
                  <span className="truncate font-medium text-foreground">{item.platform}</span>
                  <span className="num text-muted-foreground">
                    <span className="font-medium text-foreground">{formatMoney(item.remainingCny)}</span>
                    {" / "}
                    {formatMoney(item.purchasedCny)}
                  </span>
                </div>
                <div className="h-1.5 w-full overflow-hidden rounded-full bg-zinc-200/80 dark:bg-muted">
                  <div
                    className={cn(
                      "h-full rounded-full",
                      item.isLowStock ? "bg-amber-500" : "bg-indigo-500"
                    )}
                    style={{ width: `${Math.min(100, Math.max(0, item.consumedRate))}%` }}
                  />
                </div>
              </div>
            ))}
          </div>
        </Card>
      )}

      <div className="grid gap-4 lg:grid-cols-12">
        <div className="grid gap-3 sm:grid-cols-2 lg:col-span-5">
          {canRevenue && (
            <button
              type="button"
              onClick={() => navigate("/relay/revenues")}
              className="group flex flex-col justify-between rounded-xl border border-border bg-card p-4 text-left transition hover:border-primary/30 hover:bg-muted/20"
            >
              <div className="flex items-center justify-between">
                <span className="flex items-center gap-2 text-[13px] font-medium">
                  <CircleDollarSign className="size-4 text-teal-600" /> 站点收入
                </span>
                <ArrowRight className="size-4 text-muted-foreground transition-transform group-hover:translate-x-0.5" />
              </div>
              <div className="mt-3">
                <div className="num text-lg font-semibold">{formatMoney(totalRevenue)}</div>
                <div className="text-[11px] text-muted-foreground">
                  {revenueStatsQ.data?.totalCount ?? 0} 笔收款
                </div>
              </div>
            </button>
          )}
          {canRecharge && (
            <button
              type="button"
              onClick={() => navigate("/relay/recharges")}
              className="group flex flex-col justify-between rounded-xl border border-border bg-card p-4 text-left transition hover:border-primary/30 hover:bg-muted/20"
            >
              <div className="flex items-center justify-between">
                <span className="flex items-center gap-2 text-[13px] font-medium">
                  <Coins className="size-4 text-indigo-600" /> 中转充值
                </span>
                <ArrowRight className="size-4 text-muted-foreground transition-transform group-hover:translate-x-0.5" />
              </div>
              <div className="mt-3">
                <div className="num text-lg font-semibold">{formatMoney(totalRecharge)}</div>
                <div className="text-[11px] text-muted-foreground">
                  {rechargeStatsQ.data?.totalCount ?? 0} 笔采购
                </div>
              </div>
            </button>
          )}
          {canCost && (
            <button
              type="button"
              onClick={() => navigate("/relay/costs")}
              className="group flex flex-col justify-between rounded-xl border border-border bg-card p-4 text-left transition hover:border-primary/30 hover:bg-muted/20"
            >
              <div className="flex items-center justify-between">
                <span className="flex items-center gap-2 text-[13px] font-medium">
                  <Server className="size-4 text-violet-600" /> 运营成本
                </span>
                <ArrowRight className="size-4 text-muted-foreground transition-transform group-hover:translate-x-0.5" />
              </div>
              <div className="mt-3">
                <div className="num text-lg font-semibold">{formatMoney(totalOpCost)}</div>
                <div className="text-[11px] text-muted-foreground">
                  月均 {formatMoney(costStatsQ.data?.monthlyRunRate)}
                </div>
              </div>
            </button>
          )}
          {canCheckin && (
            <button
              type="button"
              onClick={() => navigate("/relay/checkins")}
              className="group flex flex-col justify-between rounded-xl border border-border bg-card p-4 text-left transition hover:border-primary/30 hover:bg-muted/20"
            >
              <div className="flex items-center justify-between">
                <span className="flex items-center gap-2 text-[13px] font-medium">
                  <Gift className="size-4 text-amber-600" /> 签到奖励
                </span>
                <ArrowRight className="size-4 text-muted-foreground transition-transform group-hover:translate-x-0.5" />
              </div>
              <div className="mt-3">
                <div className="num text-lg font-semibold">
                  {Number(checkinStatsQ.data?.totalQuota ?? 0).toFixed(2)} 🥚
                </div>
                <div className="text-[11px] text-muted-foreground">
                  最近 {formatDate(checkinStatsQ.data?.lastCheckinDate)}
                </div>
              </div>
            </button>
          )}
        </div>

        <Card className="gap-0 py-0 lg:col-span-7">
          <div className="border-b border-border/80 px-4 py-3 text-[13px] font-medium text-foreground">
            最近经营流水
          </div>
          <div className="divide-y divide-border/70">
            {recentFeed.length === 0 ? (
              <div className="py-10 text-center text-[12px] text-muted-foreground">暂无近期流水</div>
            ) : (
              recentFeed.map((row) => (
                <button
                  key={row.id}
                  type="button"
                  onClick={() => navigate(row.to)}
                  className="flex w-full items-center justify-between gap-3 px-4 py-2.5 text-left transition hover:bg-muted/35"
                >
                  <div className="min-w-0 flex-1">
                    <div className="truncate text-[12px] font-medium text-foreground">{row.title}</div>
                    <div className="truncate text-[11px] text-muted-foreground">
                      {row.subtitle} · {row.date}
                    </div>
                  </div>
                  <div
                    className={cn(
                      "num shrink-0 text-[13px] font-semibold",
                      row.amount >= 0 ? "text-emerald-600 dark:text-emerald-400" : "text-foreground",
                    )}
                  >
                    {row.amount >= 0 ? `+${formatMoney(row.amount)}` : `-${formatMoney(Math.abs(row.amount))}`}
                  </div>
                </button>
              ))
            )}
          </div>
        </Card>
      </div>
    </div>
  )
}
