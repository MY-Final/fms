import { useEffect, useMemo, useState } from "react"
import { toast } from "sonner"

import { createShoppingItem, updateShoppingItem } from "@/api/shopping"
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
import { flattenTree } from "@/lib/tree"
import { toNumber } from "@/lib/format"
import type { CategoryVO } from "@/types/asset"
import type { ShoppingItemVO, ShoppingSuggestionVO, ShoppingItemPayload } from "@/types/shopping"

export function ShoppingItemDialog({
  open,
  onOpenChange,
  item,
  suggestion,
  categories,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  item?: ShoppingItemVO | null
  suggestion?: ShoppingSuggestionVO | null
  categories: CategoryVO[]
  onSaved: () => void
}) {
  const [name, setName] = useState("")
  const [categoryId, setCategoryId] = useState("")
  const [quantity, setQuantity] = useState("1")
  const [unit, setUnit] = useState("个")
  const [source, setSource] = useState("MANUAL")
  const [remark, setRemark] = useState("")
  const [submitting, setSubmitting] = useState(false)
  const editing = Boolean(item)
  const categoryOptions = useMemo(() => flattenTree(categories), [categories])

  useEffect(() => {
    if (!open) return
    if (item) {
      setName(item.name)
      setCategoryId(item.categoryId && item.categoryId !== "0" ? item.categoryId : "")
      setQuantity(String(item.quantity))
      setUnit(item.unit)
      setSource(item.source)
      setRemark(item.remark ?? "")
      return
    }
    if (suggestion) {
      setName(suggestion.name)
      setCategoryId(suggestion.categoryId && suggestion.categoryId !== "0" ? suggestion.categoryId : "")
      setQuantity(String(suggestion.warnQuantity ?? suggestion.quantity ?? 1))
      setUnit(suggestion.unit || "个")
      setSource(suggestion.lowStock ? "LOW_STOCK" : "EXPIRING")
      setRemark("")
      return
    }
    setName("")
    setCategoryId("")
    setQuantity("1")
    setUnit("个")
    setSource("MANUAL")
    setRemark("")
  }, [open, item, suggestion])

  const handleSubmit = async () => {
    if (!name.trim()) {
      toast.error("请输入物品名称")
      return
    }
    const amount = toNumber(quantity)
    if (amount <= 0) {
      toast.error("数量必须大于 0")
      return
    }
    setSubmitting(true)
    try {
      if (editing && item) {
        await updateShoppingItem(item.id, {
          name: name.trim(),
          categoryId: categoryId || null,
          quantity: amount,
          unit: unit.trim() || "个",
          remark: remark.trim(),
        })
        toast.success("清单项已更新")
      } else {
        await createShoppingItem({
          name: name.trim(),
          categoryId: categoryId || null,
          quantity: amount,
          unit: unit.trim() || "个",
          assetId: suggestion?.assetId ?? null,
          source: source as ShoppingItemPayload["source"],
          remark: remark.trim(),
        })
        toast.success("已加入购物清单")
      }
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
          <DialogTitle>{editing ? "编辑清单项" : suggestion ? "加入补货清单" : "新增购物项"}</DialogTitle>
          <DialogDescription>
            {suggestion
              ? "补货建议来自消耗品的低库存或临期资产；入库时可以回写资产库存。"
              : "购物清单是租户共享的，家庭成员都能看到并勾选已购。"}
          </DialogDescription>
        </DialogHeader>

        <div className="grid gap-4">
          <Field label="物品名称" required>
            <Input autoFocus value={name} onChange={(event) => setName(event.target.value)} placeholder="牛奶 / 洗衣液" />
          </Field>
          <FormGrid>
            <Field label="分类">
              <Select
                value={categoryId || "none"}
                onValueChange={(value) => setCategoryId(value === "none" ? "" : value)}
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
            <Field label="数量" required>
              <Input
                type="number"
                min={0.001}
                step="0.001"
                value={quantity}
                onChange={(event) => setQuantity(event.target.value)}
              />
            </Field>
            <Field label="单位">
              <Input value={unit} onChange={(event) => setUnit(event.target.value)} placeholder="个 / 盒 / 瓶" />
            </Field>
            {!editing && (
              <Field label="来源">
                <Select value={source} onValueChange={setSource} disabled={Boolean(suggestion)}>
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="MANUAL">手动添加</SelectItem>
                    <SelectItem value="LOW_STOCK">库存不足</SelectItem>
                    <SelectItem value="EXPIRING">临期补货</SelectItem>
                  </SelectContent>
                </Select>
              </Field>
            )}
          </FormGrid>
          {suggestion && (
            <div className="rounded-lg border border-border bg-muted/25 px-3 py-2 text-[11px] text-muted-foreground">
              关联资产：{suggestion.name} · 当前 {suggestion.quantity}
              {suggestion.unit} · 预警 {suggestion.warnQuantity ?? "—"}
              {suggestion.unit}
            </div>
          )}
          <Field label="备注">
            <Textarea value={remark} onChange={(event) => setRemark(event.target.value)} placeholder="可选，例如品牌 / 规格" />
          </Field>
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting}>
            {submitting ? "保存中…" : editing ? "保存修改" : "加入清单"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
