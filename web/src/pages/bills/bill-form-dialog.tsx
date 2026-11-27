import { useEffect, useState } from "react"
import { toast } from "sonner"

import { createBill, updateBill } from "@/api/bill"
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
import { Switch } from "@/components/ui/switch"
import { Textarea } from "@/components/ui/textarea"
import { Field, FormGrid } from "@/components/shared/form"
import { DatePicker } from "@/components/shared/date-picker"
import { billCycleLabels } from "@/lib/constants"
import { useDictionary } from "@/lib/dict"
import { dateInputValue, todayIso, toNumber } from "@/lib/format"
import type { BillItemVO, BillItemPayload } from "@/types/bill"

export function BillFormDialog({
  open,
  onOpenChange,
  bill,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  bill?: BillItemVO | null
  onSaved: () => void
}) {
  const categoryDict = useDictionary("bill_category")
  const channelDict = useDictionary("payment_channel")
  const [name, setName] = useState("")
  const [category, setCategory] = useState("OTHER")
  const [amount, setAmount] = useState("")
  const [cycle, setCycle] = useState("MONTHLY")
  const [nextDueDate, setNextDueDate] = useState(todayIso())
  const [remindDays, setRemindDays] = useState("7")
  const [autoPay, setAutoPay] = useState(false)
  const [channel, setChannel] = useState("")
  const [remark, setRemark] = useState("")
  const [submitting, setSubmitting] = useState(false)
  const editing = Boolean(bill)

  useEffect(() => {
    if (!open) return
    if (bill) {
      setName(bill.name)
      setCategory(bill.category || "OTHER")
      setAmount(bill.amount == null ? "" : String(bill.amount))
      setCycle(bill.cycle)
      setNextDueDate(dateInputValue(bill.nextDueDate) || todayIso())
      setRemindDays(String(bill.remindDays ?? 7))
      setAutoPay(bill.autoPay)
      setChannel(bill.paymentChannel ?? "")
      setRemark(bill.remark ?? "")
      return
    }
    setName("")
    setCategory("OTHER")
    setAmount("")
    setCycle("MONTHLY")
    setNextDueDate(todayIso())
    setRemindDays("7")
    setAutoPay(false)
    setChannel("")
    setRemark("")
  }, [open, bill])

  const handleSubmit = async () => {
    if (!name.trim()) {
      toast.error("请输入账单名称")
      return
    }
    if (!nextDueDate) {
      toast.error("请选择下次到期日")
      return
    }
    const payload = {
      name: name.trim(),
      category,
      amount: amount.trim() ? toNumber(amount) : null,
      cycle: cycle as BillItemPayload["cycle"],
      nextDueDate,
      remindDays: toNumber(remindDays),
      autoPay,
      paymentChannel: channel,
      remark: remark.trim(),
    }
    setSubmitting(true)
    try {
      if (editing && bill) {
        await updateBill(bill.id, payload)
        toast.success("账单已更新")
      } else {
        await createBill(payload)
        toast.success("账单已创建")
      }
      onOpenChange(false)
      onSaved()
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{editing ? "编辑账单" : "新增账单"}</DialogTitle>
          <DialogDescription>账单是家庭共享数据，不做 SELF 数据范围过滤。</DialogDescription>
        </DialogHeader>
        <div className="grid gap-4">
          <Field label="账单名称" required>
            <Input autoFocus value={name} onChange={(event) => setName(event.target.value)} placeholder="物业费 / 电费" />
          </Field>
          <FormGrid>
            <Field label="分类">
              <Select value={category} onValueChange={setCategory}>
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {categoryDict.items.length === 0 && <SelectItem value="OTHER">其他</SelectItem>}
                  {categoryDict.items.map((item) => (
                    <SelectItem key={item.id} value={item.itemValue}>
                      {item.itemLabel}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
            <Field label="金额">
              <Input
                type="number"
                min={0}
                step="0.01"
                value={amount}
                onChange={(event) => setAmount(event.target.value)}
                placeholder="预计 / 上次金额"
              />
            </Field>
            <Field label="周期">
              <Select value={cycle} onValueChange={setCycle}>
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {Object.entries(billCycleLabels).map(([value, label]) => (
                    <SelectItem key={value} value={value}>
                      {label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
            <Field label="下次到期日" required>
              <DatePicker value={nextDueDate} onChange={setNextDueDate} />
            </Field>
            <Field label="提前提醒天数">
              <Input
                type="number"
                min={0}
                max={60}
                value={remindDays}
                onChange={(event) => setRemindDays(event.target.value)}
              />
            </Field>
            <Field label="默认缴费方式">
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
            <Field label="自动扣费">
              <div className="flex h-9 items-center gap-2 rounded-md border border-input bg-card px-3">
                <Switch checked={autoPay} onCheckedChange={setAutoPay} />
                <span className="text-[12px] text-muted-foreground">{autoPay ? "是" : "否"}</span>
              </div>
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
            {submitting ? "保存中…" : editing ? "保存修改" : "创建账单"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
