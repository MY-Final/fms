import { useEffect, useState } from "react"
import { Tags, UserRound } from "lucide-react"
import { toast } from "sonner"

import { createCustomerProfile, deleteCustomerProfile, updateCustomerProfile } from "@/api/relay"
import { Field } from "@/components/shared/form"
import { useConfirm } from "@/components/shared/confirm-dialog"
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
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import type { CustomerVO } from "@/types/relay"

const splitList = (value: string) =>
  value
    .split(/[,，、]/)
    .map((item) => item.trim())
    .filter(Boolean)

export function CustomerProfileDialog({
  open,
  onOpenChange,
  customer,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  customer: CustomerVO | null
  onSaved: () => void
}) {
  const confirm = useConfirm()
  const [name, setName] = useState("")
  const [aliases, setAliases] = useState("")
  const [tags, setTags] = useState("")
  const [remark, setRemark] = useState("")
  const [saving, setSaving] = useState(false)

  const editingID = customer?.profileId ?? null

  useEffect(() => {
    if (!open) return
    setName(customer?.customerName ?? "")
    setAliases((customer?.aliases ?? []).join(", "))
    setTags((customer?.tags ?? []).join(", "))
    setRemark("")
  }, [open, customer])

  const handleSave = async () => {
    const payload = {
      name: name.trim(),
      aliases: splitList(aliases),
      tags: splitList(tags),
      remark: remark.trim(),
    }
    if (!payload.name) {
      toast.error("客户名不能为空")
      return
    }
    setSaving(true)
    try {
      if (editingID) {
        await updateCustomerProfile(editingID, payload)
      } else {
        await createCustomerProfile(payload)
      }
      toast.success("客户档案已保存")
      onOpenChange(false)
      onSaved()
    } finally {
      setSaving(false)
    }
  }

  const handleDelete = async () => {
    if (!editingID) return
    const ok = await confirm({
      title: `删除客户档案「${name}」？`,
      description: "只删除档案与别名归并，收入流水本身不受影响。",
      confirmText: "删除档案",
    })
    if (!ok) return
    await deleteCustomerProfile(editingID)
    toast.success("客户档案已删除")
    onOpenChange(false)
    onSaved()
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <UserRound className="size-4 text-primary" /> 客户档案
          </DialogTitle>
          <DialogDescription>
            把同一客户在收入里出现的不同写法（别名）归并到一个主名下，并打上标签方便筛选。
          </DialogDescription>
        </DialogHeader>

        <div className="grid gap-4">
          <Field label="客户主名" required hint="台账与统计按这个名字聚合">
            <Input
              value={name}
              onChange={(event) => setName(event.target.value)}
              placeholder="例如 lu123ck"
              maxLength={100}
            />
          </Field>
          <Field label="别名" hint="多个用逗号分隔">
            <Input
              value={aliases}
              onChange={(event) => setAliases(event.target.value)}
              placeholder="例如 lu123、lu_123"
            />
          </Field>
          <Field label="标签" hint="多个用逗号分隔，最多 10 个">
            <Input
              value={tags}
              onChange={(event) => setTags(event.target.value)}
              placeholder="例如 大客户、渠道A"
            />
          </Field>
          <div className="grid gap-1.5">
            <Label>备注</Label>
            <Textarea
              value={remark}
              onChange={(event) => setRemark(event.target.value)}
              placeholder="可选，例如联系方式、结算约定"
              maxLength={500}
            />
          </div>
          {editingID && (
            <div className="flex items-center gap-2 rounded-lg border border-border bg-muted/25 px-3 py-2 text-[11px] text-muted-foreground">
              <Tags className="size-3.5" />
              已经建立档案的客户，改名会同步影响台账聚合口径。
            </div>
          )}
        </div>

        <DialogFooter className="sm:justify-between">
          <div>
            {editingID && (
              <Button type="button" variant="ghost" className="text-destructive" onClick={() => void handleDelete()}>
                删除档案
              </Button>
            )}
          </div>
          <div className="flex gap-2">
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              取消
            </Button>
            <Button type="button" disabled={saving} onClick={() => void handleSave()}>
              {saving ? "保存中…" : "保存"}
            </Button>
          </div>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
