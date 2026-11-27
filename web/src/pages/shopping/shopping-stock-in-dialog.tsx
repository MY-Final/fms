import { useEffect, useState } from "react"
import { PackageCheck } from "lucide-react"
import { toast } from "sonner"

import { stockInShoppingItem } from "@/api/shopping"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Field } from "@/components/shared/form"
import { Input } from "@/components/ui/input"
import { toNumber } from "@/lib/format"
import type { ShoppingItemVO } from "@/types/shopping"

export function ShoppingStockInDialog({
  open,
  onOpenChange,
  item,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  item: ShoppingItemVO | null
  onSaved: () => void
}) {
  const [quantity, setQuantity] = useState("1")
  const [unitPrice, setUnitPrice] = useState("")
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    if (!open || !item) return
    setQuantity(String(item.quantity || 1))
    setUnitPrice("")
  }, [open, item])

  const handleSubmit = async () => {
    if (!item) return
    const amount = toNumber(quantity)
    if (amount <= 0) {
      toast.error("入库数量必须大于 0")
      return
    }
    setSubmitting(true)
    try {
      await stockInShoppingItem(item.id, {
        quantity: amount,
        unitPrice: unitPrice ? toNumber(unitPrice) : undefined,
      })
      toast.success("已入库，资产库存流水已更新")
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
            <PackageCheck className="size-4 text-primary" />
            入库到资产
          </DialogTitle>
          <DialogDescription>
            {item ? `「${item.name}」入库后会写资产库存流水，并标记该清单项已入库。` : ""}
          </DialogDescription>
        </DialogHeader>
        <div className="grid gap-4">
          <Field label="入库数量" required>
            <Input
              type="number"
              min={0.001}
              step="0.001"
              value={quantity}
              onChange={(event) => setQuantity(event.target.value)}
            />
          </Field>
          <Field label="单价（可选）" hint="用于计算本次入库金额并写入库存流水">
            <Input
              type="number"
              min={0}
              step="0.01"
              value={unitPrice}
              onChange={(event) => setUnitPrice(event.target.value)}
              placeholder="0.00"
            />
          </Field>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting}>
            {submitting ? "入库中…" : "确认入库"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
