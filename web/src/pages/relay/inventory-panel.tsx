import { useEffect, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  AlertTriangle,
  Boxes,
  ChevronDown,
  ChevronUp,
  ClipboardCheck,
  Clock,
} from "lucide-react"
import { toast } from "sonner"

import { fetchRelayInventory, upsertRelayInventory } from "@/api/relay"
import { Field, FormGrid } from "@/components/shared/form"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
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
import { Skeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { formatDateTime, formatMoney } from "@/lib/format"
import { invalidateRelayData } from "@/lib/relay-cache"
import { cn } from "@/lib/utils"
import { PlatformBadge } from "@/pages/relay/relay-visuals"
import type { InventoryItemVO } from "@/types/relay"

export function RelayInventoryPanel({ canEdit }: { canEdit: boolean }) {
  const [collapsed, setCollapsed] = useState(true)
  const [editing, setEditing] = useState<InventoryItemVO | null>(null)

  const inventoryQuery = useQuery({
    queryKey: ["relay-inventory"],
    queryFn: fetchRelayInventory,
  })

  const data = inventoryQuery.data
  const summary = data?.summary
  const items = data?.items ?? []

  return (
    <>
      <div className="rounded-xl border border-zinc-200/80 bg-white shadow-[0_1px_2px_rgba(15,23,42,0.03)] dark:border-border dark:bg-card">
        <div className="flex flex-wrap items-center justify-between gap-2 px-5 py-3">
          <div className="flex flex-wrap items-center gap-2.5">
            <Boxes className="size-4 text-indigo-500" />
            <span className="text-[13px] font-medium text-zinc-900 dark:text-foreground">
              上游库存盘点
            </span>
            {summary && (
              <div className="flex flex-wrap items-center gap-1.5">
                <span className="num rounded-md bg-indigo-50 px-2 py-0.5 text-[11px] font-medium text-indigo-700 dark:bg-indigo-950/60 dark:text-indigo-300">
                  剩余库存 {formatMoney(summary.totalRemainingCny)}
                </span>
                <span className="num rounded-md bg-zinc-100 px-2 py-0.5 text-[11px] font-medium text-zinc-600 dark:bg-muted dark:text-muted-foreground">
                  已消耗 {formatMoney(summary.totalConsumedCny)} ({summary.consumedRate.toFixed(1)}%)
                </span>
                <span className="num rounded-md bg-zinc-100 px-2 py-0.5 text-[11px] font-medium text-zinc-600 dark:bg-muted dark:text-muted-foreground">
                  已盘点 {summary.configuredCount}/{summary.platformCount}
                </span>
                {summary.dailyBurnCny > 0 && (
                  <span
                    className="num rounded-md bg-zinc-100 px-2 py-0.5 text-[11px] font-medium text-zinc-600 dark:bg-muted dark:text-muted-foreground"
                    title={summary.burnEstimated ? "库存快照不足，按近 30 天充值节奏估算" : "按近 30 天真实消耗计算"}
                  >
                    日耗 {formatMoney(summary.dailyBurnCny)}
                    {summary.burnEstimated ? "（估算）" : ""}
                  </span>
                )}
                {summary.daysLeft > 0 && (
                  <span
                    className={`num inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-[11px] font-medium ${
                      summary.daysLeft <= 7
                        ? "bg-red-50 text-red-700 dark:bg-red-950/50 dark:text-red-300"
                        : "bg-emerald-50 text-emerald-700 dark:bg-emerald-950/50 dark:text-emerald-300"
                    }`}
                    title="按近期日均消耗估算的库存可支撑天数"
                  >
                    <Clock className="size-3" />
                    可支撑 {summary.daysLeft.toFixed(1)} 天
                  </span>
                )}
                {summary.lowStockCount > 0 && (
                  <span className="inline-flex items-center gap-1 rounded-md bg-amber-50 px-2 py-0.5 text-[11px] font-medium text-amber-700 dark:bg-amber-950/50 dark:text-amber-300">
                    <AlertTriangle className="size-3" />
                    {summary.lowStockCount} 个低库存
                  </span>
                )}
              </div>
            )}
          </div>
          <Button
            variant="ghost"
            size="sm"
            className="h-7 gap-1 text-[12px] text-muted-foreground"
            onClick={() => setCollapsed((v) => !v)}
          >
            {collapsed ? (
              <>
                展开盘点 <ChevronDown className="size-3.5" />
              </>
            ) : (
              <>
                收起 <ChevronUp className="size-3.5" />
              </>
            )}
          </Button>
        </div>

        {!collapsed && (
          <div className="border-t border-border/70">
            {inventoryQuery.isLoading ? (
              <div className="space-y-2 p-4">
                {Array.from({ length: 4 }).map((_, i) => (
                  <Skeleton key={i} className="h-9 w-full" />
                ))}
              </div>
            ) : items.length === 0 ? (
              <div className="py-8 text-center text-[12px] text-muted-foreground">
                暂无上游平台充值记录，新增充值后即可在此盘点库存
              </div>
            ) : (
              <div className="overflow-x-auto">
                <Table>
                  <TableHeader>
                    <TableRow className="hover:bg-transparent">
                      <TableHead className="pl-5">上游平台</TableHead>
                      <TableHead className="text-right">剩余库存</TableHead>
                      <TableHead className="text-right">累计采购</TableHead>
                      <TableHead className="text-right">已消耗</TableHead>
                      <TableHead className="w-[150px]">消耗进度</TableHead>
                      <TableHead>最近盘点</TableHead>
                      {canEdit && <TableHead className="w-[84px] pr-5 text-right">操作</TableHead>}
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {items.map((item) => {
                      const creditSymbol = item.creditCurrency === "CNY" ? "¥" : "$"
                      const showDiffCredit =
                        item.creditCurrency !== "CNY" ||
                        Math.abs(Number(item.remainingCredit) - Number(item.remainingCny)) > 0.01
                      return (
                        <TableRow key={item.platform}>
                          <TableCell className="pl-5">
                            <div className="flex items-center gap-2">
                              <PlatformBadge platform={item.platform} />
                              {!item.configured ? (
                                <Badge variant="outline" className="text-[10px]">
                                  待盘点
                                </Badge>
                              ) : item.isLowStock ? (
                                <Badge variant="destructive" className="text-[10px]">
                                  低库存
                                </Badge>
                              ) : null}
                            </div>
                          </TableCell>
                          <TableCell className="text-right">
                            <span className="num font-medium text-foreground">
                              {formatMoney(item.remainingCny)}
                            </span>
                            {showDiffCredit && (
                              <span className="num ml-1.5 text-[11px] text-muted-foreground">
                                ({creditSymbol}
                                {Number(item.remainingCredit ?? 0).toFixed(2)})
                              </span>
                            )}
                          </TableCell>
                          <TableCell className="num text-right text-muted-foreground">
                            {formatMoney(item.purchasedCny)}
                          </TableCell>
                          <TableCell className="num text-right text-muted-foreground">
                            {formatMoney(item.consumedCny)}
                          </TableCell>
                          <TableCell>
                            <div className="flex items-center gap-2">
                              <div className="h-1.5 flex-1 overflow-hidden rounded-full bg-zinc-200/80 dark:bg-muted">
                                <div
                                  className={cn(
                                    "h-full rounded-full",
                                    item.isLowStock ? "bg-amber-500" : "bg-indigo-500"
                                  )}
                                  style={{
                                    width: `${Math.min(100, Math.max(0, item.consumedRate))}%`,
                                  }}
                                />
                              </div>
                              <span className="num w-9 text-right text-[11px] text-muted-foreground">
                                {item.consumedRate.toFixed(0)}%
                              </span>
                            </div>
                          </TableCell>
                          <TableCell className="text-[12px] text-muted-foreground">
                            {item.lastCheckedAt ? formatDateTime(item.lastCheckedAt) : "尚未盘点"}
                          </TableCell>
                          {canEdit && (
                            <TableCell className="pr-5 text-right">
                              <Button
                                size="sm"
                                variant="ghost"
                                className="h-7 px-2 text-[12px]"
                                onClick={() => setEditing(item)}
                              >
                                <ClipboardCheck className="size-3.5" />
                                盘点
                              </Button>
                            </TableCell>
                          )}
                        </TableRow>
                      )
                    })}
                  </TableBody>
                </Table>
              </div>
            )}
          </div>
        )}
      </div>

      <InventoryEditDialog
        item={editing}
        open={editing !== null}
        onOpenChange={(open) => {
          if (!open) setEditing(null)
        }}
      />
    </>
  )
}

function InventoryEditDialog({
  item,
  open,
  onOpenChange,
}: {
  item: InventoryItemVO | null
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const queryClient = useQueryClient()
  const [currency, setCurrency] = useState("USD")
  const [remainingCredit, setRemainingCredit] = useState("0")
  const [remainingCny, setRemainingCny] = useState("0")
  const [lowThresholdCny, setLowThresholdCny] = useState("0")
  const [remark, setRemark] = useState("")

  useEffect(() => {
    if (!item) return
    setCurrency(item.creditCurrency || "USD")
    setRemainingCredit(String(item.remainingCredit ?? 0))
    setRemainingCny(String(item.remainingCny ?? 0))
    setLowThresholdCny(String(item.lowThresholdCny ?? 0))
    setRemark(item.remark ?? "")
  }, [item])

  const mutation = useMutation({
    mutationFn: upsertRelayInventory,
    onSuccess: () => {
      toast.success("库存盘点已更新")
      void invalidateRelayData(queryClient)
      onOpenChange(false)
    },
  })

  if (!item) return null

  const avgUnitCost = item.avgUnitCost != null ? Number(item.avgUnitCost) : null

  const handleCreditChange = (val: string) => {
    setRemainingCredit(val)
    const num = Number(val)
    if (avgUnitCost !== null && Number.isFinite(num) && num >= 0) {
      setRemainingCny((num * avgUnitCost).toFixed(2))
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>盘点上游库存 · {item.platform}</DialogTitle>
        </DialogHeader>

        <div className="grid gap-4 py-2">
          <div className="rounded-lg border border-border bg-muted/30 px-3.5 py-2.5 text-[12px] text-muted-foreground">
            累计采购 <span className="num font-medium text-foreground">{formatMoney(item.purchasedCny)}</span>
            {avgUnitCost !== null && (
              <>
                {" "}· 历史平均单价{" "}
                <span className="num font-medium text-foreground">
                  ¥{avgUnitCost.toFixed(4)}/{item.creditCurrency}
                </span>
              </>
            )}
          </div>

          <FormGrid>
            <Field label="额度币种">
              <Select value={currency} onValueChange={setCurrency}>
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="USD">USD ($)</SelectItem>
                  <SelectItem value="CNY">CNY (¥)</SelectItem>
                </SelectContent>
              </Select>
            </Field>
            <Field label="当前剩余额度" hint="平台后台显示的当前余额">
              <Input
                type="number"
                step="0.01"
                min="0"
                value={remainingCredit}
                onChange={(e) => handleCreditChange(e.target.value)}
              />
            </Field>
          </FormGrid>

          <FormGrid>
            <Field
              label="折合人民币成本 (¥)"
              hint={avgUnitCost !== null ? "已按历史平均单价自动折算，可微调" : "填写剩余库存对应的成本"}
            >
              <Input
                type="number"
                step="0.01"
                min="0"
                value={remainingCny}
                onChange={(e) => setRemainingCny(e.target.value)}
              />
            </Field>
            <Field label="低库存预警阈值 (¥)" hint="0 表示不预警">
              <Input
                type="number"
                step="1"
                min="0"
                value={lowThresholdCny}
                onChange={(e) => setLowThresholdCny(e.target.value)}
              />
            </Field>
          </FormGrid>

          <Field label="盘点备注">
            <Input
              value={remark}
              onChange={(e) => setRemark(e.target.value)}
              placeholder="例如：主号+备用号合并余额"
            />
          </Field>
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button
            disabled={mutation.isPending}
            onClick={() =>
              mutation.mutate({
                platform: item.platform,
                creditCurrency: currency,
                remainingCredit: Number(remainingCredit) || 0,
                remainingCny: Number(remainingCny) || 0,
                lowThresholdCny: Number(lowThresholdCny) || 0,
                remark: remark.trim() || undefined,
              })
            }
          >
            {mutation.isPending ? "保存中…" : "保存盘点"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
