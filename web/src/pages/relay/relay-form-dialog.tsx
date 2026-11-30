import { useEffect, useMemo, useState } from "react"
import { toast } from "sonner"

import { createRelayRecharge, fetchRelayPlatforms, updateRelayRecharge } from "@/api/relay"
import { useQuery } from "@tanstack/react-query"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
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
import { DateTimePicker } from "@/components/shared/date-picker"
import { Autocomplete } from "@/components/shared/autocomplete"
import { relayStatusLabels } from "@/lib/constants"
import { useDictionary } from "@/lib/dict"
import { datetimeInputValue, formatMoney, nowLocalInput, toNumber } from "@/lib/format"
import type { RelayRechargeVO, RelayRechargePayload, RelaySettlementType } from "@/types/relay"

export function RelayFormDialog({
  open,
  onOpenChange,
  recharge,
  duplicateFrom,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  recharge?: RelayRechargeVO | null
  duplicateFrom?: RelayRechargeVO | null
  onSaved: () => void
}) {
  const channelDict = useDictionary("payment_channel")
  const platformsQuery = useQuery({ queryKey: ["relay-platforms"], queryFn: fetchRelayPlatforms, enabled: open })
  const [platform, setPlatform] = useState("")
  const [accountLabel, setAccountLabel] = useState("")
  const [amount, setAmount] = useState("")
  const [creditAmount, setCreditAmount] = useState("")
  const [creditCurrency, setCreditCurrency] = useState("USD")
  const [paidTime, setPaidTime] = useState(nowLocalInput())
  const [channel, setChannel] = useState("")
  const [transactionNo, setTransactionNo] = useState("")
  const [status, setStatus] = useState("PAID")
  const [settlementType, setSettlementType] = useState<RelaySettlementType>("PREPAID")
  const [settlementMonth, setSettlementMonth] = useState("")
  const [remark, setRemark] = useState("")
  const [submitting, setSubmitting] = useState(false)
  const editing = Boolean(recharge)

  useEffect(() => {
    if (!open) return
    const source = recharge ?? duplicateFrom
    const nowInput = nowLocalInput()
    if (source) {
      setPlatform(source.platform)
      setAccountLabel(source.accountLabel ?? "")
      setAmount(String(source.amount ?? 0))
      setCreditAmount(source.creditAmount == null ? "" : String(source.creditAmount))
      setCreditCurrency(source.creditCurrency || "USD")
      setPaidTime(recharge ? datetimeInputValue(recharge.paidTime) || nowInput : nowInput)
      setChannel(source.paymentChannel ?? "")
      setTransactionNo(recharge ? (recharge.transactionNo ?? "") : "")
      setStatus(source.status)
      setSettlementType(source.settlementType ?? "PREPAID")
      setSettlementMonth(recharge ? (recharge.settlementMonth ?? "") : nowInput.slice(0, 7))
      setRemark(source.remark ?? "")
      return
    }
    setPlatform("")
    setAccountLabel("")
    setAmount("")
    setCreditAmount("")
    setCreditCurrency("USD")
    setPaidTime(nowInput)
    setChannel("")
    setTransactionNo("")
    setStatus("PAID")
    setSettlementType("PREPAID")
    setSettlementMonth(nowInput.slice(0, 7))
    setRemark("")
  }, [open, recharge, duplicateFrom])

  const unitCost = useMemo(() => {
    const paid = toNumber(amount)
    const credit = toNumber(creditAmount)
    return credit > 0 ? paid / credit : null
  }, [amount, creditAmount])

  const handleSubmit = async () => {
    if (!platform.trim()) {
      toast.error("请输入上游平台")
      return
    }
    const numAmount = amount.trim() === "" ? 0 : toNumber(amount)
    if (settlementType === "CREDIT") {
      if (numAmount < 0) {
        toast.error("垫资金额不能为负数")
        return
      }
    } else if (numAmount <= 0) {
      toast.error("实付金额必须大于 0")
      return
    }
    if (creditAmount.trim() && toNumber(creditAmount) <= 0) {
      toast.error("到账额度必须大于 0")
      return
    }
    if (!paidTime) {
      toast.error("请选择充值时间")
      return
    }
    const payload: RelayRechargePayload = {
      platform: platform.trim(),
      accountLabel: accountLabel.trim(),
      amount: numAmount,
      creditAmount: creditAmount.trim() ? toNumber(creditAmount) : null,
      creditCurrency,
      paidTime: paidTime.length === 16 ? `${paidTime}:00` : paidTime,
      paymentChannel: channel,
      transactionNo: transactionNo.trim(),
      status: status as RelayRechargePayload["status"],
      settlementType,
      settlementMonth: settlementType === "CREDIT" ? (settlementMonth.trim() || paidTime.slice(0, 7)) : undefined,
      remark: remark.trim(),
    }
    setSubmitting(true)
    try {
      if (editing && recharge) {
        await updateRelayRecharge(recharge.id, payload)
        toast.success("充值记录已更新")
      } else {
        await createRelayRecharge(payload)
        toast.success("充值记录已创建")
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
          <DialogTitle>{editing ? "编辑充值记录" : "新增充值记录"}</DialogTitle>
        </DialogHeader>

        <div className="grid gap-4">
          <FormGrid>
            <Field label="上游平台" required>
              <Autocomplete
                value={platform}
                onChange={setPlatform}
                options={platformsQuery.data ?? []}
                placeholder="OpenAI / 某中转站"
              />
            </Field>
            <Field label="账号 / 分组">
              <Input value={accountLabel} onChange={(event) => setAccountLabel(event.target.value)} placeholder="可选" />
            </Field>
            <Field label="结算方式">
              <Select
                value={settlementType}
                onValueChange={(v) => {
                  const next = v as RelaySettlementType
                  setSettlementType(next)
                  if (!editing) {
                    if (next === "CREDIT") {
                      setStatus("PENDING")
                      if (!settlementMonth) setSettlementMonth(paidTime.slice(0, 7))
                      if (!amount) setAmount("0")
                    } else {
                      setStatus("PAID")
                    }
                  }
                }}
              >
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="PREPAID">现结（立即付款）</SelectItem>
                  <SelectItem value="CREDIT">供应商垫资（月结挂账）</SelectItem>
                </SelectContent>
              </Select>
            </Field>
            {settlementType === "CREDIT" && (
              <Field label="所属账期（YYYY-MM）">
                <Input
                  value={settlementMonth}
                  onChange={(e) => setSettlementMonth(e.target.value)}
                  placeholder="2026-11"
                  maxLength={7}
                />
              </Field>
            )}
            <Field label={settlementType === "CREDIT" ? "约定/预估金额（CNY，可填 0）" : "实付金额（CNY）"} required>
              <Input
                type="number"
                min={settlementType === "CREDIT" ? 0 : 0.01}
                step="0.01"
                value={amount}
                onChange={(event) => setAmount(event.target.value)}
              />
            </Field>
            <Field label="到账额度">
              <Input
                type="number"
                min={0.01}
                step="0.01"
                value={creditAmount}
                onChange={(event) => setCreditAmount(event.target.value)}
              />
            </Field>
            <Field label="到账币种">
              <Select value={creditCurrency} onValueChange={setCreditCurrency}>
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="USD">USD</SelectItem>
                  <SelectItem value="CNY">CNY</SelectItem>
                  <SelectItem value="USDT">USDT</SelectItem>
                </SelectContent>
              </Select>
            </Field>
            <Field label="采购成本">
              <div className="flex h-9 items-center rounded-md border border-input bg-muted/25 px-3 text-[12px] text-muted-foreground">
                {unitCost == null ? "—" : `¥${unitCost.toFixed(4)} / 1 ${creditCurrency}`}
              </div>
            </Field>
            <Field label="充值时间" required>
              <DateTimePicker value={paidTime} onChange={setPaidTime} />
            </Field>
            <Field label="状态">
              <Select value={status} onValueChange={setStatus}>
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {Object.entries(relayStatusLabels).map(([value, label]) => (
                    <SelectItem key={value} value={value}>
                      {label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
            <Field label="支付方式">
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
            <Field label="订单号">
              <Input value={transactionNo} onChange={(event) => setTransactionNo(event.target.value)} placeholder="可选" />
            </Field>
          </FormGrid>
          <Field label="备注">
            <Textarea value={remark} onChange={(event) => setRemark(event.target.value)} placeholder="可选" />
          </Field>
          {amount && creditAmount && (
            <div className="rounded-lg border border-border bg-muted/25 px-3 py-2 text-[11px] text-muted-foreground">
              实付 {formatMoney(amount)}，到账 {creditAmount} {creditCurrency}
              {unitCost != null && ` · 成本 ¥${unitCost.toFixed(4)} / 1 ${creditCurrency}`}
            </div>
          )}
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting}>
            {submitting ? "保存中…" : editing ? "保存修改" : "创建记录"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
