import { useMemo, useState } from "react"
import {
  ArrowDownRight,
  ArrowUpRight,
  BarChart3,
  ChevronDown,
  ChevronUp,
  Copy,
  Pencil,
  ReceiptText,
  Trash2,
} from "lucide-react"
import {
  Area,
  AreaChart,
  Cell,
  Pie,
  PieChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Skeleton } from "@/components/ui/skeleton"
import { PaymentChannelBadge, PlatformBadge } from "@/pages/relay/relay-visuals"
import { relayStatusTone } from "@/lib/badges"
import { isQuotaGrant } from "@/lib/revenue"
import { revenuePaymentLabels, revenueSourceLabels, revenueStatusLabels } from "@/lib/constants"
import { formatDate, formatDateTime, formatMoney } from "@/lib/format"
import { cn } from "@/lib/utils"
import type { SiteRevenueStatsVO, SiteRevenueVO } from "@/types/relay"

const SOURCE_STYLE: Record<string, { color: string; pill: string }> = {
  topup: {
    color: "#6366f1",
    pill: "border-indigo-200/70 bg-indigo-50/70 text-indigo-700 dark:border-indigo-500/30 dark:bg-indigo-950/35 dark:text-indigo-300",
  },
  subscription: {
    color: "#0d9488",
    pill: "border-teal-200/70 bg-teal-50/70 text-teal-700 dark:border-teal-500/30 dark:bg-teal-950/35 dark:text-teal-300",
  },
  redemption: {
    color: "#8b5cf6",
    pill: "border-violet-200/70 bg-violet-50/70 text-violet-700 dark:border-violet-500/30 dark:bg-violet-950/35 dark:text-violet-300",
  },
  manual: {
    color: "#64748b",
    pill: "border-slate-200/80 bg-slate-50/80 text-slate-700 dark:border-slate-500/30 dark:bg-slate-900/50 dark:text-slate-300",
  },
}

export function SourceBadge({ source }: { source: string }) {
  const style = SOURCE_STYLE[source] ?? SOURCE_STYLE.manual
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full border px-2 py-0.5 text-[11px] font-medium",
        style.pill,
      )}
    >
      {revenueSourceLabels[source] ?? source}
    </span>
  )
}

function MoneyValue({ value, muted = false }: { value: number | undefined; muted?: boolean }) {
  const num = Number(value ?? 0)
  const formatted = new Intl.NumberFormat("zh-CN", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(Number.isFinite(num) ? num : 0)

  return (
    <div
      className={cn(
        "num mt-2 text-2xl font-semibold tracking-tight",
        muted ? "text-amber-700 dark:text-amber-400" : "text-zinc-900 dark:text-foreground",
      )}
    >
      <span className="mr-0.5 text-base font-medium text-zinc-400 dark:text-muted-foreground">¥</span>
      {formatted}
    </div>
  )
}

function buildDailySeries(records: SiteRevenueVO[], days: number) {
  const paid = records.filter((item) => item.status === "PAID" && !isQuotaGrant(item))
  const map = new Map<string, { amount: number; count: number }>()
  for (const item of paid) {
    const key = item.receivedTime.slice(0, 10)
    const prev = map.get(key) ?? { amount: 0, count: 0 }
    prev.amount += Number(item.amount) || 0
    prev.count += 1
    map.set(key, prev)
  }

  const now = new Date()
  const series: { date: string; label: string; amount: number; count: number }[] = []
  for (let i = days - 1; i >= 0; i -= 1) {
    const d = new Date(now)
    d.setDate(now.getDate() - i)
    const offset = d.getTimezoneOffset() * 60_000
    const iso = new Date(d.getTime() - offset).toISOString().slice(0, 10)
    const entry = map.get(iso) ?? { amount: 0, count: 0 }
    series.push({
      date: iso,
      label: iso.slice(5),
      amount: Number(entry.amount.toFixed(2)),
      count: entry.count,
    })
  }
  return series
}

export function RevenueKpiGrid({
  stats,
  records,
  loading,
}: {
  stats?: SiteRevenueStatsVO
  records: SiteRevenueVO[]
  loading: boolean
}) {
  const { momPercent, recent7Count, avgAmount, paidCount, monthGrantAmount, monthGrantCount } =
    useMemo(() => {
      const spark = buildDailySeries(records, 7)
      const paid = records.filter((item) => item.status === "PAID")
      const orders = paid.filter((item) => Number(item.amount) > 0)

      const now = new Date()
      const curMonth = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, "0")}`
      const prevDate = new Date(now.getFullYear(), now.getMonth() - 1, 1)
      const prevMonth = `${prevDate.getFullYear()}-${String(prevDate.getMonth() + 1).padStart(2, "0")}`

      let curSum = 0
      let prevSum = 0
      let grantAmount = 0
      let grantCount = 0
      for (const item of paid) {
        const ym = item.receivedTime.slice(0, 7)
        // 赠送/补偿没有实收，单独统计，不混进收款趋势和笔数。
        if (isQuotaGrant(item)) {
          if (ym === curMonth) {
            grantAmount += Number(item.quotaAmount) || 0
            grantCount += 1
          }
          continue
        }
        const amount = Number(item.amount) || 0
        if (ym === curMonth) curSum += amount
        else if (ym === prevMonth) prevSum += amount
      }

      const effectiveCur = stats?.monthAmount ?? curSum
      const mom =
        prevSum > 0
          ? Math.round(((effectiveCur - prevSum) / prevSum) * 100)
          : effectiveCur > 0
            ? null
            : 0

      const count7 = spark.reduce((sum, day) => sum + day.count, 0)
      const avg =
        orders.length > 0
          ? orders.reduce((sum, item) => sum + (Number(item.amount) || 0), 0) / orders.length
          : 0

      return {
        momPercent: mom,
        recent7Count: count7,
        avgAmount: avg,
        paidCount: orders.length,
        monthGrantAmount: Number(grantAmount.toFixed(2)),
        monthGrantCount: grantCount,
      }
    }, [records, stats])

  if (loading) {
    return (
      <section className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-5">
        {Array.from({ length: 5 }).map((_, index) => (
          <div
            key={index}
            className="rounded-xl border border-zinc-200/80 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.03)] dark:border-border dark:bg-card"
          >
            <div className="flex items-center justify-between">
              <Skeleton className="h-3.5 w-16" />
              <Skeleton className="h-5 w-16 rounded-md" />
            </div>
            <Skeleton className="mt-3 h-7 w-28" />
            <Skeleton className="mt-2 h-3 w-24" />
          </div>
        ))}
      </section>
    )
  }

  const cardClass =
    "rounded-xl border border-zinc-200/80 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.03)] dark:border-border dark:bg-card"
  const pillClass =
    "num inline-flex items-center gap-0.5 rounded-md bg-zinc-100 px-2 py-0.5 text-[11px] font-medium text-zinc-600 dark:bg-muted dark:text-muted-foreground"
  const monthAmountValue = Number(stats?.monthAmount ?? 0)
  const grantRatio =
    monthGrantCount > 0 && monthAmountValue > 0 ? (monthGrantAmount / monthAmountValue) * 100 : null
  const grantRate =
    grantRatio == null
      ? null
      : grantRatio >= 10
        ? `${Math.round(grantRatio)}%`
        : `${grantRatio.toFixed(1)}%`

  return (
    <section className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-5 animate-content-enter">
      <div className={cardClass}>
        <div className="flex items-center justify-between gap-2">
          <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
            累计收款
          </span>
          <span className={pillClass}>均单 {formatMoney(avgAmount)}</span>
        </div>
        <MoneyValue value={stats?.totalAmount} />
        <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
          仅统计已收款订单
        </div>
      </div>

      <div className={cardClass}>
        <div className="flex items-center justify-between gap-2">
          <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
            本月收款
          </span>
          {momPercent == null ? (
            <span className={pillClass}>
              <ArrowUpRight className="size-3 text-emerald-600 dark:text-emerald-400" />
              本月新增
            </span>
          ) : momPercent >= 0 ? (
            <span className={pillClass}>
              <ArrowUpRight className="size-3 text-emerald-600 dark:text-emerald-400" />
              较上月 +{momPercent}%
            </span>
          ) : (
            <span className={pillClass}>
              <ArrowDownRight className="size-3 text-zinc-400" />
              较上月 {momPercent}%
            </span>
          )}
        </div>
        <MoneyValue value={stats?.monthAmount} />
        <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
          按收款时间统计
        </div>
      </div>

      <div className={cardClass}>
        <div className="flex items-center justify-between gap-2">
          <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
            待支付
          </span>
          <span className={pillClass}>{stats?.pendingCount ?? 0} 笔</span>
        </div>
        <MoneyValue value={stats?.pendingAmount} muted={(stats?.pendingCount ?? 0) > 0} />
        <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
          {(stats?.pendingCount ?? 0) > 0 ? "存在待回调支付订单" : "当前无未支付订单"}
        </div>
      </div>

      <div className={cardClass}>
        <div className="flex items-center justify-between gap-2">
          <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
            本月赠送额度
          </span>
          <span className={pillClass}>{monthGrantCount} 笔</span>
        </div>
        <MoneyValue value={monthGrantAmount} muted={monthGrantCount > 0} />
        <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
          {grantRate != null ? `占本月收款 ${grantRate}%` : "本月暂无赠送/补偿额度"}
        </div>
      </div>

      <div className={cardClass}>
        <div className="flex items-center justify-between gap-2">
          <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
            收款笔数
          </span>
          <span className={pillClass}>近 7 天 +{recent7Count} 笔</span>
        </div>
        <div className="num mt-2 text-2xl font-semibold tracking-tight text-zinc-900 dark:text-foreground">
          {paidCount > 0 ? paidCount : "—"}
        </div>
        <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
          {stats?.lastReceivedTime ? `最近 ${formatDate(stats.lastReceivedTime)}` : "暂无已收款记录"}
        </div>
      </div>
    </section>
  )
}

export function RevenueAnalyticsPanel({
  records,
  loading,
}: {
  records: SiteRevenueVO[]
  loading: boolean
}) {
  const [collapsed, setCollapsed] = useState(false)
  const [rangeDays, setRangeDays] = useState<7 | 30>(7)

  const trendSeries = useMemo(() => buildDailySeries(records, rangeDays), [records, rangeDays])

  const sourceShare = useMemo(() => {
    const map = new Map<string, number>()
    for (const item of records) {
      if (item.status !== "PAID") continue
      map.set(item.source, (map.get(item.source) ?? 0) + (Number(item.amount) || 0))
    }
    const total = [...map.values()].reduce((sum, val) => sum + val, 0)
    return [...map.entries()]
      .sort((a, b) => b[1] - a[1])
      .map(([source, amount]) => ({
        key: source,
        name: revenueSourceLabels[source] ?? source,
        amount: Number(amount.toFixed(2)),
        percent: total > 0 ? Math.round((amount / total) * 100) : 0,
        color: (SOURCE_STYLE[source] ?? SOURCE_STYLE.manual).color,
      }))
  }, [records])

  return (
    <Card className="gap-0 overflow-hidden py-0">
      <div className="flex items-center justify-between border-b border-border/80 px-4 py-2.5">
        <div className="flex items-center gap-2 text-[12px] font-medium text-foreground">
          <BarChart3 className="size-3.5 text-primary" />
          <span>收款趋势与来源分布</span>
        </div>
        <div className="flex items-center gap-2">
          {!collapsed && (
            <div className="inline-flex rounded-md border border-border bg-muted/40 p-0.5">
              <button
                type="button"
                onClick={() => setRangeDays(7)}
                className={cn(
                  "rounded px-2 py-0.5 text-[11px] font-medium transition-colors",
                  rangeDays === 7
                    ? "bg-card text-foreground shadow-xs"
                    : "text-muted-foreground hover:text-foreground",
                )}
              >
                近 7 天
              </button>
              <button
                type="button"
                onClick={() => setRangeDays(30)}
                className={cn(
                  "rounded px-2 py-0.5 text-[11px] font-medium transition-colors",
                  rangeDays === 30
                    ? "bg-card text-foreground shadow-xs"
                    : "text-muted-foreground hover:text-foreground",
                )}
              >
                近 30 天
              </button>
            </div>
          )}
          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="h-7 px-2 text-[11px] text-muted-foreground"
            onClick={() => setCollapsed((prev) => !prev)}
          >
            {collapsed ? (
              <>
                展开看板 <ChevronDown className="size-3.5" />
              </>
            ) : (
              <>
                收起 <ChevronUp className="size-3.5" />
              </>
            )}
          </Button>
        </div>
      </div>

      {!collapsed && (
        <div className="grid gap-4 p-4 lg:grid-cols-12 animate-content-enter">
          <div className="lg:col-span-7">
            <div className="mb-1.5 flex items-center justify-between text-[11px] text-muted-foreground">
              <span>近 {rangeDays} 天实收金额（已收款）</span>
              <span className="num">
                合计 {formatMoney(trendSeries.reduce((sum, item) => sum + item.amount, 0))}
              </span>
            </div>
            <div className="h-[156px] w-full">
              {loading ? (
                <Skeleton className="h-full w-full rounded-lg" />
              ) : (
                <ResponsiveContainer width="100%" height="100%">
                  <AreaChart data={trendSeries} margin={{ top: 6, right: 6, left: -18, bottom: 0 }}>
                    <defs>
                      <linearGradient id="revenueTrendFill" x1="0" y1="0" x2="0" y2="1">
                        <stop offset="5%" stopColor="#0d9488" stopOpacity={0.22} />
                        <stop offset="95%" stopColor="#0d9488" stopOpacity={0} />
                      </linearGradient>
                    </defs>
                    <XAxis
                      dataKey="label"
                      tickLine={false}
                      axisLine={false}
                      tick={{ fontSize: 10, fill: "var(--muted-foreground)" }}
                      interval={rangeDays === 30 ? 4 : 0}
                    />
                    <YAxis
                      tickLine={false}
                      axisLine={false}
                      tick={{ fontSize: 10, fill: "var(--muted-foreground)" }}
                      tickFormatter={(val) => `¥${val}`}
                    />
                    <Tooltip
                      contentStyle={{
                        background: "var(--popover)",
                        border: "1px solid var(--border)",
                        borderRadius: "8px",
                        fontSize: "12px",
                      }}
                      formatter={(value) => [formatMoney(Number(value)), "实收金额"]}
                      labelFormatter={(label) => `日期 ${label}`}
                    />
                    <Area
                      type="monotone"
                      dataKey="amount"
                      stroke="#0d9488"
                      strokeWidth={1.75}
                      fill="url(#revenueTrendFill)"
                    />
                  </AreaChart>
                </ResponsiveContainer>
              )}
            </div>
          </div>

          <div className="border-t border-border/70 pt-3 lg:col-span-5 lg:border-t-0 lg:border-l lg:pt-0 lg:pl-4">
            <div className="mb-1.5 text-[11px] text-muted-foreground">收入来源构成</div>
            {loading ? (
              <Skeleton className="h-[156px] w-full rounded-lg" />
            ) : sourceShare.length === 0 ? (
              <div className="flex h-[156px] items-center justify-center text-[12px] text-muted-foreground">
                暂无已收款来源数据
              </div>
            ) : (
              <div className="flex h-[156px] items-center gap-3">
                <div className="h-full w-[140px] shrink-0">
                  <ResponsiveContainer width="100%" height="100%">
                    <PieChart>
                      <Pie
                        data={sourceShare}
                        dataKey="amount"
                        nameKey="name"
                        innerRadius={38}
                        outerRadius={58}
                        paddingAngle={3}
                      >
                        {sourceShare.map((entry) => (
                          <Cell key={entry.key} fill={entry.color} stroke="none" />
                        ))}
                      </Pie>
                      <Tooltip
                        contentStyle={{
                          background: "var(--popover)",
                          border: "1px solid var(--border)",
                          borderRadius: "8px",
                          fontSize: "12px",
                        }}
                        formatter={(value) => [formatMoney(Number(value)), "累计收款"]}
                      />
                    </PieChart>
                  </ResponsiveContainer>
                </div>
                <div className="flex max-h-full flex-1 flex-col justify-center space-y-2.5 overflow-hidden pr-1">
                  {sourceShare.map((entry) => (
                    <div key={entry.key} className="flex items-center justify-between gap-2 text-[12px]">
                      <div className="flex min-w-0 items-center gap-2">
                        <span
                          className="size-2.5 shrink-0 rounded-full"
                          style={{ background: entry.color }}
                        />
                        <span className="truncate font-medium text-foreground">{entry.name}</span>
                      </div>
                      <div className="num shrink-0 text-right">
                        <span className="font-medium text-foreground">{entry.percent}%</span>
                        <span className="ml-1.5 text-[10px] text-muted-foreground">
                          {formatMoney(entry.amount)}
                        </span>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </div>
        </div>
      )}
    </Card>
  )
}

export function RevenueDetailDialog({
  item,
  open,
  onOpenChange,
  canEdit,
  canDelete,
  onEdit,
  onDelete,
}: {
  item: SiteRevenueVO | null
  open: boolean
  onOpenChange: (open: boolean) => void
  canEdit: boolean
  canDelete: boolean
  onEdit: (item: SiteRevenueVO) => void
  onDelete: (item: SiteRevenueVO) => void
}) {
  if (!item) return null

  const paymentLabel = item.paymentMethod
    ? revenuePaymentLabels[item.paymentMethod] ?? item.paymentMethod
    : "未指定"
  const grant = isQuotaGrant(item)

  const copyText = async (text: string, label: string) => {
    try {
      await navigator.clipboard.writeText(text)
      toast.success(`${label}已复制`)
    } catch {
      toast.error("复制失败")
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader className="border-b border-border pb-4">
          <div className="flex flex-wrap items-center gap-2 pr-6">
            <PlatformBadge platform={item.siteName} />
            <SourceBadge source={item.source} />
            {grant && <Badge variant="warning">赠送额度</Badge>}
            {!item.settled && <Badge variant="info">待结算</Badge>}
            <Badge variant={relayStatusTone(item.status)}>
              {revenueStatusLabels[item.status] ?? item.status}
            </Badge>
          </div>
          <DialogTitle className="mt-2 flex items-baseline gap-2">
            {grant ? (
              <span className="num text-2xl font-bold tracking-tight text-amber-700 dark:text-amber-400">
                赠送 {item.quotaAmount} {item.quotaCurrency}
              </span>
            ) : (
              <>
                <span className="num text-2xl font-bold tracking-tight text-foreground">
                  {formatMoney(item.amount)}
                </span>
                {item.quotaAmount != null && (
                  <span className="num text-[12px] font-normal text-muted-foreground">
                    发放 {item.quotaAmount} {item.quotaCurrency}
                  </span>
                )}
              </>
            )}
          </DialogTitle>
          <DialogDescription className="flex items-center gap-1.5 text-[12px]">
            <ReceiptText className="size-3.5" />
            {grant ? "赠送/补偿额度记录，不计入实收金额" : "站点收款凭证与订单详情"}
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-3">
          <div className="rounded-xl border border-border bg-muted/20 p-4">
            <dl className="grid gap-2.5 text-[12px]">
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">下单用户</dt>
                <dd className="font-mono font-medium text-foreground">{item.customerName || "—"}</dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">支付方式</dt>
                <dd>
                  <PaymentChannelBadge channel={item.paymentMethod} label={paymentLabel} />
                </dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">收款时间</dt>
                <dd className="num text-foreground">{formatDateTime(item.receivedTime)}</dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">回款结算</dt>
                <dd className="num text-foreground">
                  {item.settled
                    ? item.settledTime
                      ? formatDateTime(item.settledTime)
                      : "已结算"
                    : "待结算"}
                </dd>
              </div>
              <div className="flex items-start justify-between gap-3">
                <dt className="shrink-0 text-muted-foreground">交易单号</dt>
                <dd className="flex items-center gap-1.5 text-right font-mono text-foreground">
                  <span className="break-all">{item.tradeNo || "—"}</span>
                  {item.tradeNo && (
                    <button
                      type="button"
                      onClick={() => void copyText(item.tradeNo!, "交易单号")}
                      className="shrink-0 rounded p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
                      aria-label="复制交易单号"
                    >
                      <Copy className="size-3" />
                    </button>
                  )}
                </dd>
              </div>
              {item.createTime && (
                <div className="flex items-center justify-between gap-3">
                  <dt className="text-muted-foreground">登记时间</dt>
                  <dd className="num text-muted-foreground">{formatDateTime(item.createTime)}</dd>
                </div>
              )}
            </dl>
          </div>

          <div className="rounded-xl border border-border bg-muted/20 p-4">
            <div className="mb-1.5 text-[11px] font-medium text-muted-foreground uppercase">备注 / 订单说明</div>
            <div className="text-[12px] leading-relaxed whitespace-pre-wrap text-foreground">
              {item.remark || "无备注信息"}
            </div>
          </div>
        </div>

        <DialogFooter className="flex-row items-center justify-between border-t border-border pt-3 sm:justify-between">
          <div>
            {canDelete && (
              <Button
                variant="outline"
                size="sm"
                className="text-destructive hover:bg-destructive/10 hover:text-destructive"
                onClick={() => {
                  onOpenChange(false)
                  onDelete(item)
                }}
              >
                <Trash2 /> 删除
              </Button>
            )}
          </div>
          <div className="flex items-center gap-2">
            <Button variant="outline" size="sm" onClick={() => onOpenChange(false)}>
              关闭
            </Button>
            {canEdit && (
              <Button
                size="sm"
                onClick={() => {
                  onOpenChange(false)
                  onEdit(item)
                }}
              >
                <Pencil /> 编辑记录
              </Button>
            )}
          </div>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
