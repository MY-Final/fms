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
  fetchRelayRechargeStats,
  fetchSiteCheckinStats,
  fetchSiteCostPage,
  fetchSiteCostStats,
  fetchSiteRevenuePage,
  fetchSiteRevenueStats,
  syncRelayAll,
} from "@/api/relay"
import { PageHeader } from "@/components/shared/page-header"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { useAuth } from "@/lib/auth"
import { permissionCodes, revenueSourceLabels } from "@/lib/constants"
import { formatDate, formatMoney } from "@/lib/format"
import { cn } from "@/lib/utils"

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
  const [rangeMode, setRangeMode] = useState<"month" | "7d" | "30d" | "monthly">("month")

  const canRecharge = hasPermission(permissionCodes.relayQuery)
  const canRevenue = hasPermission(permissionCodes.revenueQuery)
  const canCost = hasPermission(permissionCodes.costQuery)
  const canCheckin = hasPermission(permissionCodes.checkinQuery)

  const rechargeStatsQ = useQuery({
    queryKey: ["relay-stats"],
    queryFn: fetchRelayRechargeStats,
    enabled: canRecharge,
  })
  const rechargeListQ = useQuery({
    queryKey: ["relay-analytics"],
    queryFn: () => fetchRelayRechargePage({ current: 1, size: 200 }),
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
    queryFn: async () => {
      const first = await fetchSiteRevenuePage({ current: 1, size: 200 })
      if (first.pages <= 1) return first
      const rest = await Promise.all(
        Array.from({ length: first.pages - 1 }, (_, i) =>
          fetchSiteRevenuePage({ current: i + 2, size: 200 }),
        ),
      )
      return {
        ...first,
        records: [first, ...rest].flatMap((p) => p.records),
      }
    },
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
    queryFn: () => fetchSiteCostPage({ current: 1, size: 200 }),
    enabled: canCost,
    staleTime: 60_000,
  })

  const checkinStatsQ = useQuery({
    queryKey: ["relay-checkin-stats"],
    queryFn: fetchSiteCheckinStats,
    enabled: canCheckin,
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
      toast.success(
        `同步完成：收入新增 ${res.revenue.inserted} 条，签到汇总 ${res.checkin.daysSynced} 天`
      )
      queryClient.invalidateQueries({ queryKey: ["relay-stats"] })
      queryClient.invalidateQueries({ queryKey: ["site-revenue-stats"] })
      queryClient.invalidateQueries({ queryKey: ["site-cost-stats"] })
      queryClient.invalidateQueries({ queryKey: ["site-checkin-stats"] })
      queryClient.invalidateQueries({ queryKey: ["biz-dashboard-revenues"] })
      queryClient.invalidateQueries({ queryKey: ["biz-dashboard-recharges"] })
      queryClient.invalidateQueries({ queryKey: ["biz-dashboard-costs"] })
    },
  })

  return (
    <div className="grid gap-5">
      <PageHeader
        title="经营看板"
        actions={
          canSync ? (
            <Button
              size="sm"
              variant="outline"
              disabled={syncMutation.isPending}
              onClick={() => syncMutation.mutate()}
            >
              <RefreshCw className={cn("size-3.5", syncMutation.isPending && "animate-spin")} />
              {syncMutation.isPending ? "同步中…" : "同步站点数据"}
            </Button>
          ) : undefined
        }
      />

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
                累计净利润
              </span>
              <span className={pillClass}>净利率 {marginPct}%</span>
            </div>
            <MoneyValue
              value={netProfit}
              tone={netProfit > 0 ? "positive" : netProfit < 0 ? "negative" : "default"}
              prefix={netProfit > 0 ? "+" : netProfit < 0 ? "-" : ""}
            />
            <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
              {(invSummary?.configuredCount ?? 0) > 0 ? (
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
                  本月净现金流 {monthProfit >= 0 ? "+" : ""}
                  {formatMoney(monthProfit)}
                </>
              )}
            </div>
          </div>

          <div className={cardClass}>
            <div className="flex items-center justify-between gap-2">
              <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
                站点实收
              </span>
              <span className={pillClass}>本月 {formatMoney(monthRevenue)}</span>
            </div>
            <MoneyValue value={totalRevenue} />
            <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
              {revenueStatsQ.data?.totalCount ?? 0} 笔已收款订单
            </div>
          </div>

          <div className={cardClass}>
            <div className="flex items-center justify-between gap-2">
              <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
                现金总支出
              </span>
              <span className={pillClass}>本月 {formatMoney(monthRecharge + monthOpCost)}</span>
            </div>
            <MoneyValue value={totalOutflow} />
            <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
              上游 {formatMoney(totalRecharge)}
              {remainingInventory > 0 ? ` (剩 ${formatMoney(remainingInventory)})` : ""} · 运维{" "}
              {formatMoney(totalOpCost)}
            </div>
          </div>

          <div className={cardClass}>
            <div className="flex items-center justify-between gap-2">
              <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
                签到营销补贴
              </span>
              <span className={pillClass}>{checkinStatsQ.data?.totalCheckins ?? 0} 人次</span>
            </div>
            <div className="num mt-2 text-2xl font-semibold tracking-tight text-zinc-900 dark:text-foreground">
              {Number(checkinStatsQ.data?.totalQuota ?? 0).toFixed(2)}
              <span className="ml-1 text-sm font-normal text-zinc-400">🥚</span>
            </div>
            <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
              独立统计，不计入现金支出
            </div>
          </div>
        </section>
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
