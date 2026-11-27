import { useEffect, useMemo, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { toast } from "sonner"

import {
  createPayment,
  fetchSubscriptionPage,
  updatePayment,
} from "@/api/subscription"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Textarea } from "@/components/ui/textarea"
import { Field, FormGrid } from "@/components/shared/form"
import { useDictionary } from "@/lib/dict"
import { dateInputValue, formatMoney, todayIso, toNumber } from "@/lib/format"
import type { SubscriptionItemVO, SubscriptionPaymentVO } from "@/types/subscription"

export function SubscriptionPaymentDialog({
  open,
  onOpenChange,
  subscription,
  payment,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  subscription?: SubscriptionItemVO | null
  payment?: SubscriptionPaymentVO | null
  onSaved: () => void
}) {
  const channelDict = useDictionary("payment_channel")
  const editing = Boolean(payment)
  const [subscriptionId, setSubscriptionId] = useState("")
  const [amount, setAmount] = useState("")
  const [currency, setCurrency] = useState("CNY")
  const [rate, setRate] = useState("1")
  const [fee, setFee] = useState("0")
  const [paidDate, setPaidDate] = useState(todayIso())
  const [periodStart, setPeriodStart] = useState("")
  const [periodEnd, setPeriodEnd] = useState("")
  const [channel, setChannel] = useState("")
  const [transactionNo, setTransactionNo] = useState("")
  const [remark, setRemark] = useState("")
  const [submitting, setSubmitting] = useState(false)

  const needsPicker = !subscription && !payment
  const subscriptionOptionsQuery = useQuery({
    queryKey: ["subscription-options"],
    queryFn: () => fetchSubscriptionPage({ current: 1, size: 200 }),
    enabled: open && needsPicker,
  })

  useEffect(() => {
    if (!open) return
    if (payment) {
      setSubscriptionId(payment.subscriptionId)
      setAmount(String(payment.amount ?? 0))
      setCurrency(payment.currency || "CNY")
      setRate(String(payment.exchangeRate ?? 1))
      setFee(String(payment.fee ?? 0))
      setPaidDate(dateInputValue(payment.paidDate) || todayIso())
      setPeriodStart(dateInputValue(payment.periodStart))
      setPeriodEnd(dateInputValue(payment.periodEnd))
      setChannel(payment.paymentChannel ?? "")
      setTransactionNo(payment.transactionNo ?? "")
      setRemark(payment.remark ?? "")
      return
    }
    setSubscriptionId(subscription?.id ?? "")
    setAmount(subscription ? String(subscription.price ?? 0) : "")
    setCurrency(subscription?.currency || "CNY")
    setRate(String(subscription?.exchangeRate ?? 1))
    setFee(String(subscription?.fee ?? 0))
    setPaidDate(todayIso())
    setPeriodStart("")
    setPeriodEnd("")
    setChannel(subscription?.paymentChannel ?? "")
    setTransactionNo("")
    setRemark("")
  }, [open, payment, subscription])

  const total = useMemo(
    () => toNumber(amount) * (toNumber(rate) || 1) + toNumber(fee),
    [amount, rate, fee],
  )

  const handleSubmit = async () => {
    if (!editing && !subscriptionId) {
      toast.error("请选择订阅")
      return
    }
    if (!amount.trim()) {
      toast.error("请输入金额")
      return
    }
    if (!paidDate) {
      toast.error("请选择支付日期")
      return
    }
    const payload = {
      amount: toNumber(amount),
      currency: currency.trim().toUpperCase() || "CNY",
      exchangeRate: toNumber(rate) || 1,
      fee: toNumber(fee),
      paidDate,
      periodStart: periodStart || null,
      periodEnd: periodEnd || null,
      paymentChannel: channel || undefined,
      transactionNo: transactionNo.trim() || undefined,
      remark: remark.trim() || undefined,
    }
    setSubmitting(true)
    try {
      if (editing && payment) {
        await updatePayment(payment.id, payload)
        toast.success("缴费记录已更新")
      } else {
        await createPayment({ ...payload, subscriptionId })
        toast.success("缴费记录已创建")
      }
      onOpenChange(false)
      onSaved()
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>{editing ? "编辑缴费记录" : "新增缴费记录"}</DialogTitle>
          <DialogDescription>
            每条记录保存独立的金额、汇率、手续费快照，不会随订阅当前汇率变化。
          </DialogDescription>
        </DialogHeader>

        <div className="grid gap-4">
          {needsPicker && (
            <Field label="订阅" required>
              <Select value={subscriptionId} onValueChange={setSubscriptionId}>
                <SelectTrigger className="w-full">
                  <SelectValue placeholder="选择订阅" />
                </SelectTrigger>
                <SelectContent>
                  {(subscriptionOptionsQuery.data?.records ?? []).map((item) => (
                    <SelectItem key={item.id} value={item.id}>
                      {item.name} · {item.vendor}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
          )}

          <FormGrid>
            <Field label="金额" required>
              <Input type="number" min={0} step="0.01" value={amount} onChange={(event) => setAmount(event.target.value)} />
            </Field>
            <Field label="币种" required>
              <Input value={currency} onChange={(event) => setCurrency(event.target.value.toUpperCase())} />
            </Field>
            <Field label="汇率">
              <Input
                type="number"
                min={0.0001}
                step="0.0001"
                value={rate}
                onChange={(event) => setRate(event.target.value)}
              />
            </Field>
            <Field label="手续费（CNY）">
              <Input type="number" min={0} step="0.01" value={fee} onChange={(event) => setFee(event.target.value)} />
            </Field>
            <Field label="支付日期" required>
              <Input type="date" value={paidDate} onChange={(event) => setPaidDate(event.target.value)} />
            </Field>
            <Field label="支付渠道">
              <Select value={channel || "none"} onValueChange={(value) => setChannel(value === "none" ? "" : value)}>
                <SelectTrigger className="w-full">
                  <SelectValue placeholder="未指定" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">未指定</SelectItem>
                  {channelDict.items.map((item) => (
                    <SelectItem key={item.id} value={item.itemValue}>
                      {item.itemLabel}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
            <Field label="周期开始">
              <Input type="date" value={periodStart} onChange={(event) => setPeriodStart(event.target.value)} />
            </Field>
            <Field label="周期结束">
              <Input type="date" value={periodEnd} onChange={(event) => setPeriodEnd(event.target.value)} />
            </Field>
          </FormGrid>

          <div className="rounded-lg border border-border bg-muted/25 px-3 py-2 text-[11px] text-muted-foreground">
            折算 CNY：<span className="num font-medium text-foreground">{formatMoney(total)}</span>
          </div>

          <FormGrid>
            <Field label="交易号">
              <Input
                value={transactionNo}
                onChange={(event) => setTransactionNo(event.target.value)}
                placeholder="订单号 / 流水号"
              />
            </Field>
            <Field label="备注">
              <Input value={remark} onChange={(event) => setRemark(event.target.value)} placeholder="可选" />
            </Field>
          </FormGrid>
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting}>
            {submitting ? "保存中…" : editing ? "保存修改" : "新增记录"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
