import { useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { HeartPulse, Pencil, Plus, Trash2 } from "lucide-react"
import { toast } from "sonner"

import {
  createMedicalMember,
  deleteMedicalMember,
  listMedicalMembers,
  updateMedicalMember,
  type MedicalBloodType,
  type MedicalMemberPayload,
  type MedicalMemberVO,
  type MedicalRelation,
} from "@/api/medical"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { DatePicker } from "@/components/shared/date-picker"
import { EmptyState } from "@/components/shared/empty-state"
import { PageHeader } from "@/components/shared/page-header"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { Textarea } from "@/components/ui/textarea"
import { useAuth } from "@/lib/auth"
import { medicalBloodTypeLabels, medicalRelationLabels } from "@/lib/constants"

const defaultForm: MedicalMemberPayload = {
  name: "",
  relation: "SELF",
  gender: 0,
  birthDate: "",
  bloodType: "UNKNOWN",
  allergies: "",
  chronicConditions: "",
  remark: "",
}

export function MedicalMembersPage() {
  const { hasPermission } = useAuth()
  const confirm = useConfirm()
  const queryClient = useQueryClient()
  const canAdd = hasPermission("medical:member:add")
  const canEdit = hasPermission("medical:member:edit")
  const canDelete = hasPermission("medical:member:delete")

  const [open, setOpen] = useState(false)
  const [editing, setEditing] = useState<MedicalMemberVO | null>(null)
  const [form, setForm] = useState<MedicalMemberPayload>(defaultForm)

  const membersQuery = useQuery({
    queryKey: ["medical", "members"],
    queryFn: listMedicalMembers,
  })
  const { data: members = [], isLoading } = membersQuery

  const saveMutation = useMutation({
    mutationFn: () => {
      const payload: MedicalMemberPayload = {
        ...form,
        birthDate: form.birthDate?.trim() ? form.birthDate.trim() : null,
      }
      return editing ? updateMedicalMember(editing.id, payload) : createMedicalMember(payload)
    },
    onSuccess: async () => {
      toast.success(editing ? "档案已更新" : "成员档案已创建")
      setOpen(false)
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["medical", "members"] }),
        queryClient.invalidateQueries({ queryKey: ["medical", "visits"] }),
        queryClient.invalidateQueries({ queryKey: ["medical", "expenses"] }),
      ])
    },
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => deleteMedicalMember(id),
    onSuccess: async () => {
      toast.success("档案已删除")
      await queryClient.invalidateQueries({ queryKey: ["medical", "members"] })
    },
  })

  const openCreate = () => {
    setEditing(null)
    setForm(defaultForm)
    setOpen(true)
  }

  const openEdit = (m: MedicalMemberVO) => {
    setEditing(m)
    setForm({
      name: m.name,
      relation: m.relation,
      gender: m.gender,
      birthDate: m.birthDate ?? "",
      bloodType: m.bloodType,
      allergies: m.allergies ?? "",
      chronicConditions: m.chronicConditions ?? "",
      remark: m.remark ?? "",
    })
    setOpen(true)
  }

  const handleDelete = async (m: MedicalMemberVO) => {
    const ok = await confirm({
      title: `删除「${m.name}」的健康档案？`,
      description: "如果该成员名下仍有就诊或消费记录，系统会阻止删除。",
      destructive: true,
    })
    if (ok) deleteMutation.mutate(m.id)
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="健康档案"
        description="维护家庭成员血型、过敏史、基础病及累计医疗支出。"
        actions={
          canAdd && (
            <Button size="sm" onClick={openCreate}>
              <Plus className="mr-1.5 size-4" />
              新增成员
            </Button>
          )
        }
      />

      {membersQuery.isError && (
        <QueryErrorState compact title="健康档案加载失败" onRetry={() => void membersQuery.refetch()} />
      )}

      {isLoading ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 3 }).map((_, i) => (
            <Card key={i}>
              <CardHeader>
                <Skeleton className="h-5 w-28" />
              </CardHeader>
              <CardContent className="space-y-2">
                <Skeleton className="h-4 w-full" />
                <Skeleton className="h-4 w-2/3" />
              </CardContent>
            </Card>
          ))}
        </div>
      ) : membersQuery.isError && !membersQuery.data ? (
        <Card>
          <QueryErrorState title="健康档案加载失败" onRetry={() => void membersQuery.refetch()} />
        </Card>
      ) : members.length === 0 ? (
        <Card>
          <EmptyState
            icon={HeartPulse}
            title="暂无健康档案"
            description="先创建一个就诊人档案（如本人、父母或子女），即可开始记录医院就诊与医疗消费。"
            action={
              canAdd && (
                <Button size="sm" onClick={openCreate}>
                  新增成员
                </Button>
              )
            }
          />
        </Card>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {members.map((m) => (
            <Card key={m.id} className="flex flex-col justify-between">
              <CardHeader className="pb-3">
                <div className="flex items-start justify-between gap-2">
                  <div className="space-y-1">
                    <div className="flex items-center gap-2">
                      <CardTitle className="text-base">{m.name}</CardTitle>
                      <Badge variant="outline">{medicalRelationLabels[m.relation] ?? m.relation}</Badge>
                      {m.bloodType !== "UNKNOWN" && (
                        <Badge variant="secondary">{medicalBloodTypeLabels[m.bloodType]}</Badge>
                      )}
                    </div>
                    <div className="text-xs text-muted-foreground">
                      {m.birthDate ? `出生日期：${m.birthDate}` : "未填写出生日期"}
                    </div>
                  </div>
                  <div className="flex items-center gap-1">
                    {canEdit && (
                      <Button variant="ghost" size="icon" className="size-7" onClick={() => openEdit(m)}>
                        <Pencil className="size-3.5" />
                      </Button>
                    )}
                    {canDelete && (
                      <Button
                        variant="ghost"
                        size="icon"
                        className="size-7 text-destructive"
                        onClick={() => void handleDelete(m)}
                      >
                        <Trash2 className="size-3.5" />
                      </Button>
                    )}
                  </div>
                </div>
              </CardHeader>
              <CardContent className="space-y-2 text-xs">
                <div>
                  <span className="text-muted-foreground">过敏史：</span>
                  <span>{m.allergies || "无记录"}</span>
                </div>
                <div>
                  <span className="text-muted-foreground">基础病/慢性病：</span>
                  <span>{m.chronicConditions || "无记录"}</span>
                </div>
                <div className="flex items-center justify-between border-t border-border/60 pt-2.5 text-xs">
                  <span className="text-muted-foreground">就诊 {m.visitCount} 次</span>
                  <span className="font-medium">累计 ¥{Number(m.totalSpent).toFixed(2)}</span>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>{editing ? "编辑健康档案" : "新增健康档案"}</DialogTitle>
          </DialogHeader>
          <div className="grid gap-3 py-2">
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label>姓名/称呼 *</Label>
                <Input
                  value={form.name}
                  onChange={(e) => setForm({ ...form, name: e.target.value })}
                  placeholder="例如：本人、爸爸"
                />
              </div>
              <div className="space-y-1.5">
                <Label>关系</Label>
                <Select
                  value={form.relation}
                  onValueChange={(v) => setForm({ ...form, relation: v as MedicalRelation })}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {Object.entries(medicalRelationLabels).map(([k, label]) => (
                      <SelectItem key={k} value={k}>
                        {label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label>血型</Label>
                <Select
                  value={form.bloodType ?? "UNKNOWN"}
                  onValueChange={(v) => setForm({ ...form, bloodType: v as MedicalBloodType })}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {Object.entries(medicalBloodTypeLabels).map(([k, label]) => (
                      <SelectItem key={k} value={k}>
                        {label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1.5">
                <Label>出生日期</Label>
                <DatePicker
                  value={form.birthDate ?? ""}
                  onChange={(v) => setForm({ ...form, birthDate: v })}
                  fromYear={1920}
                  placeholder="选择出生日期"
                />
              </div>
            </div>
            <div className="space-y-1.5">
              <Label>过敏史</Label>
              <Input
                value={form.allergies ?? ""}
                onChange={(e) => setForm({ ...form, allergies: e.target.value })}
                placeholder="如：青霉素、磺胺类、海鲜"
              />
            </div>
            <div className="space-y-1.5">
              <Label>基础病/慢性病</Label>
              <Input
                value={form.chronicConditions ?? ""}
                onChange={(e) => setForm({ ...form, chronicConditions: e.target.value })}
                placeholder="如：高血压、鼻炎"
              />
            </div>
            <div className="space-y-1.5">
              <Label>备注</Label>
              <Textarea
                rows={2}
                value={form.remark ?? ""}
                onChange={(e) => setForm({ ...form, remark: e.target.value })}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setOpen(false)}>
              取消
            </Button>
            <Button
              disabled={saveMutation.isPending || !form.name.trim()}
              onClick={() => saveMutation.mutate()}
            >
              保存
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
