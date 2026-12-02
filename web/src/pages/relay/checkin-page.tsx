import { useEffect, useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  BarChart3,
  ChevronDown,
  ChevronUp,
  ExternalLink,
  Gift,
  Info,
  MoreHorizontal,
  Pencil,
  Plus,
  RefreshCw,
  SearchX,
  Trash2,
  Trophy,
  Users,
} from "lucide-react"
import { useNavigate, useSearchParams } from "react-router-dom"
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
  deleteSiteCheckin,
  fetchSiteCheckinDetails,
  fetchSiteCheckinLeaderboard,
  fetchSiteCheckinPage,
  fetchSiteCheckinSites,
  fetchSiteCheckinStats,
  syncSiteCheckins,
} from "@/api/relay"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { DateRangePicker, type DateRangeValue } from "@/components/shared/date-range-picker"
import { dateRangeFromUrl } from "@/lib/date-range"
import { EmptyState } from "@/components/shared/empty-state"
import { PageHeader } from "@/components/shared/page-header"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { SearchInput } from "@/components/shared/search-input"
import { TablePagination } from "@/components/shared/table-pagination"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Skeleton, TableRowSkeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { useAuth } from "@/lib/auth"
import { permissionCodes } from "@/lib/constants"
import { formatDate, formatDateTime, formatMoney } from "@/lib/format"
import { useDebouncedValue } from "@/lib/use-debounced-value"
import { cn } from "@/lib/utils"
import { CheckinFormDialog } from "@/pages/relay/checkin-form-dialog"
import { PlatformBadge } from "@/pages/relay/relay-visuals"
import type { SiteCheckinVO } from "@/types/relay"

function formatQuota(value: number | undefined) {
  const num = Number(value ?? 0)
  return new Intl.NumberFormat("zh-CN", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 4,
  }).format(Number.isFinite(num) ? num : 0)
}

export function CheckinPage() {
  const { hasPermission } = useAuth()
  const confirm = useConfirm()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [searchParams, setSearchParams] = useSearchParams()
  const [tab, setTab] = useState<"summary" | "leaderboard">("summary")
  const [keyword, setKeyword] = useState(() => searchParams.get("q") ?? "")
  const debouncedKeyword = useDebouncedValue(keyword, 350)
  const [siteName, setSiteName] = useState("")
  const [dateRange, setDateRange] = useState<DateRangeValue>(dateRangeFromUrl)
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(20)
  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<SiteCheckinVO | null>(null)
  const [detailTarget, setDetailTarget] = useState<{ siteName: string; date: string; count: number } | null>(null)
  const [chartCollapsed, setChartCollapsed] = useState(false)
  const [rangeDays, setRangeDays] = useState<7 | 30>(14 as never)

  const canAdd = hasPermission(permissionCodes.checkinAdd)
  const canEdit = hasPermission(permissionCodes.checkinEdit)
  const canDelete = hasPermission(permissionCodes.checkinDelete)
  const canSync = hasPermission(permissionCodes.relaySync)

  const syncMutation = useMutation({
    mutationFn: syncSiteCheckins,
    onSuccess: (res) => {
      toast.success(
        `同步完成：汇总 ${res.daysSynced} 天 / ${res.matchedLogs} 人次签到（${formatQuota(res.totalQuota)} 🥚）`
      )
      queryClient.invalidateQueries({ queryKey: ["site-checkins"] })
      queryClient.invalidateQueries({ queryKey: ["site-checkin-stats"] })
      queryClient.invalidateQueries({ queryKey: ["site-checkin-sites"] })
      queryClient.invalidateQueries({ queryKey: ["site-checkin-trend"] })
      queryClient.invalidateQueries({ queryKey: ["relay-checkins"] })
      queryClient.invalidateQueries({ queryKey: ["relay-checkin-stats"] })
      queryClient.invalidateQueries({ queryKey: ["relay-checkin-analytics"] })
      queryClient.invalidateQueries({ queryKey: ["relay-checkin-details"] })
      queryClient.invalidateQueries({ queryKey: ["relay-checkin-leaderboard"] })
    },
  })

  useEffect(() => {
    setRangeDays(7)
  }, [])

  useEffect(() => {
    if (searchParams.get("new") === "1" && canAdd) {
      setEditing(null)
      setFormOpen(true)
      setSearchParams({}, { replace: true })
    }
  }, [searchParams, setSearchParams, canAdd])

  useEffect(() => {
    const q = searchParams.get("q")
    if (q !== null) setKeyword(q)
  }, [searchParams])

  const statsQuery = useQuery({ queryKey: ["relay-checkin-stats"], queryFn: fetchSiteCheckinStats })
  const sitesQuery = useQuery({ queryKey: ["relay-checkin-sites"], queryFn: fetchSiteCheckinSites })
  const analyticsQuery = useQuery({
    queryKey: ["relay-checkin-analytics"],
    queryFn: () => fetchSiteCheckinPage({ current: 1, size: 200 }),
    staleTime: 60_000,
  })
  const listQuery = useQuery({
    queryKey: ["relay-checkins", page, size, debouncedKeyword, siteName, dateRange.from, dateRange.to],
    queryFn: () =>
      fetchSiteCheckinPage({
        current: page,
        size,
        keyword: debouncedKeyword || undefined,
        siteName: siteName || undefined,
        fromDate: dateRange.from || undefined,
        toDate: dateRange.to || undefined,
      }),
    placeholderData: (previous) => previous,
  })

  const leaderboardQuery = useQuery({
    queryKey: ["relay-checkin-leaderboard", debouncedKeyword, siteName, dateRange.from, dateRange.to],
    queryFn: () =>
      fetchSiteCheckinLeaderboard({
        keyword: debouncedKeyword || undefined,
        siteName: siteName || undefined,
        fromDate: dateRange.from || undefined,
        toDate: dateRange.to || undefined,
      }),
    enabled: tab === "leaderboard",
  })

  const detailsQuery = useQuery({
    queryKey: ["relay-checkin-details", detailTarget?.siteName, detailTarget?.date],
    queryFn: () =>
      fetchSiteCheckinDetails({
        siteName: detailTarget?.siteName,
        date: detailTarget?.date,
      }),
    enabled: Boolean(detailTarget),
  })

  const stats = statsQuery.data
  const records = listQuery.data?.records ?? []
  const analyticsRecords = analyticsQuery.data?.records ?? []

  const trendSeries = useMemo(() => {
    const days = rangeDays === 30 ? 30 : 7
    const map = new Map<string, { quota: number; count: number }>()
    for (const item of analyticsRecords) {
      const key = item.checkinDate.slice(0, 10)
      const prev = map.get(key) ?? { quota: 0, count: 0 }
      prev.quota += Number(item.quotaAmount) || 0
      prev.count += Number(item.checkinCount) || 0
      map.set(key, prev)
    }
    const now = new Date()
    const out: { date: string; label: string; quota: number; count: number }[] = []
    for (let i = days - 1; i >= 0; i -= 1) {
      const d = new Date(now)
      d.setDate(now.getDate() - i)
      const offset = d.getTimezoneOffset() * 60_000
      const iso = new Date(d.getTime() - offset).toISOString().slice(0, 10)
      const entry = map.get(iso) ?? { quota: 0, count: 0 }
      out.push({
        date: iso,
        label: iso.slice(5),
        quota: Number(entry.quota.toFixed(4)),
        count: entry.count,
      })
    }
    return out
  }, [analyticsRecords, rangeDays])

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ["relay-checkins"] })
    void queryClient.invalidateQueries({ queryKey: ["relay-checkin-stats"] })
    void queryClient.invalidateQueries({ queryKey: ["relay-checkin-analytics"] })
    void queryClient.invalidateQueries({ queryKey: ["relay-checkin-sites"] })
    void queryClient.invalidateQueries({ queryKey: ["relay-checkin-details"] })
    void queryClient.invalidateQueries({ queryKey: ["relay-checkin-leaderboard"] })
  }

  const deleteMutation = useMutation({
    mutationFn: deleteSiteCheckin,
    onSuccess: () => {
      toast.success("签到奖励记录已删除")
      refresh()
    },
  })

  const handleDelete = async (item: SiteCheckinVO) => {
    const ok = await confirm({
      title: `删除 ${formatDate(item.checkinDate)} 的签到奖励记录？`,
      description: "记录会逻辑删除，统计会立即重新计算。",
      confirmText: "删除记录",
    })
    if (ok) deleteMutation.mutate(item.id)
  }

  const cardClass =
    "rounded-xl border border-zinc-200/80 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.03)] dark:border-border dark:bg-card"
  const pillClass =
    "num inline-flex items-center gap-0.5 rounded-md bg-zinc-100 px-2 py-0.5 text-[11px] font-medium text-zinc-600 dark:bg-muted dark:text-muted-foreground"

  return (
    <div className="grid gap-5">
      <PageHeader
        title="签到奖励"
        description={
          <span className="inline-flex items-center gap-1.5">
            <Info className="size-3.5 text-muted-foreground" />
            仅作运营补贴与营销赠送额度统计，不重复计入现金支出
          </span>
        }
        actions={
          (canSync || canAdd) ? (
            <div className="flex items-center gap-2">
              {canSync && (
                <Button
                  size="sm"
                  variant="outline"
                  disabled={syncMutation.isPending}
                  onClick={() => syncMutation.mutate()}
                >
                  <RefreshCw className={cn("size-3.5", syncMutation.isPending && "animate-spin")} />
                  {syncMutation.isPending ? "同步中…" : "同步数据"}
                </Button>
              )}
              {canAdd && (
                <Button size="sm" onClick={() => { setEditing(null); setFormOpen(true) }}>
                  <Plus /> 登记签到奖励
                </Button>
              )}
            </div>
          ) : undefined
        }
      />

      {(statsQuery.isError || analyticsQuery.isError || (tab === "leaderboard" ? leaderboardQuery.isError : listQuery.isError)) && (
        <QueryErrorState
          compact
          title={statsQuery.isError ? "签到统计加载失败" : "签到数据加载失败"}
          onRetry={refresh}
        />
      )}

      {statsQuery.isLoading ? (
        <section className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
          {Array.from({ length: 4 }).map((_, index) => (
            <div key={index} className={cardClass}>
              <div className="flex items-center justify-between">
                <Skeleton className="h-3.5 w-16" />
                <Skeleton className="h-5 w-16 rounded-md" />
              </div>
              <Skeleton className="mt-3 h-7 w-28" />
              <Skeleton className="mt-2 h-3 w-24" />
            </div>
          ))}
        </section>
      ) : (
        <section className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4 animate-content-enter">
          <div className={cardClass}>
            <div className="flex items-center justify-between gap-2">
              <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
                累计奖励额度
              </span>
              <span className={pillClass}>{stats?.recordCount ?? 0} 条记录</span>
            </div>
            <div className="num mt-2 text-2xl font-semibold tracking-tight text-zinc-900 dark:text-foreground">
              {formatQuota(stats?.totalQuota)}
              <span className="ml-1 text-sm font-normal text-zinc-400">🥚</span>
            </div>
            <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
              累计发放的站点赠送额度
            </div>
          </div>

          <div className={cardClass}>
            <div className="flex items-center justify-between gap-2">
              <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
                本月奖励额度
              </span>
              <span className={pillClass}>{stats?.monthCheckins ?? 0} 人次</span>
            </div>
            <div className="num mt-2 text-2xl font-semibold tracking-tight text-zinc-900 dark:text-foreground">
              {formatQuota(stats?.monthQuota)}
              <span className="ml-1 text-sm font-normal text-zinc-400">🥚</span>
            </div>
            <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
              按签到日期统计
            </div>
          </div>

          <div className={cardClass}>
            <div className="flex items-center justify-between gap-2">
              <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
                折合参考成本
              </span>
              <span className={pillClass}>本月 {formatMoney(stats?.monthCost)}</span>
            </div>
            <div className="num mt-2 text-2xl font-semibold tracking-tight text-zinc-900 dark:text-foreground">
              <span className="mr-0.5 text-base font-medium text-zinc-400 dark:text-muted-foreground">¥</span>
              {new Intl.NumberFormat("zh-CN", { minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(
                Number(stats?.totalCost ?? 0),
              )}
            </div>
            <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
              仅作运营评估参考，不计现金支出
            </div>
          </div>

          <div className={cardClass}>
            <div className="flex items-center justify-between gap-2">
              <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
                累计签到人次
              </span>
              <span className={pillClass}>
                {stats?.lastCheckinDate ? `最近 ${formatDate(stats.lastCheckinDate)}` : "暂无记录"}
              </span>
            </div>
            <div className="num mt-2 text-2xl font-semibold tracking-tight text-zinc-900 dark:text-foreground">
              {stats?.totalCheckins ?? 0}
            </div>
            <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
              日均{" "}
              {stats?.recordCount
                ? (stats.totalCheckins / stats.recordCount).toFixed(1)
                : "0.0"}{" "}
              人次/条
            </div>
          </div>
        </section>
      )}

      <Card className="gap-0 overflow-hidden py-0">
        <div className="flex items-center justify-between border-b border-border/80 px-4 py-2.5">
          <div className="flex items-center gap-2 text-[12px] font-medium text-foreground">
            <BarChart3 className="size-3.5 text-primary" />
            <span>签到额度发放趋势</span>
          </div>
          <div className="flex items-center gap-2">
            {!chartCollapsed && (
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
              onClick={() => setChartCollapsed((prev) => !prev)}
            >
              {chartCollapsed ? (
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

        {!chartCollapsed && (
          <div className="p-4 animate-content-enter">
            <div className="mb-1.5 flex items-center justify-between text-[11px] text-muted-foreground">
              <span>近 {rangeDays} 天每日签到奖励额度</span>
              <span className="num">
                合计 {formatQuota(trendSeries.reduce((sum, item) => sum + item.quota, 0))} 🥚 ·{" "}
                {trendSeries.reduce((sum, item) => sum + item.count, 0)} 人次
              </span>
            </div>
            <div className="h-[156px] w-full">
              {analyticsQuery.isLoading ? (
                <Skeleton className="h-full w-full rounded-lg" />
              ) : (
                <ResponsiveContainer width="100%" height="100%">
                  <AreaChart data={trendSeries} margin={{ top: 6, right: 6, left: -18, bottom: 0 }}>
                    <defs>
                      <linearGradient id="checkinTrendFill" x1="0" y1="0" x2="0" y2="1">
                        <stop offset="5%" stopColor="#8b5cf6" stopOpacity={0.22} />
                        <stop offset="95%" stopColor="#8b5cf6" stopOpacity={0} />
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
                    />
                    <Tooltip
                      contentStyle={{
                        background: "var(--popover)",
                        border: "1px solid var(--border)",
                        borderRadius: "8px",
                        fontSize: "12px",
                      }}
                      formatter={(value) => [`${formatQuota(Number(value))} 🥚`, "发放额度"]}
                      labelFormatter={(label) => `日期 ${label}`}
                    />
                    <Area
                      type="monotone"
                      dataKey="quota"
                      stroke="#8b5cf6"
                      strokeWidth={1.75}
                      fill="url(#checkinTrendFill)"
                    />
                  </AreaChart>
                </ResponsiveContainer>
              )}
            </div>
          </div>
        )}
      </Card>

      <Card className="gap-0 py-0">
        <div className="flex flex-col gap-3 border-b border-border p-4">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <Tabs value={tab} onValueChange={(v) => setTab(v as "summary" | "leaderboard")}>
              <TabsList>
                <TabsTrigger value="summary" className="gap-1.5">
                  <Gift className="size-3.5" /> 每日汇总
                </TabsTrigger>
                <TabsTrigger value="leaderboard" className="gap-1.5">
                  <Trophy className="size-3.5" /> 签到排行
                </TabsTrigger>
              </TabsList>
            </Tabs>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <SearchInput
              value={keyword}
              onChange={(value) => {
                setKeyword(value)
                setPage(1)
              }}
              placeholder={tab === "leaderboard" ? "搜索用户名…" : "搜索站点、用户或备注…"}
              className="w-full sm:w-[260px]"
            />
            <Select
              value={siteName || "all"}
              onValueChange={(value) => {
                setSiteName(value === "all" ? "" : value)
                setPage(1)
              }}
            >
              <SelectTrigger className="w-[140px]">
                <SelectValue placeholder="全部站点" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部站点</SelectItem>
                {(sitesQuery.data ?? []).map((value) => (
                  <SelectItem key={value} value={value}>
                    {value}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <DateRangePicker
              value={dateRange}
              onChange={(next) => {
                setDateRange(next)
                setPage(1)
              }}
              clearable
            />
            <Button
              variant="ghost"
              size="sm"
              onClick={() => {
                setKeyword("")
                setSiteName("")
                setDateRange({ preset: "all", from: "", to: "" })
                setPage(1)
              }}
            >
              <SearchX /> 清空
            </Button>
          </div>
        </div>

        {tab === "leaderboard" ? (
          leaderboardQuery.isLoading ? (
            <TableRowSkeleton rows={6} columns={7} />
          ) : leaderboardQuery.isError && !leaderboardQuery.data ? (
            <QueryErrorState title="签到排行加载失败" onRetry={() => void leaderboardQuery.refetch()} />
          ) : (leaderboardQuery.data ?? []).length === 0 ? (
            <EmptyState
              icon={Trophy}
              title="暂无签到排行数据"
              description="点击右上角「同步数据」即可从上游系统日志拉取每个人的签到明细。"
            />
          ) : (
            <Table>
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  <TableHead className="w-16 pl-4">排名</TableHead>
                  <TableHead>用户名</TableHead>
                  <TableHead>站点</TableHead>
                  <TableHead className="text-right">签到次数</TableHead>
                  <TableHead className="text-right">累计领取</TableHead>
                  <TableHead className="text-right">参考成本</TableHead>
                  <TableHead>客户转化</TableHead>
                  <TableHead className="pr-4 text-right">最近签到</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {(leaderboardQuery.data ?? []).map((item) => (
                  <TableRow key={`${item.siteName}-${item.username}`}>
                    <TableCell className="pl-4">
                      <Badge
                        variant={item.rank <= 3 ? (item.rank === 1 ? "warning" : "info") : "muted"}
                        className="num"
                      >
                        #{item.rank}
                      </Badge>
                    </TableCell>
                    <TableCell className="font-medium">{item.username}</TableCell>
                    <TableCell>
                      <PlatformBadge platform={item.siteName} />
                    </TableCell>
                    <TableCell className="num text-right font-semibold">{item.checkinCount}</TableCell>
                    <TableCell className="num text-right font-semibold text-foreground">
                      {formatQuota(item.totalQuota)} 🥚
                    </TableCell>
                    <TableCell className="num text-right text-muted-foreground">
                      {formatMoney(item.totalEstimatedCost)}
                    </TableCell>
                    <TableCell>
                      {item.paidOrderCount > 0 ? (
                        <button
                          type="button"
                          onClick={() =>
                            navigate(`/relay/revenues?customer=${encodeURIComponent(item.username)}`, {
                              state: { from: { label: "签到奖励", to: "/relay/checkins" } },
                            })
                          }
                          className="inline-flex items-center gap-1 rounded-full transition-opacity hover:opacity-80"
                        >
                          <Badge variant="success" className="num gap-1">
                            已消费 {formatMoney(item.paidAmount)} · {item.paidOrderCount}单
                            <ExternalLink className="size-2.5" />
                          </Badge>
                        </button>
                      ) : (
                        <Badge variant="muted">纯签到</Badge>
                      )}
                    </TableCell>
                    <TableCell className="num pr-4 text-right text-[12px] text-muted-foreground">
                      {item.lastCheckinTime ? formatDateTime(item.lastCheckinTime) : "—"}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )
        ) : listQuery.isLoading ? (
          <TableRowSkeleton rows={6} columns={6} />
        ) : listQuery.isError && !listQuery.data ? (
          <QueryErrorState title="签到列表加载失败" onRetry={() => void listQuery.refetch()} />
        ) : records.length === 0 ? (
          <EmptyState
            icon={Gift}
            title={debouncedKeyword || siteName ? "没有匹配的签到记录" : "还没有签到奖励记录"}
            description="可按天汇总或逐条记录站点的签到赠送额度，用于评估运营补贴。"
            action={
              canAdd ? (
                <Button size="sm" onClick={() => { setEditing(null); setFormOpen(true) }}>
                  <Plus /> 登记签到奖励
                </Button>
              ) : undefined
            }
          />
        ) : (
          <>
            <Table>
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  <TableHead className="pl-4">站点 / 对象</TableHead>
                  <TableHead>签到日期</TableHead>
                  <TableHead className="text-right">签到人次</TableHead>
                  <TableHead className="text-right">奖励额度</TableHead>
                  <TableHead className="text-right">参考成本</TableHead>
                  <TableHead>备注</TableHead>
                  <TableHead className="w-12 pr-4 text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {records.map((item) => (
                  <TableRow
                    key={item.id}
                    className="cursor-pointer"
                    onClick={() =>
                      setDetailTarget({
                        siteName: item.siteName,
                        date: item.checkinDate.slice(0, 10),
                        count: item.checkinCount,
                      })
                    }
                  >
                    <TableCell className="max-w-[220px] pl-4">
                      <PlatformBadge platform={item.siteName} />
                      <div className="mt-1 truncate text-[11px] text-muted-foreground">
                        {item.customerName || "日汇总"}
                      </div>
                    </TableCell>
                    <TableCell className="num text-[12px]">{formatDate(item.checkinDate)}</TableCell>
                    <TableCell className="num text-right">
                      <span className="inline-flex items-center gap-1 font-medium text-primary">
                        <Users className="size-3" />
                        {item.checkinCount}
                      </span>
                    </TableCell>
                    <TableCell className="num text-right font-semibold text-foreground">
                      {formatQuota(item.quotaAmount)} {item.quotaCurrency}
                    </TableCell>
                    <TableCell className="num text-right text-muted-foreground">
                      {item.estimatedCost == null ? "—" : formatMoney(item.estimatedCost)}
                    </TableCell>
                    <TableCell className="max-w-[220px] truncate text-[12px] text-muted-foreground">
                      {item.remark || "—"}
                    </TableCell>
                    <TableCell className="pr-4 text-right" onClick={(e) => e.stopPropagation()}>
                      <DropdownMenu>
                        <DropdownMenuTrigger asChild>
                          <Button variant="ghost" size="icon-sm" aria-label="签到操作">
                            <MoreHorizontal />
                          </Button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end">
                          <DropdownMenuItem
                            onSelect={() =>
                              setDetailTarget({
                                siteName: item.siteName,
                                date: item.checkinDate.slice(0, 10),
                                count: item.checkinCount,
                              })
                            }
                          >
                            <Users /> 查看签到名单
                          </DropdownMenuItem>
                          {canEdit && (
                            <DropdownMenuItem
                              onSelect={() => {
                                setEditing(item)
                                setFormOpen(true)
                              }}
                            >
                              <Pencil /> 编辑
                            </DropdownMenuItem>
                          )}
                          {canDelete && (
                            <>
                              <DropdownMenuSeparator />
                              <DropdownMenuItem
                                variant="destructive"
                                onSelect={() => void handleDelete(item)}
                              >
                                <Trash2 /> 删除
                              </DropdownMenuItem>
                            </>
                          )}
                        </DropdownMenuContent>
                      </DropdownMenu>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
            <TablePagination
              total={listQuery.data?.total ?? 0}
              current={listQuery.data?.current ?? page}
              size={listQuery.data?.size ?? size}
              pages={listQuery.data?.pages ?? 0}
              onPageChange={setPage}
              onSizeChange={(next) => {
                setSize(next)
                setPage(1)
              }}
            />
          </>
        )}
      </Card>

      <CheckinFormDialog
        open={formOpen}
        onOpenChange={setFormOpen}
        checkin={editing}
        onSaved={refresh}
      />

      <Dialog open={Boolean(detailTarget)} onOpenChange={(open) => !open && setDetailTarget(null)}>
        <DialogContent className="sm:max-w-2xl">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <Users className="size-4 text-primary" />
              <span>当日签到名单</span>
              {detailTarget && (
                <Badge variant="muted" className="num">
                  {detailTarget.siteName} · {detailTarget.date}
                </Badge>
              )}
            </DialogTitle>
            <DialogDescription>
              展示当天同步自上游系统日志的用户签到明细（共 {detailsQuery.data?.length ?? detailTarget?.count ?? 0} 条）。
            </DialogDescription>
          </DialogHeader>

          <div className="scrollbar-thin max-h-[60dvh] overflow-y-auto rounded-lg border border-border">
            {detailsQuery.isLoading ? (
              <div className="grid gap-2 p-4">
                {Array.from({ length: 5 }).map((_, idx) => (
                  <Skeleton key={idx} className="h-9 w-full" />
                ))}
              </div>
            ) : (detailsQuery.data ?? []).length === 0 ? (
              <EmptyState
                icon={Users}
                title="暂无签到人员明细"
                description="请点击页面右上角「同步数据」，系统会自动拉取每位用户的签到记录。"
                className="py-10"
              />
            ) : (
              <Table>
                <TableHeader>
                  <TableRow className="hover:bg-transparent">
                    <TableHead className="pl-4">用户名</TableHead>
                    <TableHead>签到时间</TableHead>
                    <TableHead className="text-right">奖励额度</TableHead>
                    <TableHead className="pr-4 text-right">参考成本</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {(detailsQuery.data ?? []).map((row) => (
                    <TableRow key={row.id}>
                      <TableCell className="pl-4 font-medium">{row.username}</TableCell>
                      <TableCell className="num text-[12px] text-muted-foreground">
                        {row.checkinTime ? formatDateTime(row.checkinTime) : formatDate(row.checkinDate)}
                      </TableCell>
                      <TableCell className="num text-right font-semibold">
                        {formatQuota(row.quotaAmount)} {row.quotaCurrency}
                      </TableCell>
                      <TableCell className="num pr-4 text-right text-muted-foreground">
                        {row.estimatedCost == null ? "—" : formatMoney(row.estimatedCost)}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}
          </div>
        </DialogContent>
      </Dialog>
    </div>
  )
}
