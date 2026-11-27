import { useMemo, useState } from "react"
import {
  ArrowDownRight,
  ArrowUpRight,
  BarChart3,
  ChevronDown,
  ChevronUp,
  Copy,
  CreditCard,
  Landmark,
  Pencil,
  QrCode,
  ReceiptText,
  Smartphone,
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
import { relayStatusTone } from "@/lib/badges"
import { relayStatusLabels } from "@/lib/constants"
import { formatDate, formatDateTime, formatMoney } from "@/lib/format"
import { cn } from "@/lib/utils"
import type { RelayRechargeStatsVO, RelayRechargeVO } from "@/types/relay"

const PLATFORM_PALETTE = [
  {
    color: "#6366f1",
    badge: "border-indigo-200/70 bg-indigo-50/70 text-indigo-700 dark:border-indigo-500/30 dark:bg-indigo-950/35 dark:text-indigo-300",
    avatar: "bg-indigo-600/90 text-white",
  },
  {
    color: "#0d9488",
    badge: "border-teal-200/70 bg-teal-50/70 text-teal-700 dark:border-teal-500/30 dark:bg-teal-950/35 dark:text-teal-300",
    avatar: "bg-teal-600/90 text-white",
  },
  {
    color: "#64748b",
    badge: "border-slate-200/80 bg-slate-50/80 text-slate-700 dark:border-slate-500/30 dark:bg-slate-900/50 dark:text-slate-300",
    avatar: "bg-slate-600 text-white",
  },
  {
    color: "#8b5cf6",
    badge: "border-violet-200/70 bg-violet-50/70 text-violet-700 dark:border-violet-500/30 dark:bg-violet-950/35 dark:text-violet-300",
    avatar: "bg-violet-600/90 text-white",
  },
  {
    color: "#d97706",
    badge: "border-amber-200/70 bg-amber-50/70 text-amber-700 dark:border-amber-500/30 dark:bg-amber-950/35 dark:text-amber-300",
    avatar: "bg-amber-600/90 text-white",
  },
  {
    color: "#0284c7",
    badge: "border-sky-200/70 bg-sky-50/70 text-sky-700 dark:border-sky-500/30 dark:bg-sky-950/35 dark:text-sky-300",
    avatar: "bg-sky-600/90 text-white",
  },
  {
    color: "#e11d48",
    badge: "border-rose-200/70 bg-rose-50/70 text-rose-700 dark:border-rose-500/30 dark:bg-rose-950/35 dark:text-rose-300",
    avatar: "bg-rose-600/90 text-white",
  },
  {
    color: "#0891b2",
    badge: "border-cyan-200/70 bg-cyan-50/70 text-cyan-700 dark:border-cyan-500/30 dark:bg-cyan-950/35 dark:text-cyan-300",
    avatar: "bg-cyan-600/90 text-white",
  },
]

function platformTheme(name: string) {
  const lower = name.toLowerCase()
  if (lower.includes("flow")) return PLATFORM_PALETTE[0]
  if (lower.includes("huanling")) return PLATFORM_PALETTE[1]
  let hash = 0
  for (let i = 0; i < name.length; i += 1) {
    hash = (hash * 31 + name.charCodeAt(i)) >>> 0
  }
  return PLATFORM_PALETTE[hash % PLATFORM_PALETTE.length]
}

export function PlatformBadge({ platform }: { platform: string }) {
  const theme = platformTheme(platform)
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full border py-0.5 pr-2.5 pl-1 text-[11px] font-medium",
        theme.badge,
      )}
    >
      <span
        className={cn(
          "flex size-4 shrink-0 items-center justify-center rounded-full text-[9px] font-bold uppercase",
          theme.avatar,
        )}
      >
        {platform.slice(0, 1)}
      </span>
      <span className="truncate">{platform}</span>
    </span>
  )
}

export function PaymentChannelBadge({
  channel,
  label,
}: {
  channel: string | null
  label: string
}) {
  const raw = `${channel ?? ""} ${label}`.toLowerCase()
  if (raw.includes("alipay") || raw.includes("支付宝")) {
    return (
      <span className="inline-flex items-center gap-1.5 text-[12px] font-medium text-[#1677ff] dark:text-sky-400">
        <span className="flex size-5 shrink-0 items-center justify-center rounded-md bg-[#1677ff]/10 text-[#1677ff] dark:bg-sky-500/20 dark:text-sky-300">
          <Smartphone className="size-3" />
        </span>
        <span>{label}</span>
      </span>
    )
  }
  if (raw.includes("qq")) {
    return (
      <span className="inline-flex items-center gap-1.5 text-[12px] font-medium text-sky-600 dark:text-sky-400">
        <span className="flex size-5 shrink-0 items-center justify-center rounded-md bg-sky-500/12 text-sky-600 dark:bg-sky-500/20 dark:text-sky-300">
          <Smartphone className="size-3" />
        </span>
        <span>{label}</span>
      </span>
    )
  }
  if (raw.includes("wechat") || raw.includes("wx") || raw.includes("微信")) {
    return (
      <span className="inline-flex items-center gap-1.5 text-[12px] font-medium text-[#07c160] dark:text-emerald-400">
        <span className="flex size-5 shrink-0 items-center justify-center rounded-md bg-[#07c160]/10 text-[#07c160] dark:bg-emerald-500/20 dark:text-emerald-300">
          <QrCode className="size-3" />
        </span>
        <span>{label}</span>
      </span>
    )
  }
  if (raw.includes("bank") || raw.includes("card") || raw.includes("union") || raw.includes("银联") || raw.includes("银行")) {
    return (
      <span className="inline-flex items-center gap-1.5 text-[12px] font-medium text-amber-700 dark:text-amber-300">
        <span className="flex size-5 shrink-0 items-center justify-center rounded-md bg-amber-500/12 text-amber-600 dark:bg-amber-500/20 dark:text-amber-300">
          <Landmark className="size-3" />
        </span>
        <span>{label}</span>
      </span>
    )
  }
  return (
    <span className="inline-flex items-center gap-1.5 text-[12px] text-foreground/85">
      <span className="flex size-5 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground">
        <CreditCard className="size-3" />
      </span>
      <span>{label}</span>
    </span>
  )
}

function buildDailySeries(records: RelayRechargeVO[], days: number) {
  const paid = records.filter((item) => item.status === "PAID")
  const map = new Map<string, { amount: number; count: number }>()
  for (const item of paid) {
    const key = item.paidTime.slice(0, 10)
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

export function RelayKpiGrid({
  stats,
  records,
  loading,
}: {
  stats?: RelayRechargeStatsVO
  records: RelayRechargeVO[]
  loading: boolean
}) {
  const { momPercent, recent7Count, avgAmount } = useMemo(() => {
    const spark = buildDailySeries(records, 7)
    const paid = records.filter((item) => item.status === "PAID")

    const now = new Date()
    const curMonth = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, "0")}`
    const prevDate = new Date(now.getFullYear(), now.getMonth() - 1, 1)
    const prevMonth = `${prevDate.getFullYear()}-${String(prevDate.getMonth() + 1).padStart(2, "0")}`

    let curSum = 0
    let prevSum = 0
    for (const item of paid) {
      const ym = item.paidTime.slice(0, 7)
      if (ym === curMonth) curSum += Number(item.amount) || 0
      else if (ym === prevMonth) prevSum += Number(item.amount) || 0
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
      stats && stats.totalCount > 0 ? stats.totalAmount / stats.totalCount : 0

    return {
      momPercent: mom,
      recent7Count: count7,
      avgAmount: avg,
    }
  }, [records, stats])

  if (loading) {
    return (
      <section className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
        {Array.from({ length: 4 }).map((_, index) => (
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

  return (
    <section className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4 animate-content-enter">
      <div className={cardClass}>
        <div className="flex items-center justify-between gap-2">
          <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
            累计进货
          </span>
          <span className={pillClass}>均单 {formatMoney(avgAmount)}</span>
        </div>
        <MoneyValue value={stats?.totalAmount} />
        <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
          仅统计已到账
        </div>
      </div>

      <div className={cardClass}>
        <div className="flex items-center justify-between gap-2">
          <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
            本月进货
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
          按充值时间统计
        </div>
      </div>

      <div className={cardClass}>
        <div className="flex items-center justify-between gap-2">
          <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
            待到账
          </span>
          <span className={pillClass}>{stats?.pendingCount ?? 0} 笔</span>
        </div>
        <MoneyValue value={stats?.pendingAmount} muted={(stats?.pendingCount ?? 0) > 0} />
        <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
          {(stats?.pendingCount ?? 0) > 0 ? "存在未确认到账订单" : "全部充值已顺利到账"}
        </div>
      </div>

      <div className={cardClass}>
        <div className="flex items-center justify-between gap-2">
          <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
            台账笔数
          </span>
          <span className={pillClass}>近 7 天 +{recent7Count} 笔</span>
        </div>
        <div className="num mt-2 text-2xl font-semibold tracking-tight text-zinc-900 dark:text-foreground">
          {stats?.totalCount ?? "—"}
        </div>
        <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
          {stats?.lastPaidTime ? `最近 ${formatDate(stats.lastPaidTime)}` : "暂无已到账记录"}
        </div>
      </div>
    </section>
  )
}

export function RelayAnalyticsPanel({
  records,
  loading,
}: {
  records: RelayRechargeVO[]
  loading: boolean
}) {
  const [collapsed, setCollapsed] = useState(false)
  const [rangeDays, setRangeDays] = useState<7 | 30>(7)

  const trendSeries = useMemo(() => buildDailySeries(records, rangeDays), [records, rangeDays])

  const { platformShare, platformTotal } = useMemo(() => {
    const map = new Map<string, number>()
    for (const item of records) {
      if (item.status !== "PAID") continue
      map.set(item.platform, (map.get(item.platform) ?? 0) + (Number(item.amount) || 0))
    }
    const total = [...map.values()].reduce((sum, val) => sum + val, 0)
    const sorted = [...map.entries()].sort((a, b) => b[1] - a[1])

    const top = sorted.slice(0, sorted.length > 5 ? 4 : 5).map(([name, amount]) => ({
      name,
      amount: Number(amount.toFixed(2)),
      percent: total > 0 ? Math.round((amount / total) * 100) : 0,
      color: platformTheme(name).color,
    }))

    if (sorted.length > 5) {
      const rest = sorted.slice(4)
      const restAmount = rest.reduce((sum, [, amt]) => sum + amt, 0)
      top.push({
        name: `其他 (${rest.length} 个)`,
        amount: Number(restAmount.toFixed(2)),
        percent: total > 0 ? Math.max(1, Math.round((restAmount / total) * 100)) : 0,
        color: "#94a3b8",
      })
    }

    return { platformShare: top, platformTotal: sorted.length }
  }, [records])

  return (
    <Card className="gap-0 overflow-hidden py-0">
      <div className="flex items-center justify-between border-b border-border/80 px-4 py-2.5">
        <div className="flex items-center gap-2 text-[12px] font-medium text-foreground">
          <BarChart3 className="size-3.5 text-primary" />
          <span>充值趋势与平台分布</span>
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
              <span>近 {rangeDays} 天充值金额（已到账）</span>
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
                      <linearGradient id="relayTrendFill" x1="0" y1="0" x2="0" y2="1">
                        <stop offset="5%" stopColor="#6366f1" stopOpacity={0.22} />
                        <stop offset="95%" stopColor="#6366f1" stopOpacity={0} />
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
                      formatter={(value) => [formatMoney(Number(value)), "充值金额"]}
                      labelFormatter={(label) => `日期 ${label}`}
                    />
                    <Area
                      type="monotone"
                      dataKey="amount"
                      stroke="#6366f1"
                      strokeWidth={1.75}
                      fill="url(#relayTrendFill)"
                    />
                  </AreaChart>
                </ResponsiveContainer>
              )}
            </div>
          </div>

          <div className="border-t border-border/70 pt-3 lg:col-span-5 lg:border-t-0 lg:border-l lg:pt-0 lg:pl-4">
            <div className="mb-1.5 flex items-center justify-between text-[11px] text-muted-foreground">
              <span>各平台充值占比</span>
              {platformTotal > 0 && <span className="num">共 {platformTotal} 个平台</span>}
            </div>
            {loading ? (
              <Skeleton className="h-[156px] w-full rounded-lg" />
            ) : platformShare.length === 0 ? (
              <div className="flex h-[156px] items-center justify-center text-[12px] text-muted-foreground">
                暂无已到账平台数据
              </div>
            ) : (
              <div className="flex h-[156px] items-center gap-3">
                <div className="h-full w-[140px] shrink-0">
                  <ResponsiveContainer width="100%" height="100%">
                    <PieChart>
                      <Pie
                        data={platformShare}
                        dataKey="amount"
                        nameKey="name"
                        innerRadius={38}
                        outerRadius={58}
                        paddingAngle={3}
                      >
                        {platformShare.map((entry) => (
                          <Cell key={entry.name} fill={entry.color} stroke="none" />
                        ))}
                      </Pie>
                      <Tooltip
                        contentStyle={{
                          background: "var(--popover)",
                          border: "1px solid var(--border)",
                          borderRadius: "8px",
                          fontSize: "12px",
                        }}
                        formatter={(value) => [formatMoney(Number(value)), "累计充值"]}
                      />
                    </PieChart>
                  </ResponsiveContainer>
                </div>
                <div className="flex max-h-full flex-1 flex-col justify-center space-y-2.5 overflow-hidden pr-1">
                  {platformShare.map((entry) => (
                    <div key={entry.name} className="flex items-center justify-between gap-2 text-[12px]">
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

export function RelayDetailSheet({
  item,
  open,
  onOpenChange,
  channelLabel,
  canEdit,
  canDelete,
  onEdit,
  onDelete,
}: {
  item: RelayRechargeVO | null
  open: boolean
  onOpenChange: (open: boolean) => void
  channelLabel: string
  canEdit: boolean
  canDelete: boolean
  onEdit: (item: RelayRechargeVO) => void
  onDelete: (item: RelayRechargeVO) => void
}) {
  if (!item) return null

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
      <DialogContent className="gap-4 sm:max-w-lg">
        <DialogHeader className="border-b border-border pb-4">
          <div className="flex items-center gap-2 pr-6">
            <PlatformBadge platform={item.platform} />
            <Badge variant={relayStatusTone(item.status)}>
              {relayStatusLabels[item.status] ?? item.status}
            </Badge>
          </div>
          <DialogTitle className="mt-2 flex items-baseline gap-2">
            <span className="num text-2xl font-bold tracking-tight text-foreground">
              {formatMoney(item.amount)}
            </span>
            {item.creditAmount != null && (
              <span className="num text-[12px] font-normal text-muted-foreground">
                到账 {item.creditAmount} {item.creditCurrency}
              </span>
            )}
          </DialogTitle>
          <DialogDescription className="flex items-center gap-1.5 text-[12px]">
            <ReceiptText className="size-3.5" />
            充值凭证与订单详情
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-3">
          <div className="rounded-xl border border-border bg-muted/20 p-4">
            <dl className="grid gap-2.5 text-[12px]">
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">平台账号</dt>
                <dd className="font-mono font-medium text-foreground">{item.accountLabel || "—"}</dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">支付方式</dt>
                <dd>
                  <PaymentChannelBadge channel={item.paymentChannel} label={channelLabel} />
                </dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">采购单价</dt>
                <dd className="num font-medium text-foreground">
                  {item.unitCost == null ? "—" : `¥${Number(item.unitCost).toFixed(4)} / ${item.creditCurrency}`}
                </dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">充值时间</dt>
                <dd className="num text-foreground">{formatDateTime(item.paidTime)}</dd>
              </div>
              <div className="flex items-start justify-between gap-3">
                <dt className="shrink-0 text-muted-foreground">交易单号</dt>
                <dd className="flex items-center gap-1.5 text-right font-mono text-foreground">
                  <span className="break-all">{item.transactionNo || "—"}</span>
                  {item.transactionNo && (
                    <button
                      type="button"
                      onClick={() => void copyText(item.transactionNo!, "交易单号")}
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
                  <dt className="text-muted-foreground">创建时间</dt>
                  <dd className="num text-muted-foreground">{formatDateTime(item.createTime)}</dd>
                </div>
              )}
            </dl>
          </div>

          <div className="rounded-xl border border-border bg-muted/20 p-4">
            <div className="mb-1.5 text-[11px] font-medium text-muted-foreground uppercase">备注 / 凭证说明</div>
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
