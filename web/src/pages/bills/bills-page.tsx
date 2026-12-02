import { useEffect, useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { CalendarClock, MoreHorizontal, Pencil, Play, Plus, ReceiptText, SearchX, Trash2, Upload, Wallet } from "lucide-react"
import { useSearchParams } from "react-router-dom"
import { toast } from "sonner"

import {
  deleteBill,
  fetchBillPayments,
  fetchBills,
  updateBillStatus,
} from "@/api/bill"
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
import { Input } from "@/components/ui/input"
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
import { BillFormDialog } from "@/pages/bills/bill-form-dialog"
import { BillPayDialog } from "@/pages/bills/bill-pay-dialog"
import { useAuth } from "@/lib/auth"
import { billStatusTone } from "@/lib/badges"
import {
  billCycleLabels,
  billStatusLabels,
  permissionCodes,
} from "@/lib/constants"
import { useDictionary } from "@/lib/dict"
import { daysUntil, formatDate, formatMoney } from "@/lib/format"
import { useDebouncedValue } from "@/lib/use-debounced-value"
import type { BillItemVO } from "@/types/bill"

export function BillsPage() {
  const { hasPermission } = useAuth()
  const confirm = useConfirm()
  const queryClient = useQueryClient()
  const [searchParams, setSearchParams] = useSearchParams()
  const categoryDict = useDictionary("bill_category")
  const channelDict = useDictionary("payment_channel")

  const [tab, setTab] = useState("items")
  const [keyword, setKeyword] = useState(() => searchParams.get("q") ?? "")
  useEffect(() => {
    const q = searchParams.get("q")
    if (q !== null) setKeyword(q)
  }, [searchParams])
  const debouncedKeyword = useDebouncedValue(keyword, 350)
  const [status, setStatus] = useState("")
  const [itemRange, setItemRange] = useState<DateRangeValue>(dateRangeFromUrl)
  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<BillItemVO | null>(null)
  const [payOpen, setPayOpen] = useState(false)
  const [paying, setPaying] = useState<BillItemVO | null>(null)

  const [paymentKeyword, setPaymentKeyword] = useState("")
  const debouncedPaymentKeyword = useDebouncedValue(paymentKeyword, 350)
  const [paymentBill, setPaymentBill] = useState("")
  const [paymentRange, setPaymentRange] = useState<DateRangeValue>(dateRangeFromUrl)

  const [importOpen, setImportOpen] = useState(false)
  const canAdd = hasPermission(permissionCodes.billAdd)
  const canEdit = hasPermission(permissionCodes.billEdit)
  const canDelete = hasPermission(permissionCodes.billDelete)
  const canPay = hasPermission(permissionCodes.billPay)

  useEffect(() => {
    if (searchParams.get("new") === "1" && canAdd) {
      setEditing(null)
      setFormOpen(true)
      setSearchParams({}, { replace: true })
    }
  }, [searchParams, setSearchParams, canAdd])

  const billsQuery = useQuery({
    queryKey: ["bills", debouncedKeyword, status, itemRange.from, itemRange.to],
    queryFn: () =>
      fetchBills({
        keyword: debouncedKeyword || undefined,
        status: status ? (status as never) : undefined,
        fromDate: itemRange.from || undefined,
        toDate: itemRange.to || undefined,
      }),
    placeholderData: (previous) => previous,
  })
  const paymentsQuery = useQuery({
    queryKey: ["bill-payments", debouncedPaymentKeyword, paymentBill, paymentRange.from, paymentRange.to],
    queryFn: () =>
      fetchBillPayments({
        keyword: debouncedPaymentKeyword || undefined,
        billId: paymentBill || undefined,
        fromDate: paymentRange.from || undefined,
        toDate: paymentRange.to || undefined,
      }),
    enabled: tab === "payments",
  })

  const bills = billsQuery.data ?? []
  const payments = paymentsQuery.data ?? []
  const optionsQuery = useQuery({
    queryKey: ["bill-options"],
    queryFn: () => fetchBills(),
    staleTime: 60_000,
  })

  const summary = useMemo(() => {
    const active = bills.filter((bill) => bill.status === "ACTIVE")
    const overdue = active.filter((bill) => (daysUntil(bill.nextDueDate) ?? 0) < 0)
    const dueSoon = active.filter((bill) => {
      const days = daysUntil(bill.nextDueDate)
      return days != null && days >= 0 && days <= 7
    })
    const monthly = active.reduce((sum, bill) => {
      if (bill.amount == null) return sum
      const months = bill.cycle === "MONTHLY" ? 1 : bill.cycle === "QUARTERLY" ? 3 : bill.cycle === "YEARLY" ? 12 : 0
      return months > 0 ? sum + bill.amount / months : sum
    }, 0)
    return { active: active.length, overdue: overdue.length, dueSoon: dueSoon.length, monthly }
  }, [bills])

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ["bills"] })
    void queryClient.invalidateQueries({ queryKey: ["bill-options"] })
    void queryClient.invalidateQueries({ queryKey: ["bill-payments"] })
    void queryClient.invalidateQueries({ queryKey: ["overview"] })
  }

  const statusMutation = useMutation({
    mutationFn: ({ id, next }: { id: string; next: string }) => updateBillStatus(id, next as never),
    onSuccess: () => {
      toast.success("账单状态已更新")
      refresh()
    },
  })

  const deleteMutation = useMutation({
    mutationFn: deleteBill,
    onSuccess: () => {
      toast.success("账单已删除，缴费记录保留")
      refresh()
    },
  })

  const handleDelete = async (bill: BillItemVO) => {
    const ok = await confirm({
      title: `删除账单「${bill.name}」？`,
      description: "账单会逻辑删除，历史缴费记录会保留名称快照。",
      confirmText: "删除账单",
    })
    if (ok) deleteMutation.mutate(bill.id)
  }

  const openCreate = () => {
    setEditing(null)
    setFormOpen(true)
  }

  return (
    <div className="grid gap-5">
      <PageHeader
        title="周期账单"
        actions={
          canAdd ? (
            <>
              <Button variant="outline" size="sm" onClick={() => setImportOpen(true)}>
                <Upload /> 批量导入
              </Button>
              <Button size="sm" onClick={openCreate}>
                <Plus /> 新增账单
              </Button>
            </>
          ) : undefined
        }
      />

      <ImportDialog
        open={importOpen}
        onOpenChange={setImportOpen}
        title="批量导入账单"
        description="支持 .xlsx 或 .csv 文件（最大 10MB，最多 5000 行）。下次到期为必填列，格式 yyyy-MM-dd。"
        templateUrl="/bill/items/import/template"
        importUrl="/bill/items/import"
        templatePrefix="bill-import-template"
        successLabel="账单"
        onImported={() => void queryClient.invalidateQueries()}
      />


      <SummaryStrip
        items={[
          { label: "进行中", value: summary.active, hint: `${summary.dueSoon} 笔七天内到期`, icon: Wallet },
          {
            label: "已逾期",
            value: summary.overdue,
            hint: "建议尽快处理",
            tone: summary.overdue > 0 ? "danger" : "default",
            icon: CalendarClock,
          },
          { label: "月均支出", value: formatMoney(summary.monthly), hint: "按周期折算，不含一次性账单" },
          { label: "缴费记录", value: paymentsQuery.data?.length ?? "—", hint: "当前筛选条件下的记录数", icon: ReceiptText },
        ]}
      />

      {billsQuery.isError && (
        <QueryErrorState
          compact
          title="账单列表加载失败"
          onRetry={() => void billsQuery.refetch()}
        />
      )}

      <Card className="gap-0 py-0">
        <Tabs value={tab} onValueChange={setTab} className="gap-0">
          <div className="flex flex-col gap-3 border-b border-border p-4 lg:flex-row lg:items-center lg:justify-between">
            <TabsList>
              <TabsTrigger value="items">
                <Wallet className="size-3.5" /> 账单列表
              </TabsTrigger>
              <TabsTrigger value="payments">
                <ReceiptText className="size-3.5" /> 缴费记录
              </TabsTrigger>
            </TabsList>
            {tab === "items" ? (
              <div className="flex flex-wrap items-center gap-2">
                <SearchInput
                  value={keyword}
                  onChange={setKeyword}
                  placeholder="搜索名称或备注…"
                  className="w-full sm:w-[260px]"
                />
                <Select value={status || "all"} onValueChange={(value) => setStatus(value === "all" ? "" : value)}>
                  <SelectTrigger className="w-[130px]">
                    <SelectValue placeholder="全部状态" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">全部状态</SelectItem>
                    {Object.entries(billStatusLabels).map(([value, label]) => (
                      <SelectItem key={value} value={value}>
                        {label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <DateRangePicker value={itemRange} onChange={setItemRange} />
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => {
                    setKeyword("")
                    setStatus("")
                    setItemRange({ preset: "all", from: "", to: "" })
                  }}
                >
                  <SearchX /> 清空
                </Button>
              </div>
            ) : (
              <div className="flex flex-wrap items-center gap-2">
                <SearchInput
                  value={paymentKeyword}
                  onChange={setPaymentKeyword}
                  placeholder="搜索账单名称或备注…"
                  className="w-full sm:w-[260px]"
                />
                <Select
                  value={paymentBill || "all"}
                  onValueChange={(value) => setPaymentBill(value === "all" ? "" : value)}
                >
                  <SelectTrigger className="w-[170px]">
                    <SelectValue placeholder="全部账单" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">全部账单</SelectItem>
                    {(optionsQuery.data ?? []).map((bill) => (
                      <SelectItem key={bill.id} value={bill.id}>
                        {bill.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <DateRangePicker value={paymentRange} onChange={setPaymentRange} />
              </div>
            )}
          </div>

          <TabsContent value="items" className="m-0">
            {billsQuery.isLoading ? (
              <TableRowSkeleton rows={5} columns={6} />
            ) : billsQuery.isError && !billsQuery.data ? (
              <QueryErrorState
                title="账单列表加载失败"
                description="暂时无法读取账单记录，请稍后重试。"
                onRetry={() => void billsQuery.refetch()}
              />
            ) : bills.length === 0 ? (
              <EmptyState
                icon={Wallet}
                title={debouncedKeyword || status ? "没有匹配的账单" : "还没有账单"}
                description={
                  debouncedKeyword || status
                    ? "调整筛选条件再试试。"
                    : "新增第一笔固定支出，设置到期日和提醒天数。"
                }
                action={
                  canAdd ? (
                    <Button size="sm" onClick={openCreate}>
                      <Plus /> 新增账单
                    </Button>
                  ) : undefined
                }
              />
            ) : (
              <Table>
                <TableHeader>
                  <TableRow className="hover:bg-transparent">
                    <TableHead className="pl-4">账单</TableHead>
                    <TableHead>分类</TableHead>
                    <TableHead className="text-right">金额</TableHead>
                    <TableHead>周期</TableHead>
                    <TableHead>下次到期</TableHead>
                    <TableHead>状态</TableHead>
                    <TableHead className="w-12 pr-4 text-right">操作</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {bills.map((bill) => {
                    const days = daysUntil(bill.nextDueDate)
                    const overdue = days != null && days < 0
                    const urgent = days != null && days <= 7
                    return (
                      <TableRow key={bill.id}>
                        <TableCell className="pl-4">
                          <div className="text-[13px] font-medium">{bill.name}</div>
                          <div className="mt-0.5 text-[11px] text-muted-foreground">
                            {bill.autoPay ? "自动扣费" : "手动缴费"}
                            {bill.remindDays ? ` · 提前 ${bill.remindDays} 天提醒` : ""}
                          </div>
                        </TableCell>
                        <TableCell>
                          <Badge variant="secondary">{categoryDict.labelOf(bill.category)}</Badge>
                        </TableCell>
                        <TableCell className="num text-right">{formatMoney(bill.amount)}</TableCell>
                        <TableCell>{billCycleLabels[bill.cycle] ?? bill.cycle}</TableCell>
                        <TableCell>
                          <div className="text-[12px]">{formatDate(bill.nextDueDate)}</div>
                          <div className={`mt-0.5 text-[10px] ${overdue || urgent ? "font-medium text-destructive" : "text-muted-foreground"}`}>
                            {overdue ? `已逾期 ${Math.abs(days!)} 天` : days === 0 ? "今天到期" : `${days ?? "—"} 天后`}
                          </div>
                        </TableCell>
                        <TableCell>
                          <Badge variant={billStatusTone(bill.status)}>{billStatusLabels[bill.status]}</Badge>
                        </TableCell>
                        <TableCell className="pr-4 text-right">
                          <DropdownMenu>
                            <DropdownMenuTrigger asChild>
                              <Button variant="ghost" size="icon-sm" aria-label="账单操作">
                                <MoreHorizontal />
                              </Button>
                            </DropdownMenuTrigger>
                            <DropdownMenuContent align="end">
                              {canPay && bill.status === "ACTIVE" && (
                                <DropdownMenuItem
                                  onSelect={() => {
                                    setPaying(bill)
                                    setPayOpen(true)
                                  }}
                                >
                                  <ReceiptText /> 记录缴费
                                </DropdownMenuItem>
                              )}
                              {canEdit && (
                                <DropdownMenuItem
                                  onSelect={() => {
                                    setEditing(bill)
                                    setFormOpen(true)
                                  }}
                                >
                                  <Pencil /> 编辑
                                </DropdownMenuItem>
                              )}
                              {canEdit && bill.status !== "FINISHED" && (
                                <DropdownMenuItem
                                  onSelect={() =>
                                    statusMutation.mutate({
                                      id: bill.id,
                                      next: bill.status === "ACTIVE" ? "PAUSED" : "ACTIVE",
                                    })
                                  }
                                >
                                  {bill.status === "ACTIVE" ? (
                                    <>
                                      <CalendarClock /> 暂停账单
                                    </>
                                  ) : (
                                    <>
                                      <Play /> 恢复账单
                                    </>
                                  )}
                                </DropdownMenuItem>
                              )}
                              {canDelete && (
                                <>
                                  <DropdownMenuSeparator />
                                  <DropdownMenuItem variant="destructive" onSelect={() => void handleDelete(bill)}>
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
            )}
          </TabsContent>

          <TabsContent value="payments" className="m-0">
            {paymentsQuery.isLoading ? (
              <div className="grid gap-2 p-4">
                {Array.from({ length: 5 }).map((_, index) => (
                  <Skeleton key={index} className="h-11 w-full" />
                ))}
              </div>
            ) : payments.length === 0 ? (
              <EmptyState
                icon={ReceiptText}
                title="没有缴费记录"
                description="在账单列表里点击「记录缴费」，这里会保留账单名称快照。"
              />
            ) : (
              <Table>
                <TableHeader>
                  <TableRow className="hover:bg-transparent">
                    <TableHead className="pl-4">账单</TableHead>
                    <TableHead>到期日</TableHead>
                    <TableHead className="text-right">金额</TableHead>
                    <TableHead>缴费日期</TableHead>
                    <TableHead>缴费方式</TableHead>
                    <TableHead>缴费人</TableHead>
                    <TableHead className="pr-4">备注</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {payments.map((payment) => (
                    <TableRow key={payment.id}>
                      <TableCell className="pl-4 text-[13px] font-medium">{payment.billName}</TableCell>
                      <TableCell>{formatDate(payment.dueDate)}</TableCell>
                      <TableCell className="num text-right font-medium">{formatMoney(payment.amount)}</TableCell>
                      <TableCell>{formatDate(payment.paidDate)}</TableCell>
                      <TableCell>{channelDict.labelOf(payment.paymentChannel)}</TableCell>
                      <TableCell>{payment.paidByName ?? "—"}</TableCell>
                      <TableCell className="max-w-[220px] truncate pr-4 text-[11px] text-muted-foreground">
                        {payment.remark || "—"}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}
          </TabsContent>
        </Tabs>
      </Card>

      <BillFormDialog open={formOpen} onOpenChange={setFormOpen} bill={editing} onSaved={refresh} />
      <BillPayDialog open={payOpen} onOpenChange={setPayOpen} bill={paying} onSaved={refresh} />
    </div>
  )
}
