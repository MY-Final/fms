import { useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  CalendarClock,
  CreditCard,
  Pencil,
  Plus,
  RefreshCw,
  RotateCw,
  Trash2,
  Wallet,
} from "lucide-react"
import { toast } from "sonner"

import {
  deletePayment,
  deleteSubscription,
  fetchSubscriptionDetail,
  fetchSubscriptionPayments,
  updateSubscriptionStatus,
} from "@/api/subscription"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  DetailDialog,
  DetailDialogBody,
  DetailDialogHeader,
} from "@/components/shared/detail-dialog"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { InfoRow, KeyValueGrid } from "@/components/shared/info"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { EmptyState } from "@/components/shared/empty-state"
import { ProviderMark } from "@/components/shared/provider-mark"
import { SubscriptionPaymentDialog } from "@/pages/subscriptions/subscription-payment-dialog"
import { SubscriptionRenewDialog } from "@/pages/subscriptions/subscription-renew-dialog"
import { useAuth } from "@/lib/auth"
import { subscriptionStatusTone } from "@/lib/badges"
import {
  billingCycleLabels,
  permissionCodes,
  subscriptionStatusLabels,
} from "@/lib/constants"
import { useDictionary } from "@/lib/dict"
import { formatDate, formatDateTime, formatMoney } from "@/lib/format"
import { cn } from "@/lib/utils"
import type { SubscriptionItemVO, SubscriptionPaymentVO } from "@/types/subscription"

export function SubscriptionDetailDialog({
  open,
  onOpenChange,
  subscription,
  onEdit,
  onChanged,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  subscription: SubscriptionItemVO | null
  onEdit: (subscription: SubscriptionItemVO) => void
  onChanged: () => void
}) {
  const { hasPermission } = useAuth()
  const confirm = useConfirm()
  const queryClient = useQueryClient()
  const categoryDict = useDictionary("subscription_category")
  const channelDict = useDictionary("payment_channel")

  const [statusOpen, setStatusOpen] = useState(false)
  const [status, setStatus] = useState("ACTIVE")
  const [renewOpen, setRenewOpen] = useState(false)
  const [paymentOpen, setPaymentOpen] = useState(false)
  const [editingPayment, setEditingPayment] = useState<SubscriptionPaymentVO | null>(null)

  const canEdit = hasPermission(permissionCodes.subscriptionEdit)
  const canDelete = hasPermission(permissionCodes.subscriptionDelete)
  const canRenew = hasPermission(permissionCodes.subscriptionEdit)
  const canPayment = hasPermission(permissionCodes.paymentAdd)
  const canEditPayment = hasPermission(permissionCodes.paymentEdit)
  const canDeletePayment = hasPermission(permissionCodes.paymentDelete)

  const detailQuery = useQuery({
    queryKey: ["subscription-detail", subscription?.id],
    queryFn: () => fetchSubscriptionDetail(subscription!.id),
    enabled: open && Boolean(subscription?.id),
  })
  const detail = detailQuery.data ?? subscription

  const paymentsQuery = useQuery({
    queryKey: ["subscription-payments", subscription?.id],
    queryFn: () => fetchSubscriptionPayments(subscription!.id),
    enabled: open && Boolean(subscription?.id),
  })

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ["subscription-detail", subscription?.id] })
    void queryClient.invalidateQueries({ queryKey: ["subscription-payments", subscription?.id] })
    void queryClient.invalidateQueries({ queryKey: ["subscriptions"] })
    void queryClient.invalidateQueries({ queryKey: ["subscription-stats"] })
    void queryClient.invalidateQueries({ queryKey: ["payments"] })
    void queryClient.invalidateQueries({ queryKey: ["overview"] })
    onChanged()
  }

  const statusMutation = useMutation({
    mutationFn: () => updateSubscriptionStatus(subscription!.id, status),
    onSuccess: () => {
      toast.success("订阅状态已更新")
      setStatusOpen(false)
      refresh()
    },
  })

  const deleteMutation = useMutation({
    mutationFn: () => deleteSubscription(subscription!.id),
    onSuccess: () => {
      toast.success("订阅已删除")
      onOpenChange(false)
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

  const handleDelete = async () => {
    if (!detail) return
    const ok = await confirm({
      title: `删除订阅「${detail.name}」？`,
      description: "订阅及其缴费记录会一起逻辑删除，历史统计数据会立即刷新。",
      confirmText: "删除订阅",
    })
    if (ok) deleteMutation.mutate()
  }

  const handleDeletePayment = async (payment: SubscriptionPaymentVO) => {
    const ok = await confirm({
      title: "删除这条缴费记录？",
      description: `${payment.paidDate} · ${formatMoney(payment.amountCny)}，删除后统计会重新计算。`,
      confirmText: "删除记录",
    })
    if (ok) deletePaymentMutation.mutate(payment.id)
  }

  if (!subscription) return null

  return (
    <>
      <DetailDialog open={open} onOpenChange={onOpenChange}>
        <DetailDialogHeader>
            <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
              <div className="flex min-w-0 items-start gap-3">
                <ProviderMark
                  vendor={detail?.vendor}
                  name={detail?.name}
                  website={detail?.website}
                  size={48}
                />
                <div className="min-w-0">
                  <div className="flex flex-wrap items-center gap-2">
                    <DialogTitle className="text-lg">{detail?.name}</DialogTitle>
                    <Badge variant="secondary">
                      {billingCycleLabels[detail?.billingCycle ?? ""] ?? detail?.billingCycle}
                    </Badge>
                    <Badge variant={subscriptionStatusTone(detail?.effectiveStatus ?? "")}>
                      {subscriptionStatusLabels[detail?.effectiveStatus ?? ""] ?? detail?.effectiveStatus}
                    </Badge>
                  </div>
                  <DialogDescription className="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1">
                    <span>{detail?.vendor}</span>
                    <span className="text-border">/</span>
                    <span>{categoryDict.labelOf(detail?.category)}</span>
                    {detail?.plan && (
                      <>
                        <span className="text-border">/</span>
                        <span>{detail.plan}</span>
                      </>
                    )}
                  </DialogDescription>
                </div>
              </div>
              <div className="flex shrink-0 flex-wrap gap-2 pr-8">
                <Button variant="outline" size="sm" onClick={() => void detailQuery.refetch()}>
                  <RefreshCw /> 刷新
                </Button>
                {canEdit && detail && (
                  <Button variant="outline" size="sm" onClick={() => onEdit(detail)}>
                    <Pencil /> 编辑
                  </Button>
                )}
                {canRenew && detail && detail.billingCycle !== "LIFETIME" && (
                  <Button variant="outline" size="sm" onClick={() => setRenewOpen(true)}>
                    <RotateCw /> 续费
                  </Button>
                )}
                {canPayment && detail && (
                  <Button size="sm" onClick={() => { setEditingPayment(null); setPaymentOpen(true) }}>
                    <Plus /> 缴费
                  </Button>
                )}
                {canEdit && detail && (
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => {
                      setStatus(detail.status)
                      setStatusOpen(true)
                    }}
                  >
                    状态
                  </Button>
                )}
                {canDelete && detail && (
                  <Button variant="outline" size="sm" className="text-destructive" onClick={() => void handleDelete()}>
                    <Trash2 /> 删除
                  </Button>
                )}
              </div>
            </div>
          </DetailDialogHeader>

          <DetailDialogBody>
            <Tabs defaultValue="overview">
              <TabsList className="mt-1">
                <TabsTrigger value="overview">订阅详情</TabsTrigger>
                <TabsTrigger value="payments">缴费记录</TabsTrigger>
              </TabsList>

              <TabsContent value="overview">
                {detailQuery.isLoading ? (
                  <Skeleton className="h-40 w-full" />
                ) : detail ? (
                  <div className="grid gap-5">
                    <div className="grid gap-4 rounded-xl border border-border bg-muted/20 p-4 sm:grid-cols-4">
                      <div>
                        <div className="text-[10px] tracking-wide text-muted-foreground uppercase">每周期价格</div>
                        <div className="num mt-1 text-lg font-semibold">
                          {formatMoney(detail.price, detail.currency)}
                        </div>
                      </div>
                      <div>
                        <div className="text-[10px] tracking-wide text-muted-foreground uppercase">月均 CNY</div>
                        <div className="num mt-1 text-lg font-semibold">{formatMoney(detail.monthlyCostCny)}</div>
                      </div>
                      <div>
                        <div className="text-[10px] tracking-wide text-muted-foreground uppercase">年化 CNY</div>
                        <div className="num mt-1 text-lg font-semibold">{formatMoney(detail.yearlyCostCny)}</div>
                      </div>
                      <div>
                        <div className="text-[10px] tracking-wide text-muted-foreground uppercase">剩余天数</div>
                        <div
                          className={cn(
                            "num mt-1 text-lg font-semibold",
                            detail.daysLeft != null && detail.daysLeft <= 7 && "text-destructive",
                          )}
                        >
                          {detail.daysLeft == null ? "买断" : `${detail.daysLeft > 0 ? detail.daysLeft : 0} 天`}
                        </div>
                      </div>
                    </div>

                    <KeyValueGrid>
                      <InfoRow label="服务商">{detail.vendor}</InfoRow>
                      <InfoRow label="分类">{categoryDict.labelOf(detail.category)}</InfoRow>
                      <InfoRow label="套餐">{detail.plan || "—"}</InfoRow>
                      <InfoRow label="账号标识">{detail.accountLabel || "—"}</InfoRow>
                      <InfoRow label="使用人">{detail.ownerName || "—"}</InfoRow>
                      <InfoRow label="席位">{detail.seats}</InfoRow>
                      <InfoRow label="汇率">{detail.exchangeRate}</InfoRow>
                      <InfoRow label="手续费">{formatMoney(detail.fee)}</InfoRow>
                      <InfoRow label="开始日期">{formatDate(detail.startDate)}</InfoRow>
                      <InfoRow label="结束日期">{formatDate(detail.endDate)}</InfoRow>
                      <InfoRow label="自动续费">{detail.autoRenew ? "是" : "否"}</InfoRow>
                      <InfoRow label="支付渠道">{channelDict.labelOf(detail.paymentChannel)}</InfoRow>
                      <InfoRow label="提醒天数">{detail.remindDays} 天</InfoRow>
                      <InfoRow label="官网">{detail.website || "—"}</InfoRow>
                      <InfoRow label="标签">{detail.tags || "—"}</InfoRow>
                      <InfoRow label="备注">{detail.remark || "—"}</InfoRow>
                      <InfoRow label="创建时间">{formatDateTime(detail.createTime)}</InfoRow>
                      <InfoRow label="更新时间">{formatDateTime(detail.updateTime)}</InfoRow>
                    </KeyValueGrid>
                  </div>
                ) : null}
              </TabsContent>

              <TabsContent value="payments">
                {paymentsQuery.isLoading ? (
                  <div className="grid gap-2">
                    {Array.from({ length: 3 }).map((_, index) => (
                      <Skeleton key={index} className="h-12 w-full" />
                    ))}
                  </div>
                ) : (paymentsQuery.data ?? []).length === 0 ? (
                  <EmptyState
                    icon={Wallet}
                    title="还没有缴费记录"
                    description="新增订阅时记录首笔费用，或在这里补登历史缴费。"
                    action={
                      canPayment ? (
                        <Button size="sm" onClick={() => { setEditingPayment(null); setPaymentOpen(true) }}>
                          <Plus /> 新增缴费
                        </Button>
                      ) : undefined
                    }
                  />
                ) : (
                  <div className="rounded-xl border border-border">
                    <Table>
                      <TableHeader>
                        <TableRow className="hover:bg-transparent">
                          <TableHead className="pl-4">支付日期</TableHead>
                          <TableHead className="text-right">金额</TableHead>
                          <TableHead className="text-right">折算 CNY</TableHead>
                          <TableHead>周期</TableHead>
                          <TableHead>渠道</TableHead>
                          <TableHead className="w-20 pr-4 text-right">操作</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {(paymentsQuery.data ?? []).map((payment) => (
                          <TableRow key={payment.id}>
                            <TableCell className="pl-4">{formatDate(payment.paidDate)}</TableCell>
                            <TableCell className={`num text-right ${Number(payment.amount) < 0 ? "text-emerald-600" : ""}`}>
                              {formatMoney(payment.amount, payment.currency)}
                              <div className="text-[10px] text-muted-foreground">
                                汇率 {payment.exchangeRate} · 手续费 {payment.fee}
                              </div>
                            </TableCell>
                            <TableCell className={`num text-right font-medium ${Number(payment.amountCny) < 0 ? "text-emerald-600" : ""}`}>
                              {formatMoney(payment.amountCny)}
                            </TableCell>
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
                                    onClick={() => { setEditingPayment(payment); setPaymentOpen(true) }}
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
                  </div>
                )}
              </TabsContent>
            </Tabs>
          </DetailDialogBody>
      </DetailDialog>

      <Dialog open={statusOpen} onOpenChange={setStatusOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>变更订阅状态</DialogTitle>
          </DialogHeader>
          <Select value={status} onValueChange={setStatus}>
            <SelectTrigger className="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {["ACTIVE", "PAUSED", "CANCELLED"].map((value) => (
                <SelectItem key={value} value={value}>
                  {subscriptionStatusLabels[value]}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <DialogFooter>
            <Button variant="outline" onClick={() => setStatusOpen(false)}>
              取消
            </Button>
            <Button onClick={() => statusMutation.mutate()} disabled={statusMutation.isPending}>
              确认变更
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <SubscriptionRenewDialog open={renewOpen} onOpenChange={setRenewOpen} subscription={detail ?? null} onSaved={refresh} />
      <SubscriptionPaymentDialog
        open={paymentOpen}
        onOpenChange={(next) => {
          setPaymentOpen(next)
          if (!next) setEditingPayment(null)
        }}
        subscription={detail ?? null}
        payment={editingPayment}
        onSaved={refresh}
      />
    </>
  )
}
