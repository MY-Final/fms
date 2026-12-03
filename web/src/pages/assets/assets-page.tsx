import { useEffect, useMemo, useState } from "react"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import {
  Box,
  Download,
  FolderTree,
  MoreHorizontal,
  PackageOpen,
  Pencil,
  Plus,
  SearchX,
  Trash2,
  Upload,
  Eye,
} from "lucide-react"
import { useNavigate, useSearchParams } from "react-router-dom"

import { deleteAsset, fetchAssetPage, fetchAssetStats, fetchCategoryTree, fetchLocationTree } from "@/api/asset"
import { AssetDetailDialog } from "@/pages/assets/asset-detail-dialog"
import { AssetFormDialog } from "@/pages/assets/asset-form-dialog"
import { AssetImportDialog } from "@/pages/assets/asset-import-dialog"
import { TaxonomyDialog } from "@/pages/assets/taxonomy-dialog"
import { downloadFile } from "@/lib/download"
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
import { useConfirm } from "@/components/shared/confirm-dialog"
import { EmptyState } from "@/components/shared/empty-state"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { PageHeader } from "@/components/shared/page-header"
import { SearchInput } from "@/components/shared/search-input"
import { createPresetDateRange, DateRangePicker, type DateRangeValue } from "@/components/shared/date-range-picker"
import { dateRangeFromUrl } from "@/lib/date-range"
import { SummaryStrip } from "@/components/shared/summary-strip"
import { TablePagination } from "@/components/shared/table-pagination"
import { useAuth } from "@/lib/auth"
import { assetStatusTone } from "@/lib/badges"
import {
  assetKindLabels,
  assetStatusLabels,
  assetStatusOptions,
  permissionCodes,
} from "@/lib/constants"
import { daysUntil, formatDate, formatMoney } from "@/lib/format"
import { flattenTree } from "@/lib/tree"
import { useDebouncedValue } from "@/lib/use-debounced-value"
import { toast } from "sonner"
import type { AssetItemVO } from "@/types/asset"

const PAGE_SIZE = 20

export function AssetsPage() {
  const { hasPermission } = useAuth()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const confirm = useConfirm()
  const [searchParams, setSearchParams] = useSearchParams()

  const [keyword, setKeyword] = useState(() => searchParams.get("q") ?? "")
  const debouncedKeyword = useDebouncedValue(keyword, 350)
  const [categoryId, setCategoryId] = useState(() => searchParams.get("category") ?? "")
  const [locationId, setLocationId] = useState(() => searchParams.get("location") ?? "")
  const [kind, setKind] = useState(() => searchParams.get("kind") ?? "")
  const [status, setStatus] = useState(() => searchParams.get("status") ?? "")
  const [dateRange, setDateRange] = useState<DateRangeValue>(() => dateRangeFromUrl("all"))
  const [sort, setSort] = useState(() => searchParams.get("sort") ?? "createTime:desc")
  const [page, setPage] = useState(() => Math.max(1, Number(searchParams.get("page")) || 1))
  const [size, setSize] = useState(PAGE_SIZE)

  const [formOpen, setFormOpen] = useState(false)
  const [editingAsset, setEditingAsset] = useState<AssetItemVO | null>(null)
  const [detailAsset, setDetailAsset] = useState<AssetItemVO | null>(null)
  const [detailOpen, setDetailOpen] = useState(false)
  const [taxonomyOpen, setTaxonomyOpen] = useState(false)
  const [importOpen, setImportOpen] = useState(false)
  const [exporting, setExporting] = useState(false)

  const canAdd = hasPermission(permissionCodes.assetAdd)
  const canEdit = hasPermission(permissionCodes.assetEdit)
  const canDelete = hasPermission(permissionCodes.assetDelete)
  const canTaxonomy =
    hasPermission(permissionCodes.categoryQuery) || hasPermission(permissionCodes.locationQuery)

  useEffect(() => {
    if (searchParams.get("new") === "1" && canAdd) {
      setEditingAsset(null)
      setFormOpen(true)
      const next = new URLSearchParams(searchParams)
      next.delete("new")
      setSearchParams(next, { replace: true })
    }
  }, [searchParams, setSearchParams, canAdd])

  useEffect(() => {
    const next = new URLSearchParams()
    if (debouncedKeyword) next.set("q", debouncedKeyword)
    if (categoryId) next.set("category", categoryId)
    if (locationId) next.set("location", locationId)
    if (kind) next.set("kind", kind)
    if (status) next.set("status", status)
    if (sort !== "createTime:desc") next.set("sort", sort)
    if (page > 1) next.set("page", String(page))
    const detailId = searchParams.get("detail")
    if (detailId) next.set("detail", detailId)
    if (next.toString() !== searchParams.toString()) {
      setSearchParams(next, { replace: true })
    }
  }, [debouncedKeyword, categoryId, locationId, kind, status, sort, page, searchParams, setSearchParams])

  const categoriesQuery = useQuery({ queryKey: ["asset-categories"], queryFn: fetchCategoryTree })
  const locationsQuery = useQuery({ queryKey: ["asset-locations"], queryFn: fetchLocationTree })
  const statsQuery = useQuery({ queryKey: ["asset-stats"], queryFn: fetchAssetStats })

  const [sortBy, sortOrder] = sort.split(":")
  const assetsQuery = useQuery({
    queryKey: ["assets", page, size, debouncedKeyword, categoryId, locationId, kind, status, dateRange.from, dateRange.to, sort],
    queryFn: () =>
      fetchAssetPage({
        current: page,
        size,
        keyword: debouncedKeyword || undefined,
        categoryId: categoryId || undefined,
        locationId: locationId || undefined,
        kind: kind || undefined,
        status: status || undefined,
        fromDate: dateRange.from || undefined,
        toDate: dateRange.to || undefined,
        sortBy,
        sortOrder: sortOrder as "asc" | "desc",
      }),
    placeholderData: (previous) => previous,
  })

  const categories = categoriesQuery.data ?? []
  const locations = locationsQuery.data ?? []
  const categoryOptions = useMemo(() => flattenTree(categories), [categories])
  const locationOptions = useMemo(() => flattenTree(locations), [locations])
  const stats = statsQuery.data
  const pageData = assetsQuery.data
  const records = pageData?.records ?? []
  const activeFilterCount = [keyword, categoryId, locationId, kind, status, dateRange.preset !== "all" ? "date" : ""].filter(Boolean).length

  useEffect(() => {
    const detailId = searchParams.get("detail")
    if (!detailId) return
    const matched = records.find((item) => item.id === detailId)
    if (matched) {
      setDetailAsset(matched)
      setDetailOpen(true)
      const next = new URLSearchParams(searchParams)
      next.delete("detail")
      setSearchParams(next, { replace: true })
    }
  }, [records, searchParams, setSearchParams])

  const resetFilters = () => {
    setKeyword("")
    setCategoryId("")
    setLocationId("")
    setKind("")
    setStatus("")
    setDateRange(createPresetDateRange("all"))
    setSort("createTime:desc")
    setPage(1)
  }

  const refreshAll = () => {
    void queryClient.invalidateQueries({ queryKey: ["assets"] })
    void queryClient.invalidateQueries({ queryKey: ["asset-stats"] })
    void queryClient.invalidateQueries({ queryKey: ["asset-detail"] })
    void queryClient.invalidateQueries({ queryKey: ["asset-logs"] })
    void queryClient.invalidateQueries({ queryKey: ["shopping-suggestions"] })
    void queryClient.invalidateQueries({ queryKey: ["overview"] })
    void queryClient.invalidateQueries({ queryKey: ["asset-categories"] })
    void queryClient.invalidateQueries({ queryKey: ["asset-locations"] })
  }

  const handleDelete = async (asset: AssetItemVO) => {
    const ok = await confirm({
      title: `删除资产「${asset.name}」？`,
      description: "删除后资产会从台账隐藏，库存流水仍会保留。",
      confirmText: "删除资产",
    })
    if (!ok) return
    try {
      await deleteAsset(asset.id)
      toast.success("资产已删除")
      refreshAll()
    } catch {
      // http client 已经提示错误
    }
  }

  const openCreate = () => {
    setEditingAsset(null)
    setFormOpen(true)
  }

  const openEdit = (asset: AssetItemVO) => {
    setDetailOpen(false)
    setEditingAsset(asset)
    setFormOpen(true)
  }

  const openDetail = (asset: AssetItemVO) => {
    setDetailAsset(asset)
    setDetailOpen(true)
  }

  const handleExport = async (format: "xlsx" | "csv") => {
    setExporting(true)
    try {
      await downloadFile("/asset/items/export", {
        params: {
          format,
          keyword: debouncedKeyword || undefined,
          categoryId: categoryId || undefined,
          locationId: locationId || undefined,
          kind: kind || undefined,
          status: status || undefined,
        },
        fallbackFilename: `assets.${format}`,
      })
      toast.success(`已导出资产台账（${format.toUpperCase()}）`)
    } catch {
      // downloadFile 已提示
    } finally {
      setExporting(false)
    }
  }

  return (
    <div className="grid gap-5">
      <PageHeader
        title="资产台账"
        actions={
          <>
            {canTaxonomy && (
              <Button variant="outline" size="sm" onClick={() => setTaxonomyOpen(true)}>
                <FolderTree />
                分类与位置
              </Button>
            )}
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button variant="outline" size="sm" disabled={exporting}>
                  <Download />
                  {exporting ? "导出中…" : "导出"}
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem onSelect={() => void handleExport("xlsx")}>
                  导出为 Excel (.xlsx)
                </DropdownMenuItem>
                <DropdownMenuItem onSelect={() => void handleExport("csv")}>
                  导出为 CSV (.csv)
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
            {canAdd && (
              <Button variant="outline" size="sm" onClick={() => setImportOpen(true)}>
                <Upload />
                导入
              </Button>
            )}
            {canAdd && (
              <Button size="sm" onClick={openCreate}>
                <Plus />
                新增资产
              </Button>
            )}
          </>
        }
      />

      <SummaryStrip
        loading={statsQuery.isLoading}
        items={[
          {
            label: "资产总数",
            value: stats?.totalCount ?? "—",
            hint: "当前租户内未删除资产",
            icon: Box,
          },
          {
            label: "资产总值",
            value: formatMoney(stats?.totalValue),
            hint: "按购入价合计 · 未含折旧",
          },
          {
            label: "临期数量",
            value: stats?.expiringCount ?? "—",
            hint: "7 天内到期",
            tone: (stats?.expiringCount ?? 0) > 0 ? "warning" : "default",
          },
          {
            label: "借出数量",
            value: stats?.lentCount ?? "—",
            hint: "状态为借出的资产",
          },
        ]}
      />

      {(assetsQuery.isError || statsQuery.isError) && (
        <QueryErrorState
          compact
          title={assetsQuery.isError ? "资产列表加载失败" : "资产统计加载失败"}
          onRetry={() => {
            if (assetsQuery.isError) void assetsQuery.refetch()
            if (statsQuery.isError) void statsQuery.refetch()
          }}
        />
      )}

      <Card className="gap-0 py-0">
        <div className="flex flex-col gap-3 border-b border-border p-4 xl:flex-row xl:items-center">
          <div className="flex flex-1 flex-wrap items-center gap-2">
            <SearchInput
              value={keyword}
              onChange={(value) => {
                setKeyword(value)
                setPage(1)
              }}
              placeholder="搜索名称、品牌、型号、序列号或拼音…"
              className="w-full sm:w-[280px]"
            />
            <Select
              value={categoryId || "all"}
              onValueChange={(value) => {
                setCategoryId(value === "all" ? "" : value)
                setPage(1)
              }}
            >
              <SelectTrigger className="w-[150px]">
                <SelectValue placeholder="全部分类" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部分类</SelectItem>
                {categoryOptions.map(({ node, depth }) => (
                  <SelectItem key={node.id} value={node.id}>
                    {"　".repeat(depth)}
                    {node.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <Select
              value={locationId || "all"}
              onValueChange={(value) => {
                setLocationId(value === "all" ? "" : value)
                setPage(1)
              }}
            >
              <SelectTrigger className="w-[150px]">
                <SelectValue placeholder="全部位置" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部位置</SelectItem>
                {locationOptions.map(({ node, depth }) => (
                  <SelectItem key={node.id} value={node.id}>
                    {"　".repeat(depth)}
                    {node.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <Select
              value={kind || "all"}
              onValueChange={(value) => {
                setKind(value === "all" ? "" : value)
                setPage(1)
              }}
            >
              <SelectTrigger className="w-[130px]">
                <SelectValue placeholder="全部类型" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部类型</SelectItem>
                <SelectItem value="DURABLE">耐用品</SelectItem>
                <SelectItem value="CONSUMABLE">消耗品</SelectItem>
              </SelectContent>
            </Select>
            <Select
              value={status || "all"}
              onValueChange={(value) => {
                setStatus(value === "all" ? "" : value)
                setPage(1)
              }}
            >
              <SelectTrigger className="w-[130px]">
                <SelectValue placeholder="全部状态" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部状态</SelectItem>
                {assetStatusOptions.map((option) => (
                  <SelectItem key={option.value} value={option.value}>
                    {option.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <DateRangePicker
              value={dateRange}
              onChange={(next) => {
                setDateRange(next)
                setPage(1)
              }}
            />
            {activeFilterCount > 0 && (
              <Button variant="ghost" size="sm" onClick={resetFilters}>
                <SearchX />
                清空 ({activeFilterCount})
              </Button>
            )}
          </div>
          <div className="flex items-center gap-2">
            <span className="text-[11px] text-muted-foreground">排序</span>
            <Select
              value={sort}
              onValueChange={(value) => {
                setSort(value)
                setPage(1)
              }}
            >
              <SelectTrigger className="w-[150px]">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="createTime:desc">最近创建</SelectItem>
                <SelectItem value="updateTime:desc">最近修改</SelectItem>
                <SelectItem value="name:asc">名称 A-Z</SelectItem>
                <SelectItem value="purchasePrice:desc">购入价从高到低</SelectItem>
                <SelectItem value="purchaseDate:desc">购入日期从新到旧</SelectItem>
                <SelectItem value="expireDate:asc">到期日从近到远</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>

        {assetsQuery.isLoading ? (
          <TableRowSkeleton rows={7} columns={7} />
        ) : assetsQuery.isError ? (
          <QueryErrorState
            title="资产列表加载失败"
            description="暂时无法读取资产记录，请稍后重试。"
            onRetry={() => void assetsQuery.refetch()}
          />
        ) : records.length === 0 ? (
          <EmptyState
            icon={PackageOpen}
            title={debouncedKeyword || categoryId || status ? "没有匹配的资产" : "还没有资产"}
            description={
              debouncedKeyword || categoryId || status
                ? "试试调整搜索词或筛选条件。"
                : "新增第一件物品，开始记录家庭资产。"
            }
            action={
              canAdd ? (
                <Button size="sm" onClick={openCreate}>
                  <Plus /> 新增资产
                </Button>
              ) : undefined
            }
          />
        ) : (
          <div className="animate-content-enter">
            <div className="divide-y divide-border md:hidden">
              {records.map((asset) => {
                const display = displayAssetStatus(asset)
                return (
                  <div
                    key={asset.id}
                    className="flex items-start justify-between gap-3 p-4"
                    onClick={() => openDetail(asset)}
                  >
                    <div className="min-w-0 flex-1">
                      <div className="flex items-center gap-2">
                        <span className="truncate text-[13px] font-medium text-foreground">{asset.name}</span>
                        <Badge variant={display.tone}>{display.label}</Badge>
                      </div>
                      <div className="mt-1 truncate text-[11px] text-muted-foreground">
                        {assetKindLabels[asset.kind] ?? asset.kind} · {asset.categoryName ?? "未分类"}
                        {asset.locationName ? ` · ${asset.locationName}` : ""}
                      </div>
                      <div className="mt-1 flex items-center gap-3 text-[11px] text-muted-foreground">
                        <span className="num">
                          {asset.quantity} {asset.unit}
                        </span>
                        <span className="num font-medium text-foreground">{formatMoney(asset.purchasePrice)}</span>
                        {asset.expireDate && <span>到期 {formatDate(asset.expireDate)}</span>}
                      </div>
                    </div>
                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          aria-label="资产操作"
                          onClick={(event) => event.stopPropagation()}
                        >
                          <MoreHorizontal />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end" onClick={(event) => event.stopPropagation()}>
                        <DropdownMenuItem onSelect={() => openDetail(asset)}>
                          <Eye /> 查看详情
                        </DropdownMenuItem>
                        {canEdit && (
                          <DropdownMenuItem onSelect={() => openEdit(asset)}>
                            <Pencil /> 编辑
                          </DropdownMenuItem>
                        )}
                        {canDelete && (
                          <>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem
                              variant="destructive"
                              onSelect={() => void handleDelete(asset)}
                            >
                              <Trash2 /> 删除
                            </DropdownMenuItem>
                          </>
                        )}
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </div>
                )
              })}
            </div>
            <div className="hidden md:block">
              <Table>
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  <TableHead className="pl-4">资产</TableHead>
                  <TableHead>类型</TableHead>
                  <TableHead>分类 / 位置</TableHead>
                  <TableHead className="text-right">数量</TableHead>
                  <TableHead className="text-right">购入价</TableHead>
                  <TableHead>到期 / 保修</TableHead>
                  <TableHead>状态</TableHead>
                  <TableHead className="w-12 pr-4 text-right">操作</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {records.map((asset) => {
                  const display = displayAssetStatus(asset)
                  return (
                    <TableRow key={asset.id}>
                      <TableCell className="max-w-[280px] pl-4">
                        <button type="button" className="group block max-w-full text-left" onClick={() => openDetail(asset)}>
                          <div className="truncate text-[13px] font-medium text-foreground group-hover:text-primary">
                            {asset.name}
                          </div>
                          <div className="mt-0.5 truncate text-[11px] text-muted-foreground">
                            {[asset.brand, asset.model, asset.spec].filter(Boolean).join(" · ") || "—"}
                          </div>
                        </button>
                      </TableCell>
                      <TableCell>
                        <Badge variant="secondary">{assetKindLabels[asset.kind] ?? asset.kind}</Badge>
                      </TableCell>
                      <TableCell>
                        <div className="text-[12px] text-foreground">{asset.categoryName ?? "未分类"}</div>
                        <div className="mt-0.5 text-[11px] text-muted-foreground">
                          {asset.locationName ?? "未指定位置"}
                        </div>
                      </TableCell>
                      <TableCell className="num text-right">
                        {asset.quantity}
                        <span className="ml-1 text-[10px] text-muted-foreground">{asset.unit}</span>
                      </TableCell>
                      <TableCell className="num text-right">{formatMoney(asset.purchasePrice)}</TableCell>
                      <TableCell>
                        <div className="text-[12px]">{formatDate(asset.expireDate)}</div>
                        <div className="mt-0.5 text-[11px] text-muted-foreground">
                          保修 {formatDate(asset.warrantyEnd)}
                        </div>
                      </TableCell>
                      <TableCell>
                        <Badge variant={display.tone}>{display.label}</Badge>
                      </TableCell>
                      <TableCell className="pr-4 text-right">
                        <DropdownMenu>
                          <DropdownMenuTrigger asChild>
                            <Button variant="ghost" size="icon-sm" aria-label="资产操作">
                              <MoreHorizontal />
                            </Button>
                          </DropdownMenuTrigger>
                          <DropdownMenuContent align="end">
                            <DropdownMenuItem onSelect={() => openDetail(asset)}>
                              <Eye /> 查看详情
                            </DropdownMenuItem>
                            {canEdit && (
                              <DropdownMenuItem onSelect={() => openEdit(asset)}>
                                <Pencil /> 编辑
                              </DropdownMenuItem>
                            )}
                            {canDelete && (
                              <>
                                <DropdownMenuSeparator />
                                <DropdownMenuItem
                                  variant="destructive"
                                  onSelect={() => void handleDelete(asset)}
                                >
                                  <Trash2 /> 删除
                                </DropdownMenuItem>
                              </>
                            )}
                          </DropdownMenuContent>
                        </DropdownMenu>
                      </TableCell>
                    </TableRow>
                  )
                })}
              </TableBody>
            </Table>
            </div>
            <TablePagination
              total={pageData?.total ?? 0}
              current={pageData?.current ?? page}
              size={pageData?.size ?? size}
              pages={pageData?.pages ?? 0}
              onPageChange={setPage}
              onSizeChange={(next) => {
                setSize(next)
                setPage(1)
              }}
            />
          </div>
        )}
      </Card>

      <AssetFormDialog
        open={formOpen}
        onOpenChange={setFormOpen}
        asset={editingAsset}
        categories={categories}
        locations={locations}
        onSaved={refreshAll}
      />
      <AssetDetailDialog
        open={detailOpen}
        onOpenChange={setDetailOpen}
        asset={detailAsset}
        onEdit={openEdit}
        onChanged={refreshAll}
      />
      <TaxonomyDialog open={taxonomyOpen} onOpenChange={setTaxonomyOpen} onChanged={refreshAll} />
      <AssetImportDialog open={importOpen} onOpenChange={setImportOpen} onImported={refreshAll} />
    </div>
  )
}

function displayAssetStatus(asset: AssetItemVO) {
  const days = daysUntil(asset.expireDate)
  if (days != null && days >= 0 && days <= 7 && (asset.status === "IN_USE" || asset.status === "IDLE")) {
    return { label: "临期", tone: "warning" as const }
  }
  return {
    label: assetStatusLabels[asset.status] ?? asset.status,
    tone: assetStatusTone(asset.status),
  }
}
