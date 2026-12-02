import { useEffect, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { CalendarClock, CreditCard, Eye, MoreHorizontal, Pencil, Plus, ReceiptText, RotateCw, SearchX, Trash2, Upload } from "lucide-react"
import { useSearchParams } from "react-router-dom"
import { toast } from "sonner"

import {
  deletePayment,
  deleteSubscription,
  fetchPaymentPage,
  fetchSubscriptionPage,
  fetchSubscriptionStats,
} from "@/api/subscription"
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
import { Skeleton, TableRowSkeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { EmptyState } from "@/components/shared/empty-state"
import { ImportDialog } from "@/components/shared/import-dialog"
import { PageHeader } from "@/components/shared/page-header"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { SearchInput } from "@/components/shared/search-input"
import { DateRangePicker, type DateRangeValue } from "@/components/shared/date-range-picker"
import { dateRangeFromUrl } from "@/lib/date-range"
import { SummaryStrip } from "@/components/shared/summary-strip"
import { TablePagination } from "@/components/shared/table-pagination"
import { SubscriptionDetailDialog } from "@/pages/subscriptions/subscription-detail-dialog"
import { SubscriptionFormDialog } from "@/pages/subscriptions/subscription-form-dialog"
import { SubscriptionPaymentDialog } from "@/pages/subscriptions/subscription-payment-dialog"
import { ProviderMark } from "@/components/shared/provider-mark"
import { useAuth } from "@/lib/auth"
import { subscriptionStatusTone } from "@/lib/badges"
import {
  billingCycleLabels,
  permissionCodes,
  subscriptionStatusLabels,
} from "@/lib/constants"
import { useDictionary } from "@/lib/dict"
import { formatDate, formatMoney } from "@/lib/format"
import { useDebouncedValue } from "@/lib/use-debounced-value"
import { cn } from "@/lib/utils"
import type { SubscriptionItemVO, SubscriptionPaymentVO } from "@/types/subscription"

function statusLabel(effective: string) {
  return subscriptionStatusLabels[effective] ?? effective
}

export function SubscriptionsPage() {
  const { hasPermission } = useAuth()
  const confirm = useConfirm()
  const queryClient = useQueryClient()
  const [searchParams, setSearchParams] = useSearchParams()
  const categoryDict = useDictionary("subscription_category")
  const channelDict = useDictionary("payment_channel")

  const [tab, setTab] = useState("items")
  const [keyword, setKeyword] = useState(() => searchParams.get("q") ?? "")
  useEffect(() => {
    const q = searchParams.get("q")
    if (q !== null) setKeyword(q)
  }, [searchParams])
  const debouncedKeyword = useDebouncedValue(keyword, 350)
  const [category, setCategory] = useState("")
  const [status, setStatus] = useState("")
  const [cycle, setCycle] = useState("")
  const [sort, setSort] = useState("createTime:desc")
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(20)

  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<SubscriptionItemVO | null>(null)
  const [detail, setDetail] = useState<SubscriptionItemVO | null>(null)
  const [detailOpen, setDetailOpen] = useState(false)

  const [paymentKeyword, setPaymentKeyword] = useState("")
  const debouncedPaymentKeyword = useDebouncedValue(paymentKeyword, 350)
  const [paymentSubscription, setPaymentSubscription] = useState("")
  const [paymentRange, setPaymentRange] = useState<DateRangeValue>(dateRangeFromUrl)
  const [paymentPage, setPaymentPage] = useState(1)
  const [paymentSize, setPaymentSize] = useState(20)
  const [paymentDialogOpen, setPaymentDialogOpen] = useState(false)
  const [editingPayment, setEditingPayment] = useState<SubscriptionPaymentVO | null>(null)

  const [importOpen, setImportOpen] = useState(false)
  const canAdd = hasPermission(permissionCodes.subscriptionAdd)
  const canEdit = hasPermission(permissionCodes.subscriptionEdit)
  const canDelete = hasPermission(permissionCodes.subscriptionDelete)
  const canRenew = hasPermission(permissionCodes.subscriptionEdit)
  const canPayment = hasPermission(permissionCodes.paymentAdd)
  const canEditPayment = hasPermission(permissionCodes.paymentEdit)
  const canDeletePayment = hasPermission(permissionCodes.paymentDelete)

  useEffect(() => {
    if (searchParams.get("new") === "1" && canAdd) {
      setEditing(null)
      setFormOpen(true)
      setSearchParams({}, { replace: true })
    }
  }, [searchParams, setSearchParams, canAdd])

  const statsQuery = useQuery({ queryKey: ["subscription-stats"], queryFn: fetchSubscriptionStats })
  const [sortBy, sortOrder] = sort.split(":")
  const itemsQuery = useQuery({
    queryKey: ["subscriptions", page, size, debouncedKeyword, category, status, cycle, sort],
    queryFn: () =>
      fetchSubscriptionPage({
        current: page,
        size,
        keyword: debouncedKeyword || undefined,
        category: category || undefined,
        status: status || undefined,
        billingCycle: cycle || undefined,
        sortBy,
        sortOrder: sortOrder as "asc" | "desc",
      }),
    placeholderData: (previous) => previous,
  })

  const paymentsQuery = useQuery({
    queryKey: ["payments", paymentPage, paymentSize, debouncedPaymentKeyword, paymentSubscription, paymentRange.from, paymentRange.to],
    queryFn: () =>
      fetchPaymentPage({
        current: paymentPage,
        size: paymentSize,
        keyword: debouncedPaymentKeyword || undefined,
        subscriptionId: paymentSubscription || undefined,
        fromDate: paymentRange.from || undefined,
        toDate: paymentRange.to || undefined,
      }),
    placeholderData: (previous) => previous,
    enabled: tab === "payments",
  })

  const subscriptionOptionsQuery = useQuery({
    queryKey: ["subscription-options"],
    queryFn: () => fetchSubscriptionPage({ current: 1, size: 200 }),
  })

  const items = itemsQuery.data?.records ?? []
  const stats = statsQuery.data
  const payments = paymentsQuery.data?.records ?? []
  const subscriptionOptions = subscriptionOptionsQuery.data?.records ?? []
  const currentTabItems = tab === "items" ? items : payments

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ["subscriptions"] })
    void queryClient.invalidateQueries({ queryKey: ["subscription-stats"] })
    void queryClient.invalidateQueries({ queryKey: ["payments"] })
    void queryClient.invalidateQueries({ queryKey: ["subscription-detail"] })
    void queryClient.invalidateQueries({ queryKey: ["subscription-payments"] })
    void queryClient.invalidateQueries({ queryKey: ["subscription-options"] })
    void queryClient.invalidateQueries({ queryKey: ["overview"] })
  }

  const deleteMutation = useMutation({
    mutationFn: deleteSubscription,
    onSuccess: () => {
      toast.success("订阅已删除")
      refresh()
    },
  })

  const deletePaymentMutation = useMutation({
    mutationFn: deletePayment,
    onSuccess: () => {
      toast.success("缴费记录已删除")
      refresh()
    },
  })

  const handleDeleteSubscription = async (item: SubscriptionItemVO) => {
    const ok = await confirm({
      title: `删除订阅「${item.name}」？`,
      description: "订阅及关联缴费记录会一起逻辑删除。",
      confirmText: "删除订阅",
    })
    if (ok) deleteMutation.mutate(item.id)
  }

  const handleDeletePayment = async (payment: SubscriptionPaymentVO) => {
    const ok = await confirm({
      title: "删除缴费记录？",
      description: `${payment.paidDate} · ${formatMoney(payment.amountCny)}，删除后统计会重新计算。`,
      confirmText: "删除记录",
    })
    if (ok) deletePaymentMutation.mutate(payment.id)
  }

  const openCreate = () => {
    setEditing(null)
    setFormOpen(true)
  }

  const openEdit = (item: SubscriptionItemVO) => {
    setDetailOpen(false)
    setEditing(item)
    setFormOpen(true)
  }

  const openDetail = (item: SubscriptionItemVO) => {
    setDetail(item)
    setDetailOpen(true)
  }

  return (
    <div className="grid gap-5">
      <PageHeader
        title="会员订阅"
        actions={
          canAdd ? (
            <>
              <Button variant="outline" size="sm" onClick={() => setImportOpen(true)}>
                <Upload /> 批量导入
              </Button>
              <Button size="sm" onClick={openCreate}>
                <Plus /> 新增订阅
              </Button>
            </>
          ) : undefined
        }
      />

      <ImportDialog
        open={importOpen}
        onOpenChange={setImportOpen}
        title="批量导入订阅"
        description="支持 .xlsx 或 .csv 文件（最大 10MB，最多 5000 行）。导入只写订阅本身，不生成首期缴费记录。"
        templateUrl="/subscription/items/import/template"
        importUrl="/subscription/items/import"
        templatePrefix="subscription-import-template"
        successLabel="订阅"
        onImported={() => void queryClient.invalidateQueries()}
      />


      <SummaryStrip
        items={[
          {
            label: "生效订阅",
            value: stats?.activeCount ?? "—",
            hint: `${stats?.expiringCount ?? 0} 个临期 · ${stats?.pausedCount ?? 0} 个暂停`,
            icon: CreditCard,
          },
          {
            label: "月均成本",
            value: formatMoney(stats?.monthlyCostCny),
            hint: `年化 ${formatMoney(stats?.yearlyCostCny)}`,
          },
          {
            label: "30 天内续费",
            value: stats?.upcomingCount ?? "—",
            hint: "未来 30 天到期的订阅",
            icon: CalendarClock,
            tone: (stats?.upcomingCount ?? 0) > 0 ? "warning" : "default",
          },
          {
            label: "累计已付",
            value: formatMoney(stats?.totalPaidCny),
            hint: `今年 ${formatMoney(stats?.thisYearPaidCny)} · ${stats?.paymentCount ?? 0} 笔`,
          },
        ]}
      />

      {(itemsQuery.isError || statsQuery.isError) && (
        <QueryErrorState
          compact
          title={itemsQuery.isError ? "订阅列表加载失败" : "订阅统计加载失败"}
          onRetry={() => {
            if (itemsQuery.isError) void itemsQuery.refetch()
            if (statsQuery.isError) void statsQuery.refetch()
          }}
        />
      )}

      <Card className="gap-0 py-0">
        <Tabs
          value={tab}
          onValueChange={(value) => {
            setTab(value)
            setPage(1)
            setPaymentPage(1)
          }}
          className="gap-0"
        >
          <div className="flex flex-col gap-3 border-b border-border p-4 xl:flex-row xl:items-center xl:justify-between">
            <TabsList>
              <TabsTrigger value="items">
                <CreditCard className="size-3.5" /> 订阅列表
              </TabsTrigger>
              <TabsTrigger value="payments">
                <ReceiptText className="size-3.5" /> 缴费记录
              </TabsTrigger>
            </TabsList>
            {tab === "items" ? (
              <div className="flex flex-1 flex-wrap items-center justify-end gap-2">
                <SearchInput
                  value={keyword}
                  onChange={(value) => {
                    setKeyword(value)
                    setPage(1)
                  }}
                  placeholder="搜索名称、服务商、账号或标签…"
                  className="w-full sm:w-[260px]"
                />
                <Select
                  value={category || "all"}
                  onValueChange={(value) => {
                    setCategory(value === "all" ? "" : value)
                    setPage(1)
                  }}
                >
                  <SelectTrigger className="w-[130px]">
                    <SelectValue placeholder="全部分类" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">全部分类</SelectItem>
                    {categoryDict.items.map((item) => (
                      <SelectItem key={item.id} value={item.itemValue}>
                        {item.itemLabel}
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
                  <SelectTrigger className="w-[130px]">
                    <SelectValue placeholder="全部状态" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">全部状态</SelectItem>
                    {["ACTIVE", "EXPIRING", "EXPIRED", "PAUSED", "CANCELLED"].map((value) => (
                      <SelectItem key={value} value={value}>
                        {subscriptionStatusLabels[value]}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Select
                  value={cycle || "all"}
                  onValueChange={(value) => {
                    setCycle(value === "all" ? "" : value)
                    setPage(1)
                  }}
                >
                  <SelectTrigger className="w-[120px]">
                    <SelectValue placeholder="全部周期" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">全部周期</SelectItem>
                    {Object.entries(billingCycleLabels).map(([value, label]) => (
                      <SelectItem key={value} value={value}>
                        {label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Select
                  value={sort}
                  onValueChange={(value) => {
                    setSort(value)
                    setPage(1)
                  }}
                >
                  <SelectTrigger className="w-[140px]">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="createTime:desc">最近创建</SelectItem>
                    <SelectItem value="updateTime:desc">最近修改</SelectItem>
                    <SelectItem value="endDate:asc">到期日最近</SelectItem>
                    <SelectItem value="price:desc">价格从高到低</SelectItem>
                    <SelectItem value="name:asc">名称 A-Z</SelectItem>
                  </SelectContent>
                </Select>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => {
                    setKeyword("")
                    setCategory("")
                    setStatus("")
                    setCycle("")
                    setSort("createTime:desc")
                  }}
                >
                  <SearchX /> 清空
                </Button>
              </div>
            ) : (
              <div className="flex flex-1 flex-wrap items-center justify-end gap-2">
                <SearchInput
                  value={paymentKeyword}
                  onChange={(value) => {
                    setPaymentKeyword(value)
                    setPaymentPage(1)
                  }}
                  placeholder="搜索备注或交易号…"
                  className="w-full sm:w-[220px]"
                />
                <Select
                  value={paymentSubscription || "all"}
                  onValueChange={(value) => {
                    setPaymentSubscription(value === "all" ? "" : value)
                    setPaymentPage(1)
                  }}
                >
                  <SelectTrigger className="w-[170px]">
                    <SelectValue placeholder="全部订阅" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">全部订阅</SelectItem>
                    {subscriptionOptions.map((item) => (
                      <SelectItem key={item.id} value={item.id}>
                        {item.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <DateRangePicker
                  value={paymentRange}
                  onChange={(next) => {
                    setPaymentRange(next)
                    setPaymentPage(1)
                  }}
                  clearable
                />
                {canPayment && (
                  <Button size="sm" onClick={() => { setEditingPayment(null); setPaymentDialogOpen(true) }}>
                    <Plus /> 新增缴费
                  </Button>
                )}
              </div>
            )}
          </div>

          <TabsContent value="items" className="m-0">
            {itemsQuery.isLoading ? (
              <TableRowSkeleton rows={7} columns={7} />
            ) : itemsQuery.isError && !itemsQuery.data ? (
              <QueryErrorState
                title="订阅列表加载失败"
                description="暂时无法读取订阅记录，请稍后重试。"
                onRetry={() => void itemsQuery.refetch()}
              />
            ) : items.length === 0 ? (
              <EmptyState
                icon={CreditCard}
                title={debouncedKeyword || category || status ? "没有匹配的订阅" : "还没有订阅"}
                description={
                  debouncedKeyword || category || status
                    ? "调整搜索或筛选条件再试试。"
                    : "新增第一个订阅，开始管理月均与年化成本。"
                }
                action={
                  canAdd ? (
                    <Button size="sm" onClick={openCreate}>
                      <Plus /> 新增订阅
                    </Button>
                  ) : undefined
                }
              />
            ) : (
              <>
                <Table>
                  <TableHeader>
                    <TableRow className="hover:bg-transparent">
                      <TableHead className="pl-4">订阅</TableHead>
                      <TableHead>分类</TableHead>
                      <TableHead>周期</TableHead>
                      <TableHead className="text-right">价格</TableHead>
                      <TableHead className="text-right">月均 CNY</TableHead>
                      <TableHead>到期日</TableHead>
                      <TableHead>状态</TableHead>
                      <TableHead className="w-12 pr-4 text-right">操作</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {items.map((item) => (
                      <TableRow key={item.id}>
                        <TableCell className="max-w-[240px] pl-4">
                          <button
                            type="button"
                            className="group flex w-full max-w-full items-center gap-2.5 text-left"
                            onClick={() => openDetail(item)}
                          >
                            <ProviderMark
                              vendor={item.vendor}
                              name={item.name}
                              website={item.website}
                              size={34}
                            />
                            <span className="min-w-0">
                              <div className="truncate text-[13px] font-medium group-hover:text-primary">{item.name}</div>
                              <div className="mt-0.5 truncate text-[11px] text-muted-foreground">
                                {item.vendor}
                                {item.plan ? ` · ${item.plan}` : ""}
                              </div>
                            </span>
                          </button>
                        </TableCell>
                        <TableCell>
                          <Badge variant="secondary">{categoryDict.labelOf(item.category)}</Badge>
                        </TableCell>
                        <TableCell>{billingCycleLabels[item.billingCycle] ?? item.billingCycle}</TableCell>
                        <TableCell className="num text-right">
                          {formatMoney(item.price, item.currency)}
                          {item.currency !== "CNY" && (
                            <div className="text-[10px] text-muted-foreground">汇率 {item.exchangeRate}</div>
                          )}
                        </TableCell>
                        <TableCell className="num text-right font-medium">{formatMoney(item.monthlyCostCny)}</TableCell>
                        <TableCell>
                          <div className="text-[12px]">{formatDate(item.endDate)}</div>
                          <div
                            className={cn(
                              "mt-0.5 text-[10px]",
                              item.daysLeft != null && item.daysLeft <= 7
                                ? "font-medium text-destructive"
                                : "text-muted-foreground",
                            )}
                          >
                            {item.daysLeft == null ? "买断" : item.daysLeft < 0 ? `已过期 ${Math.abs(item.daysLeft)} 天` : `${item.daysLeft} 天后`}
                          </div>
                        </TableCell>
                        <TableCell>
                          <Badge variant={subscriptionStatusTone(item.effectiveStatus)}>
                            {statusLabel(item.effectiveStatus)}
                          </Badge>
                        </TableCell>
                        <TableCell className="pr-4 text-right">
                          <DropdownMenu>
                            <DropdownMenuTrigger asChild>
                              <Button variant="ghost" size="icon-sm" aria-label="订阅操作">
                                <MoreHorizontal />
                              </Button>
                            </DropdownMenuTrigger>
                            <DropdownMenuContent align="end">
                              <DropdownMenuItem onSelect={() => openDetail(item)}>
                                <Eye /> 查看详情
                              </DropdownMenuItem>
                              {canEdit && (
                                <DropdownMenuItem onSelect={() => openEdit(item)}>
                                  <Pencil /> 编辑
                                </DropdownMenuItem>
                              )}
                              {canRenew && item.billingCycle !== "LIFETIME" && (
                                <DropdownMenuItem
                                  onSelect={() => {
                                    setDetail(item)
                                    setDetailOpen(true)
                                  }}
                                >
                                  <RotateCw /> 续费
                                </DropdownMenuItem>
                              )}
                              {canDelete && (
                                <>
                                  <DropdownMenuSeparator />
                                  <DropdownMenuItem variant="destructive" onSelect={() => void handleDeleteSubscription(item)}>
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
                  total={itemsQuery.data?.total ?? 0}
                  current={itemsQuery.data?.current ?? page}
                  size={itemsQuery.data?.size ?? size}
                  pages={itemsQuery.data?.pages ?? 0}
                  onPageChange={setPage}
                  onSizeChange={(next) => {
                    setSize(next)
                    setPage(1)
                  }}
                />
              </>
            )}
          </TabsContent>

          <TabsContent value="payments" className="m-0">
            {paymentsQuery.isLoading ? (
              <div className="grid gap-2 p-4">
                {Array.from({ length: 6 }).map((_, index) => (
                  <Skeleton key={index} className="h-11 w-full" />
                ))}
              </div>
            ) : payments.length === 0 ? (
              <EmptyState
                icon={ReceiptText}
                title="没有缴费记录"
                description="缴费记录可以从订阅详情或这里新增，每条记录都会保存汇率与手续费快照。"
                action={
                  canPayment ? (
                    <Button size="sm" onClick={() => { setEditingPayment(null); setPaymentDialogOpen(true) }}>
                      <Plus /> 新增缴费
                    </Button>
                  ) : undefined
                }
              />
            ) : (
              <>
                <Table>
                  <TableHeader>
                    <TableRow className="hover:bg-transparent">
                      <TableHead className="pl-4">订阅</TableHead>
                      <TableHead className="text-right">原币金额</TableHead>
                      <TableHead className="text-right">折算 CNY</TableHead>
                      <TableHead>支付日期</TableHead>
                      <TableHead>周期</TableHead>
                      <TableHead>渠道</TableHead>
                      <TableHead className="w-20 pr-4 text-right">操作</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {payments.map((payment) => (
                      <TableRow key={payment.id}>
                        <TableCell className="pl-4">
                          <div className="flex items-center gap-2.5">
                            <ProviderMark
                              vendor={payment.subscriptionVendor}
                              name={payment.subscriptionName}
                              size={28}
                            />
                            <div className="min-w-0">
                              <div className="truncate text-[13px] font-medium">{payment.subscriptionName ?? "—"}</div>
                              <div className="truncate text-[10px] text-muted-foreground">{payment.subscriptionVendor ?? ""}</div>
                            </div>
                          </div>
                        </TableCell>
                        <TableCell className={`num text-right ${Number(payment.amount) < 0 ? "text-emerald-600" : ""}`}>
                          {formatMoney(payment.amount, payment.currency)}
                        </TableCell>
                        <TableCell className={`num text-right font-medium ${Number(payment.amountCny) < 0 ? "text-emerald-600" : ""}`}>
                          {formatMoney(payment.amountCny)}
                        </TableCell>
                        <TableCell>{formatDate(payment.paidDate)}</TableCell>
                        <TableCell className="text-[11px] text-muted-foreground">
                          {formatDate(payment.periodStart)} ~ {formatDate(payment.periodEnd)}
                        </TableCell>
                        <TableCell>{channelDict.labelOf(payment.paymentChannel)}</TableCell>
                        <TableCell className="pr-4 text-right">
                          <div className="flex justify-end gap-0.5">
                            {canEditPayment && (
                              <Button
                                variant="ghost"
                                size="icon-sm"
                                title="编辑"
                                onClick={() => { setEditingPayment(payment); setPaymentDialogOpen(true) }}
                              >
                                <Pencil />
                              </Button>
                            )}
                            {canDeletePayment && (
                              <Button
                                variant="ghost"
                                size="icon-sm"
                                className="text-muted-foreground hover:text-destructive"
                                title="删除"
                                onClick={() => void handleDeletePayment(payment)}
                              >
                                <Trash2 />
                              </Button>
                            )}
                          </div>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
                <TablePagination
                  total={paymentsQuery.data?.total ?? 0}
                  current={paymentsQuery.data?.current ?? paymentPage}
                  size={paymentsQuery.data?.size ?? paymentSize}
                  pages={paymentsQuery.data?.pages ?? 0}
                  onPageChange={setPaymentPage}
                  onSizeChange={(next) => {
                    setPaymentSize(next)
                    setPaymentPage(1)
                  }}
                />
              </>
            )}
          </TabsContent>
        </Tabs>
      </Card>

      <SubscriptionFormDialog
        open={formOpen}
        onOpenChange={setFormOpen}
        subscription={editing}
        onSaved={refresh}
      />
      <SubscriptionDetailDialog
        open={detailOpen}
        onOpenChange={setDetailOpen}
        subscription={detail}
        onEdit={openEdit}
        onChanged={refresh}
      />
      <SubscriptionPaymentDialog
        open={paymentDialogOpen}
        onOpenChange={(next) => {
          setPaymentDialogOpen(next)
          if (!next) setEditingPayment(null)
        }}
        payment={editingPayment}
        onSaved={refresh}
      />
    </div>
  )
}
