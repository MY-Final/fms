import { useEffect, useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Lock, MoreHorizontal, Pencil, Plus, SearchX, Tags, Trash2 } from "lucide-react"
import { toast } from "sonner"

import {
  createDictItem,
  deleteDictItem,
  fetchDictItems,
  fetchDictTypes,
  updateDictItem,
  updateDictItemStatus,
} from "@/api/dict"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Textarea } from "@/components/ui/textarea"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { EmptyState } from "@/components/shared/empty-state"
import { Field, FormGrid } from "@/components/shared/form"
import { PageHeader } from "@/components/shared/page-header"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { SearchInput } from "@/components/shared/search-input"
import { useAuth } from "@/lib/auth"
import { dictTypeLabels, permissionCodes } from "@/lib/constants"
import { useDebouncedValue } from "@/lib/use-debounced-value"
import { cn } from "@/lib/utils"
import type { DictItemVO, DictTypeCode } from "@/types/dict"

const autoColorPalette = [
  "#2563EB",
  "#0EA5E9",
  "#0891B2",
  "#10B981",
  "#14B8A6",
  "#F59E0B",
  "#F97316",
  "#EF4444",
  "#EC4899",
  "#8B5CF6",
  "#6366F1",
  "#64748B",
]

function autoColor(seed: string) {
  let hash = 0
  for (let index = 0; index < seed.length; index += 1) {
    hash = (hash * 31 + seed.charCodeAt(index)) >>> 0
  }
  return autoColorPalette[hash % autoColorPalette.length]
}

export function DictionariesPage() {
  const { hasPermission } = useAuth()
  const confirm = useConfirm()
  const queryClient = useQueryClient()
  const [dictType, setDictType] = useState<DictTypeCode>("subscription_vendor")
  const [keyword, setKeyword] = useState("")
  const debouncedKeyword = useDebouncedValue(keyword, 300)
  const [includeDisabled, setIncludeDisabled] = useState(true)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<DictItemVO | null>(null)

  const canAdd = hasPermission(permissionCodes.dictAdd)
  const canEdit = hasPermission(permissionCodes.dictEdit)
  const canDelete = hasPermission(permissionCodes.dictDelete)

  const typesQuery = useQuery({ queryKey: ["dict-types"], queryFn: fetchDictTypes })
  const itemsQuery = useQuery({
    queryKey: ["dict-items", dictType, debouncedKeyword, includeDisabled],
    queryFn: () => fetchDictItems(dictType, { keyword: debouncedKeyword || undefined, includeDisabled }),
  })

  const items = itemsQuery.data ?? []
  const types = typesQuery.data ?? []
  const activeType = dictTypeLabels[dictType] ?? dictType

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ["dict"] })
    void queryClient.invalidateQueries({ queryKey: ["dict-types"] })
    void queryClient.invalidateQueries({ queryKey: ["dict-items"] })
  }

  const statusMutation = useMutation({
    mutationFn: ({ id, status }: { id: string; status: number }) => updateDictItemStatus(id, status),
    onSuccess: () => {
      toast.success("字典项状态已更新")
      refresh()
    },
  })

  const deleteMutation = useMutation({
    mutationFn: deleteDictItem,
    onSuccess: () => {
      toast.success("字典项已删除")
      refresh()
    },
  })

  const handleDelete = async (item: DictItemVO) => {
    const ok = await confirm({
      title: `删除字典项「${item.itemLabel}」？`,
      description: "内置字典项不能删除，可停用；自定义项删除后历史数据仍保留业务值。",
      confirmText: "删除",
    })
    if (ok) deleteMutation.mutate(item.id)
  }

  return (
    <div className="grid gap-5">
      <PageHeader
        title="字典管理"
        actions={
          canAdd ? (
            <Button size="sm" onClick={() => { setEditing(null); setDialogOpen(true) }}>
              <Plus /> 新增字典项
            </Button>
          ) : undefined
        }
      />

      {(itemsQuery.isError || typesQuery.isError) && (
        <QueryErrorState
          compact
          title={itemsQuery.isError ? "字典项加载失败" : "字典类型加载失败"}
          onRetry={() => {
            if (itemsQuery.isError) void itemsQuery.refetch()
            if (typesQuery.isError) void typesQuery.refetch()
          }}
        />
      )}

      <div className="grid gap-4 lg:grid-cols-[240px_1fr]">
        <Card className="h-fit gap-1 p-2">
          <div className="px-2 py-2 text-[10px] font-semibold tracking-[0.08em] text-muted-foreground uppercase">
            字典类型
          </div>
          {(typesQuery.isLoading ? [] : types).map((type) => (
            <button
              key={type.type}
              type="button"
              onClick={() => setDictType(type.type as DictTypeCode)}
              className={cn(
                "flex items-center justify-between rounded-md px-2.5 py-2 text-left text-[13px] transition",
                dictType === type.type
                  ? "bg-primary/[0.06] font-medium text-primary"
                  : "text-foreground hover:bg-muted/50",
              )}
            >
              <span className="flex items-center gap-2">
                <Tags className="size-3.5" />
                {dictTypeLabels[type.type] ?? type.label}
              </span>
              <span className="num text-[10px] text-muted-foreground">{type.count}</span>
            </button>
          ))}
          {typesQuery.isLoading && (
            <div className="grid gap-1 p-1">
              {Array.from({ length: 4 }).map((_, index) => (
                <Skeleton key={index} className="h-8 w-full" />
              ))}
            </div>
          )}
        </Card>

        <Card className="gap-0 py-0">
          <div className="flex flex-col gap-3 border-b border-border p-4 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <div className="text-[13px] font-semibold">{activeType}</div>
              <div className="mt-0.5 text-[11px] text-muted-foreground">
                共 {items.length} 项 · 业务值创建后不可修改
              </div>
            </div>
            <div className="flex flex-wrap items-center gap-2">
              <SearchInput
                value={keyword}
                onChange={setKeyword}
                placeholder="搜索名称或业务值…"
                className="w-[220px]"
              />
              <label className="flex items-center gap-2 rounded-md border border-border px-2.5 py-1.5 text-[11px] text-muted-foreground">
                <Switch checked={includeDisabled} onCheckedChange={setIncludeDisabled} />
                显示停用
              </label>
              {(keyword || !includeDisabled) && (
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => {
                    setKeyword("")
                    setIncludeDisabled(true)
                  }}
                >
                  <SearchX /> 清空
                </Button>
              )}
            </div>
          </div>

          {itemsQuery.isLoading ? (
            <div className="grid gap-2 p-4">
              {Array.from({ length: 5 }).map((_, index) => (
                <Skeleton key={index} className="h-11 w-full" />
              ))}
            </div>
          ) : itemsQuery.isError && !itemsQuery.data ? (
            <QueryErrorState title="字典项加载失败" onRetry={() => void itemsQuery.refetch()} />
          ) : items.length === 0 ? (
            <EmptyState
              icon={Tags}
              title="没有字典项"
              description="新增一项后，前端表单和统计会立即使用。"
              action={
                canAdd ? (
                  <Button size="sm" onClick={() => { setEditing(null); setDialogOpen(true) }}>
                    <Plus /> 新增字典项
                  </Button>
                ) : undefined
              }
            />
          ) : (
            <Table>
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  <TableHead className="pl-4">名称</TableHead>
                  <TableHead>业务值</TableHead>
                  <TableHead>排序</TableHead>
                  <TableHead>状态</TableHead>
                  <TableHead>来源</TableHead>
                  <TableHead className="w-12 pr-4 text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {items.map((item) => (
                  <TableRow key={item.id}>
                    <TableCell className="pl-4">
                      <div className="flex items-center gap-2">
                        <span
                          className="size-2.5 rounded-full"
                          style={{ background: item.color ?? autoColor(item.itemValue || item.itemLabel) }}
                        />
                        <span className="text-[13px] font-medium">{item.itemLabel}</span>
                      </div>
                      {item.remark && (
                        <div className="mt-0.5 max-w-[240px] truncate text-[10px] text-muted-foreground">{item.remark}</div>
                      )}
                    </TableCell>
                    <TableCell className="font-mono text-[12px]">{item.itemValue}</TableCell>
                    <TableCell className="num">{item.sort}</TableCell>
                    <TableCell>
                      <div className="inline-flex items-center gap-1.5">
                        <Switch
                          checked={item.status === 1}
                          disabled={!canEdit}
                          onCheckedChange={(checked) =>
                            statusMutation.mutate({ id: item.id, status: checked ? 1 : 0 })
                          }
                        />
                        <span className="text-[11px] text-muted-foreground">
                          {item.status === 1 ? "启用" : "停用"}
                        </span>
                      </div>
                    </TableCell>
                    <TableCell>
                      {item.isSystem ? (
                        <Badge variant="secondary">
                          <Lock className="size-3" /> 内置
                        </Badge>
                      ) : (
                        <Badge variant="outline">自定义</Badge>
                      )}
                    </TableCell>
                    <TableCell className="pr-4 text-right">
                      <DropdownMenu>
                        <DropdownMenuTrigger asChild>
                          <Button variant="ghost" size="icon-sm" aria-label="字典操作">
                            <MoreHorizontal />
                          </Button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end">
                          {canEdit && (
                            <DropdownMenuItem onSelect={() => { setEditing(item); setDialogOpen(true) }}>
                              <Pencil /> 编辑
                            </DropdownMenuItem>
                          )}
                          {canDelete && !item.isSystem && (
                            <>
                              <DropdownMenuSeparator />
                              <DropdownMenuItem variant="destructive" onSelect={() => void handleDelete(item)}>
                                <Trash2 /> 删除
                              </DropdownMenuItem>
                            </>
                          )}
                        </DropdownMenuContent>
                      </DropdownMenu>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </Card>
      </div>

      <DictItemDialog
        open={dialogOpen}
        onOpenChange={(open) => {
          setDialogOpen(open)
          if (!open) setEditing(null)
        }}
        dictType={dictType}
        item={editing}
        onSaved={refresh}
      />
    </div>
  )
}

function DictItemDialog({
  open,
  onOpenChange,
  dictType,
  item,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  dictType: DictTypeCode
  item: DictItemVO | null
  onSaved: () => void
}) {
  const [itemValue, setItemValue] = useState("")
  const [itemLabel, setItemLabel] = useState("")
  const [sort, setSort] = useState("0")
  const [status, setStatus] = useState(1)
  const [remark, setRemark] = useState("")
  const [submitting, setSubmitting] = useState(false)
  const editing = Boolean(item)

  useEffect(() => {
    if (!open) return
    if (item) {
      setItemValue(item.itemValue)
      setItemLabel(item.itemLabel)
      setSort(String(item.sort))
      setStatus(item.status)
      setRemark(item.remark ?? "")
      return
    }
    setItemValue("")
    setItemLabel("")
    setSort("0")
    setStatus(1)
    setRemark("")
  }, [open, item])

  const handleSubmit = async () => {
    if (!itemLabel.trim()) {
      toast.error("请输入名称")
      return
    }
    setSubmitting(true)
    try {
      const resolvedColor = item?.color ?? autoColor(itemValue.trim() || itemLabel.trim())
      if (editing && item) {
        await updateDictItem(item.id, {
          itemLabel: itemLabel.trim(),
          color: resolvedColor,
          sort: Number(sort) || 0,
          status,
          remark: remark.trim(),
        })
        toast.success("字典项已保存")
      } else {
        await createDictItem({
          dictType,
          itemValue: itemValue.trim() || undefined,
          itemLabel: itemLabel.trim(),
          color: resolvedColor,
          sort: Number(sort) || 0,
          status,
          remark: remark.trim(),
        })
        toast.success("字典项已创建")
      }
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
          <DialogTitle>{editing ? "编辑字典项" : "新增字典项"}</DialogTitle>
        </DialogHeader>
        <div className="grid gap-4">
          <FormGrid>
            <Field label="业务值" hint={editing ? "不可修改" : "例如 OPENAI"}>
              <Input
                value={itemValue}
                disabled={editing}
                onChange={(event) => setItemValue(event.target.value)}
                placeholder="留空使用名称"
              />
            </Field>
            <Field label="名称" required>
              <Input autoFocus value={itemLabel} onChange={(event) => setItemLabel(event.target.value)} placeholder="展示名称" />
            </Field>
            <Field label="排序">
              <Input type="number" min={0} value={sort} onChange={(event) => setSort(event.target.value)} />
            </Field>
            <Field label="状态">
              <Select value={String(status)} onValueChange={(value) => setStatus(Number(value))}>
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="1">启用</SelectItem>
                  <SelectItem value="0">停用</SelectItem>
                </SelectContent>
              </Select>
            </Field>
          </FormGrid>
          <Field label="备注">
            <Textarea value={remark} onChange={(event) => setRemark(event.target.value)} placeholder="可选" />
          </Field>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting}>
            {submitting ? "保存中…" : editing ? "保存修改" : "创建"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
