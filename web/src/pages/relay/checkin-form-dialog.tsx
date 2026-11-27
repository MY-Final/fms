import { useEffect, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { toast } from "sonner"

import { createSiteCheckin, fetchSiteCheckinSites, updateSiteCheckin } from "@/api/relay"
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
import { toNumber } from "@/lib/format"
import type { SiteCheckinPayload, SiteCheckinVO } from "@/types/relay"

function todayISO() {
  const now = new Date()
  const offset = now.getTimezoneOffset() * 60_000
  return new Date(now.getTime() - offset).toISOString().slice(0, 10)
}

export function CheckinFormDialog({
  open,
  onOpenChange,
  checkin,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  checkin?: SiteCheckinVO | null
  onSaved: () => void
}) {
  const sitesQuery = useQuery({
    queryKey: ["relay-checkin-sites"],
    queryFn: fetchSiteCheckinSites,
    enabled: open,
  })
  const [siteName, setSiteName] = useState("kunrouter")
  const [checkinDate, setCheckinDate] = useState(todayISO())
  const [customerName, setCustomerName] = useState("")
  const [checkinCount, setCheckinCount] = useState("1")
  const [quotaAmount, setQuotaAmount] = useState("")
  const [quotaCurrency, setQuotaCurrency] = useState("🥚")
  const [rawQuota, setRawQuota] = useState("")
  const [estimatedCost, setEstimatedCost] = useState("")
  const [remark, setRemark] = useState("")
  const [submitting, setSubmitting] = useState(false)
  const editing = Boolean(checkin)

  useEffect(() => {
    if (!open) return
    if (checkin) {
      setSiteName(checkin.siteName || "kunrouter")
      setCheckinDate(checkin.checkinDate || todayISO())
      setCustomerName(checkin.customerName ?? "")
      setCheckinCount(String(checkin.checkinCount || 1))
      setQuotaAmount(String(checkin.quotaAmount ?? ""))
      setQuotaCurrency(checkin.quotaCurrency || "🥚")
      setRawQuota(checkin.rawQuota == null ? "" : String(checkin.rawQuota))
      setEstimatedCost(checkin.estimatedCost == null ? "" : String(checkin.estimatedCost))
      setRemark(checkin.remark ?? "")
      return
    }
    setSiteName("kunrouter")
    setCheckinDate(todayISO())
    setCustomerName("")
    setCheckinCount("1")
    setQuotaAmount("")
    setQuotaCurrency("🥚")
    setRawQuota("")
    setEstimatedCost("")
    setRemark("")
  }, [open, checkin])

  const siteOptions = Array.from(new Set(["kunrouter", ...(sitesQuery.data ?? [])]))

  const handleSubmit = async () => {
    if (!checkinDate) {
      toast.error("请选择签到日期")
      return
    }
    const parsedQuota = toNumber(quotaAmount)
    if (!(parsedQuota > 0)) {
      toast.error("请输入大于 0 的奖励额度")
      return
    }
    const parsedCount = Math.max(1, Math.round(toNumber(checkinCount) || 1))
    const parsedRaw = rawQuota.trim() ? Math.round(toNumber(rawQuota)) : null
    const parsedCost = estimatedCost.trim() ? toNumber(estimatedCost) : null

    const payload: SiteCheckinPayload = {
      siteName: siteName.trim() || "kunrouter",
      checkinDate,
      customerName: customerName.trim() || undefined,
      checkinCount: parsedCount,
      quotaAmount: parsedQuota,
      quotaCurrency,
      rawQuota: parsedRaw,
      estimatedCost: parsedCost,
      remark: remark.trim() || undefined,
    }

    setSubmitting(true)
    try {
      if (editing && checkin) {
        await updateSiteCheckin(checkin.id, payload)
        toast.success("签到奖励记录已更新")
      } else {
        await createSiteCheckin(payload)
        toast.success("签到奖励已登记")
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
          <DialogTitle>{editing ? "编辑签到奖励" : "登记签到奖励"}</DialogTitle>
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
          <Field label="签到日期" required>
            <DatePicker value={checkinDate} onChange={setCheckinDate} />
          </Field>
          <Field label="用户 / 汇总标识">
            <Input
              value={customerName}
              onChange={(event) => setCustomerName(event.target.value)}
              placeholder="如：每日汇总 或 username"
            />
          </Field>
          <Field label="签到人次">
            <Input
              type="number"
              min="1"
              step="1"
              value={checkinCount}
              onChange={(event) => setCheckinCount(event.target.value)}
              placeholder="1"
            />
          </Field>
          <Field label="奖励额度面值" required>
            <div className="flex gap-2">
              <Input
                type="number"
                step="0.0001"
                min="0.0001"
                value={quotaAmount}
                onChange={(event) => setQuotaAmount(event.target.value)}
                placeholder="1.50"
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
          <Field label="折合参考成本 (CNY)">
            <Input
              type="number"
              step="0.01"
              min="0"
              value={estimatedCost}
              onChange={(event) => setEstimatedCost(event.target.value)}
              placeholder="可选，不计入现金支出"
            />
          </Field>
          <Field label="原始 NewAPI Quota" className="sm:col-span-2">
            <Input
              type="number"
              step="1"
              min="0"
              value={rawQuota}
              onChange={(event) => setRawQuota(event.target.value)}
              placeholder="可选，如 500000 = 1 🥚"
            />
          </Field>
          <Field label="备注" className="sm:col-span-2">
            <Textarea
              rows={3}
              value={remark}
              onChange={(event) => setRemark(event.target.value)}
              placeholder="活动说明、异常排查备注等"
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
