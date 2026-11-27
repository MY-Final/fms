import { useEffect, useMemo, useState } from "react"
import { toast } from "sonner"

import { renewSubscription } from "@/api/subscription"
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
import { DatePicker } from "@/components/shared/date-picker"
import { billingCycleLabels } from "@/lib/constants"
import { useDictionary } from "@/lib/dict"
import { formatMoney, todayIso, toNumber } from "@/lib/format"
import type { SubscriptionItemVO } from "@/types/subscription"

export function SubscriptionRenewDialog({
  open,
  onOpenChange,
  subscription,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  subscription: SubscriptionItemVO | null
  onSaved: () => void
}) {
  const channelDict = useDictionary("payment_channel")
  const [amount, setAmount] = useState("")
  const [currency, setCurrency] = useState("CNY")
  const [rate, setRate] = useState("1")
  const [fee, setFee] = useState("0")
  const [paidDate, setPaidDate] = useState(todayIso())
  const [channel, setChannel] = useState("")
  const [remark, setRemark] = useState("")
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    if (!open || !subscription) return
    setAmount(String(subscription.price ?? 0))
    setCurrency(subscription.currency || "CNY")
    setRate(String(subscription.exchangeRate ?? 1))
    setFee(String(subscription.fee ?? 0))
    setPaidDate(todayIso())
    setChannel(subscription.paymentChannel ?? "")
    setRemark("")
  }, [open, subscription])

  const total = useMemo(
    () => toNumber(amount) * (toNumber(rate) || 1) + toNumber(fee),
    [amount, rate, fee],
  )

  const handleSubmit = async () => {
    if (!subscription) return
    if (!amount.trim()) {
      toast.error("请输入续费金额")
      return
    }
    setSubmitting(true)
    try {
      await renewSubscription(subscription.id, {
        amount: toNumber(amount),
        currency,
        exchangeRate: toNumber(rate) || 1,
        fee: toNumber(fee),
        paidDate,
        paymentChannel: channel || undefined,
        remark: remark.trim() || undefined,
      })
      toast.success("续费成功，到期日已顺延")
      onOpenChange(false)
      onSaved()
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>续费订阅</DialogTitle>
          <DialogDescription>
            {subscription
              ? `${subscription.name} · ${billingCycleLabels[subscription.billingCycle] ?? subscription.billingCycle} · 当前到期 ${subscription.endDate ?? "—"}`
              : ""}
            <br />
            本次填写的金额、汇率和手续费会成为订阅新的默认值，历史缴费记录不变。
          </DialogDescription>
        </DialogHeader>

        <div className="grid gap-4">
          <FormGrid>
            <Field label="金额">
              <Input type="number" min={0} step="0.01" value={amount} onChange={(event) => setAmount(event.target.value)} />
            </Field>
            <Field label="币种">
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
            <Field label="缴费日期">
              <DatePicker value={paidDate} onChange={setPaidDate} />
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
          </FormGrid>
          <div className="rounded-lg border border-border bg-muted/25 px-3 py-2 text-[11px] text-muted-foreground">
            本次折算 CNY：<span className="num font-medium text-foreground">{formatMoney(total)}</span>
          </div>
          <Field label="备注">
            <Textarea value={remark} onChange={(event) => setRemark(event.target.value)} placeholder="可选" />
          </Field>
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting}>
            {submitting ? "提交中…" : "确认续费"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
