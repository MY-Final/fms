import { useEffect, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  CheckSquare,
  Coins,
  Copy,
  MoreHorizontal,
  Pencil,
  Plus,
  SearchX,
  Trash2,
} from "lucide-react"
import { useSearchParams } from "react-router-dom"
import { toast } from "sonner"

import {
  deleteRelayRecharge,
  fetchRelayPlatforms,
  fetchRelayRechargePage,
  fetchRelayRechargeStats,
} from "@/api/relay"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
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
import { useConfirm } from "@/components/shared/confirm-dialog"
import { EmptyState } from "@/components/shared/empty-state"
import { MobileCard, MobileList } from "@/components/shared/mobile-card"
import { PageHeader } from "@/components/shared/page-header"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { SearchInput } from "@/components/shared/search-input"
import { DateRangePicker, type DateRangeValue } from "@/components/shared/date-range-picker"
import { dateRangeFromUrl } from "@/lib/date-range"
import { TablePagination } from "@/components/shared/table-pagination"
import { RelayFormDialog } from "@/pages/relay/relay-form-dialog"
import { RelaySettleDialog } from "@/pages/relay/relay-settle-dialog"
import { RelayInventoryPanel } from "@/pages/relay/inventory-panel"
import {
  PaymentChannelBadge,
  PlatformBadge,
  RelayAnalyticsPanel,
  RelayDetailSheet,
  RelayKpiGrid,
} from "@/pages/relay/relay-visuals"
import { useAuth } from "@/lib/auth"
import { relayStatusTone } from "@/lib/badges"
import { permissionCodes, relayStatusLabels } from "@/lib/constants"
import { useDictionary } from "@/lib/dict"
import { formatDateTime, formatMoney } from "@/lib/format"
import { useDebouncedValue } from "@/lib/use-debounced-value"
import { cn } from "@/lib/utils"
import type { RelayRechargeVO } from "@/types/relay"

export function RelayPage() {
  const { hasPermission } = useAuth()
  const confirm = useConfirm()
  const queryClient = useQueryClient()
  const [searchParams, setSearchParams] = useSearchParams()
  const channelDict = useDictionary("payment_channel")
  const [keyword, setKeyword] = useState(() => searchParams.get("q") ?? "")
  const debouncedKeyword = useDebouncedValue(keyword, 350)
  const [status, setStatus] = useState(() => searchParams.get("status") ?? "")
  const [platform, setPlatform] = useState("")
  const [settlementType, setSettlementType] = useState("")
  const [dateRange, setDateRange] = useState<DateRangeValue>(dateRangeFromUrl)
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(20)
  const [formOpen, setFormOpen] = useState(false)
  const [settleOpen, setSettleOpen] = useState(false)
  const [selectedIds, setSelectedIds] = useState<string[]>([])
  const [editing, setEditing] = useState<RelayRechargeVO | null>(null)
  const [duplicating, setDuplicating] = useState<RelayRechargeVO | null>(null)
  const [detailItem, setDetailItem] = useState<RelayRechargeVO | null>(null)

  const canAdd = hasPermission(permissionCodes.relayAdd)
  const canEdit = hasPermission(permissionCodes.relayEdit)
  const canDelete = hasPermission(permissionCodes.relayDelete)

  useEffect(() => {
    if (searchParams.get("new") === "1" && canAdd) {
      setEditing(null)
      setDuplicating(null)
      setFormOpen(true)
      setSearchParams({}, { replace: true })
    }
  }, [searchParams, setSearchParams, canAdd])

  useEffect(() => {
    const q = searchParams.get("q")
    if (q !== null) setKeyword(q)
  }, [searchParams])

  const statsQuery = useQuery({ queryKey: ["relay-stats"], queryFn: fetchRelayRechargeStats })
  const platformsQuery = useQuery({ queryKey: ["relay-platforms"], queryFn: fetchRelayPlatforms })
  const analyticsQuery = useQuery({
    queryKey: ["relay-analytics"],
    queryFn: () => fetchRelayRechargePage({ current: 1, size: 200 }),
    staleTime: 60_000,
  })
  const listQuery = useQuery({
    queryKey: ["relay", page, size, debouncedKeyword, status, platform, settlementType, dateRange.from, dateRange.to],
    queryFn: () =>
      fetchRelayRechargePage({
        current: page,
        size,
        keyword: debouncedKeyword || undefined,
        status: status || undefined,
        platform: platform || undefined,
        settlementType: settlementType || undefined,
        fromDate: dateRange.from || undefined,
        toDate: dateRange.to || undefined,
      }),
    placeholderData: (previous) => previous,
  })

  const stats = statsQuery.data
  const records = listQuery.data?.records ?? []
  const pendingRecords = records.filter((r) => r.status === "PENDING")
  const selectedItems = records.filter((r) => selectedIds.includes(r.id) && r.status === "PENDING")
  const allPendingSelected =
    pendingRecords.length > 0 && pendingRecords.every((r) => selectedIds.includes(r.id))

  const toggleSelect = (id: string, checked: boolean) => {
    setSelectedIds((prev) => (checked ? (prev.includes(id) ? prev : [...prev, id]) : prev.filter((x) => x !== id)))
  }

  const toggleSelectAllPending = (checked: boolean) => {
    const pendingIds = pendingRecords.map((r) => r.id)
    setSelectedIds((prev) =>
      checked
        ? Array.from(new Set([...prev, ...pendingIds]))
        : prev.filter((id) => !pendingIds.includes(id)),
    )
  }

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ["relay"] })
    void queryClient.invalidateQueries({ queryKey: ["relay-stats"] })
    void queryClient.invalidateQueries({ queryKey: ["relay-analytics"] })
    void queryClient.invalidateQueries({ queryKey: ["relay-platforms"] })
    void queryClient.invalidateQueries({ queryKey: ["overview"] })
  }

  const deleteMutation = useMutation({
    mutationFn: deleteRelayRecharge,
    onSuccess: () => {
      toast.success("充值记录已删除")
      refresh()
    },
  })

  const handleDelete = async (item: RelayRechargeVO) => {
    const ok = await confirm({
      title: `删除「${item.platform}」的充值记录？`,
      description: "记录会逻辑删除，统计会立即重新计算。",
      confirmText: "删除记录",
    })
    if (ok) deleteMutation.mutate(item.id)
  }

  return (
    <div className="grid gap-5">
      <PageHeader
        title="中转充值"
        actions={
          canAdd ? (
            <Button size="sm" onClick={() => { setEditing(null); setFormOpen(true) }}>
              <Plus /> 新增充值
            </Button>
          ) : undefined
        }
      />

      {(listQuery.isError || statsQuery.isError) && (
        <QueryErrorState
          compact
          title={listQuery.isError ? "充值列表加载失败" : "充值统计加载失败"}
          onRetry={() => {
            if (listQuery.isError) void listQuery.refetch()
            if (statsQuery.isError) void statsQuery.refetch()
          }}
        />
      )}

      <RelayKpiGrid
        stats={stats}
        records={analyticsQuery.data?.records ?? []}
        loading={statsQuery.isLoading}
      />

      <RelayAnalyticsPanel
        records={analyticsQuery.data?.records ?? []}
        loading={analyticsQuery.isLoading}
      />

      <RelayInventoryPanel canEdit={canEdit} />

      {(stats?.creditPendingByPlatform?.length ?? 0) > 0 && (
        <div className="flex flex-wrap items-center gap-2 rounded-xl border border-amber-500/30 bg-amber-500/5 px-4 py-2.5 text-[12px]">
          <span className="font-medium text-amber-700 dark:text-amber-300">
            供应商待结算（{stats?.pendingCount ?? 0} 笔，合计 {formatMoney(stats?.pendingAmount ?? 0)}）：
          </span>
          {stats?.creditPendingByPlatform.map((item) => (
            <button
              key={item.platform}
              type="button"
              onClick={() => {
                setPlatform(item.platform)
                setStatus("PENDING")
                setPage(1)
              }}
              className="inline-flex items-center gap-1.5 rounded-md border border-amber-500/30 bg-background px-2 py-0.5 text-[11px] transition-colors hover:bg-amber-500/10"
            >
              <span className="font-medium">{item.platform}</span>
              <span className="text-amber-700 dark:text-amber-300">
                {formatMoney(item.amount)}（{item.count} 笔）
              </span>
            </button>
          ))}
        </div>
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
              placeholder="搜索平台、账号、订单号或备注…"
              className="w-full sm:w-[280px]"
            />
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
                {Object.entries(relayStatusLabels).map(([value, label]) => (
                  <SelectItem key={value} value={value}>
                    {label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <Select
              value={platform || "all"}
              onValueChange={(value) => {
                setPlatform(value === "all" ? "" : value)
                setPage(1)
              }}
            >
              <SelectTrigger className="w-[150px]">
                <SelectValue placeholder="全部平台" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部平台</SelectItem>
                {(platformsQuery.data ?? []).map((value) => (
                  <SelectItem key={value} value={value}>
                    {value}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <Select
              value={settlementType || "all"}
              onValueChange={(value) => {
                setSettlementType(value === "all" ? "" : value)
                setPage(1)
              }}
            >
              <SelectTrigger className="w-[130px]">
                <SelectValue placeholder="结算方式" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部方式</SelectItem>
                <SelectItem value="PREPAID">现结</SelectItem>
                <SelectItem value="CREDIT">垫资月结</SelectItem>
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
                setStatus("")
                setPlatform("")
                setSettlementType("")
                setDateRange({ preset: "all", from: "", to: "" })
              }}
            >
              <SearchX /> 清空
            </Button>
            {canEdit && selectedItems.length > 0 && (
              <Button
                size="sm"
                className="ml-auto"
                onClick={() => setSettleOpen(true)}
              >
                <CheckSquare className="size-3.5" /> 批量结算 ({selectedItems.length} 笔)
              </Button>
            )}
          </div>
        </div>

        {listQuery.isLoading ? (
          <TableRowSkeleton rows={6} columns={7} />
        ) : listQuery.isError && !listQuery.data ? (
          <QueryErrorState
            title="充值列表加载失败"
            description="暂时无法读取充值记录，请稍后重试。"
            onRetry={() => void listQuery.refetch()}
          />
        ) : records.length === 0 ? (
          <EmptyState
            icon={Coins}
            title={debouncedKeyword || status || platform ? "没有匹配的充值记录" : "还没有充值记录"}
            description="记录一笔上游进货充值，统计已到账与待到账金额。"
            action={
              canAdd ? (
                <Button size="sm" onClick={() => { setEditing(null); setFormOpen(true) }}>
                  <Plus /> 新增充值
                </Button>
              ) : undefined
            }
          />
        ) : (
          <>
            <Table className="hidden md:table">
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  {canEdit && (
                    <TableHead className="w-10 pl-4">
                      <Checkbox
                        checked={allPendingSelected}
                        disabled={pendingRecords.length === 0}
                        onCheckedChange={(checked) => toggleSelectAllPending(Boolean(checked))}
                        aria-label="全选待结算记录"
                      />
                    </TableHead>
                  )}
                  <TableHead className={canEdit ? "" : "pl-4"}>平台 / 账号</TableHead>
                  <TableHead className="text-right">实付</TableHead>
                  <TableHead className="text-right">到账</TableHead>
                  <TableHead className="text-right">采购成本</TableHead>
                  <TableHead>充值时间</TableHead>
                  <TableHead>支付方式</TableHead>
                  <TableHead>状态</TableHead>
                  <TableHead className="w-12 pr-4 text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {records.map((item) => {
                  const isLarge = Number(item.amount) >= 50
                  return (
                  <TableRow
                    key={item.id}
                    onClick={() => setDetailItem(item)}
                    className="cursor-pointer transition-[background-color,box-shadow] duration-150 hover:bg-muted/45 hover:shadow-[0_2px_10px_rgba(15,23,42,0.04)]"
                  >
                    {canEdit && (
                      <TableCell className="pl-4" onClick={(e) => e.stopPropagation()}>
                        <Checkbox
                          checked={selectedIds.includes(item.id)}
                          disabled={item.status !== "PENDING"}
                          onCheckedChange={(checked) => toggleSelect(item.id, Boolean(checked))}
                          aria-label={`选择 ${item.platform}`}
                        />
                      </TableCell>
                    )}
                    <TableCell className={cn("max-w-[230px]", !canEdit && "pl-4")}>
                      <PlatformBadge platform={item.platform} />
                      <div className="mt-1 truncate text-[11px] text-muted-foreground">
                        {item.accountLabel || "—"}
                        {item.transactionNo ? ` · ${item.transactionNo}` : ""}
                      </div>
                    </TableCell>
                    <TableCell className="num text-right">
                      <span
                        className={cn(
                          "inline-flex items-center rounded-md px-1.5 py-0.5 font-semibold",
                          isLarge
                            ? "bg-primary/[0.07] text-primary dark:bg-primary/15"
                            : "text-foreground",
                        )}
                      >
                        {formatMoney(item.amount)}
                      </span>
                    </TableCell>
                    <TableCell className="num text-right">
                      {item.creditAmount == null ? "—" : `${item.creditAmount} ${item.creditCurrency}`}
                    </TableCell>
                    <TableCell className="num text-right">
                      {item.unitCost == null ? "—" : `¥${Number(item.unitCost).toFixed(4)}`}
                    </TableCell>
                    <TableCell>
                      <div className="num text-[12px]">{formatDateTime(item.paidTime)}</div>
                    </TableCell>
                    <TableCell>
                      <PaymentChannelBadge
                        channel={item.paymentChannel}
                        label={channelDict.labelOf(item.paymentChannel)}
                      />
                      {item.remark && (
                        <div className="mt-0.5 max-w-[180px] truncate text-[10px] text-muted-foreground">{item.remark}</div>
                      )}
                    </TableCell>
                    <TableCell>
                      <div className="flex flex-wrap items-center gap-1">
                        <Badge variant={relayStatusTone(item.status)}>
                          {relayStatusLabels[item.status] ?? item.status}
                        </Badge>
                        {item.settlementType === "CREDIT" && (
                          <Badge variant="muted">
                            垫资{item.settlementMonth ? ` ${item.settlementMonth}` : ""}
                          </Badge>
                        )}
                      </div>
                    </TableCell>
                    <TableCell className="pr-4 text-right" onClick={(event) => event.stopPropagation()}>
                      <DropdownMenu>
                        <DropdownMenuTrigger asChild>
                          <Button variant="ghost" size="icon-sm" aria-label="充值操作">
                            <MoreHorizontal />
                          </Button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end">
                          {canAdd && (
                            <DropdownMenuItem
                              onSelect={() => {
                                setEditing(null)
                                setDuplicating(item)
                                setFormOpen(true)
                              }}
                            >
                              <Copy /> 复制新建
                            </DropdownMenuItem>
                          )}
                          {canEdit && (
                            <DropdownMenuItem
                              onSelect={() => {
                                setDuplicating(null)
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
                              <DropdownMenuItem variant="destructive" onSelect={() => void handleDelete(item)}>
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
                  title={<PlatformBadge platform={item.platform} />}
                  subtitle={
                    [item.accountLabel, item.transactionNo].filter(Boolean).join(" · ") || undefined
                  }
                  badges={
                    <>
                      <Badge variant={relayStatusTone(item.status)}>
                        {relayStatusLabels[item.status] ?? item.status}
                      </Badge>
                      {item.settlementType === "CREDIT" && <Badge variant="muted">垫资</Badge>}
                    </>
                  }
                  fields={[
                    { label: "金额", value: formatMoney(item.amount), emphasis: true },
                    {
                      label: "信用额度",
                      value:
                        item.creditAmount == null
                          ? "—"
                          : `${item.creditAmount} ${item.creditCurrency}`,
                    },
                    { label: "支付时间", value: formatDateTime(item.paidTime) },
                    {
                      label: "单价成本",
                      value: item.unitCost == null ? "—" : `¥${Number(item.unitCost).toFixed(4)}`,
                    },
                  ]}
                  footer={
                    <>
                      <PaymentChannelBadge
                        channel={item.paymentChannel}
                        label={channelDict.labelOf(item.paymentChannel)}
                      />
                      {canEdit && (
                        <Checkbox
                          checked={selectedIds.includes(item.id)}
                          disabled={item.status !== "PENDING"}
                          onCheckedChange={(checked) => toggleSelect(item.id, Boolean(checked))}
                          aria-label={`选择 ${item.platform}`}
                        />
                      )}
                    </>
                  }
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

      <RelayFormDialog
        open={formOpen}
        onOpenChange={(open) => {
          setFormOpen(open)
          if (!open) setDuplicating(null)
        }}
        recharge={editing}
        duplicateFrom={duplicating}
        onSaved={refresh}
      />
      <RelaySettleDialog
        open={settleOpen}
        onOpenChange={setSettleOpen}
        items={selectedItems}
        onSettled={() => {
          setSelectedIds([])
          refresh()
        }}
      />
      <RelayDetailSheet
        item={detailItem}
        open={Boolean(detailItem)}
        onOpenChange={(open) => (!open ? setDetailItem(null) : undefined)}
        channelLabel={detailItem ? channelDict.labelOf(detailItem.paymentChannel) : ""}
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
