import { useEffect, useMemo, useState } from "react"
import { Calculator } from "lucide-react"
import { toast } from "sonner"

import { createSubscription, updateSubscription } from "@/api/subscription"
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
import { Field, FormGrid, FormSection } from "@/components/shared/form"
import { DatePicker } from "@/components/shared/date-picker"
import {
  billingCycleLabels,
  permissionCodes,
  subscriptionStatusLabels,
} from "@/lib/constants"
import { useDictionary } from "@/lib/dict"
import { dateInputValue, formatMoney, todayIso, toNumber } from "@/lib/format"
import type { SubscriptionItemVO, SubscriptionItemPayload } from "@/types/subscription"

const cycleMonths: Record<string, number> = {
  MONTHLY: 1,
  QUARTERLY: 3,
  HALF_YEARLY: 6,
  YEARLY: 12,
  LIFETIME: 0,
}

type FormState = {
  name: string
  vendor: string
  category: string
  plan: string
  accountLabel: string
  ownerName: string
  billingCycle: string
  price: string
  currency: string
  exchangeRate: string
  fee: string
  startDate: string
  endDate: string
  autoRenew: boolean
  status: string
  paymentChannel: string
  remindDays: string
  seats: string
  website: string
  tags: string
  remark: string
  recordPayment: boolean
}

const emptyForm: FormState = {
  name: "",
  vendor: "",
  category: "OTHER",
  plan: "",
  accountLabel: "",
  ownerName: "",
  billingCycle: "MONTHLY",
  price: "",
  currency: "CNY",
  exchangeRate: "1",
  fee: "0",
  startDate: todayIso(),
  endDate: "",
  autoRenew: false,
  status: "ACTIVE",
  paymentChannel: "",
  remindDays: "7",
  seats: "1",
  website: "",
  tags: "",
  remark: "",
  recordPayment: true,
}

function toForm(item?: SubscriptionItemVO | null): FormState {
  if (!item) return { ...emptyForm }
  return {
    name: item.name,
    vendor: item.vendor,
    category: item.category || "OTHER",
    plan: item.plan ?? "",
    accountLabel: item.accountLabel ?? "",
    ownerName: item.ownerName ?? "",
    billingCycle: item.billingCycle,
    price: String(item.price ?? 0),
    currency: item.currency || "CNY",
    exchangeRate: String(item.exchangeRate ?? 1),
    fee: String(item.fee ?? 0),
    startDate: dateInputValue(item.startDate) || todayIso(),
    endDate: dateInputValue(item.endDate),
    autoRenew: item.autoRenew,
    status: item.status,
    paymentChannel: item.paymentChannel ?? "",
    remindDays: String(item.remindDays ?? 7),
    seats: String(item.seats ?? 1),
    website: item.website ?? "",
    tags: item.tags ?? "",
    remark: item.remark ?? "",
    recordPayment: false,
  }
}

export function SubscriptionFormDialog({
  open,
  onOpenChange,
  subscription,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  subscription?: SubscriptionItemVO | null
  onSaved: () => void
}) {
  const [form, setForm] = useState<FormState>(emptyForm)
  const [submitting, setSubmitting] = useState(false)
  const categoryDict = useDictionary("subscription_category")
  const vendorDict = useDictionary("subscription_vendor")
  const channelDict = useDictionary("payment_channel")
  const editing = Boolean(subscription)

  useEffect(() => {
    if (open) setForm(toForm(subscription))
  }, [open, subscription])

  const update = <K extends keyof FormState>(key: K, value: FormState[K]) =>
    setForm((current) => ({ ...current, [key]: value }))

  const formula = useMemo(() => {
    const price = toNumber(form.price)
    const rate = toNumber(form.exchangeRate) || 1
    const fee = toNumber(form.fee)
    const months = cycleMonths[form.billingCycle] ?? 1
    const total = price * rate + fee
    return {
      total,
      monthly: months > 0 ? total / months : 0,
      yearly: months > 0 ? (total / months) * 12 : 0,
      months,
    }
  }, [form.price, form.exchangeRate, form.fee, form.billingCycle])

  const handleSubmit = async () => {
    if (!form.name.trim()) {
      toast.error("请输入订阅名称")
      return
    }
    if (!form.vendor.trim()) {
      toast.error("请输入服务商")
      return
    }
    if (!form.price.trim() || toNumber(form.price) < 0) {
      toast.error("请输入正确的价格")
      return
    }
    if (!form.startDate) {
      toast.error("请选择开始日期")
      return
    }
    const payload = {
      name: form.name.trim(),
      vendor: form.vendor.trim(),
      category: form.category || "OTHER",
      plan: form.plan.trim(),
      accountLabel: form.accountLabel.trim(),
      ownerName: form.ownerName.trim(),
      billingCycle: form.billingCycle as SubscriptionItemPayload["billingCycle"],
      price: toNumber(form.price),
      currency: form.currency.trim().toUpperCase() || "CNY",
      exchangeRate: toNumber(form.exchangeRate) || 1,
      fee: toNumber(form.fee),
      startDate: form.startDate,
      endDate: form.endDate || null,
      autoRenew: form.autoRenew,
      status: form.status as SubscriptionItemPayload["status"],
      paymentChannel: form.paymentChannel,
      remindDays: toNumber(form.remindDays),
      seats: toNumber(form.seats) || 1,
      website: form.website.trim(),
      tags: form.tags.trim(),
      remark: form.remark.trim(),
      ...(editing ? {} : { recordPayment: form.recordPayment }),
    }
    setSubmitting(true)
    try {
      if (editing && subscription) {
        await updateSubscription(subscription.id, payload)
        toast.success("订阅已更新")
      } else {
        await createSubscription(payload)
        toast.success("订阅已创建")
      }
      onOpenChange(false)
      onSaved()
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-3xl">
        <DialogHeader>
          <DialogTitle>{editing ? "编辑订阅" : "新增订阅"}</DialogTitle>
          <DialogDescription>
            金额按「原币金额 × 汇率 + 手续费」折算 CNY；每条缴费记录会保存当时的汇率与手续费快照。
          </DialogDescription>
        </DialogHeader>

        <div className="grid gap-6">
          <FormSection title="订阅信息">
            <FormGrid>
              <Field label="订阅名称" required>
                <Input
                  autoFocus
                  value={form.name}
                  onChange={(event) => update("name", event.target.value)}
                  placeholder="ChatGPT Plus"
                />
              </Field>
              <Field label="服务商" required hint="可从字典联想，也可以直接输入">
                <Input
                  list="vendor-options"
                  value={form.vendor}
                  onChange={(event) => update("vendor", event.target.value)}
                  placeholder="OpenAI"
                />
                <datalist id="vendor-options">
                  {vendorDict.items.map((item) => (
                    <option key={item.id} value={item.itemValue}>
                      {item.itemLabel}
                    </option>
                  ))}
                </datalist>
              </Field>
              <Field label="分类">
                <Select value={form.category} onValueChange={(value) => update("category", value)}>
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
              <Field label="套餐">
                <Input value={form.plan} onChange={(event) => update("plan", event.target.value)} placeholder="Plus / Pro / SVIP" />
              </Field>
              <Field label="账号标识">
                <Input
                  value={form.accountLabel}
                  onChange={(event) => update("accountLabel", event.target.value)}
                  placeholder="邮箱 / 手机号（仅展示）"
                />
              </Field>
              <Field label="使用人">
                <Input value={form.ownerName} onChange={(event) => update("ownerName", event.target.value)} placeholder="共享对象" />
              </Field>
            </FormGrid>
          </FormSection>

          <FormSection title="价格与周期" description="汇率按手动填写的值计算，默认 1">
            <FormGrid cols={3}>
              <Field label="计费周期">
                <Select value={form.billingCycle} onValueChange={(value) => update("billingCycle", value)}>
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {Object.entries(billingCycleLabels).map(([value, label]) => (
                      <SelectItem key={value} value={value}>
                        {label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </Field>
              <Field label="价格" required>
                <Input
                  type="number"
                  min={0}
                  step="0.01"
                  value={form.price}
                  onChange={(event) => update("price", event.target.value)}
                  placeholder="0.00"
                />
              </Field>
              <Field label="币种">
                <Input
                  list="currency-options"
                  value={form.currency}
                  onChange={(event) => update("currency", event.target.value.toUpperCase())}
                  maxLength={8}
                  placeholder="CNY"
                />
                <datalist id="currency-options">
                  <option value="CNY" />
                  <option value="USD" />
                  <option value="HKD" />
                  <option value="JPY" />
                  <option value="EUR" />
                </datalist>
              </Field>
              <Field label="汇率" hint="如 USD→CNY 6.7">
                <Input
                  type="number"
                  min={0.0001}
                  step="0.0001"
                  value={form.exchangeRate}
                  onChange={(event) => update("exchangeRate", event.target.value)}
                />
              </Field>
              <Field label="手续费（CNY）">
                <Input
                  type="number"
                  min={0}
                  step="0.01"
                  value={form.fee}
                  onChange={(event) => update("fee", event.target.value)}
                />
              </Field>
              <Field label="提醒天数">
                <Input
                  type="number"
                  min={0}
                  max={365}
                  value={form.remindDays}
                  onChange={(event) => update("remindDays", event.target.value)}
                />
              </Field>
              <Field label="开始日期" required>
                <DatePicker value={form.startDate} onChange={(value) => update("startDate", value)} />
              </Field>
              <Field label="结束日期" hint={form.billingCycle === "LIFETIME" ? "买断不设置结束日期" : "留空按周期自动计算"}>
                <DatePicker
                  value={form.endDate}
                  disabled={form.billingCycle === "LIFETIME"}
                  onChange={(value) => update("endDate", value)}
                />
              </Field>
              <Field label="席位数">
                <Input
                  type="number"
                  min={1}
                  max={1000}
                  value={form.seats}
                  onChange={(event) => update("seats", event.target.value)}
                />
              </Field>
            </FormGrid>

            <div className="flex flex-wrap items-center gap-4 rounded-lg border border-border bg-muted/25 px-3 py-2.5 text-[11px] text-muted-foreground">
              <span className="inline-flex items-center gap-1.5 font-medium text-foreground">
                <Calculator className="size-3.5" /> 折算预览
              </span>
              <span>
                每周期 <span className="num font-medium text-foreground">{formatMoney(formula.total)}</span>
              </span>
              <span>
                月均 <span className="num font-medium text-foreground">{formatMoney(formula.monthly)}</span>
              </span>
              <span>
                年化 <span className="num font-medium text-foreground">{formatMoney(formula.yearly)}</span>
              </span>
              {formula.months === 0 && <span>买断订阅不计入月均</span>}
            </div>
          </FormSection>

          <FormSection title="状态与支付">
            <FormGrid>
              <Field label="订阅状态">
                <Select value={form.status} onValueChange={(value) => update("status", value)}>
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {Object.entries(subscriptionStatusLabels)
                      .filter(([value]) => ["ACTIVE", "PAUSED", "CANCELLED"].includes(value))
                      .map(([value, label]) => (
                        <SelectItem key={value} value={value}>
                          {label}
                        </SelectItem>
                      ))}
                  </SelectContent>
                </Select>
              </Field>
              <Field label="支付渠道">
                <Select
                  value={form.paymentChannel || "none"}
                  onValueChange={(value) => update("paymentChannel", value === "none" ? "" : value)}
                >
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
              <Field label="自动续费">
                <div className="flex h-9 items-center gap-2 rounded-md border border-input bg-card px-3">
                  <Switch checked={form.autoRenew} onCheckedChange={(value) => update("autoRenew", value)} />
                  <span className="text-[12px] text-muted-foreground">
                    {form.autoRenew ? "开启" : "关闭"}
                  </span>
                </div>
              </Field>
              {!editing && (
                <Field label="同时记录首笔缴费" hint="价格或手续费大于 0 时生效">
                  <div className="flex h-9 items-center gap-2 rounded-md border border-input bg-card px-3">
                    <Switch checked={form.recordPayment} onCheckedChange={(value) => update("recordPayment", value)} />
                    <span className="text-[12px] text-muted-foreground">
                      {form.recordPayment ? "记录" : "暂不记录"}
                    </span>
                  </div>
                </Field>
              )}
              <Field label="官网 / 管理地址">
                <Input value={form.website} onChange={(event) => update("website", event.target.value)} placeholder="https://" />
              </Field>
              <Field label="标签">
                <Input value={form.tags} onChange={(event) => update("tags", event.target.value)} placeholder="工作,家庭" />
              </Field>
            </FormGrid>
          </FormSection>

          <FormSection title="备注">
            <Field label="备注">
              <Textarea value={form.remark} onChange={(event) => update("remark", event.target.value)} placeholder="可选" />
            </Field>
          </FormSection>
        </div>

        <DialogFooter className="sticky bottom-0 -mx-6 -mb-6 border-t border-border bg-background px-6 py-4">
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting}>
            {submitting ? "保存中…" : editing ? "保存修改" : "创建订阅"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
