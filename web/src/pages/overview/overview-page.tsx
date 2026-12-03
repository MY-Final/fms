import { useQuery, useQueryClient } from "@tanstack/react-query"
import {
  ArrowRight,
  BellRing,
  Box,
  CalendarClock,
  CircleDollarSign,
  CreditCard,
  FileClock,
  PackageCheck,
  Plus,
  ReceiptText,
  RefreshCw,
  ShoppingCart,
  TrendingUp,
  Wallet,
} from "lucide-react"
import { useNavigate } from "react-router-dom"
import { Cell, Pie, PieChart, ResponsiveContainer, Tooltip } from "recharts"

import { fetchAssetPage, fetchAssetStats } from "@/api/asset"
import { fetchBills } from "@/api/bill"
import { fetchTimeline } from "@/api/calendar"
import { fetchOperationLogs } from "@/api/log"
import { fetchShoppingItems } from "@/api/shopping"
import { fetchSubscriptionStats } from "@/api/subscription"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { ListItemSkeleton, Skeleton } from "@/components/ui/skeleton"
import { EmptyState } from "@/components/shared/empty-state"
import { PageHeader } from "@/components/shared/page-header"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { SummaryStrip } from "@/components/shared/summary-strip"
import { useAuth } from "@/lib/auth"
import {
  assetKindLabels,
  assetStatusLabels,
  billingCycleLabels,
  numeric,
  permissionCodes,
  subscriptionStatusLabels,
  timelineKindLabels,
  timelineModuleColors,
  timelineModuleLabels,
  timelineUpcomingKinds,
} from "@/lib/constants"
import { useDictionary } from "@/lib/dict"
import { daysUntil, dueLabel, formatMoney, todayIso } from "@/lib/format"
import { cn } from "@/lib/utils"
import type { TimelineEvent } from "@/types/calendar"

const chartColors = ["var(--chart-1)", "var(--chart-2)", "var(--chart-3)", "var(--chart-4)", "var(--chart-5)"]

export function OverviewPage() {
  const { user, hasPermission } = useAuth()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const canAssets = hasPermission(permissionCodes.assetQuery)
  const canSubscriptions = hasPermission(permissionCodes.subscriptionQuery)
  const canShopping = hasPermission(permissionCodes.shoppingQuery)
  const canBills = hasPermission(permissionCodes.billQuery)
  const canLogs = hasPermission(permissionCodes.logOperation)
  const categoryDict = useDictionary("subscription_category")

  const assetStatsQuery = useQuery({
    queryKey: ["overview", "asset-stats"],
    queryFn: fetchAssetStats,
    enabled: canAssets,
  })
  const recentAssetsQuery = useQuery({
    queryKey: ["overview", "recent-assets"],
    queryFn: () => fetchAssetPage({ current: 1, size: 5, sortBy: "createTime", sortOrder: "desc" }),
    enabled: canAssets,
  })
  const subscriptionStatsQuery = useQuery({
    queryKey: ["overview", "subscription-stats"],
    queryFn: fetchSubscriptionStats,
    enabled: canSubscriptions,
  })
  const shoppingQuery = useQuery({
    queryKey: ["overview", "shopping-todo"],
    queryFn: () => fetchShoppingItems({ status: "TODO" }),
    enabled: canShopping,
  })
  const billsQuery = useQuery({
    queryKey: ["overview", "bills"],
    queryFn: () => fetchBills({ status: "ACTIVE" }),
    enabled: canBills,
  })
  const logsQuery = useQuery({
    queryKey: ["overview", "logs"],
    queryFn: () => fetchOperationLogs({ current: 1, size: 6 }),
    enabled: canLogs,
  })
  // 未来 7 天的跨模块待关注事件（会员到期、账单应还、复诊、保修/权益到期等）
  const upcomingQuery = useQuery({
    queryKey: ["overview", "timeline", "upcoming"],
    queryFn: () => {
      const start = todayIso()
      const end = new Date()
      end.setDate(end.getDate() + 7)
      const offset = end.getTimezoneOffset() * 60_000
      return fetchTimeline({ startDate: start, endDate: new Date(end.getTime() - offset).toISOString().slice(0, 10) })
    },
  })

  const assetStats = assetStatsQuery.data
  const subscriptionStats = subscriptionStatsQuery.data
  const shoppingTodos = shoppingQuery.data ?? []
  const bills = billsQuery.data ?? []
  const logs = logsQuery.data?.records ?? []
  const upcomingEvents: TimelineEvent[] = (upcomingQuery.data?.items ?? [])
    .filter((event) => !event.past && timelineUpcomingKinds.has(event.kind))
    .slice(0, 8)
  const dueBills = bills.filter((bill) => {
    const days = daysUntil(bill.nextDueDate)
    return days != null && days <= 7
  })

  const attention = [
    {
      key: "assets",
      icon: Box,
      label: "临期资产",
      count: assetStats?.expiringCount ?? 0,
      to: "/assets",
      enabled: canAssets,
    },
    {
      key: "subscriptions",
      icon: CreditCard,
      label: "临期订阅",
      count: subscriptionStats?.expiringCount ?? 0,
      to: "/subscriptions",
      enabled: canSubscriptions,
    },
    {
      key: "bills",
      icon: Wallet,
      label: "七天内账单",
      count: dueBills.length,
      to: "/bills",
      enabled: canBills,
    },
    {
      key: "shopping",
      icon: ShoppingCart,
      label: "待买物品",
      count: shoppingTodos.length,
      to: "/shopping",
      enabled: canShopping,
    },
  ].filter((item) => item.enabled)

  const attentionCount = attention.reduce((sum, item) => sum + numeric(item.count), 0)
  const categories = (subscriptionStats?.categorySpend ?? []).map((item, index) => ({
    ...item,
    name: categoryDict.labelOf(item.category),
    fill: chartColors[index % chartColors.length],
  }))
  const upcoming = subscriptionStats?.upcoming ?? []

  const today = new Intl.DateTimeFormat("zh-CN", {
    year: "numeric",
    month: "long",
    day: "numeric",
    weekday: "long",
  }).format(new Date())

  const greeting = (() => {
    const hour = new Date().getHours()
    if (hour < 6) return "夜深了"
    if (hour < 12) return "早上好"
    if (hour < 18) return "下午好"
    return "晚上好"
  })()

  const isRefreshing =
    assetStatsQuery.isFetching ||
    recentAssetsQuery.isFetching ||
    subscriptionStatsQuery.isFetching ||
    shoppingQuery.isFetching ||
    billsQuery.isFetching ||
    logsQuery.isFetching

  return (
    <div className="grid gap-5">
      <PageHeader
        title="概览看板"
        description={
          <span>
            {greeting}，{user?.nickname} · {today} · {user?.tenantName}
          </span>
        }
        actions={
          <>
            <Button
              variant="outline"
              size="sm"
              disabled={isRefreshing}
              onClick={() => void queryClient.invalidateQueries({ queryKey: ["overview"] })}
            >
              <RefreshCw className={cn(isRefreshing && "animate-spin")} />
              刷新
            </Button>
            {canAssets && (
              <Button size="sm" onClick={() => navigate("/assets?new=1")}>
                <Plus />
                新增资产
              </Button>
            )}
            {canSubscriptions && (
              <Button variant="outline" size="sm" onClick={() => navigate("/subscriptions?new=1")}>
                <CreditCard />
                新增订阅
              </Button>
            )}
          </>
        }
      />

      {(assetStatsQuery.isError || recentAssetsQuery.isError || subscriptionStatsQuery.isError || shoppingQuery.isError || billsQuery.isError || logsQuery.isError || upcomingQuery.isError) && (
        <QueryErrorState
          compact
          title="部分概览数据加载失败"
          description="当前看板可能不完整，请重试刷新数据。"
          onRetry={() => void queryClient.invalidateQueries({ queryKey: ["overview"] })}
        />
      )}

      <SummaryStrip
        loading={(canAssets && assetStatsQuery.isLoading) || (canSubscriptions && subscriptionStatsQuery.isLoading)}
        items={[
          {
            label: "资产总数",
            value: canAssets ? (assetStats?.totalCount ?? "—") : "无权限",
            hint: canAssets
              ? `${assetStats?.expiringCount ?? 0} 件临期 · ${assetStats?.lentCount ?? 0} 件借出`
              : "资产模块未授权",
            icon: Box,
            onClick: canAssets ? () => navigate("/assets") : undefined,
          },
          {
            label: "资产总值",
            value: canAssets ? formatMoney(assetStats?.totalValue) : "无权限",
            hint: "按购入价统计 · 未含折旧",
            icon: CircleDollarSign,
            onClick: canAssets ? () => navigate("/assets") : undefined,
          },
          {
            label: "订阅月均",
            value: canSubscriptions ? formatMoney(subscriptionStats?.monthlyCostCny) : "无权限",
            hint: canSubscriptions
              ? `年化 ${formatMoney(subscriptionStats?.yearlyCostCny)}`
              : "订阅模块未授权",
            icon: CreditCard,
            onClick: canSubscriptions ? () => navigate("/subscriptions") : undefined,
          },
          {
            label: "30 天内续费",
            value: canSubscriptions ? (subscriptionStats?.upcomingCount ?? 0) : "无权限",
            hint: canSubscriptions
              ? `${subscriptionStats?.expiringCount ?? 0} 个已进入临期`
              : "订阅模块未授权",
            icon: CalendarClock,
            tone: (subscriptionStats?.upcomingCount ?? 0) > 0 ? "warning" : "default",
            onClick: canSubscriptions ? () => navigate("/subscriptions") : undefined,
          },
        ]}
      />

      <div
        className={cn(
          "flex flex-col gap-3 rounded-xl border px-4 py-3 sm:flex-row sm:items-center sm:justify-between",
          attentionCount > 0
            ? "border-amber-200/80 bg-amber-50/60 dark:border-amber-500/30 dark:bg-amber-950/25"
            : "border-border bg-card",
        )}
      >
        <div className="flex items-center gap-2.5">
          <span
            className={cn(
              "flex size-7 items-center justify-center rounded-lg",
              attentionCount > 0
                ? "bg-amber-100 text-amber-700 dark:bg-amber-500/20 dark:text-amber-300"
                : "bg-emerald-50 text-emerald-600 dark:bg-emerald-500/20 dark:text-emerald-300",
            )}
          >
            {attentionCount > 0 ? <BellRing className="size-4" /> : <PackageCheck className="size-4" />}
          </span>
          <div>
            <div className="text-[13px] font-medium text-foreground">
              {attentionCount > 0 ? "有需要关注的事项" : "一切正常"}
            </div>
            <div className="text-[11px] text-muted-foreground">
              {attentionCount > 0
                ? "临期、到期与待买事项已汇总，建议尽快处理。"
                : "当前没有临期资产、临期订阅、近期账单或待买物品。"}
            </div>
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-1.5">
          {attention.map((item) => {
            const hasItems = numeric(item.count) > 0
            return (
              <button
                key={item.key}
                type="button"
                onClick={() => navigate(item.to)}
                className={cn(
                  "inline-flex items-center gap-1.5 rounded-md border px-2.5 py-1 text-[11px] transition",
                  hasItems
                    ? "border-amber-300/70 bg-card text-foreground hover:border-primary/40 hover:bg-primary/[0.04] dark:border-amber-500/30"
                    : "border-border/60 bg-card/60 text-muted-foreground hover:border-border hover:text-foreground",
                )}
              >
                <item.icon className="size-3.5 text-muted-foreground" />
                {item.label}
                <span
                  className={cn(
                    "num font-semibold",
                    hasItems ? "text-amber-700 dark:text-amber-300" : "text-muted-foreground",
                  )}
                >
                  {item.count}
                </span>
              </button>
            )
          })}
        </div>
      </div>

      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <div>
            <CardTitle>未来 7 天待关注</CardTitle>
            <div className="mt-1 text-[11px] text-muted-foreground">
              会员到期、账单应还、复诊、保修与权益到期等跨模块事件
            </div>
          </div>
          <Button variant="ghost" size="sm" onClick={() => navigate("/calendar")}>
            查看日历 <ArrowRight />
          </Button>
        </CardHeader>
        <CardContent>
          {upcomingQuery.isLoading ? (
            <div className="grid gap-3">
              {Array.from({ length: 3 }).map((_, index) => (
                <Skeleton key={index} className="h-9 w-full" />
              ))}
            </div>
          ) : upcomingQuery.isError && !upcomingQuery.data ? (
            <QueryErrorState
              title="待关注事件加载失败"
              onRetry={() => void upcomingQuery.refetch()}
            />
          ) : upcomingEvents.length === 0 ? (
            <EmptyState
              icon={CalendarClock}
              title="未来 7 天没有待关注事件"
              description="会员续费、账单还款、复诊与资产到期前会出现在这里。"
            />
          ) : (
            <div className="grid gap-1.5 sm:grid-cols-2">
              {upcomingEvents.map((event) => (
                <button
                  key={`${event.sourceId}-${event.kind}`}
                  type="button"
                  onClick={() => navigate(event.linkPath)}
                  className="flex items-center gap-2.5 rounded-lg border border-border/60 px-3 py-2 text-left transition hover:border-primary/40 hover:bg-primary/[0.04]"
                >
                  <span
                    className="size-2 shrink-0 rounded-full"
                    style={{ background: timelineModuleColors[event.module] }}
                  />
                  <div className="min-w-0 flex-1">
                    <div className="truncate text-[12px] font-medium text-foreground">{event.title}</div>
                    <div className="mt-0.5 flex items-center gap-1.5 text-[10px] text-muted-foreground">
                      <span style={{ color: timelineModuleColors[event.module] }}>
                        {timelineModuleLabels[event.module]}
                      </span>
                      <span className="text-border">·</span>
                      <span>{timelineKindLabels[event.kind] ?? event.kind}</span>
                    </div>
                  </div>
                  <Badge variant={event.date <= todayIso() ? "warning" : "muted"}>
                    {event.date === todayIso() ? "今天" : `${daysUntil(event.date) ?? ""} 天`}
                  </Badge>
                </button>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      <div className="grid gap-4 xl:grid-cols-12">
        <Card className="xl:col-span-8">
          <CardHeader className="flex flex-row items-center justify-between">
            <div>
              <CardTitle>最近入库资产</CardTitle>
              <div className="mt-1 text-[11px] text-muted-foreground">按创建时间倒序，显示最近 5 件</div>
            </div>
            {canAssets && (
              <Button variant="ghost" size="sm" onClick={() => navigate("/assets")}>
                查看全部 <ArrowRight />
              </Button>
            )}
          </CardHeader>
          <CardContent className="px-0">
            {assetStatsQuery.isLoading || recentAssetsQuery.isLoading ? (
              <ListItemSkeleton rows={4} />
            ) : recentAssetsQuery.isError && !recentAssetsQuery.data ? (
              <QueryErrorState
                title="最近资产加载失败"
                onRetry={() => void recentAssetsQuery.refetch()}
              />
            ) : (recentAssetsQuery.data?.records ?? []).length === 0 ? (
              <EmptyState
                icon={Box}
                title="还没有资产"
                description="从一件常用物品开始，建立你的家庭资产台账。"
                action={
                  canAssets ? (
                    <Button size="sm" onClick={() => navigate("/assets?new=1")}>
                      <Plus /> 新增资产
                    </Button>
                  ) : undefined
                }
              />
            ) : (
              <div className="divide-y divide-border/70 animate-content-enter">
                {(recentAssetsQuery.data?.records ?? []).map((asset) => (
                  <button
                    key={asset.id}
                    type="button"
                    className="flex w-full items-center gap-3 px-5 py-3 text-left transition hover:bg-muted/35"
                    onClick={() => navigate(`/assets?detail=${asset.id}`)}
                  >
                    <span className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-muted/70 text-[11px] font-semibold text-muted-foreground">
                      {asset.name.slice(0, 1)}
                    </span>
                    <div className="min-w-0 flex-1">
                      <div className="truncate text-[13px] font-medium text-foreground">{asset.name}</div>
                      <div className="mt-0.5 flex items-center gap-2 text-[11px] text-muted-foreground">
                        <span>{assetKindLabels[asset.kind] ?? asset.kind}</span>
                        <span className="text-border">·</span>
                        <span>{asset.categoryName ?? "未分类"}</span>
                        {asset.brand && (
                          <>
                            <span className="text-border">·</span>
                            <span className="truncate">{asset.brand}</span>
                          </>
                        )}
                      </div>
                    </div>
                    <div className="hidden text-right sm:block">
                      <div className="num text-[13px] font-medium">{formatMoney(asset.purchasePrice)}</div>
                      <div className="text-[10px] text-muted-foreground">{asset.createTime?.slice(0, 10)}</div>
                    </div>
                    <Badge variant="muted">{assetStatusLabels[asset.status] ?? asset.status}</Badge>
                  </button>
                ))}
              </div>
            )}
          </CardContent>
        </Card>

        <Card className="xl:col-span-4">
          <CardHeader>
            <CardTitle>最近操作</CardTitle>
            <div className="mt-1 text-[11px] text-muted-foreground">租户内最近 6 条写操作</div>
          </CardHeader>
          <CardContent>
            {logsQuery.isLoading ? (
              <div className="grid gap-3.5">
                {Array.from({ length: 4 }).map((_, index) => (
                  <div key={index} className="flex items-start gap-3">
                    <Skeleton className="mt-1 size-2.5 shrink-0 rounded-full" />
                    <div className="min-w-0 flex-1 space-y-1.5">
                      <Skeleton className="h-3.5 w-3/5" />
                      <Skeleton className="h-2.5 w-4/5" />
                    </div>
                  </div>
                ))}
              </div>
            ) : logsQuery.isError && !logsQuery.data ? (
              <QueryErrorState title="操作记录加载失败" onRetry={() => void logsQuery.refetch()} />
            ) : logs.length === 0 ? (
              <EmptyState icon={FileClock} title="暂无操作记录" description="新增资产、修改订阅等操作会记录在这里。" />
            ) : (
              <div className="relative grid min-w-0 gap-3.5 animate-content-enter">
                <div className="absolute top-1 bottom-1 left-[5px] w-px bg-border" />
                {logs.map((log) => (
                  <div key={log.id} className="relative flex min-w-0 gap-3">
                    <span className="relative z-10 mt-1.5 size-[11px] shrink-0 rounded-full border-2 border-background bg-primary/70" />
                    <div className="min-w-0 flex-1">
                      <div className="flex items-center justify-between gap-2">
                        <div className="truncate text-[12px] font-medium text-foreground">
                          {log.module} · {log.action}
                        </div>
                        <span className="shrink-0 text-[10px] text-muted-foreground">
                          {log.operTime.slice(5, 16)}
                        </span>
                      </div>
                      <div className="mt-0.5 truncate text-[11px] text-muted-foreground">
                        {log.username ?? "系统"} · {log.path}
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>

        <Card className="xl:col-span-5">
          <CardHeader className="flex flex-row items-center justify-between">
            <div>
              <CardTitle>订阅支出结构</CardTitle>
              <div className="mt-1 text-[11px] text-muted-foreground">生效订阅的月均 CNY 成本</div>
            </div>
            <Badge variant="secondary">
              <TrendingUp className="size-3" />
              {formatMoney(subscriptionStats?.monthlyCostCny)}
            </Badge>
          </CardHeader>
          <CardContent>
            {subscriptionStatsQuery.isError && !subscriptionStatsQuery.data ? (
              <QueryErrorState
                title="订阅支出加载失败"
                onRetry={() => void subscriptionStatsQuery.refetch()}
              />
            ) : categories.length === 0 ? (
              <EmptyState icon={CreditCard} title="暂无生效订阅" description="新增订阅后，这里会展示分类支出结构。" />
            ) : (
              <div className="grid gap-4 sm:grid-cols-[150px_1fr] sm:items-center">
                <div className="h-[150px]">
                  <ResponsiveContainer width="100%" height="100%">
                    <PieChart>
                      <Pie
                        data={categories}
                        dataKey="monthlyCostCny"
                        nameKey="name"
                        innerRadius={45}
                        outerRadius={68}
                        paddingAngle={2}
                        strokeWidth={0}
                      >
                        {categories.map((entry) => (
                          <Cell key={entry.name} fill={entry.fill} />
                        ))}
                      </Pie>
                      <Tooltip
                        formatter={(value) => formatMoney(Number(value ?? 0))}
                        contentStyle={{
                          borderRadius: 8,
                          border: "1px solid var(--border)",
                          fontSize: 12,
                          background: "var(--card)",
                        }}
                      />
                    </PieChart>
                  </ResponsiveContainer>
                </div>
                <div className="grid gap-2">
                  {categories.slice(0, 5).map((item) => (
                    <div key={item.name} className="flex items-center gap-2">
                      <span className="size-2 rounded-full" style={{ background: item.fill }} />
                      <span className="min-w-0 flex-1 truncate text-[12px] text-foreground">{item.name}</span>
                      <span className="num text-[11px] text-muted-foreground">{item.count} 项</span>
                      <span className="num w-20 text-right text-[12px] font-medium">{formatMoney(item.monthlyCostCny)}</span>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </CardContent>
        </Card>

        <Card className="xl:col-span-4">
          <CardHeader className="flex flex-row items-center justify-between">
            <div>
              <CardTitle>即将续费</CardTitle>
              <div className="mt-1 text-[11px] text-muted-foreground">30 天内到期的生效订阅</div>
            </div>
            {canSubscriptions && (
              <Button variant="ghost" size="sm" onClick={() => navigate("/subscriptions")}>
                查看
              </Button>
            )}
          </CardHeader>
          <CardContent>
            {subscriptionStatsQuery.isError && !subscriptionStatsQuery.data ? (
              <QueryErrorState
                title="续费提醒加载失败"
                onRetry={() => void subscriptionStatsQuery.refetch()}
              />
            ) : upcoming.length === 0 ? (
              <EmptyState icon={CalendarClock} title="近期没有续费" description="未来 30 天内没有需要续费的订阅。" />
            ) : (
              <div className="grid gap-3">
                {upcoming.map((item) => {
                  const due = dueLabel(item.endDate)
                  return (
                    <div key={item.id} className="flex items-center justify-between gap-3">
                      <div className="min-w-0">
                        <div className="truncate text-[12px] font-medium text-foreground">{item.name}</div>
                        <div className="mt-0.5 text-[10px] text-muted-foreground">
                          {item.vendor} · 提前 {item.remindDays} 天提醒
                        </div>
                      </div>
                      <div className="text-right">
                        <div className="num text-[12px] font-medium">{formatMoney(item.price, item.currency)}</div>
                        <div
                          className={cn(
                            "text-[10px]",
                            due.tone === "danger" && "text-destructive",
                            due.tone === "warning" && "text-amber-600",
                            due.tone === "muted" && "text-muted-foreground",
                          )}
                        >
                          {due.text}
                        </div>
                      </div>
                    </div>
                  )
                })}
              </div>
            )}
          </CardContent>
        </Card>

        <Card className="xl:col-span-3">
          <CardHeader>
            <CardTitle>账单与待买</CardTitle>
            <div className="mt-1 text-[11px] text-muted-foreground">近期需要处理的家庭事项</div>
          </CardHeader>
          <CardContent className="grid gap-4">
            <div>
              <div className="mb-2 flex items-center justify-between">
                <span className="inline-flex items-center gap-1.5 text-[11px] font-medium text-muted-foreground">
                  <ReceiptText className="size-3.5" /> 近期账单
                </span>
                <Badge variant={dueBills.length > 0 ? "warning" : "muted"}>{dueBills.length}</Badge>
              </div>
              {billsQuery.isError && !billsQuery.data ? (
                <QueryErrorState
                  compact
                  title="近期账单加载失败"
                  onRetry={() => void billsQuery.refetch()}
                />
              ) : dueBills.length === 0 ? (
                <div className="text-[11px] text-muted-foreground">七天内没有到期账单。</div>
              ) : (
                <div className="grid gap-2">
                  {dueBills.slice(0, 3).map((bill) => (
                    <div key={bill.id} className="flex items-center justify-between gap-2 text-[11px]">
                      <span className="min-w-0 truncate text-foreground">{bill.name}</span>
                      <span className="shrink-0 text-amber-600">{dueLabel(bill.nextDueDate).text}</span>
                    </div>
                  ))}
                </div>
              )}
            </div>
            <div className="h-px bg-border" />
            <div>
              <div className="mb-2 flex items-center justify-between">
                <span className="inline-flex items-center gap-1.5 text-[11px] font-medium text-muted-foreground">
                  <ShoppingCart className="size-3.5" /> 待买物品
                </span>
                <Badge variant={shoppingTodos.length > 0 ? "info" : "muted"}>{shoppingTodos.length}</Badge>
              </div>
              {shoppingQuery.isError && !shoppingQuery.data ? (
                <QueryErrorState
                  compact
                  title="待买物品加载失败"
                  onRetry={() => void shoppingQuery.refetch()}
                />
              ) : shoppingTodos.length === 0 ? (
                <div className="text-[11px] text-muted-foreground">清单已清空。</div>
              ) : (
                <div className="grid gap-2">
                  {shoppingTodos.slice(0, 3).map((item) => (
                    <div key={item.id} className="flex items-center justify-between gap-2 text-[11px]">
                      <span className="min-w-0 truncate text-foreground">{item.name}</span>
                      <span className="num shrink-0 text-muted-foreground">
                        {item.quantity} {item.unit}
                      </span>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
