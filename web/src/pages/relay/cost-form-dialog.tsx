import { useEffect, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { toast } from "sonner"

import { createSiteCost, fetchSiteCostProviders, updateSiteCost } from "@/api/relay"
import { Autocomplete } from "@/components/shared/autocomplete"
import { DatePicker } from "@/components/shared/date-picker"
import { Field, FormGrid } from "@/components/shared/form"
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
import { costCycleLabels, costStatusLabels, costTypeLabels } from "@/lib/constants"
import { toNumber } from "@/lib/format"
import type { SiteCostCycle, SiteCostStatus, SiteCostType, SiteOperatingCostPayload, SiteOperatingCostVO } from "@/types/relay"

function todayISO() {
  const now = new Date()
  const offset = now.getTimezoneOffset() * 60_000
  return new Date(now.getTime() - offset).toISOString().slice(0, 10)
}

export function CostFormDialog({
  open,
  onOpenChange,
  cost,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  cost?: SiteOperatingCostVO | null
  onSaved: () => void
}) {
  const providersQuery = useQuery({
    queryKey: ["relay-cost-providers"],
    queryFn: fetchSiteCostProviders,
    enabled: open,
  })
  const [costType, setCostType] = useState<SiteCostType>("server")
  const [name, setName] = useState("")
  const [provider, setProvider] = useState("")
  const [billingCycle, setBillingCycle] = useState<SiteCostCycle>("MONTHLY")
  const [amount, setAmount] = useState("")
  const [currency, setCurrency] = useState("CNY")
  const [cnyAmount, setCnyAmount] = useState("")
  const [paidDate, setPaidDate] = useState(todayISO())
  const [expireDate, setExpireDate] = useState("")
  const [status, setStatus] = useState<SiteCostStatus>("ACTIVE")
  const [remark, setRemark] = useState("")
  const [submitting, setSubmitting] = useState(false)
  const editing = Boolean(cost)

  useEffect(() => {
    if (!open) return
    if (cost) {
      setCostType(cost.costType)
      setName(cost.name)
      setProvider(cost.provider ?? "")
      setBillingCycle(cost.billingCycle)
      setAmount(String(cost.amount ?? 0))
      setCurrency(cost.currency || "CNY")
      setCnyAmount(String(cost.cnyAmount ?? 0))
      setPaidDate(cost.paidDate || todayISO())
      setExpireDate(cost.expireDate ?? "")
      setStatus(cost.status)
      setRemark(cost.remark ?? "")
      return
    }
    setCostType("server")
    setName("")
    setProvider("")
    setBillingCycle("MONTHLY")
    setAmount("")
    setCurrency("CNY")
    setCnyAmount("")
    setPaidDate(todayISO())
    setExpireDate("")
    setStatus("ACTIVE")
    setRemark("")
  }, [open, cost])

  const providerOptions = Array.from(
    new Set(["阿里云", "腾讯云", "Cloudflare", "DMIT", "BandwagonHost", ...(providersQuery.data ?? [])]),
  )

  const handleSubmit = async () => {
    if (!name.trim()) {
      toast.error("请输入项目名称")
      return
    }
    const parsedAmount = toNumber(amount)
    if (!(parsedAmount > 0)) {
      toast.error("请输入大于 0 的金额")
      return
    }
    const parsedCny = currency === "CNY" ? parsedAmount : cnyAmount.trim() ? toNumber(cnyAmount) : parsedAmount
    if (!(parsedCny > 0)) {
      toast.error("请输入有效的折合人民币金额")
      return
    }
    if (!paidDate) {
      toast.error("请选择付款日期")
      return
    }

    const payload: SiteOperatingCostPayload = {
      costType,
      name: name.trim(),
      provider: provider.trim() || undefined,
      billingCycle,
      amount: parsedAmount,
      currency,
      cnyAmount: parsedCny,
      paidDate,
      expireDate: expireDate || null,
      status,
      remark: remark.trim() || undefined,
    }

    setSubmitting(true)
    try {
      if (editing && cost) {
        await updateSiteCost(cost.id, payload)
        toast.success("运营成本已更新")
      } else {
        await createSiteCost(payload)
        toast.success("运营成本已登记")
      }
      onOpenChange(false)
      onSaved()
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{editing ? "编辑运营成本" : "登记运营成本"}</DialogTitle>
        </DialogHeader>
        <FormGrid>
          <Field label="成本类型" required>
            <Select value={costType} onValueChange={(v) => setCostType(v as SiteCostType)}>
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {Object.entries(costTypeLabels).map(([value, label]) => (
                  <SelectItem key={value} value={value}>
                    {label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
          <Field label="项目名称" required>
            <Input
              value={name}
              onChange={(event) => setName(event.target.value)}
              placeholder="如：香港 CN2 云服务器 / wcnmb.fun"
            />
          </Field>
          <Field label="服务商 / 厂商">
            <Autocomplete
              value={provider}
              onChange={setProvider}
              options={providerOptions}
              placeholder="阿里云 / Cloudflare / DMIT…"
            />
          </Field>
          <Field label="计费周期">
            <Select value={billingCycle} onValueChange={(v) => setBillingCycle(v as SiteCostCycle)}>
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {Object.entries(costCycleLabels).map(([value, label]) => (
                  <SelectItem key={value} value={value}>
                    {label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
          <Field label="实付金额" required>
            <div className="flex gap-2">
              <Input
                type="number"
                step="0.01"
                min="0.01"
                value={amount}
                onChange={(event) => setAmount(event.target.value)}
                placeholder="99.00"
                className="flex-1"
              />
              <Select value={currency} onValueChange={setCurrency}>
                <SelectTrigger className="w-24">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="CNY">CNY</SelectItem>
                  <SelectItem value="USD">USD</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </Field>
          {currency !== "CNY" ? (
            <Field label="折合人民币 (CNY)" required>
              <Input
                type="number"
                step="0.01"
                min="0.01"
                value={cnyAmount}
                onChange={(event) => setCnyAmount(event.target.value)}
                placeholder="按汇率折算 CNY"
              />
            </Field>
          ) : (
            <Field label="状态">
              <Select value={status} onValueChange={(v) => setStatus(v as SiteCostStatus)}>
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {Object.entries(costStatusLabels).map(([value, label]) => (
                    <SelectItem key={value} value={value}>
                      {label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
          )}
          <Field label="付款日期" required>
            <DatePicker value={paidDate} onChange={setPaidDate} />
          </Field>
          <Field label="到期日期">
            <DatePicker value={expireDate} onChange={setExpireDate} />
          </Field>
          {currency !== "CNY" && (
            <Field label="状态" className="sm:col-span-2">
              <Select value={status} onValueChange={(v) => setStatus(v as SiteCostStatus)}>
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {Object.entries(costStatusLabels).map(([value, label]) => (
                    <SelectItem key={value} value={value}>
                      {label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
          )}
          <Field label="备注" className="sm:col-span-2">
            <Textarea
              rows={3}
              value={remark}
              onChange={(event) => setRemark(event.target.value)}
              placeholder="配置规格、IP、地区、续费提醒等"
            />
          </Field>
        </FormGrid>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting}>
            {submitting ? "保存中…" : editing ? "保存修改" : "确认登记"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
