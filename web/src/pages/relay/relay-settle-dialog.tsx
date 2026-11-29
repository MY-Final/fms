import { useEffect, useMemo, useState } from "react"
import { toast } from "sonner"

import { settleRelayRecharges } from "@/api/relay"
import { DateTimePicker } from "@/components/shared/date-picker"
import { Field, FormGrid } from "@/components/shared/form"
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
import { useDictionary } from "@/lib/dict"
import { formatMoney, nowLocalInput, toNumber } from "@/lib/format"
import type { RelayRechargeVO } from "@/types/relay"

export function RelaySettleDialog({
  open,
  onOpenChange,
  items,
  onSettled,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  items: RelayRechargeVO[]
  onSettled: () => void
}) {
  const channelDict = useDictionary("payment_channel")
  const [totalPaidAmount, setTotalPaidAmount] = useState("")
  const [settledTime, setSettledTime] = useState(nowLocalInput())
  const [paymentChannel, setPaymentChannel] = useState("")
  const [transactionNo, setTransactionNo] = useState("")
  const [remark, setRemark] = useState("")
  const [submitting, setSubmitting] = useState(false)

  const summary = useMemo(() => {
    let rawAmount = 0
    let credit = 0
    for (const it of items) {
      rawAmount += Number(it.amount || 0)
      credit += Number(it.creditAmount || 0)
    }
    return {
      count: items.length,
      rawAmount: Number(rawAmount.toFixed(2)),
      credit: Number(credit.toFixed(2)),
    }
  }, [items])

  useEffect(() => {
    if (!open) return
    setTotalPaidAmount(summary.rawAmount > 0 ? String(summary.rawAmount) : "")
    setSettledTime(nowLocalInput())
    setPaymentChannel("")
    setTransactionNo("")
    setRemark("")
  }, [open, summary.rawAmount])

  const handleSubmit = async () => {
    if (items.length === 0) return
    const trimmedTotal = totalPaidAmount.trim()
    if (trimmedTotal !== "" && toNumber(trimmedTotal) < 0) {
      toast.error("实付总额不能为负数")
      return
    }
    setSubmitting(true)
    try {
      const res = await settleRelayRecharges({
        ids: items.map((it) => it.id),
        totalPaidAmount: trimmedTotal === "" ? undefined : toNumber(trimmedTotal),
        settledTime: settledTime.length === 16 ? `${settledTime}:00` : settledTime || undefined,
        paymentChannel: paymentChannel || undefined,
        transactionNo: transactionNo.trim() || undefined,
        remark: remark.trim() || undefined,
      })
      toast.success(`已完成 ${res.settledCount} 笔挂账结算`)
      onOpenChange(false)
      onSettled()
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>批量结算垫资挂账</DialogTitle>
          <DialogDescription>
            将选中的待结算记录统一转为「已付款」，若修改实付总额将按原金额/额度比例分摊到每笔记录。
          </DialogDescription>
        </DialogHeader>

        <div className="grid gap-4">
          <div className="grid grid-cols-3 gap-2 rounded-lg border border-border bg-muted/25 p-3 text-center">
            <div>
              <div className="text-[11px] text-muted-foreground">结算笔数</div>
              <div className="mt-0.5 text-sm font-semibold">{summary.count} 笔</div>
            </div>
            <div>
              <div className="text-[11px] text-muted-foreground">原挂账金额</div>
              <div className="mt-0.5 text-sm font-semibold">{formatMoney(summary.rawAmount)}</div>
            </div>
            <div>
              <div className="text-[11px] text-muted-foreground">合计到账额度</div>
              <div className="mt-0.5 text-sm font-semibold">{summary.credit}</div>
            </div>
          </div>

          <FormGrid>
            <Field label="最终实付总额（CNY，留空按原金额）">
              <Input
                type="number"
                min={0}
                step="0.01"
                value={totalPaidAmount}
                onChange={(e) => setTotalPaidAmount(e.target.value)}
                placeholder={String(summary.rawAmount)}
              />
            </Field>
            <Field label="实际付款时间">
              <DateTimePicker value={settledTime} onChange={setSettledTime} />
            </Field>
            <Field label="支付方式">
              <Select
                value={paymentChannel || "keep"}
                onValueChange={(v) => setPaymentChannel(v === "keep" ? "" : v)}
              >
                <SelectTrigger className="w-full">
                  <SelectValue placeholder="保持原记录" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="keep">保持原记录</SelectItem>
                  {channelDict.items.map((item) => (
                    <SelectItem key={item.id} value={item.itemValue}>
                      {item.itemLabel}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
            <Field label="付款流水号">
              <Input
                value={transactionNo}
                onChange={(e) => setTransactionNo(e.target.value)}
                placeholder="可选"
              />
            </Field>
          </FormGrid>

          <Field label="结算备注">
            <Textarea
              value={remark}
              onChange={(e) => setRemark(e.target.value)}
              placeholder="例如：11 月底微信转账一次性结清"
              rows={2}
            />
          </Field>
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button type="button" disabled={submitting} onClick={() => void handleSubmit()}>
            {submitting ? "结算中…" : "确认结算"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
