import { useEffect, useState } from "react"
import { Receipt } from "lucide-react"
import { toast } from "sonner"

import { payBill } from "@/api/bill"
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
import { useDictionary } from "@/lib/dict"
import { formatDate, todayIso, toNumber } from "@/lib/format"
import type { BillItemVO } from "@/types/bill"

export function BillPayDialog({
  open,
  onOpenChange,
  bill,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  bill: BillItemVO | null
  onSaved: () => void
}) {
  const channelDict = useDictionary("payment_channel")
  const [amount, setAmount] = useState("")
  const [paidDate, setPaidDate] = useState(todayIso())
  const [channel, setChannel] = useState("")
  const [remark, setRemark] = useState("")
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    if (!open || !bill) return
    setAmount(bill.amount == null ? "" : String(bill.amount))
    setPaidDate(todayIso())
    setChannel(bill.paymentChannel ?? "")
    setRemark("")
  }, [open, bill])

  const handleSubmit = async () => {
    if (!bill) return
    if (!amount.trim() || toNumber(amount) <= 0) {
      toast.error("缴费金额必须大于 0")
      return
    }
    setSubmitting(true)
    try {
      await payBill(bill.id, {
        amount: toNumber(amount),
        paidDate,
        paymentChannel: channel || undefined,
        remark: remark.trim() || undefined,
      })
      toast.success("缴费成功，到期日已顺延")
      onOpenChange(false)
      onSaved()
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Receipt className="size-4 text-primary" />
            记录缴费
          </DialogTitle>
          <DialogDescription>
            {bill
              ? `${bill.name} · 本次到期 ${formatDate(bill.nextDueDate)} · ${bill.cycle === "ONCE" ? "一次性账单" : "缴费后按周期顺延"}`
              : ""}
          </DialogDescription>
        </DialogHeader>
        <div className="grid gap-4">
          <FormGrid>
            <Field label="缴费金额" required>
              <Input type="number" min={0.01} step="0.01" value={amount} onChange={(event) => setAmount(event.target.value)} />
            </Field>
            <Field label="缴费日期">
              <DatePicker value={paidDate} onChange={setPaidDate} />
            </Field>
            <Field label="缴费方式">
              <Select value={channel || "none"} onValueChange={(value) => setChannel(value === "none" ? "" : value)}>
                <SelectTrigger className="w-full">
                  <SelectValue placeholder="沿用账单默认" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">沿用账单默认</SelectItem>
                  {channelDict.items.map((item) => (
                    <SelectItem key={item.id} value={item.itemValue}>
                      {item.itemLabel}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
          </FormGrid>
          <Field label="备注">
            <Textarea value={remark} onChange={(event) => setRemark(event.target.value)} placeholder="可选" />
          </Field>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting}>
            {submitting ? "提交中…" : "确认缴费"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
