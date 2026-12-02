import { useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { RotateCcw, SearchX, Trash2 } from "lucide-react"
import { toast } from "sonner"

import {
  fetchRecycleModules,
  fetchRecyclePage,
  purgeRecycleItems,
  restoreRecycleItems,
  type RecycleItemRef,
  type RecycleItemVO,
} from "@/api/recycle"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { createPresetDateRange, DateRangePicker, type DateRangeValue } from "@/components/shared/date-range-picker"
import { EmptyState } from "@/components/shared/empty-state"
import { PageHeader } from "@/components/shared/page-header"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { SearchInput } from "@/components/shared/search-input"
import { TablePagination } from "@/components/shared/table-pagination"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { TableRowSkeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { useAuth } from "@/lib/auth"
import { permissionCodes } from "@/lib/constants"
import { formatDateTime } from "@/lib/format"
import { useDebouncedValue } from "@/lib/use-debounced-value"

function itemKey(item: Pick<RecycleItemVO, "module" | "id">): string {
  return `${item.module}:${item.id}`
}

export function RecyclePage() {
  const { hasPermission } = useAuth()
  const confirm = useConfirm()
  const queryClient = useQueryClient()

  const canRestore = hasPermission(permissionCodes.recycleRestore)
  const canDelete = hasPermission(permissionCodes.recycleDelete)

  const [moduleFilter, setModuleFilter] = useState("")
  const [keyword, setKeyword] = useState("")
  const debouncedKeyword = useDebouncedValue(keyword, 350)
  const [dateRange, setDateRange] = useState<DateRangeValue>(() => createPresetDateRange("month"))
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(20)
  const [selectedMap, setSelectedMap] = useState<Record<string, RecycleItemRef>>({})

  const modulesQuery = useQuery({
    queryKey: ["recycle-modules"],
    queryFn: fetchRecycleModules,
  })

  const listQuery = useQuery({
    queryKey: ["recycle", page, size, moduleFilter, debouncedKeyword, dateRange.from, dateRange.to],
    queryFn: () =>
      fetchRecyclePage({
        current: page,
        size,
        module: moduleFilter || undefined,
        keyword: debouncedKeyword || undefined,
        fromDate: dateRange.from || undefined,
        toDate: dateRange.to || undefined,
      }),
    placeholderData: (prev) => prev,
  })

  const records = listQuery.data?.records ?? []
  const selectedRefs = Object.values(selectedMap)
  const allChecked =
    records.length > 0 && records.every((item) => Boolean(selectedMap[itemKey(item)]))

  const toggleItem = (item: RecycleItemVO, checked: boolean) => {
    const key = itemKey(item)
    setSelectedMap((prev) => {
      if (checked) {
        return { ...prev, [key]: { module: item.module, id: item.id } }
      }
      const next = { ...prev }
      delete next[key]
      return next
    })
  }

  const toggleAll = (checked: boolean) => {
    setSelectedMap((prev) => {
      const next = { ...prev }
      for (const item of records) {
        const key = itemKey(item)
        if (checked) {
          next[key] = { module: item.module, id: item.id }
        } else {
          delete next[key]
        }
      }
      return next
    })
  }

  const restoreMutation = useMutation({
    mutationFn: restoreRecycleItems,
    onSuccess: (res) => {
      toast.success(`已恢复 ${res.restoredCount} 条记录`)
      setSelectedMap({})
      void queryClient.invalidateQueries()
    },
  })

  const purgeMutation = useMutation({
    mutationFn: purgeRecycleItems,
    onSuccess: (res) => {
      toast.success(`已彻底删除 ${res.deletedCount} 条记录`)
      setSelectedMap({})
      void queryClient.invalidateQueries({ queryKey: ["recycle"] })
      void queryClient.invalidateQueries({ queryKey: ["recycle-modules"] })
    },
  })

  const handleRestore = async (items: RecycleItemRef[]) => {
    if (items.length === 0) return
    await restoreMutation.mutateAsync(items)
  }

  const handlePurge = async (items: RecycleItemRef[], label?: string) => {
    if (items.length === 0) return
    const ok = await confirm({
      title: "彻底删除确认",
      description:
        items.length === 1 && label
          ? `确认彻底删除「${label}」吗？此操作将从数据库物理移除，不可恢复。`
          : `确认彻底删除选中的 ${items.length} 条记录吗？此操作将从数据库物理移除，不可恢复。`,
      destructive: true,
      confirmText: "彻底删除",
    })
    if (!ok) return
    await purgeMutation.mutateAsync(items)
  }

  const modules = modulesQuery.data ?? []

  return (
    <div className="grid gap-5">
      <PageHeader
        title="回收站"
        description="已删除的记录可恢复或彻底删除。"
        actions={
          selectedRefs.length > 0 && (canRestore || canDelete) ? (
            <div className="flex items-center gap-2">
              {canRestore && (
                <Button
                  size="sm"
                  variant="outline"
                  disabled={restoreMutation.isPending}
                  onClick={() => void handleRestore(selectedRefs)}
                >
                  <RotateCcw className="size-3.5" /> 批量恢复 ({selectedRefs.length})
                </Button>
              )}
              {canDelete && (
                <Button
                  size="sm"
                  variant="destructive"
                  disabled={purgeMutation.isPending}
                  onClick={() => void handlePurge(selectedRefs)}
                >
                  <Trash2 className="size-3.5" /> 彻底删除 ({selectedRefs.length})
                </Button>
              )}
            </div>
          ) : undefined
        }
      />

      {listQuery.isError && (
        <QueryErrorState compact title="回收站列表加载失败" onRetry={() => void listQuery.refetch()} />
      )}

      <Card className="gap-0 py-0">
        <CardContent className="p-0">
          <div className="flex flex-wrap items-center gap-2 border-b border-border p-4">
            <Select
              value={moduleFilter || "all"}
              onValueChange={(v) => {
                setModuleFilter(v === "all" ? "" : v)
                setPage(1)
              }}
            >
              <SelectTrigger className="w-[180px]">
                <SelectValue placeholder="全部模块" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部模块</SelectItem>
                {modules.map((m) => (
                  <SelectItem key={m.module} value={m.module}>
                    {m.label} ({m.count})
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>

            <SearchInput
              value={keyword}
              onChange={(v) => {
                setKeyword(v)
                setPage(1)
              }}
              placeholder="搜索标题或副标题…"
              className="w-full sm:w-[240px]"
            />

            <DateRangePicker
              value={dateRange}
              onChange={(next) => {
                setDateRange(next)
                setPage(1)
              }}
              clearable
            />

            <Button
              variant="ghost"
              size="sm"
              onClick={() => {
                setModuleFilter("")
                setKeyword("")
                setDateRange({ preset: "all", from: "", to: "" })
                setPage(1)
              }}
            >
              <SearchX /> 清空
            </Button>
          </div>

          {listQuery.isLoading ? (
            <TableRowSkeleton rows={6} columns={6} />
          ) : listQuery.isError && !listQuery.data ? (
            <QueryErrorState
              title="回收站列表加载失败"
              description="暂时无法读取回收站记录，请稍后重试。"
              onRetry={() => void listQuery.refetch()}
            />
          ) : records.length === 0 ? (
            <EmptyState
              icon={Trash2}
              title="回收站为空"
              description="各业务模块软删除的数据会暂存到这里，支持恢复或彻底删除。"
            />
          ) : (
            <>
              <div className="overflow-x-auto">
                <Table>
                  <TableHeader>
                    <TableRow className="hover:bg-transparent">
                      {(canRestore || canDelete) && (
                        <TableHead className="w-10 pl-4">
                          <Checkbox
                            checked={allChecked}
                            onCheckedChange={(c) => toggleAll(Boolean(c))}
                            aria-label="全选当前页"
                          />
                        </TableHead>
                      )}
                      <TableHead className={!canRestore && !canDelete ? "pl-4" : ""}>模块</TableHead>
                      <TableHead>内容</TableHead>
                      <TableHead>删除时间</TableHead>
                      <TableHead>删除人</TableHead>
                      <TableHead className="pr-4 text-right">操作</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {records.map((item) => {
                      const key = itemKey(item)
                      const checked = Boolean(selectedMap[key])
                      return (
                        <TableRow key={key}>
                          {(canRestore || canDelete) && (
                            <TableCell className="pl-4">
                              <Checkbox
                                checked={checked}
                                onCheckedChange={(c) => toggleItem(item, Boolean(c))}
                                aria-label={`选择 ${item.title}`}
                              />
                            </TableCell>
                          )}
                          <TableCell className={!canRestore && !canDelete ? "pl-4" : ""}>
                            <Badge variant="muted">{item.moduleLabel}</Badge>
                          </TableCell>
                          <TableCell className="max-w-[360px]">
                            <div className="truncate font-medium text-foreground">{item.title || "—"}</div>
                            {item.subtitle && (
                              <div className="mt-0.5 truncate text-[11px] text-muted-foreground">
                                {item.subtitle}
                              </div>
                            )}
                          </TableCell>
                          <TableCell className="num whitespace-nowrap text-[12px]">
                            {formatDateTime(item.deletedAt)}
                          </TableCell>
                          <TableCell className="whitespace-nowrap text-[12px] text-muted-foreground">
                            {item.deletedBy}
                          </TableCell>
                          <TableCell className="pr-4 text-right">
                            <div className="flex justify-end gap-1">
                              {canRestore && (
                                <Button
                                  type="button"
                                  variant="ghost"
                                  size="sm"
                                  disabled={restoreMutation.isPending}
                                  onClick={() => void handleRestore([{ module: item.module, id: item.id }])}
                                >
                                  <RotateCcw className="size-3.5" /> 恢复
                                </Button>
                              )}
                              {canDelete && (
                                <Button
                                  type="button"
                                  variant="ghost"
                                  size="icon-sm"
                                  disabled={purgeMutation.isPending}
                                  title="彻底删除"
                                  onClick={() =>
                                    void handlePurge([{ module: item.module, id: item.id }], item.title)
                                  }
                                >
                                  <Trash2 className="size-3.5 text-destructive" />
                                </Button>
                              )}
                            </div>
                          </TableCell>
                        </TableRow>
                      )
                    })}
                  </TableBody>
                </Table>
              </div>
              <TablePagination
                total={listQuery.data?.total ?? 0}
                current={listQuery.data?.current ?? page}
                size={listQuery.data?.size ?? size}
                pages={listQuery.data?.pages ?? 0}
                onPageChange={setPage}
                onSizeChange={(s) => {
                  setSize(s)
                  setPage(1)
                }}
              />
            </>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
