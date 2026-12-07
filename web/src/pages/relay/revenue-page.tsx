import { useEffect, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  BadgeCheck,
  CircleDollarSign,
  MoreHorizontal,
  Pencil,
  Plus,
  RefreshCw,
  SearchX,
  Trash2,
  Undo2,
  X,
} from "lucide-react"
import { useSearchParams } from "react-router-dom"
import { toast } from "sonner"

import { deleteSiteRevenue, fetchRelayCampaigns, fetchSiteRevenuePage, fetchSiteRevenueSites, fetchSiteRevenueStats, settleSiteRevenue, syncSiteRevenues } from "@/api/relay"
import { DateRangePicker, type DateRangeValue } from "@/components/shared/date-range-picker"
import { dateRangeFromUrl } from "@/lib/date-range"
import { EmptyState } from "@/components/shared/empty-state"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { MobileCard, MobileList } from "@/components/shared/mobile-card"
import { PageHeader } from "@/components/shared/page-header"
import { SearchInput } from "@/components/shared/search-input"
import { TablePagination } from "@/components/shared/table-pagination"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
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
import { TableRowSkeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { useAuth } from "@/lib/auth"
import { relayStatusTone } from "@/lib/badges"
import {
  permissionCodes,
  revenuePaymentLabels,
  revenueSourceLabels,
  revenueStatusLabels,
} from "@/lib/constants"
import { formatDateTime, formatMoney } from "@/lib/format"
import { invalidateRelayData } from "@/lib/relay-cache"
import { isQuotaGrant } from "@/lib/revenue"
import { useDebouncedValue } from "@/lib/use-debounced-value"
import { cn } from "@/lib/utils"
import { PaymentChannelBadge, PlatformBadge } from "@/pages/relay/relay-visuals"
import { RevenueFormDialog } from "@/pages/relay/revenue-form-dialog"
import {
  RevenueAnalyticsPanel,
  RevenueDetailDialog,
  RevenueKpiGrid,
  SourceBadge,
} from "@/pages/relay/revenue-visuals"
import type { SiteRevenueVO } from "@/types/relay"
import { useConfirm } from "@/components/shared/confirm-dialog"

export function RevenuePage() {
  const { hasPermission } = useAuth()
  const confirm = useConfirm()
  const queryClient = useQueryClient()
  const [searchParams, setSearchParams] = useSearchParams()
  const [keyword, setKeyword] = useState(() => searchParams.get("q") ?? "")
  const [customerName, setCustomerName] = useState(() => searchParams.get("customer") ?? "")
  const [campaign, setCampaign] = useState(() => searchParams.get("campaign") ?? "")
  const debouncedKeyword = useDebouncedValue(keyword, 350)
  const [status, setStatus] = useState("")
  const [source, setSource] = useState("")
  const [gift, setGift] = useState("")
  const [settled, setSettled] = useState("")
  const [siteName, setSiteName] = useState("")
  const [dateRange, setDateRange] = useState<DateRangeValue>(dateRangeFromUrl)
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(20)
  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<SiteRevenueVO | null>(null)
  const [detailItem, setDetailItem] = useState<SiteRevenueVO | null>(null)

  const canAdd = hasPermission(permissionCodes.revenueAdd)
  const canEdit = hasPermission(permissionCodes.revenueEdit)
  const canDelete = hasPermission(permissionCodes.revenueDelete)
  const canSync = hasPermission(permissionCodes.relaySync)

  const syncMutation = useMutation({
    mutationFn: syncSiteRevenues,
    onSuccess: (res) => {
      toast.success(
        `同步完成：新增 ${res.inserted} 条，跳过重复 ${res.skippedDuplicate} 条` +
          (res.repaired > 0 ? `，修正历史金额 ${res.repaired} 条` : "") +
          (res.skippedExcluded > 0 ? `，排除内部账号 ${res.skippedExcluded} 条` : "")
      )
      void invalidateRelayData(queryClient)
    },
  })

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
    const customer = searchParams.get("customer")
    if (customer !== null) setCustomerName(customer)
    const campaignParam = searchParams.get("campaign")
    if (campaignParam !== null) setCampaign(campaignParam)
  }, [searchParams])

  const statsQuery = useQuery({ queryKey: ["relay-revenue-stats"], queryFn: fetchSiteRevenueStats })
  const sitesQuery = useQuery({ queryKey: ["relay-revenue-sites"], queryFn: fetchSiteRevenueSites })
  const campaignsQuery = useQuery({ queryKey: ["relay-campaigns"], queryFn: fetchRelayCampaigns })
  const analyticsQuery = useQuery({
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
    staleTime: 60_000,
  })
  const listQuery = useQuery({
    queryKey: ["relay-revenues", page, size, debouncedKeyword, status, source, gift, settled, siteName, customerName, campaign, dateRange.from, dateRange.to],
    queryFn: () =>
      fetchSiteRevenuePage({
        current: page,
        size,
        keyword: debouncedKeyword || undefined,
        status: status || undefined,
        source: source || undefined,
        gift: gift || undefined,
        settled: settled || undefined,
        siteName: siteName || undefined,
        customerName: customerName || undefined,
        campaign: campaign || undefined,
        fromDate: dateRange.from || undefined,
        toDate: dateRange.to || undefined,
      }),
    placeholderData: (previous) => previous,
  })

  const stats = statsQuery.data
  const records = listQuery.data?.records ?? []

  const refresh = () => {
    void invalidateRelayData(queryClient)
  }

  const deleteMutation = useMutation({
    mutationFn: deleteSiteRevenue,
    onSuccess: () => {
      toast.success("收入记录已删除")
      refresh()
    },
  })

  const settleMutation = useMutation({
    mutationFn: (input: { id: string; settled: boolean }) => settleSiteRevenue(input.id, input.settled),
    onSuccess: (_data, input) => {
      toast.success(input.settled ? "已标记为回款" : "已撤销回款标记")
      refresh()
    },
  })

  const handleDelete = async (item: SiteRevenueVO) => {
    const ok = await confirm({
      title: `删除「${item.siteName}」的收款记录？`,
      description: "记录会逻辑删除，统计会立即重新计算。",
      confirmText: "删除记录",
    })
    if (ok) deleteMutation.mutate(item.id)
  }

  return (
    <div className="grid gap-5">
      <PageHeader
        title="站点收入"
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
                  <Plus /> 登记收入
                </Button>
              )}
            </div>
          ) : undefined
        }
      />

      <RevenueKpiGrid
        stats={stats}
        records={analyticsQuery.data?.records ?? []}
        loading={statsQuery.isLoading}
      />

      <RevenueAnalyticsPanel
        records={analyticsQuery.data?.records ?? []}
        loading={analyticsQuery.isLoading}
      />

      {(stats?.unsettledCount ?? 0) > 0 && (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-sky-200/70 bg-sky-50/60 px-4 py-2.5 text-[12px] text-sky-900 dark:border-sky-500/25 dark:bg-sky-950/20 dark:text-sky-200">
          <span>
            有 <b className="num">{stats?.unsettledCount}</b> 笔渠道收入共{" "}
            <b className="num">{formatMoney(stats?.unsettledAmount)}</b> 待结算（兑换码等先记账、后回款）
          </span>
          <Button
            size="sm"
            variant="outline"
            onClick={() => {
              setSettled("no")
              setPage(1)
            }}
          >
            只看待结算
          </Button>
        </div>
      )}

      {(listQuery.isError || statsQuery.isError || analyticsQuery.isError || campaignsQuery.isError) && (
        <QueryErrorState
          compact
          title={listQuery.isError ? "收入列表加载失败" : "收入数据加载失败"}
          onRetry={() => {
            if (listQuery.isError) void listQuery.refetch()
            if (statsQuery.isError) void statsQuery.refetch()
            if (analyticsQuery.isError) void analyticsQuery.refetch()
            if (campaignsQuery.isError) void campaignsQuery.refetch()
          }}
        />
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
              placeholder="搜索站点、用户、订单号或备注…"
              className="w-full sm:w-[260px]"
            />
            {customerName && (
              <Button
                variant="secondary"
                size="sm"
                onClick={() => {
                  setCustomerName("")
                  setPage(1)
                  setSearchParams({}, { replace: true })
                }}
              >
                客户：{customerName} <X className="size-3.5" />
              </Button>
            )}
            {campaign && (
              <Button
                variant="secondary"
                size="sm"
                onClick={() => {
                  setCampaign("")
                  setPage(1)
                  setSearchParams({}, { replace: true })
                }}
              >
                活动：{campaign} <X className="size-3.5" />
              </Button>
            )}
            <Select
              value={source || "all"}
              onValueChange={(value) => {
                setSource(value === "all" ? "" : value)
                setPage(1)
              }}
            >
              <SelectTrigger className="w-[125px]">
                <SelectValue placeholder="全部来源" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部来源</SelectItem>
                {Object.entries(revenueSourceLabels).map(([value, label]) => (
                  <SelectItem key={value} value={value}>
                    {label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <Select
              value={gift || "all"}
              onValueChange={(value) => {
                setGift(value === "all" ? "" : value)
                setPage(1)
              }}
            >
              <SelectTrigger className="w-[120px]">
                <SelectValue placeholder="全部类型" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部类型</SelectItem>
                <SelectItem value="no">仅收款</SelectItem>
                <SelectItem value="yes">仅赠送额度</SelectItem>
              </SelectContent>
            </Select>
            <Select
              value={settled || "all"}
              onValueChange={(value) => {
                setSettled(value === "all" ? "" : value)
                setPage(1)
              }}
            >
              <SelectTrigger className="w-[130px]">
                <SelectValue placeholder="全部结算" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部结算</SelectItem>
                <SelectItem value="no">待结算</SelectItem>
                <SelectItem value="yes">已结算</SelectItem>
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
                {Object.entries(revenueStatusLabels).map(([value, label]) => (
                  <SelectItem key={value} value={value}>
                    {label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <Select
              value={siteName || "all"}
              onValueChange={(value) => {
                setSiteName(value === "all" ? "" : value)
                setPage(1)
              }}
            >
              <SelectTrigger className="w-[135px]">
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
            {(campaignsQuery.data?.items.length ?? 0) > 0 && (
              <Select
                value={campaign || "all"}
                onValueChange={(value) => {
                  setCampaign(value === "all" ? "" : value)
                  setPage(1)
                }}
              >
                <SelectTrigger className="w-[150px]">
                  <SelectValue placeholder="全部活动" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">全部活动</SelectItem>
                  {campaignsQuery.data?.items.map((item) => (
                    <SelectItem key={item.campaign} value={item.campaign}>
                      {item.campaign}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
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
                setCustomerName("")
                setCampaign("")
                setSource("")
                setGift("")
                setSettled("")
                setStatus("")
                setSiteName("")
                setDateRange({ preset: "all", from: "", to: "" })
                setPage(1)
                setSearchParams({}, { replace: true })
              }}
            >
              <SearchX /> 清空
            </Button>
          </div>
        </div>

        {listQuery.isLoading ? (
          <TableRowSkeleton rows={6} columns={7} />
        ) : listQuery.isError ? (
          <QueryErrorState
            title="收入列表加载失败"
            description="暂时无法读取收入记录，请稍后重试。"
            onRetry={() => void listQuery.refetch()}
          />
        ) : records.length === 0 ? (
          <EmptyState
            icon={CircleDollarSign}
            title={
              debouncedKeyword || status || source || gift || settled || siteName || customerName || campaign
                ? "没有匹配的收入记录"
                : "还没有站点收入记录"
            }
            description="记录来自 kunrouter 等自建站点的用户充值、套餐订阅与兑换码收款。"
            action={
              canAdd ? (
                <Button size="sm" onClick={() => { setEditing(null); setFormOpen(true) }}>
                  <Plus /> 登记收入
                </Button>
              ) : undefined
            }
          />
        ) : (
          <>
            <Table className="hidden md:table">
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  <TableHead className="pl-4">站点 / 用户</TableHead>
                  <TableHead>来源</TableHead>
                  <TableHead className="text-right">实收</TableHead>
                  <TableHead className="text-right">发放额度</TableHead>
                  <TableHead>收款时间</TableHead>
                  <TableHead>支付方式</TableHead>
                  <TableHead>状态</TableHead>
                  <TableHead className="w-12 pr-4 text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {records.map((item) => {
                  const isLarge = Number(item.amount) >= 50
                  const grant = isQuotaGrant(item)
                  const paymentLabel = item.paymentMethod
                    ? revenuePaymentLabels[item.paymentMethod] ?? item.paymentMethod
                    : "—"
                  return (
                    <TableRow
                      key={item.id}
                      onClick={() => setDetailItem(item)}
                      className="cursor-pointer transition-[background-color,box-shadow] duration-150 hover:bg-muted/45 hover:shadow-[0_2px_10px_rgba(15,23,42,0.04)]"
                    >
                      <TableCell className="max-w-[230px] pl-4">
                        <PlatformBadge platform={item.siteName} />
                        <div className="mt-1 truncate text-[11px] text-muted-foreground">
                          {item.customerName || "匿名用户"}
                          {item.tradeNo ? ` · ${item.tradeNo}` : ""}
                        </div>
                      </TableCell>
                      <TableCell>
                        <div className="flex items-center gap-1.5">
                          <SourceBadge source={item.source} />
                          {grant && <Badge variant="warning">赠送</Badge>}
                        </div>
                      </TableCell>
                      <TableCell className="num text-right">
                        {grant ? (
                          <span className="text-[11px] text-muted-foreground">不计收入</span>
                        ) : (
                          <span
                            className={cn(
                              "inline-flex items-center rounded-md px-1.5 py-0.5 font-semibold",
                              isLarge
                                ? "bg-teal-500/10 text-teal-700 dark:bg-teal-500/20 dark:text-teal-300"
                                : "text-foreground",
                            )}
                          >
                            {formatMoney(item.amount)}
                          </span>
                        )}
                      </TableCell>
                      <TableCell className="num text-right">
                        {item.quotaAmount == null ? (
                          "—"
                        ) : (
                          <span
                            className={cn(
                              grant && "font-semibold text-amber-700 dark:text-amber-400",
                            )}
                          >
                            {item.quotaAmount} {item.quotaCurrency}
                          </span>
                        )}
                      </TableCell>
                      <TableCell>
                        <div className="num text-[12px]">{formatDateTime(item.receivedTime)}</div>
                      </TableCell>
                      <TableCell>
                        <PaymentChannelBadge channel={item.paymentMethod} label={paymentLabel} />
                        {item.remark && (
                          <div className="mt-0.5 max-w-[180px] truncate text-[10px] text-muted-foreground">
                            {item.remark}
                          </div>
                        )}
                      </TableCell>
                      <TableCell>
                        <div className="flex items-center gap-1.5">
                          <Badge variant={relayStatusTone(item.status)}>
                            {revenueStatusLabels[item.status] ?? item.status}
                          </Badge>
                          {!item.settled && <Badge variant="info">待结算</Badge>}
                        </div>
                      </TableCell>
                      <TableCell className="pr-4 text-right" onClick={(event) => event.stopPropagation()}>
                        <DropdownMenu>
                          <DropdownMenuTrigger asChild>
                            <Button variant="ghost" size="icon-sm" aria-label="收入操作">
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
                            {canEdit && (
                              <DropdownMenuItem
                                onSelect={() =>
                                  settleMutation.mutate({ id: item.id, settled: !item.settled })
                                }
                              >
                                {item.settled ? (
                                  <>
                                    <Undo2 /> 撤销回款标记
                                  </>
                                ) : (
                                  <>
                                    <BadgeCheck /> 标记已回款
                                  </>
                                )}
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
            <MobileList>
              {records.map((item) => (
                <MobileCard
                  key={item.id}
                  title={item.siteName}
                  subtitle={item.customerName ? `客户：${item.customerName}` : undefined}
                  badges={
                    <>
                      <Badge variant={relayStatusTone(item.status)}>
                        {revenueStatusLabels[item.status] ?? item.status}
                      </Badge>
                      <Badge variant="muted">
                        {revenueSourceLabels[item.source] ?? item.source}
                      </Badge>
                      {isQuotaGrant(item) && <Badge variant="warning">赠送</Badge>}
                      {!item.settled && <Badge variant="info">待结算</Badge>}
                    </>
                  }
                  fields={[
                    {
                      label: "实收金额",
                      value: isQuotaGrant(item) ? "赠送（不计收入）" : formatMoney(item.amount),
                      emphasis: true,
                    },
                    {
                      label: "额度",
                      value:
                        item.quotaAmount == null ? "—" : `${item.quotaAmount} ${item.quotaCurrency}`,
                    },
                    { label: "收款时间", value: formatDateTime(item.receivedTime) },
                    { label: "支付方式", value: item.paymentMethod ?? "—" },
                  ]}
                  onClick={() => setDetailItem(item)}
                />
              ))}
            </MobileList>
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

      <RevenueFormDialog
        open={formOpen}
        onOpenChange={setFormOpen}
        revenue={editing}
        onSaved={refresh}
      />
      <RevenueDetailDialog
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
