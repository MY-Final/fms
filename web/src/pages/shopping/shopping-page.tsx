import { useEffect, useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Check, CheckCircle2, MoreHorizontal, PackageCheck, Pencil, Plus, ShoppingCart, Sparkles, Trash2, Upload } from "lucide-react"
import { useSearchParams } from "react-router-dom"
import { toast } from "sonner"

import { fetchCategoryTree } from "@/api/asset"
import {
  createShoppingItem,
  deleteShoppingItem,
  fetchShoppingItems,
  fetchShoppingSuggestions,
  updateShoppingStatus,
} from "@/api/shopping"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { EmptyState } from "@/components/shared/empty-state"
import { ImportDialog } from "@/components/shared/import-dialog"
import { PageHeader } from "@/components/shared/page-header"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { SearchInput } from "@/components/shared/search-input"
import { createPresetDateRange, DateRangePicker, type DateRangeValue } from "@/components/shared/date-range-picker"
import { SummaryStrip } from "@/components/shared/summary-strip"
import { ShoppingItemDialog } from "@/pages/shopping/shopping-item-dialog"
import { ShoppingStockInDialog } from "@/pages/shopping/shopping-stock-in-dialog"
import { useAuth } from "@/lib/auth"
import {
  permissionCodes,
  shoppingSourceLabels,
  shoppingStatusLabels,
} from "@/lib/constants"
import { daysUntil, formatDate } from "@/lib/format"
import { useDebouncedValue } from "@/lib/use-debounced-value"
import type { ShoppingItemVO, ShoppingSuggestionVO } from "@/types/shopping"

export function ShoppingPage() {
  const { hasPermission } = useAuth()
  const confirm = useConfirm()
  const queryClient = useQueryClient()
  const [searchParams, setSearchParams] = useSearchParams()
  const [tab, setTab] = useState("TODO")
  const [keyword, setKeyword] = useState(() => searchParams.get("q") ?? "")
  const debouncedKeyword = useDebouncedValue(keyword, 350)
  const [categoryId, setCategoryId] = useState("")
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<ShoppingItemVO | null>(null)
  const [suggestion, setSuggestion] = useState<ShoppingSuggestionVO | null>(null)
  const [stockInOpen, setStockInOpen] = useState(false)
  const [stockInItem, setStockInItem] = useState<ShoppingItemVO | null>(null)
  const [quickName, setQuickName] = useState("")
  const [quickQty, setQuickQty] = useState("1")
  const [dateRange, setDateRange] = useState<DateRangeValue>(() => createPresetDateRange("month"))

  const [importOpen, setImportOpen] = useState(false)
  const canAdd = hasPermission(permissionCodes.shoppingAdd)
  const canEdit = hasPermission(permissionCodes.shoppingEdit)
  const canDelete = hasPermission(permissionCodes.shoppingDelete)
  const canStockIn = hasPermission(permissionCodes.shoppingEdit) && hasPermission(permissionCodes.assetEdit)

  useEffect(() => {
    if (searchParams.get("new") === "1" && canAdd) {
      setEditing(null)
      setSuggestion(null)
      setDialogOpen(true)
      setSearchParams({}, { replace: true })
    }
  }, [searchParams, setSearchParams, canAdd])

  useEffect(() => {
    const q = searchParams.get("q")
    if (q !== null) setKeyword(q)
  }, [searchParams])

  const categoriesQuery = useQuery({ queryKey: ["asset-categories"], queryFn: fetchCategoryTree })
  const listQuery = useQuery({
    queryKey: ["shopping", debouncedKeyword, categoryId, dateRange.from, dateRange.to],
    queryFn: () =>
      fetchShoppingItems({
        keyword: debouncedKeyword || undefined,
        categoryId: categoryId || undefined,
        fromDate: dateRange.from || undefined,
        toDate: dateRange.to || undefined,
      }),
  })
  const suggestionsQuery = useQuery({
    queryKey: ["shopping-suggestions"],
    queryFn: fetchShoppingSuggestions,
  })

  const items = listQuery.data ?? []
  const suggestions = suggestionsQuery.data ?? []
  const todo = items.filter((item) => item.status === "TODO")
  const done = items.filter((item) => item.status === "DONE")
  const stocked = items.filter((item) => item.stockedIn)

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ["shopping"] })
    void queryClient.invalidateQueries({ queryKey: ["shopping-suggestions"] })
    void queryClient.invalidateQueries({ queryKey: ["assets"] })
    void queryClient.invalidateQueries({ queryKey: ["asset-stats"] })
    void queryClient.invalidateQueries({ queryKey: ["asset-detail"] })
    void queryClient.invalidateQueries({ queryKey: ["asset-logs"] })
    void queryClient.invalidateQueries({ queryKey: ["overview"] })
  }

  const quickAddMutation = useMutation({
    mutationFn: () =>
      createShoppingItem({
        name: quickName.trim(),
        quantity: Math.max(1, Number(quickQty) || 1),
        source: "MANUAL",
      }),
    onSuccess: () => {
      setQuickName("")
      setQuickQty("1")
      toast.success("已加入待买清单")
      refresh()
    },
  })

  const statusMutation = useMutation({
    mutationFn: ({ id, status }: { id: string; status: string }) =>
      updateShoppingStatus(id, status as never),
    onSuccess: () => {
      toast.success("状态已更新")
      refresh()
    },
  })

  const deleteMutation = useMutation({
    mutationFn: deleteShoppingItem,
    onSuccess: () => {
      toast.success("清单项已删除")
      refresh()
    },
  })

  const handleDelete = async (item: ShoppingItemVO) => {
    const ok = await confirm({
      title: `删除「${item.name}」？`,
      description: "已入库的清单项也会从清单隐藏，但资产库存不会回滚。",
      confirmText: "删除",
    })
    if (ok) deleteMutation.mutate(item.id)
  }

  const openCreate = () => {
    setEditing(null)
    setSuggestion(null)
    setDialogOpen(true)
  }

  const openEdit = (item: ShoppingItemVO) => {
    setEditing(item)
    setSuggestion(null)
    setDialogOpen(true)
  }

  const openStockIn = (item: ShoppingItemVO) => {
    setStockInItem(item)
    setStockInOpen(true)
  }

  const openSuggestion = (next: ShoppingSuggestionVO) => {
    setEditing(null)
    setSuggestion(next)
    setDialogOpen(true)
  }

  const activeList = tab === "DONE" ? done : todo

  return (
    <div className="grid gap-5">
      <PageHeader
        title="购物清单"
        actions={
          canAdd ? (
            <>
              <Button variant="outline" size="sm" onClick={() => setImportOpen(true)}>
                <Upload /> 批量导入
              </Button>
              <Button size="sm" onClick={openCreate}>
                <Plus /> 新增物品
              </Button>
            </>
          ) : undefined
        }
      />

      <ImportDialog
        open={importOpen}
        onOpenChange={setImportOpen}
        title="批量导入购物清单"
        description="支持 .xlsx 或 .csv 文件（最大 10MB，最多 5000 行）。分类按名称匹配现有资产分类。"
        templateUrl="/shopping/items/import/template"
        importUrl="/shopping/items/import"
        templatePrefix="shopping-import-template"
        successLabel="购物条目"
        onImported={() => void queryClient.invalidateQueries()}
      />


      <SummaryStrip
        items={[
          { label: "待买", value: todo.length, hint: "未完成清单项", icon: ShoppingCart, onClick: () => setTab("TODO") },
          { label: "已购", value: done.length, hint: "等待或已入库", icon: CheckCircle2, onClick: () => setTab("DONE") },
          {
            label: "低库存 / 临期建议",
            value: suggestions.length,
            hint: "打开补货建议标签查看",
            icon: Sparkles,
            tone: suggestions.length > 0 ? "warning" : "default",
            onClick: () => {
              setTab("suggestions")
              void suggestionsQuery.refetch()
            },
          },
          { label: "已入库", value: stocked.length, hint: "已回写资产库存", icon: PackageCheck, onClick: () => setTab("DONE") },
        ]}
      />

      {listQuery.isError && (
        <QueryErrorState
          compact
          title="购物清单加载失败"
          onRetry={() => void listQuery.refetch()}
        />
      )}

      <Card className="gap-0 py-0">
        <Tabs
          value={tab}
          onValueChange={(value) => {
            setTab(value)
            if (value === "suggestions") void suggestionsQuery.refetch()
          }}
          className="gap-0"
        >
          <div className="flex flex-col gap-3 border-b border-border p-4 lg:flex-row lg:items-center lg:justify-between">
            <TabsList>
              <TabsTrigger value="TODO">
                待买 <span className="num text-[10px] opacity-60">{todo.length}</span>
              </TabsTrigger>
              <TabsTrigger value="DONE">
                已购 <span className="num text-[10px] opacity-60">{done.length}</span>
              </TabsTrigger>
              <TabsTrigger value="suggestions">
                补货建议 <span className="num text-[10px] opacity-60">{suggestions.length}</span>
              </TabsTrigger>
            </TabsList>
            {tab !== "suggestions" && (
              <div className="flex flex-wrap items-center gap-2">
                <SearchInput
                  value={keyword}
                  onChange={setKeyword}
                  placeholder="搜索名称或备注…"
                  className="w-full sm:w-[260px]"
                />
                <DateRangePicker value={dateRange} onChange={setDateRange} />
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => {
                    setKeyword("")
                    setCategoryId("")
                    setDateRange({ preset: "all", from: "", to: "" })
                  }}
                >
                  清空
                </Button>
              </div>
            )}
          </div>

          <TabsContent value="TODO" className="m-0">
            {canAdd && (
              <form
                onSubmit={(event) => {
                  event.preventDefault()
                  if (!quickName.trim() || quickAddMutation.isPending) return
                  quickAddMutation.mutate()
                }}
                className="flex flex-wrap items-center gap-2 border-b border-border bg-muted/20 px-4 py-2.5"
              >
                <Input
                  value={quickName}
                  onChange={(event) => setQuickName(event.target.value)}
                  placeholder="快速添加待买物品，回车确认…"
                  className="h-8 min-w-[200px] flex-1 bg-card text-[13px]"
                />
                <Input
                  type="number"
                  min={1}
                  value={quickQty}
                  onChange={(event) => setQuickQty(event.target.value)}
                  className="num h-8 w-20 bg-card text-center text-[13px]"
                  aria-label="数量"
                />
                <Button
                  type="submit"
                  size="sm"
                  variant="secondary"
                  disabled={!quickName.trim() || quickAddMutation.isPending}
                >
                  <Plus />
                  {quickAddMutation.isPending ? "添加中…" : "快速添加"}
                </Button>
              </form>
            )}
            <ShoppingList
              items={activeList}
              loading={listQuery.isLoading}
              error={listQuery.isError && !listQuery.data}
              onRetry={() => void listQuery.refetch()}
              canEdit={canEdit}
              canDelete={canDelete}
              canStockIn={canStockIn}
              onToggle={(item) => statusMutation.mutate({ id: item.id, status: "DONE" })}
              onEdit={openEdit}
              onDelete={(item) => void handleDelete(item)}
              onStockIn={openStockIn}
              emptyAction={
                canAdd ? (
                  <Button size="sm" onClick={openCreate}>
                    <Plus /> 新增物品
                  </Button>
                ) : undefined
              }
            />
          </TabsContent>
          <TabsContent value="DONE" className="m-0">
            <ShoppingList
              items={activeList}
              loading={listQuery.isLoading}
              error={listQuery.isError && !listQuery.data}
              onRetry={() => void listQuery.refetch()}
              canEdit={canEdit}
              canDelete={canDelete}
              canStockIn={canStockIn}
              onToggle={(item) => statusMutation.mutate({ id: item.id, status: "TODO" })}
              onEdit={openEdit}
              onDelete={(item) => void handleDelete(item)}
              onStockIn={openStockIn}
              emptyAction={
                canAdd ? (
                  <Button size="sm" onClick={openCreate}>
                    <Plus /> 新增物品
                  </Button>
                ) : undefined
              }
            />
          </TabsContent>
          <TabsContent value="suggestions" className="m-0">
            {suggestionsQuery.isLoading ? (
              <div className="grid gap-2 p-4 sm:grid-cols-2">
                {Array.from({ length: 4 }).map((_, index) => (
                  <Skeleton key={index} className="h-24 w-full" />
                ))}
              </div>
            ) : suggestions.length === 0 ? (
              <EmptyState
                icon={Sparkles}
                title="没有补货建议"
                description="消耗品低于预警值或 7 天内到期时，会出现在这里。"
              />
            ) : (
              <div className="grid gap-2 p-4 sm:grid-cols-2">
                {suggestions.map((item) => (
                  <div key={item.assetId} className="rounded-lg border border-border bg-card p-3.5">
                    <div className="flex items-start justify-between gap-2">
                      <div className="min-w-0">
                        <div className="truncate text-[13px] font-medium">{item.name}</div>
                        <div className="mt-0.5 text-[11px] text-muted-foreground">
                          {item.categoryName ?? "未分类"} · 当前 {item.quantity} {item.unit}
                          {item.warnQuantity != null && ` · 预警 ${item.warnQuantity}`}
                        </div>
                      </div>
                      <div className="flex shrink-0 flex-wrap justify-end gap-1">
                        {item.lowStock && <Badge variant="warning">低库存</Badge>}
                        {item.expiring && <Badge variant="destructive">临期</Badge>}
                      </div>
                    </div>
                    <div className="mt-2 flex items-center justify-between gap-2">
                      <span className="text-[10px] text-muted-foreground">
                        {item.expireDate
                          ? `到期 ${formatDate(item.expireDate)} · ${daysUntil(item.expireDate)} 天`
                          : "无到期日"}
                      </span>
                      {canAdd && (
                        <Button size="sm" variant="outline" onClick={() => openSuggestion(item)}>
                          <Plus /> 加入清单
                        </Button>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </TabsContent>
        </Tabs>
      </Card>

      <ShoppingItemDialog
        open={dialogOpen}
        onOpenChange={(next) => {
          setDialogOpen(next)
          if (!next) setSuggestion(null)
        }}
        item={editing}
        suggestion={suggestion}
        categories={categoriesQuery.data ?? []}
        onSaved={refresh}
      />
      <ShoppingStockInDialog
        open={stockInOpen}
        onOpenChange={setStockInOpen}
        item={stockInItem}
        onSaved={refresh}
      />
    </div>
  )
}

function ShoppingList({
  items,
  loading,
  error,
  onRetry,
  canEdit,
  canDelete,
  canStockIn,
  onToggle,
  onEdit,
  onDelete,
  onStockIn,
  emptyAction,
}: {
  items: ShoppingItemVO[]
  loading: boolean
  error: boolean
  onRetry: () => void
  canEdit: boolean
  canDelete: boolean
  canStockIn: boolean
  onToggle: (item: ShoppingItemVO) => void
  onEdit: (item: ShoppingItemVO) => void
  onDelete: (item: ShoppingItemVO) => void
  onStockIn: (item: ShoppingItemVO) => void
  emptyAction?: React.ReactNode
}) {
  if (loading) {
    return (
      <div className="grid gap-2 p-4">
        {Array.from({ length: 5 }).map((_, index) => (
          <Skeleton key={index} className="h-12 w-full" />
        ))}
      </div>
    )
  }
  if (error) {
    return (
      <QueryErrorState
        title="购物清单加载失败"
        description="暂时无法读取清单记录，请稍后重试。"
        onRetry={onRetry}
      />
    )
  }
  if (items.length === 0) {
    return (
      <EmptyState
        icon={ShoppingCart}
        title="清单是空的"
        description="把需要买的东西加进来，或从补货建议一键加入。"
        action={emptyAction}
      />
    )
  }
  return (
    <div className="divide-y divide-border">
      {items.map((item) => (
        <div key={item.id} className="flex items-center gap-3 px-4 py-3">
          <button
            type="button"
            className={[
              "flex size-5 shrink-0 items-center justify-center rounded-full border transition",
              item.status === "DONE"
                ? "border-emerald-500 bg-emerald-500 text-white"
                : "border-border text-transparent hover:border-primary",
            ].join(" ")}
            onClick={() => onToggle(item)}
            disabled={!canEdit}
            aria-label={item.status === "DONE" ? "恢复待买" : "标记已购"}
          >
            <Check className="size-3" />
          </button>
          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-center gap-2">
              <span
                className={[
                  "truncate text-[13px] font-medium",
                  item.status === "DONE" && "text-muted-foreground line-through",
                ].join(" ")}
              >
                {item.name}
              </span>
              <Badge variant="outline">{shoppingSourceLabels[item.source] ?? item.source}</Badge>
              {item.stockedIn && <Badge variant="success">已入库</Badge>}
            </div>
            <div className="mt-0.5 text-[11px] text-muted-foreground">
              {item.quantity} {item.unit}
              {item.categoryName ? ` · ${item.categoryName}` : ""}
              {item.assetId ? " · 关联资产" : ""}
              {item.remark ? ` · ${item.remark}` : ""}
            </div>
          </div>
          <div className="flex shrink-0 items-center gap-1">
            {canStockIn && item.status === "DONE" && item.assetId && !item.stockedIn && (
              <Button variant="outline" size="sm" onClick={() => onStockIn(item)}>
                <PackageCheck /> 入库
              </Button>
            )}
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button variant="ghost" size="icon-sm" aria-label="清单操作">
                  <MoreHorizontal />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                {canEdit && !item.stockedIn && (
                  <DropdownMenuItem onSelect={() => onEdit(item)}>
                    <Pencil /> 编辑
                  </DropdownMenuItem>
                )}
                {canEdit && (
                  <DropdownMenuItem
                    onSelect={() => onToggle(item)}
                  >
                    {item.status === "DONE" ? (
                      <>
                        <ShoppingCart /> 恢复待买
                      </>
                    ) : (
                      <>
                        <CheckCircle2 /> 标记已购
                      </>
                    )}
                  </DropdownMenuItem>
                )}
                {canDelete && (
                  <>
                    <DropdownMenuSeparator />
                    <DropdownMenuItem variant="destructive" onSelect={() => onDelete(item)}>
                      <Trash2 /> 删除
                    </DropdownMenuItem>
                  </>
                )}
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </div>
      ))}
    </div>
  )
}
