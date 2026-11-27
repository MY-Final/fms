import { useEffect, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  Coins,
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
import { PageHeader } from "@/components/shared/page-header"
import { SearchInput } from "@/components/shared/search-input"
import { DatePicker } from "@/components/shared/date-picker"
import { TablePagination } from "@/components/shared/table-pagination"
import { RelayFormDialog } from "@/pages/relay/relay-form-dialog"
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
  const [keyword, setKeyword] = useState("")
  const debouncedKeyword = useDebouncedValue(keyword, 350)
  const [status, setStatus] = useState("")
  const [platform, setPlatform] = useState("")
  const [fromDate, setFromDate] = useState("")
  const [toDate, setToDate] = useState("")
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(20)
  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<RelayRechargeVO | null>(null)
  const [detailItem, setDetailItem] = useState<RelayRechargeVO | null>(null)

  const canAdd = hasPermission(permissionCodes.relayAdd)
  const canEdit = hasPermission(permissionCodes.relayEdit)
  const canDelete = hasPermission(permissionCodes.relayDelete)

  useEffect(() => {
    if (searchParams.get("new") === "1" && canAdd) {
      setEditing(null)
      setFormOpen(true)
      setSearchParams({}, { replace: true })
    }
  }, [searchParams, setSearchParams, canAdd])

  const statsQuery = useQuery({ queryKey: ["relay-stats"], queryFn: fetchRelayRechargeStats })
  const platformsQuery = useQuery({ queryKey: ["relay-platforms"], queryFn: fetchRelayPlatforms })
  const analyticsQuery = useQuery({
    queryKey: ["relay-analytics"],
    queryFn: () => fetchRelayRechargePage({ current: 1, size: 200 }),
    staleTime: 60_000,
  })
  const listQuery = useQuery({
    queryKey: ["relay", page, size, debouncedKeyword, status, platform, fromDate, toDate],
    queryFn: () =>
      fetchRelayRechargePage({
        current: page,
        size,
        keyword: debouncedKeyword || undefined,
        status: status || undefined,
        platform: platform || undefined,
        fromDate: fromDate || undefined,
        toDate: toDate || undefined,
      }),
    placeholderData: (previous) => previous,
  })

  const stats = statsQuery.data
  const records = listQuery.data?.records ?? []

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
            <DatePicker
              value={fromDate}
              onChange={(value) => { setFromDate(value); setPage(1) }}
              className="w-[140px]"
              title="开始日期"
            />
            <span className="text-[11px] text-muted-foreground">至</span>
            <DatePicker
              value={toDate}
              onChange={(value) => { setToDate(value); setPage(1) }}
              className="w-[140px]"
              title="结束日期"
            />
            <Button
              variant="ghost"
              size="sm"
              onClick={() => {
                setKeyword("")
                setStatus("")
                setPlatform("")
                setFromDate("")
                setToDate("")
              }}
            >
              <SearchX /> 清空
            </Button>
          </div>
        </div>

        {listQuery.isLoading ? (
          <TableRowSkeleton rows={6} columns={7} />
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
            <Table>
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  <TableHead className="pl-4">平台 / 账号</TableHead>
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
                    <TableCell className="max-w-[230px] pl-4">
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
                      <Badge variant={relayStatusTone(item.status)}>
                        {relayStatusLabels[item.status] ?? item.status}
                      </Badge>
                    </TableCell>
                    <TableCell className="pr-4 text-right" onClick={(event) => event.stopPropagation()}>
                      <DropdownMenu>
                        <DropdownMenuTrigger asChild>
                          <Button variant="ghost" size="icon-sm" aria-label="充值操作">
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

      <RelayFormDialog open={formOpen} onOpenChange={setFormOpen} recharge={editing} onSaved={refresh} />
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
