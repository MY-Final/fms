import { useEffect, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { toast } from "sonner"

import {
  createSiteRevenue,
  fetchCustomerProfiles,
  fetchSiteRevenueSites,
  updateSiteRevenue,
} from "@/api/relay"
import { Autocomplete } from "@/components/shared/autocomplete"
import { DateTimePicker } from "@/components/shared/date-picker"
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
import {
  revenuePaymentLabels,
  revenueSourceLabels,
  revenueStatusLabels,
} from "@/lib/constants"
import { datetimeInputValue, nowLocalInput, toNumber } from "@/lib/format"
import type { SiteRevenuePayload, SiteRevenueSource, SiteRevenueStatus, SiteRevenueVO } from "@/types/relay"

export function RevenueFormDialog({
  open,
  onOpenChange,
  revenue,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  revenue?: SiteRevenueVO | null
  onSaved: () => void
}) {
  const sitesQuery = useQuery({
    queryKey: ["relay-revenue-sites"],
    queryFn: fetchSiteRevenueSites,
    enabled: open,
  })
  const [siteName, setSiteName] = useState("kunrouter")
  const [source, setSource] = useState<SiteRevenueSource>("topup")
  const [customerName, setCustomerName] = useState("")
  const profilesQuery = useQuery({ queryKey: ["customer-profiles"], queryFn: fetchCustomerProfiles })
  const customerOptions = (profilesQuery.data ?? []).map((profile) => ({
    value: profile.name,
    label:
      profile.aliases.length > 0
        ? `${profile.name}（${profile.aliases.join(" / ")}）`
        : profile.name,
  }))
  const [amount, setAmount] = useState("")
  const [quotaAmount, setQuotaAmount] = useState("")
  const [quotaCurrency, setQuotaCurrency] = useState("🥚")
  const [receivedTime, setReceivedTime] = useState(nowLocalInput())
  const [paymentMethod, setPaymentMethod] = useState("epay")
  const [tradeNo, setTradeNo] = useState("")
  const [status, setStatus] = useState<SiteRevenueStatus>("PAID")
  const [remark, setRemark] = useState("")
  const [campaign, setCampaign] = useState("")
  const [submitting, setSubmitting] = useState(false)
  const editing = Boolean(revenue)

  useEffect(() => {
    if (!open) return
    if (revenue) {
      setSiteName(revenue.siteName || "kunrouter")
      setSource(revenue.source || "topup")
      setCustomerName(revenue.customerName ?? "")
      setAmount(String(revenue.amount ?? 0))
      setQuotaAmount(revenue.quotaAmount == null ? "" : String(revenue.quotaAmount))
      setQuotaCurrency(revenue.quotaCurrency || "🥚")
      setReceivedTime(datetimeInputValue(revenue.receivedTime) || nowLocalInput())
      setPaymentMethod(revenue.paymentMethod ?? "")
      setTradeNo(revenue.tradeNo ?? "")
      setStatus(revenue.status)
      setRemark(revenue.remark ?? "")
    setCampaign(revenue.campaign ?? "")
      return
    }
    setSiteName("kunrouter")
    setSource("topup")
    setCustomerName("")
    setAmount("")
    setQuotaAmount("")
    setQuotaCurrency("🥚")
    setReceivedTime(nowLocalInput())
    setPaymentMethod("epay")
    setTradeNo("")
    setStatus("PAID")
    setRemark("")
    setCampaign("")
  }, [open, revenue])

  const siteOptions = Array.from(new Set(["kunrouter", ...(sitesQuery.data ?? [])]))

  const handleSubmit = async () => {
    const parsedAmount = toNumber(amount)
    if (amount.trim() === "") {
      toast.error("请输入实收金额")
      return
    }
    const zeroAllowed = source === "manual" || source === "subscription"
    if (parsedAmount < 0 || (!zeroAllowed && parsedAmount <= 0)) {
      toast.error(zeroAllowed ? "实收金额不能为负数" : "实收金额必须大于 0")
      return
    }
    if (!receivedTime) {
      toast.error("请选择收款时间")
      return
    }
    const parsedQuota = quotaAmount.trim() ? toNumber(quotaAmount) : null
    if (parsedQuota !== null && !(parsedQuota > 0)) {
      toast.error("发放额度必须大于 0")
      return
    }

    const payload: SiteRevenuePayload = {
      siteName: siteName.trim() || "kunrouter",
      source,
      customerName: customerName.trim() || undefined,
      amount: parsedAmount,
      quotaAmount: parsedQuota,
      quotaCurrency,
      receivedTime: `${receivedTime}:00`,
      paymentMethod: paymentMethod || undefined,
      tradeNo: tradeNo.trim() || undefined,
      status,
      remark: remark.trim() || undefined,
    campaign: campaign.trim() || undefined,
    }

    setSubmitting(true)
    try {
      if (editing && revenue) {
        await updateSiteRevenue(revenue.id, payload)
        toast.success("收入记录已更新")
      } else {
        await createSiteRevenue(payload)
        toast.success("收入记录已登记")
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
          <DialogTitle>{editing ? "编辑站点收入" : "登记站点收入"}</DialogTitle>
        </DialogHeader>
        <FormGrid>
          <Field label="站点名称" required>
            <Autocomplete
              value={siteName}
              onChange={setSiteName}
              options={siteOptions}
              placeholder="kunrouter"
            />
          </Field>
          <Field label="收入来源" required>
            <Select value={source} onValueChange={(value) => setSource(value as SiteRevenueSource)}>
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {Object.entries(revenueSourceLabels).map(([value, label]) => (
                  <SelectItem key={value} value={value}>
                    {label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
          <Field label="下单用户 / 客户" hint="可从客户档案中选择">
            <Autocomplete
              value={customerName}
              onChange={setCustomerName}
              options={customerOptions}
              placeholder="username 或 UID"
            />
          </Field>
          <Field label="实收金额 (CNY)" required>
            <Input
              type="number"
              step="0.01"
              min={source === "manual" || source === "subscription" ? "0" : "0.01"}
              value={amount}
              onChange={(event) => setAmount(event.target.value)}
              placeholder="50.00"
            />
          </Field>
          <Field label="发放额度 / 面值">
            <div className="flex gap-2">
              <Input
                type="number"
                step="0.01"
                min="0.01"
                value={quotaAmount}
                onChange={(event) => setQuotaAmount(event.target.value)}
                placeholder="可选"
                className="flex-1"
              />
              <Select value={quotaCurrency} onValueChange={setQuotaCurrency}>
                <SelectTrigger className="w-24">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="🥚">🥚</SelectItem>
                  <SelectItem value="USD">USD</SelectItem>
                  <SelectItem value="CNY">CNY</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </Field>
          <Field label="收款时间" required>
            <DateTimePicker value={receivedTime} onChange={setReceivedTime} />
          </Field>
          <Field label="支付方式">
            <Select value={paymentMethod || "none"} onValueChange={(v) => setPaymentMethod(v === "none" ? "" : v)}>
              <SelectTrigger className="w-full">
                <SelectValue placeholder="选择支付方式" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="none">未指定</SelectItem>
                {Object.entries(revenuePaymentLabels).map(([value, label]) => (
                  <SelectItem key={value} value={value}>
                    {label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
          <Field label="状态">
            <Select value={status} onValueChange={(value) => setStatus(value as SiteRevenueStatus)}>
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {Object.entries(revenueStatusLabels).map(([value, label]) => (
                  <SelectItem key={value} value={value}>
                    {label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
          <Field label="订单号 / 流水号" className="sm:col-span-2">
            <Input
              value={tradeNo}
              onChange={(event) => setTradeNo(event.target.value)}
              placeholder="NewAPI TopUp trade_no"
            />
          </Field>
          <Field label="活动批次" hint="用于活动效果统计，例如 双十二2026">
            <Input
              value={campaign}
              onChange={(event) => setCampaign(event.target.value)}
              placeholder="不参与活动可留空"
              maxLength={64}
            />
          </Field>
          <Field label="备注" className="sm:col-span-2">
            <Textarea
              rows={3}
              value={remark}
              onChange={(event) => setRemark(event.target.value)}
              placeholder="套餐名称、折扣说明等"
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
