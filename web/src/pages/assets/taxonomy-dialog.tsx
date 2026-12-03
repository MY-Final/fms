import { useEffect, useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { FolderPlus, Pencil, Plus, Trash2 } from "lucide-react"
import { toast } from "sonner"

import {
  createCategory,
  createLocation,
  deleteCategory,
  deleteLocation,
  fetchCategoryTree,
  fetchLocationTree,
  updateCategory,
  updateLocation,
} from "@/api/asset"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  DetailDialog,
  DetailDialogBody,
  DetailDialogHeader,
} from "@/components/shared/detail-dialog"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Textarea } from "@/components/ui/textarea"
import { EmptyState } from "@/components/shared/empty-state"
import { Field, FormGrid } from "@/components/shared/form"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { Skeleton } from "@/components/ui/skeleton"
import { useAuth } from "@/lib/auth"
import { permissionCodes } from "@/lib/constants"
import { flattenTree } from "@/lib/tree"
import type { CategoryVO, LocationVO } from "@/types/asset"

type Mode = "category" | "location"
type Node = { id: string; name: string; parentId: string; sort?: number; code?: string | null; path?: string }

type FormState = {
  id: string
  parentId: string
  name: string
  code: string
  icon: string
  sort: string
  remark: string
}

const emptyForm: FormState = {
  id: "",
  parentId: "",
  name: "",
  code: "",
  icon: "",
  sort: "0",
  remark: "",
}

export function TaxonomyDialog({
  open,
  onOpenChange,
  onChanged,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onChanged: () => void
}) {
  const { hasPermission } = useAuth()
  const confirm = useConfirm()
  const queryClient = useQueryClient()
  const [mode, setMode] = useState<Mode>("category")
  const [formOpen, setFormOpen] = useState(false)
  const [form, setForm] = useState<FormState>(emptyForm)
  const [editing, setEditing] = useState(false)

  const categoriesQuery = useQuery({
    queryKey: ["asset-categories"],
    queryFn: fetchCategoryTree,
    enabled: open,
  })
  const locationsQuery = useQuery({
    queryKey: ["asset-locations"],
    queryFn: fetchLocationTree,
    enabled: open,
  })

  const categories = categoriesQuery.data ?? []
  const locations = locationsQuery.data ?? []
  const nodes: Node[] = useMemo(
    () =>
      mode === "category"
        ? flattenTree(categories).map(({ node, depth }) => ({
            id: node.id,
            name: node.name,
            parentId: node.parentId,
            sort: node.sort,
            code: node.code,
            path: node.path,
            depth,
          })) as Node[]
        : flattenTree(locations).map(({ node, depth }) => ({
            id: node.id,
            name: node.name,
            parentId: node.parentId,
            sort: node.sort,
            path: node.path,
            depth,
          })) as Node[],
    [mode, categories, locations],
  )

  const parentOptions = useMemo(() => {
    const list = mode === "category" ? flattenTree(categories) : flattenTree(locations)
    return list
      .filter(({ node }) => node.id !== form.id)
      .map(({ node, depth }) => ({ id: node.id, name: node.name, depth }))
  }, [mode, categories, locations, form.id])

  useEffect(() => {
    if (!open) {
      setFormOpen(false)
      setForm(emptyForm)
    }
  }, [open])

  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ["asset-categories"] })
    void queryClient.invalidateQueries({ queryKey: ["asset-locations"] })
    void queryClient.invalidateQueries({ queryKey: ["assets"] })
    void queryClient.invalidateQueries({ queryKey: ["asset-detail"] })
    void queryClient.invalidateQueries({ queryKey: ["shopping-suggestions"] })
    void queryClient.invalidateQueries({ queryKey: ["overview"] })
    onChanged()
  }

  const saveMutation = useMutation({
    mutationFn: async () => {
      const payload = {
        name: form.name.trim(),
        parentId: form.parentId || null,
        sort: Number(form.sort) || 0,
        remark: form.remark.trim() || undefined,
      }
      if (mode === "category") {
        if (editing) {
          await updateCategory(form.id, {
            name: payload.name,
            code: form.code.trim() || null,
            icon: form.icon.trim() || null,
            sort: payload.sort,
            remark: form.remark.trim() || null,
          })
        } else {
          await createCategory({
            ...payload,
            code: form.code.trim() || undefined,
            icon: form.icon.trim() || undefined,
          })
        }
      } else if (editing) {
        await updateLocation(form.id, {
          name: payload.name,
          sort: payload.sort,
          remark: form.remark.trim() || null,
        })
      } else {
        await createLocation(payload)
      }
    },
    onSuccess: () => {
      toast.success(editing ? "已保存" : "已创建")
      setFormOpen(false)
      setForm(emptyForm)
      invalidate()
    },
  })

  const deleteMutation = useMutation({
    mutationFn: async (node: Node) => {
      if (mode === "category") await deleteCategory(node.id)
      else await deleteLocation(node.id)
    },
    onSuccess: () => {
      toast.success("已删除")
      invalidate()
    },
  })

  const openCreate = (parentId = "") => {
    setEditing(false)
    setForm({ ...emptyForm, parentId })
    setFormOpen(true)
  }

  const openEdit = (node: Node) => {
    setEditing(true)
    setForm({
      id: node.id,
      parentId: node.parentId,
      name: node.name,
      code: node.code ?? "",
      icon: "",
      sort: String(node.sort ?? 0),
      remark: "",
    })
    setFormOpen(true)
  }

  const handleDelete = async (node: Node) => {
    const ok = await confirm({
      title: `删除「${node.name}」？`,
      description: "存在子节点或仍被资产引用时无法删除，请先处理下级节点。",
      confirmText: "删除",
    })
    if (ok) deleteMutation.mutate(node)
  }

  const canAdd = mode === "category" ? hasPermission(permissionCodes.categoryAdd) : hasPermission(permissionCodes.locationAdd)
  const canEdit = mode === "category" ? hasPermission(permissionCodes.categoryEdit) : hasPermission(permissionCodes.locationEdit)
  const canDelete = mode === "category" ? hasPermission(permissionCodes.categoryDelete) : hasPermission(permissionCodes.locationDelete)

  return (
    <>
      <DetailDialog open={open} onOpenChange={onOpenChange} size="md">
        <DetailDialogHeader bordered={false} className="pb-3">
          <DialogTitle>分类与位置</DialogTitle>
        </DetailDialogHeader>

        <DetailDialogBody scrollable={false}>
          <Tabs value={mode} onValueChange={(value) => setMode(value as Mode)} className="flex min-h-0 flex-1 flex-col">
            <div className="flex shrink-0 items-center justify-between gap-3">
              <TabsList>
                <TabsTrigger value="category">资产分类</TabsTrigger>
                <TabsTrigger value="location">存放位置</TabsTrigger>
              </TabsList>
              {canAdd && (
                <Button size="sm" onClick={() => openCreate()}>
                  <Plus /> 新增根节点
                </Button>
              )}
            </div>

            <TabsContent value={mode} className="min-h-0 flex-1 overflow-y-auto">
              {(mode === "category" ? categoriesQuery.isLoading : locationsQuery.isLoading) ? (
                <div className="grid gap-2">
                  {Array.from({ length: 4 }).map((_, index) => (
                    <Skeleton key={index} className="h-11 w-full" />
                  ))}
                </div>
              ) : nodes.length === 0 ? (
                <EmptyState
                  icon={FolderPlus}
                  title={mode === "category" ? "还没有分类" : "还没有位置"}
                  description="先创建一个根节点，再按需要添加子节点。"
                  action={
                    canAdd ? (
                      <Button size="sm" onClick={() => openCreate()}>
                        <Plus /> 新增根节点
                      </Button>
                    ) : undefined
                  }
                />
              ) : (
                <div className="divide-y divide-border rounded-xl border border-border">
                  {nodes.map((node) => (
                    <div
                      key={node.id}
                      className="flex items-center gap-2 px-3 py-2.5"
                      style={{ paddingLeft: 12 + (node as Node & { depth?: number }).depth! * 18 }}
                    >
                      <div className="min-w-0 flex-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="truncate text-[13px] font-medium">{node.name}</span>
                          {node.code && <Badge variant="outline">{node.code}</Badge>}
                          <span className="text-[10px] text-muted-foreground">排序 {node.sort ?? 0}</span>
                        </div>
                      </div>
                      <div className="flex items-center gap-0.5">
                        {canAdd && (
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            title="添加子节点"
                            onClick={() => openCreate(node.id)}
                          >
                            <Plus />
                          </Button>
                        )}
                        {canEdit && (
                          <Button variant="ghost" size="icon-sm" title="编辑" onClick={() => openEdit(node)}>
                            <Pencil />
                          </Button>
                        )}
                        {canDelete && (
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            className="text-muted-foreground hover:text-destructive"
                            title="删除"
                            onClick={() => void handleDelete(node)}
                          >
                            <Trash2 />
                          </Button>
                        )}
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </TabsContent>
          </Tabs>
        </DetailDialogBody>
      </DetailDialog>

      <Dialog open={formOpen} onOpenChange={setFormOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>
              {editing ? "编辑" : "新增"}
              {mode === "category" ? "分类" : "位置"}
            </DialogTitle>
          </DialogHeader>
          <div className="grid gap-4">
            <Field label="名称" required>
              <Input
                autoFocus
                value={form.name}
                onChange={(event) => setForm((current) => ({ ...current, name: event.target.value }))}
                placeholder={mode === "category" ? "例如 3C数码" : "例如 书房 / 衣柜"}
              />
            </Field>
            {mode === "category" && (
              <FormGrid>
                <Field label="分类编码" hint="可空，用于业务识别">
                  <Input
                    value={form.code}
                    onChange={(event) => setForm((current) => ({ ...current, code: event.target.value }))}
                    placeholder="PHONE"
                  />
                </Field>
                <Field label="图标">
                  <Input
                    value={form.icon}
                    onChange={(event) => setForm((current) => ({ ...current, icon: event.target.value }))}
                    placeholder="可选"
                  />
                </Field>
              </FormGrid>
            )}
            {!editing && (
              <Field label="父节点">
                <Select
                  value={form.parentId || "root"}
                  onValueChange={(value) =>
                    setForm((current) => ({ ...current, parentId: value === "root" ? "" : value }))
                  }
                >
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="root">根节点</SelectItem>
                    {parentOptions.map((option: { id: string; name: string; depth: number }) => (
                      <SelectItem key={option.id} value={option.id}>
                        {"　".repeat(option.depth)}
                        {option.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </Field>
            )}
            <FormGrid>
              <Field label="排序">
                <Input
                  type="number"
                  value={form.sort}
                  onChange={(event) => setForm((current) => ({ ...current, sort: event.target.value }))}
                />
              </Field>
            </FormGrid>
            <Field label="备注">
              <Textarea
                value={form.remark}
                onChange={(event) => setForm((current) => ({ ...current, remark: event.target.value }))}
                placeholder="可选"
              />
            </Field>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setFormOpen(false)}>
              取消
            </Button>
            <Button onClick={() => saveMutation.mutate()} disabled={saveMutation.isPending}>
              {saveMutation.isPending ? "保存中…" : "保存"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}
