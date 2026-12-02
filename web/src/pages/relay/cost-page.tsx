import { useEffect, useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  BarChart3,
  ChevronDown,
  ChevronUp,
  Globe,
  HardDrive,
  MoreHorizontal,
  Pencil,
  Plus,
  ReceiptText,
  SearchX,
  Server,
  ShieldCheck,
  Trash2,
} from "lucide-react"
import { useSearchParams } from "react-router-dom"
import {
  Cell,
  Pie,
  PieChart,
  ResponsiveContainer,
  Tooltip,
} from "recharts"
import { toast } from "sonner"

import {
  deleteSiteCost,
  fetchSiteCostPage,
  fetchSiteCostStats,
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
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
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
import {
  costCycleLabels,
  costStatusLabels,
  costTypeLabels,
  permissionCodes,
} from "@/lib/constants"
import { daysUntil, formatDate, formatMoney } from "@/lib/format"
import { useDebouncedValue } from "@/lib/use-debounced-value"
import { cn } from "@/lib/utils"
import { CostFormDialog } from "@/pages/relay/cost-form-dialog"
import type { SiteOperatingCostVO } from "@/types/relay"

const TYPE_STYLE: Record<string, { color: string; pill: string; icon: typeof Server }> = {
  server: {
    color: "#6366f1",
    pill: "border-indigo-200/70 bg-indigo-50/70 text-indigo-700 dark:border-indigo-500/30 dark:bg-indigo-950/35 dark:text-indigo-300",
    icon: Server,
  },
  domain: {
    color: "#0d9488",
    pill: "border-teal-200/70 bg-teal-50/70 text-teal-700 dark:border-teal-500/30 dark:bg-teal-950/35 dark:text-teal-300",
    icon: Globe,
  },
  ssl: {
    color: "#8b5cf6",
    pill: "border-violet-200/70 bg-violet-50/70 text-violet-700 dark:border-violet-500/30 dark:bg-violet-950/35 dark:text-violet-300",
    icon: ShieldCheck,
  },
  storage: {
    color: "#0284c7",
    pill: "border-sky-200/70 bg-sky-50/70 text-sky-700 dark:border-sky-500/30 dark:bg-sky-950/35 dark:text-sky-300",
    icon: HardDrive,
  },
  other: {
    color: "#64748b",
    pill: "border-slate-200/80 bg-slate-50/80 text-slate-700 dark:border-slate-500/30 dark:bg-slate-900/50 dark:text-slate-300",
    icon: Server,
  },
}

function CostTypeBadge({ type }: { type: string }) {
  const cfg = TYPE_STYLE[type] ?? TYPE_STYLE.other
  const Icon = cfg.icon
  return (
    <span className={cn("inline-flex items-center gap-1.5 rounded-full border px-2 py-0.5 text-[11px] font-medium", cfg.pill)}>
      <Icon className="size-3" />
      {costTypeLabels[type] ?? type}
    </span>
  )
}

function MoneyValue({ value, warn = false }: { value: number | undefined; warn?: boolean }) {
  const num = Number(value ?? 0)
  const formatted = new Intl.NumberFormat("zh-CN", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(Number.isFinite(num) ? num : 0)

  return (
    <div
      className={cn(
        "num mt-2 text-2xl font-semibold tracking-tight",
        warn ? "text-amber-700 dark:text-amber-400" : "text-zinc-900 dark:text-foreground",
      )}
    >
      <span className="mr-0.5 text-base font-medium text-zinc-400 dark:text-muted-foreground">¥</span>
      {formatted}
    </div>
  )
}

export function CostPage() {
  const { hasPermission } = useAuth()
  const confirm = useConfirm()
  const queryClient = useQueryClient()
  const [searchParams, setSearchParams] = useSearchParams()
  const [keyword, setKeyword] = useState(() => searchParams.get("q") ?? "")
  const debouncedKeyword = useDebouncedValue(keyword, 350)
  const [costType, setCostType] = useState("")
  const [status, setStatus] = useState("")
  const [dateRange, setDateRange] = useState<DateRangeValue>(dateRangeFromUrl)
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(20)
  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<SiteOperatingCostVO | null>(null)
  const [detailItem, setDetailItem] = useState<SiteOperatingCostVO | null>(null)
  const [chartCollapsed, setChartCollapsed] = useState(false)

  const canAdd = hasPermission(permissionCodes.costAdd)
  const canEdit = hasPermission(permissionCodes.costEdit)
  const canDelete = hasPermission(permissionCodes.costDelete)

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

  const statsQuery = useQuery({ queryKey: ["relay-cost-stats"], queryFn: fetchSiteCostStats })
  const analyticsQuery = useQuery({
    queryKey: ["relay-cost-analytics"],
    queryFn: () => fetchSiteCostPage({ current: 1, size: 200 }),
    staleTime: 60_000,
  })
  const listQuery = useQuery({
    queryKey: ["relay-costs", page, size, debouncedKeyword, costType, status, dateRange.from, dateRange.to],
    queryFn: () =>
      fetchSiteCostPage({
        current: page,
        size,
        keyword: debouncedKeyword || undefined,
        costType: costType || undefined,
        status: status || undefined,
        fromDate: dateRange.from || undefined,
        toDate: dateRange.to || undefined,
      }),
    placeholderData: (previous) => previous,
  })

  const stats = statsQuery.data
  const records = listQuery.data?.records ?? []
  const analyticsRecords = analyticsQuery.data?.records ?? []

  const typeShare = useMemo(() => {
    const map = new Map<string, number>()
    for (const item of analyticsRecords) {
      map.set(item.costType, (map.get(item.costType) ?? 0) + (Number(item.cnyAmount) || 0))
    }
    const total = [...map.values()].reduce((sum, val) => sum + val, 0)
    return [...map.entries()]
      .sort((a, b) => b[1] - a[1])
      .map(([key, amount]) => ({
        key,
        name: costTypeLabels[key] ?? key,
        amount: Number(amount.toFixed(2)),
        percent: total > 0 ? Math.round((amount / total) * 100) : 0,
        color: (TYPE_STYLE[key] ?? TYPE_STYLE.other).color,
      }))
  }, [analyticsRecords])

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ["relay-costs"] })
    void queryClient.invalidateQueries({ queryKey: ["relay-cost-stats"] })
    void queryClient.invalidateQueries({ queryKey: ["relay-cost-analytics"] })
    void queryClient.invalidateQueries({ queryKey: ["relay-cost-providers"] })
  }

  const deleteMutation = useMutation({
    mutationFn: deleteSiteCost,
    onSuccess: () => {
      toast.success("运营成本记录已删除")
      refresh()
    },
  })

  const handleDelete = async (item: SiteOperatingCostVO) => {
    const ok = await confirm({
      title: `删除「${item.name}」？`,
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
        title="运营成本"
        actions={
          canAdd ? (
            <Button size="sm" onClick={() => { setEditing(null); setFormOpen(true) }}>
              <Plus /> 登记成本
            </Button>
          ) : undefined
        }
      />

      {(listQuery.isError || statsQuery.isError) && (
        <QueryErrorState
          compact
          title={listQuery.isError ? "成本列表加载失败" : "成本统计加载失败"}
          onRetry={() => {
            if (listQuery.isError) void listQuery.refetch()
            if (statsQuery.isError) void statsQuery.refetch()
          }}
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
                累计运营成本
              </span>
              <span className={pillClass}>{stats?.totalCount ?? 0} 笔</span>
            </div>
            <MoneyValue value={stats?.totalCnyAmount} />
            <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
              服务器 {formatMoney(stats?.serverCnyAmount)} · 域名 {formatMoney(stats?.domainCnyAmount)}
            </div>
          </div>

          <div className={cardClass}>
            <div className="flex items-center justify-between gap-2">
              <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
                月均摊成本
              </span>
              <span className={pillClass}>年化 {formatMoney((stats?.monthlyRunRate ?? 0) * 12)}</span>
            </div>
            <MoneyValue value={stats?.monthlyRunRate} />
            <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
              按生效中周期项目折算
            </div>
          </div>

          <div className={cardClass}>
            <div className="flex items-center justify-between gap-2">
              <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
                本月实付
              </span>
              <span className={pillClass}>当月账单</span>
            </div>
            <MoneyValue value={stats?.monthCnyAmount} />
            <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
              按付款日期统计
            </div>
          </div>

          <div className={cardClass}>
            <div className="flex items-center justify-between gap-2">
              <span className="text-[12px] font-medium text-zinc-500 dark:text-muted-foreground">
                30 天内到期
              </span>
              <span className={pillClass}>续费提醒</span>
            </div>
            <div
              className={cn(
                "num mt-2 text-2xl font-semibold tracking-tight",
                (stats?.expiringCount ?? 0) > 0
                  ? "text-amber-700 dark:text-amber-400"
                  : "text-zinc-900 dark:text-foreground",
              )}
            >
              {stats?.expiringCount ?? 0}
            </div>
            <div className="mt-1.5 text-[11px] text-zinc-400 dark:text-muted-foreground">
              {(stats?.expiringCount ?? 0) > 0 ? "建议及时续费服务器或域名" : "近期无到期基础设施"}
            </div>
          </div>
        </section>
      )}

      {typeShare.length > 0 && (
        <Card className="gap-0 overflow-hidden py-0">
          <div className="flex items-center justify-between border-b border-border/80 px-4 py-2.5">
            <div className="flex items-center gap-2 text-[12px] font-medium text-foreground">
              <BarChart3 className="size-3.5 text-primary" />
              <span>成本结构占比</span>
            </div>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              className="h-7 px-2 text-[11px] text-muted-foreground"
              onClick={() => setChartCollapsed((prev) => !prev)}
            >
              {chartCollapsed ? (
                <>
                  展开 <ChevronDown className="size-3.5" />
                </>
              ) : (
                <>
                  收起 <ChevronUp className="size-3.5" />
                </>
              )}
            </Button>
          </div>
          {!chartCollapsed && (
            <div className="flex h-[160px] items-center gap-6 p-4 animate-content-enter">
              <div className="h-full w-[140px] shrink-0">
                <ResponsiveContainer width="100%" height="100%">
                  <PieChart>
                    <Pie
                      data={typeShare}
                      dataKey="amount"
                      nameKey="name"
                      innerRadius={38}
                      outerRadius={58}
                      paddingAngle={3}
                    >
                      {typeShare.map((entry) => (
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
                      formatter={(value) => [formatMoney(Number(value)), "累计支出"]}
                    />
                  </PieChart>
                </ResponsiveContainer>
              </div>
              <div className="grid flex-1 gap-2 sm:grid-cols-2 lg:grid-cols-3">
                {typeShare.map((entry) => (
                  <div
                    key={entry.key}
                    className="flex items-center justify-between gap-2 rounded-lg border border-border/60 bg-muted/20 px-3 py-2 text-[12px]"
                  >
                    <div className="flex items-center gap-2">
                      <span className="size-2.5 shrink-0 rounded-full" style={{ background: entry.color }} />
                      <span className="font-medium text-foreground">{entry.name}</span>
                    </div>
                    <div className="num text-right">
                      <span className="font-medium text-foreground">{entry.percent}%</span>
                      <span className="ml-1.5 text-[11px] text-muted-foreground">{formatMoney(entry.amount)}</span>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}
        </Card>
      )}

      <Card className="gap-0 py-0">
        <div className="flex flex-col gap-3 border-b border-border p-4">
          <div className="flex flex-wrap items-center gap-2">
            <SearchInput
              value={keyword}
              onChange={(value) => {
                setKeyword(value)
                setPage(1)
              }}
              placeholder="搜索服务器、域名、服务商或备注…"
              className="w-full sm:w-[260px]"
            />
            <Select
              value={costType || "all"}
              onValueChange={(value) => {
                setCostType(value === "all" ? "" : value)
                setPage(1)
              }}
            >
              <SelectTrigger className="w-[125px]">
                <SelectValue placeholder="全部类型" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部类型</SelectItem>
                {Object.entries(costTypeLabels).map(([value, label]) => (
                  <SelectItem key={value} value={value}>
                    {label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <Select
              value={status || "all"}
              onValueChange={(value) => {
                setStatus(value === "all" ? "" : value)
                setPage(1)
              }}
            >
              <SelectTrigger className="w-[120px]">
                <SelectValue placeholder="全部状态" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部状态</SelectItem>
                {Object.entries(costStatusLabels).map(([value, label]) => (
                  <SelectItem key={value} value={value}>
                    {label}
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
                setCostType("")
                setStatus("")
                setDateRange({ preset: "all", from: "", to: "" })
                setPage(1)
              }}
            >
              <SearchX /> 清空
            </Button>
          </div>
        </div>

        {listQuery.isLoading ? (
          <TableRowSkeleton rows={6} columns={7} />
        ) : listQuery.isError && !listQuery.data ? (
          <QueryErrorState
            title="成本列表加载失败"
            description="暂时无法读取运营成本记录，请稍后重试。"
            onRetry={() => void listQuery.refetch()}
          />
        ) : records.length === 0 ? (
          <EmptyState
            icon={Server}
            title={debouncedKeyword || costType || status ? "没有匹配的成本记录" : "还没有运营成本记录"}
            description="登记服务器、域名、SSL 证书等固定基础设施开销，自动计算月均摊成本与到期提醒。"
            action={
              canAdd ? (
                <Button size="sm" onClick={() => { setEditing(null); setFormOpen(true) }}>
                  <Plus /> 登记成本
                </Button>
              ) : undefined
            }
          />
        ) : (
          <>
            <Table>
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  <TableHead className="pl-4">项目 / 服务商</TableHead>
                  <TableHead>类型</TableHead>
                  <TableHead>周期</TableHead>
                  <TableHead className="text-right">折合人民币</TableHead>
                  <TableHead>付款 / 到期</TableHead>
                  <TableHead>状态</TableHead>
                  <TableHead className="w-12 pr-4 text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {records.map((item) => {
                  const days = item.expireDate ? daysUntil(item.expireDate) : null
                  const isExpiring = item.status === "ACTIVE" && days != null && days >= 0 && days <= 30
                  return (
                    <TableRow
                      key={item.id}
                      onClick={() => setDetailItem(item)}
                      className="cursor-pointer transition-[background-color,box-shadow] duration-150 hover:bg-muted/45 hover:shadow-[0_2px_10px_rgba(15,23,42,0.04)]"
                    >
                      <TableCell className="max-w-[260px] pl-4">
                        <div className="truncate text-[13px] font-medium text-foreground">{item.name}</div>
                        <div className="mt-0.5 truncate text-[11px] text-muted-foreground">
                          {item.provider || "—"}
                          {item.remark ? ` · ${item.remark}` : ""}
                        </div>
                      </TableCell>
                      <TableCell>
                        <CostTypeBadge type={item.costType} />
                      </TableCell>
                      <TableCell className="text-[12px]">
                        {costCycleLabels[item.billingCycle] ?? item.billingCycle}
                      </TableCell>
                      <TableCell className="num text-right">
                        <div className="font-semibold text-foreground">{formatMoney(item.cnyAmount)}</div>
                        {item.currency !== "CNY" && (
                          <div className="text-[10px] text-muted-foreground">
                            {item.amount} {item.currency}
                          </div>
                        )}
                      </TableCell>
                      <TableCell>
                        <div className="num text-[12px]">{formatDate(item.paidDate)}</div>
                        {item.expireDate && (
                          <div
                            className={cn(
                              "num mt-0.5 text-[11px]",
                              isExpiring ? "font-medium text-amber-600 dark:text-amber-400" : "text-muted-foreground",
                            )}
                          >
                            到期 {formatDate(item.expireDate)}
                            {isExpiring ? ` (${days}天)` : ""}
                          </div>
                        )}
                      </TableCell>
                      <TableCell>
                        <Badge
                          variant={
                            item.status === "ACTIVE"
                              ? "success"
                              : item.status === "EXPIRED"
                                ? "warning"
                                : "muted"
                          }
                        >
                          {costStatusLabels[item.status] ?? item.status}
                        </Badge>
                      </TableCell>
                      <TableCell className="pr-4 text-right" onClick={(event) => event.stopPropagation()}>
                        <DropdownMenu>
                          <DropdownMenuTrigger asChild>
                            <Button variant="ghost" size="icon-sm" aria-label="成本操作">
                              <MoreHorizontal />
                            </Button>
                          </DropdownMenuTrigger>
                          <DropdownMenuContent align="end">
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
                  )
                })}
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

      <CostFormDialog
        open={formOpen}
        onOpenChange={setFormOpen}
        cost={editing}
        onSaved={refresh}
      />
      <CostDetailDialog
        item={detailItem}
        open={Boolean(detailItem)}
        onOpenChange={(open) => (!open ? setDetailItem(null) : undefined)}
        canEdit={canEdit}
        canDelete={canDelete}
        onEdit={(item) => {
          setEditing(item)
          setFormOpen(true)
        }}
        onDelete={(item) => void handleDelete(item)}
      />
    </div>
  )
}

function CostDetailDialog({
  item,
  open,
  onOpenChange,
  canEdit,
  canDelete,
  onEdit,
  onDelete,
}: {
  item: SiteOperatingCostVO | null
  open: boolean
  onOpenChange: (open: boolean) => void
  canEdit: boolean
  canDelete: boolean
  onEdit: (item: SiteOperatingCostVO) => void
  onDelete: (item: SiteOperatingCostVO) => void
}) {
  if (!item) return null
  const days = item.expireDate ? daysUntil(item.expireDate) : null
  const isExpiring = item.status === "ACTIVE" && days != null && days >= 0 && days <= 30

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader className="border-b border-border pb-4">
          <div className="flex flex-wrap items-center gap-2 pr-6">
            <CostTypeBadge type={item.costType} />
            <Badge
              variant={
                item.status === "ACTIVE"
                  ? "success"
                  : item.status === "EXPIRED"
                    ? "warning"
                    : "muted"
              }
            >
              {costStatusLabels[item.status] ?? item.status}
            </Badge>
          </div>
          <DialogTitle className="mt-2 flex items-baseline gap-2">
            <span className="num text-2xl font-bold tracking-tight text-foreground">
              {formatMoney(item.cnyAmount)}
            </span>
            {item.currency !== "CNY" && (
              <span className="num text-[12px] font-normal text-muted-foreground">
                原币 {item.amount} {item.currency}
              </span>
            )}
          </DialogTitle>
          <DialogDescription className="flex items-center gap-1.5 text-[12px]">
            <ReceiptText className="size-3.5" />
            {item.name}
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-3">
          <div className="rounded-xl border border-border bg-muted/20 p-4">
            <dl className="grid gap-2.5 text-[12px]">
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">服务商 / 厂商</dt>
                <dd className="font-medium text-foreground">{item.provider || "—"}</dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">计费周期</dt>
                <dd className="text-foreground">{costCycleLabels[item.billingCycle] ?? item.billingCycle}</dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">付款日期</dt>
                <dd className="num text-foreground">{formatDate(item.paidDate)}</dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">到期日期</dt>
                <dd
                  className={cn(
                    "num",
                    isExpiring ? "font-medium text-amber-600 dark:text-amber-400" : "text-foreground",
                  )}
                >
                  {item.expireDate ? `${formatDate(item.expireDate)}${isExpiring ? ` (${days}天后到期)` : ""}` : "—"}
                </dd>
              </div>
            </dl>
          </div>

          <div className="rounded-xl border border-border bg-muted/20 p-4">
            <div className="mb-1.5 text-[11px] font-medium text-muted-foreground uppercase">备注 / 实例与订单详情</div>
            <div className="text-[12px] leading-relaxed whitespace-pre-wrap break-all text-foreground">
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
