import { useEffect, useMemo, useState } from "react"
import { toast } from "sonner"

import { createAsset, updateAsset } from "@/api/asset"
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
import { Field, FormGrid, FormSection } from "@/components/shared/form"
import { DatePicker } from "@/components/shared/date-picker"
import { assetStatusOptions, assetStatusLabels } from "@/lib/constants"
import { dateInputValue, formatMoney, toNumber } from "@/lib/format"
import { flattenTree } from "@/lib/tree"
import type { AssetItemVO, CategoryVO, LocationVO, AssetItemPayload } from "@/types/asset"

type FormState = {
  name: string
  kind: "DURABLE" | "CONSUMABLE"
  categoryId: string
  locationId: string
  brand: string
  model: string
  spec: string
  barcode: string
  sn: string
  unit: string
  quantity: string
  warnQuantity: string
  purchasePrice: string
  currentValue: string
  purchaseDate: string
  warrantyEnd: string
  expireDate: string
  currency: string
  purchaseChannel: string
  status: string
  tags: string
  remark: string
}

const emptyForm: FormState = {
  name: "",
  kind: "CONSUMABLE",
  categoryId: "",
  locationId: "",
  brand: "",
  model: "",
  spec: "",
  barcode: "",
  sn: "",
  unit: "个",
  quantity: "1",
  warnQuantity: "",
  purchasePrice: "",
  currentValue: "",
  purchaseDate: "",
  warrantyEnd: "",
  expireDate: "",
  currency: "CNY",
  purchaseChannel: "",
  status: "IN_USE",
  tags: "",
  remark: "",
}

function toForm(asset?: AssetItemVO | null): FormState {
  if (!asset) return { ...emptyForm }
  return {
    name: asset.name,
    kind: asset.kind,
    categoryId: asset.categoryId && asset.categoryId !== "0" ? asset.categoryId : "",
    locationId: asset.locationId && asset.locationId !== "0" ? asset.locationId : "",
    brand: asset.brand ?? "",
    model: asset.model ?? "",
    spec: asset.spec ?? "",
    barcode: asset.barcode ?? "",
    sn: asset.sn ?? "",
    unit: asset.unit || "个",
    quantity: String(asset.quantity ?? 1),
    warnQuantity: asset.warnQuantity == null ? "" : String(asset.warnQuantity),
    purchasePrice: asset.purchasePrice == null ? "" : String(asset.purchasePrice),
    currentValue: asset.currentValue == null ? "" : String(asset.currentValue),
    purchaseDate: dateInputValue(asset.purchaseDate),
    warrantyEnd: dateInputValue(asset.warrantyEnd),
    expireDate: dateInputValue(asset.expireDate),
    currency: asset.currency || "CNY",
    purchaseChannel: asset.purchaseChannel ?? "",
    status: asset.status,
    tags: asset.tags ?? "",
    remark: asset.remark ?? "",
  }
}

function nullableNumber(value: string) {
  if (!value.trim()) return null
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : null
}

function nullableText(value: string) {
  const trimmed = value.trim()
  return trimmed ? trimmed : null
}

export function AssetFormDialog({
  open,
  onOpenChange,
  asset,
  categories,
  locations,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  asset?: AssetItemVO | null
  categories: CategoryVO[]
  locations: LocationVO[]
  onSaved: () => void
}) {
  const [form, setForm] = useState<FormState>(emptyForm)
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    if (open) setForm(toForm(asset))
  }, [open, asset])

  const categoryOptions = useMemo(() => flattenTree(categories), [categories])
  const locationOptions = useMemo(() => flattenTree(locations), [locations])
  const editing = Boolean(asset)

  const update = <K extends keyof FormState>(key: K, value: FormState[K]) =>
    setForm((current) => ({ ...current, [key]: value }))

  const handleSubmit = async () => {
    if (!form.name.trim()) {
      toast.error("请输入资产名称")
      return
    }
    const payload = {
      name: form.name.trim(),
      kind: form.kind,
      categoryId: form.categoryId || null,
      locationId: form.locationId || null,
      brand: form.brand.trim(),
      model: form.model.trim(),
      spec: form.spec.trim(),
      barcode: form.barcode.trim(),
      sn: form.sn.trim(),
      unit: form.unit.trim() || "个",
      quantity: form.kind === "DURABLE" ? 1 : toNumber(form.quantity),
      warnQuantity: nullableNumber(form.warnQuantity),
      purchasePrice: nullableNumber(form.purchasePrice),
      currentValue: nullableNumber(form.currentValue),
      purchaseDate: form.purchaseDate || null,
      warrantyEnd: form.warrantyEnd || null,
      expireDate: form.expireDate || null,
      currency: form.currency.trim() || "CNY",
      purchaseChannel: form.purchaseChannel.trim(),
      status: form.status as AssetItemPayload["status"],
      tags: form.tags.trim(),
      remark: form.remark.trim(),
    }
    setSubmitting(true)
    try {
      if (editing && asset) {
        await updateAsset(asset.id, payload)
        toast.success("资产已更新")
      } else {
        await createAsset(payload)
        toast.success("资产已创建")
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
          <DialogTitle>{editing ? "编辑资产" : "新增资产"}</DialogTitle>
          <DialogDescription>
            {editing ? "资产类型创建后不可修改，数量与状态变更会写入库存流水。" : "耐用品数量固定为 1；消耗品需要维护数量、单位与预警值。"}
          </DialogDescription>
        </DialogHeader>

        <div className="grid gap-6">
          <FormSection title="基本信息" description="名称与类型是资产台账的核心标识">
            <FormGrid>
              <Field label="资产名称" required className="sm:col-span-2">
                <Input
                  autoFocus
                  value={form.name}
                  onChange={(event) => update("name", event.target.value)}
                  placeholder="例如 iPhone 15 Pro / 厨房纸巾"
                />
              </Field>
              <Field label="资产类型" required>
                <Select
                  value={form.kind}
                  disabled={editing}
                  onValueChange={(value) => update("kind", value as FormState["kind"])}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="DURABLE">耐用品 · 3C / 家电 / 家具</SelectItem>
                    <SelectItem value="CONSUMABLE">消耗品 · 食品 / 日化</SelectItem>
                  </SelectContent>
                </Select>
              </Field>
              <Field label="品牌">
                <Input value={form.brand} onChange={(event) => update("brand", event.target.value)} placeholder="Apple / 无印良品" />
              </Field>
              <Field label="型号">
                <Input value={form.model} onChange={(event) => update("model", event.target.value)} placeholder="A3108" />
              </Field>
              <Field label="规格">
                <Input value={form.spec} onChange={(event) => update("spec", event.target.value)} placeholder="256G 原色钛金属" />
              </Field>
            </FormGrid>
          </FormSection>

          <FormSection title="分类与位置" description="用于资产树筛选和家庭位置管理">
            <FormGrid>
              <Field label="分类">
                <Select
                  value={form.categoryId || "none"}
                  onValueChange={(value) => update("categoryId", value === "none" ? "" : value)}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue placeholder="未分类" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">未分类</SelectItem>
                    {categoryOptions.map(({ node, depth }) => (
                      <SelectItem key={node.id} value={node.id}>
                        {"　".repeat(depth)}
                        {node.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </Field>
              <Field label="存放位置">
                <Select
                  value={form.locationId || "none"}
                  onValueChange={(value) => update("locationId", value === "none" ? "" : value)}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue placeholder="未指定" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">未指定</SelectItem>
                    {locationOptions.map(({ node, depth }) => (
                      <SelectItem key={node.id} value={node.id}>
                        {"　".repeat(depth)}
                        {node.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </Field>
              <Field label="条码">
                <Input value={form.barcode} onChange={(event) => update("barcode", event.target.value)} placeholder="扫码录入用的条码" />
              </Field>
              <Field label="序列号 / IMEI">
                <Input value={form.sn} onChange={(event) => update("sn", event.target.value)} placeholder="耐用品建议填写" />
              </Field>
            </FormGrid>
          </FormSection>

          <FormSection title="库存与金额" description="金额按人民币展示，汇率类数据在订阅模块维护">
            <FormGrid cols={3}>
              <Field label="数量">
                <Input
                  type="number"
                  min={0}
                  step="0.001"
                  value={form.kind === "DURABLE" ? "1" : form.quantity}
                  disabled={form.kind === "DURABLE"}
                  onChange={(event) => update("quantity", event.target.value)}
                />
              </Field>
              <Field label="单位">
                <Input value={form.unit} onChange={(event) => update("unit", event.target.value)} placeholder="个 / 盒 / kg" />
              </Field>
              <Field label="预警数量" hint={form.kind === "CONSUMABLE" ? "低于该值会进入补货建议" : "耐用品无需设置"}>
                <Input
                  type="number"
                  min={0}
                  step="0.001"
                  value={form.warnQuantity}
                  disabled={form.kind === "DURABLE"}
                  onChange={(event) => update("warnQuantity", event.target.value)}
                />
              </Field>
              <Field label="购入价">
                <Input
                  type="number"
                  min={0}
                  step="0.01"
                  value={form.purchasePrice}
                  onChange={(event) => update("purchasePrice", event.target.value)}
                  placeholder="0.00"
                />
              </Field>
              <Field label="当前估值">
                <Input
                  type="number"
                  min={0}
                  step="0.01"
                  value={form.currentValue}
                  onChange={(event) => update("currentValue", event.target.value)}
                  placeholder="可选"
                />
              </Field>
              <Field label="币种">
                <Input value={form.currency} onChange={(event) => update("currency", event.target.value)} placeholder="CNY" maxLength={3} />
              </Field>
            </FormGrid>
          </FormSection>

          <FormSection title="日期与状态" description="到期日进入临期提醒，保修日用于耐用品">
            <FormGrid cols={3}>
              <Field label="购买日期">
                <DatePicker value={form.purchaseDate} onChange={(value) => update("purchaseDate", value)} />
              </Field>
              <Field label="保修截止">
                <DatePicker value={form.warrantyEnd} onChange={(value) => update("warrantyEnd", value)} />
              </Field>
              <Field label="过期日期">
                <DatePicker value={form.expireDate} onChange={(value) => update("expireDate", value)} />
              </Field>
              <Field label="购买渠道">
                <Input value={form.purchaseChannel} onChange={(event) => update("purchaseChannel", event.target.value)} placeholder="京东 / 淘宝 / 线下" />
              </Field>
              <Field label="状态">
                <Select value={form.status} onValueChange={(value) => update("status", value)}>
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {assetStatusOptions.map((option) => (
                      <SelectItem key={option.value} value={option.value}>
                        {option.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </Field>
              <Field label="标签">
                <Input value={form.tags} onChange={(event) => update("tags", event.target.value)} placeholder="工作,出差" />
              </Field>
            </FormGrid>
          </FormSection>

          <FormSection title="备注">
            <Field label="备注">
              <Textarea value={form.remark} onChange={(event) => update("remark", event.target.value)} placeholder="补充说明、购买凭证信息等" />
            </Field>
          </FormSection>

          {editing && asset && (
            <div className="flex flex-wrap items-center gap-3 rounded-lg bg-muted/40 px-3 py-2 text-[11px] text-muted-foreground">
              <span>当前数量 {asset.quantity}</span>
              <span>·</span>
              <span>购入价 {formatMoney(asset.purchasePrice)}</span>
              <span>·</span>
              <span>状态 {assetStatusLabels[asset.status] ?? asset.status}</span>
            </div>
          )}
        </div>

        <DialogFooter className="sticky bottom-0 -mx-6 -mb-6 border-t border-border bg-background px-6 py-4">
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting}>
            {submitting ? "保存中…" : editing ? "保存修改" : "创建资产"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
