import { useRef, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  Download,
  ExternalLink,
  Eye,
  FileText,
  Loader2,
  Paperclip,
  Pencil,
  Plus,
  RefreshCw,
  Trash2,
  Upload,
} from "lucide-react"
import { toast } from "sonner"

import {
  abortAttachmentUpload,
  completeAttachmentUpload,
  deleteAttachment,
  fetchAttachments,
  initAttachmentUpload,
  uploadAttachment,
  uploadAttachmentPart,
} from "@/api/attachment"
import {
  deleteAsset,
  fetchAssetDetail,
  fetchAssetLogs,
  updateAssetStatus,
} from "@/api/asset"
import { Badge } from "@/components/ui/badge"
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
import { Progress } from "@/components/ui/progress"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Separator } from "@/components/ui/separator"
import { Skeleton } from "@/components/ui/skeleton"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Textarea } from "@/components/ui/textarea"
import { EmptyState } from "@/components/shared/empty-state"
import { InfoRow, KeyValueGrid } from "@/components/shared/info"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { useAuth } from "@/lib/auth"
import { assetStatusTone } from "@/lib/badges"
import {
  assetKindLabels,
  assetStatusLabels,
  assetStatusOptions,
  permissionCodes,
  stockBizLabels,
} from "@/lib/constants"
import { datetimeInputValue, formatBytes, formatDate, formatDateTime, formatMoney } from "@/lib/format"
import { md5File } from "@/lib/file"
import type { AssetItemVO, StockLogVO } from "@/types/asset"
import type { AttachmentVO } from "@/types/attachment"

type UploadState = { label: string; percent: number } | null

export function AssetDetailDialog({
  open,
  onOpenChange,
  asset,
  onEdit,
  onChanged,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  asset: AssetItemVO | null
  onEdit: (asset: AssetItemVO) => void
  onChanged: () => void
}) {
  const queryClient = useQueryClient()
  const confirm = useConfirm()
  const { hasPermission } = useAuth()
  const canEdit = hasPermission(permissionCodes.assetEdit)
  const canDelete = hasPermission(permissionCodes.assetDelete)
  const canLogs = hasPermission(permissionCodes.assetLog)
  const canAttachments = hasPermission(permissionCodes.attachmentQuery)
  const canUpload = hasPermission(permissionCodes.attachmentUpload)
  const canDeleteAttachment = hasPermission(permissionCodes.attachmentDelete)

  const [statusOpen, setStatusOpen] = useState(false)
  const [status, setStatus] = useState("IN_USE")
  const [statusRemark, setStatusRemark] = useState("")
  const [uploadState, setUploadState] = useState<UploadState>(null)
  const [previewing, setPreviewing] = useState<AttachmentVO | null>(null)
  const fileInput = useRef<HTMLInputElement>(null)

  const detailQuery = useQuery({
    queryKey: ["asset-detail", asset?.id],
    queryFn: () => fetchAssetDetail(asset!.id),
    enabled: open && Boolean(asset?.id),
  })
  const detail = detailQuery.data ?? asset

  const logsQuery = useQuery({
    queryKey: ["asset-logs", asset?.id],
    queryFn: () => fetchAssetLogs(asset!.id),
    enabled: open && Boolean(asset?.id) && canLogs,
  })

  const attachmentsQuery = useQuery({
    queryKey: ["asset-attachments", asset?.id],
    queryFn: () => fetchAttachments(asset!.id),
    enabled: open && Boolean(asset?.id) && canAttachments,
  })

  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ["asset-detail", asset?.id] })
    void queryClient.invalidateQueries({ queryKey: ["asset-logs", asset?.id] })
    void queryClient.invalidateQueries({ queryKey: ["asset-attachments", asset?.id] })
    void queryClient.invalidateQueries({ queryKey: ["assets"] })
    void queryClient.invalidateQueries({ queryKey: ["asset-stats"] })
    void queryClient.invalidateQueries({ queryKey: ["overview"] })
    onChanged()
  }

  const statusMutation = useMutation({
    mutationFn: () => updateAssetStatus(asset!.id, status as never, statusRemark.trim() || undefined),
    onSuccess: () => {
      toast.success("资产状态已更新")
      setStatusOpen(false)
      setStatusRemark("")
      invalidate()
    },
  })

  const deleteMutation = useMutation({
    mutationFn: () => deleteAsset(asset!.id),
    onSuccess: () => {
      toast.success("资产已删除")
      onOpenChange(false)
      invalidate()
    },
  })

  const deleteAttachmentMutation = useMutation({
    mutationFn: deleteAttachment,
    onSuccess: () => {
      toast.success("附件已删除")
      void queryClient.invalidateQueries({ queryKey: ["asset-attachments", asset?.id] })
    },
  })

  const handleDelete = async () => {
    if (!detail) return
    const ok = await confirm({
      title: `删除资产「${detail.name}」？`,
      description: "删除后资产会从台账隐藏，库存流水仍会保留。此操作不可撤销。",
      confirmText: "删除资产",
    })
    if (ok) deleteMutation.mutate()
  }

  const handleAttachmentDelete = async (attachment: AttachmentVO) => {
    const ok = await confirm({
      title: `删除附件「${attachment.fileName}」？`,
      description: "如果该对象仍被其他附件引用，文件本身会保留。",
      confirmText: "删除附件",
    })
    if (ok) deleteAttachmentMutation.mutate(attachment.id)
  }

  const handleUpload = async (file: File) => {
    if (!detail) return
    if (file.size > 2 * 1024 * 1024 * 1024) {
      toast.error("单个文件不能超过 2GB")
      return
    }
    let sessionId: string | null = null
    try {
      if (file.size <= 20 * 1024 * 1024) {
        setUploadState({ label: "正在上传文件", percent: 0 })
        await uploadAttachment(detail.id, file, (percent) =>
          setUploadState({ label: "正在上传文件", percent }),
        )
      } else {
        setUploadState({ label: "正在计算文件校验值", percent: 0 })
        const fileMd5 = await md5File(file, (percent) =>
          setUploadState({ label: "正在计算文件校验值", percent }),
        )
        setUploadState({ label: "正在初始化分片上传", percent: 0 })
        const init = await initAttachmentUpload({
          bizId: detail.id,
          fileName: file.name,
          fileSize: file.size,
          contentType: file.type || "application/octet-stream",
          fileMd5,
        })
        if (init.instant) {
          toast.success("文件已秒传")
          setUploadState(null)
          void queryClient.invalidateQueries({ queryKey: ["asset-attachments", detail.id] })
          return
        }
        sessionId = init.sessionId
        if (!sessionId) throw new Error("上传会话创建失败")
        const partSize = init.partSize || 5 * 1024 * 1024
        const totalParts = init.totalParts || Math.ceil(file.size / partSize)
        const uploaded = new Set(init.uploadedParts)
        for (let part = 1; part <= totalParts; part++) {
          if (uploaded.has(part)) continue
          const start = (part - 1) * partSize
          const chunk = file.slice(start, Math.min(start + partSize, file.size))
          await uploadAttachmentPart(sessionId, part, chunk, (percent) => {
            const overall = Math.round(((part - 1 + percent / 100) / totalParts) * 100)
            setUploadState({ label: `正在上传分片 ${part}/${totalParts}`, percent: overall })
          })
        }
        setUploadState({ label: "正在合并分片", percent: 100 })
        await completeAttachmentUpload(sessionId)
        sessionId = null
      }
      toast.success("附件已上传")
      void queryClient.invalidateQueries({ queryKey: ["asset-attachments", detail.id] })
    } catch (error) {
      if (sessionId) void abortAttachmentUpload(sessionId).catch(() => undefined)
      throw error
    } finally {
      setUploadState(null)
      if (fileInput.current) fileInput.current.value = ""
    }
  }

  if (!asset) return null

  return (
    <>
      <Dialog open={open} onOpenChange={onOpenChange}>
        <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto p-0 sm:max-w-4xl">
          <DialogHeader className="border-b border-border px-6 py-5">
            <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
              <div className="min-w-0">
                <div className="flex flex-wrap items-center gap-2">
                  <DialogTitle className="text-lg">{detail?.name}</DialogTitle>
                  <Badge variant="secondary">{assetKindLabels[detail?.kind ?? ""] ?? detail?.kind}</Badge>
                  <Badge variant={assetStatusTone(detail?.status ?? "")}>
                    {assetStatusLabels[detail?.status ?? ""] ?? detail?.status}
                  </Badge>
                </div>
                <DialogDescription className="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1">
                  <span>{detail?.categoryName ?? "未分类"}</span>
                  <span className="text-border">/</span>
                  <span>{detail?.locationName ?? "未指定位置"}</span>
                  <span className="text-border">/</span>
                  <span>编号 {detail?.assetCode || "—"}</span>
                </DialogDescription>
              </div>
              <div className="flex shrink-0 flex-wrap gap-2 pr-8">
                <Button variant="outline" size="sm" onClick={() => void detailQuery.refetch()}>
                  <RefreshCw />
                  刷新
                </Button>
                {canEdit && detail && (
                  <Button variant="outline" size="sm" onClick={() => onEdit(detail)}>
                    <Pencil />
                    编辑
                  </Button>
                )}
                {canEdit && detail && (
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => {
                      setStatus(detail.status)
                      setStatusOpen(true)
                    }}
                  >
                    变更状态
                  </Button>
                )}
                {canDelete && detail && (
                  <Button variant="outline" size="sm" className="text-destructive" onClick={() => void handleDelete()}>
                    <Trash2 />
                    删除
                  </Button>
                )}
              </div>
            </div>
          </DialogHeader>

          <div className="px-6 pb-6">
            <Tabs defaultValue="detail">
              <TabsList className="mt-1">
                <TabsTrigger value="detail">资产详情</TabsTrigger>
                {canLogs && <TabsTrigger value="logs">库存流水</TabsTrigger>}
                {canAttachments && <TabsTrigger value="attachments">附件</TabsTrigger>}
              </TabsList>

              <TabsContent value="detail">
                {detailQuery.isLoading ? (
                  <div className="grid gap-2">
                    <Skeleton className="h-24 w-full" />
                    <Skeleton className="h-24 w-full" />
                  </div>
                ) : detail ? (
                  <div className="grid gap-5">
                    <div className="grid gap-4 rounded-xl border border-border bg-muted/20 p-4 sm:grid-cols-4">
                      <div>
                        <div className="text-[10px] tracking-wide text-muted-foreground uppercase">数量</div>
                        <div className="num mt-1 text-lg font-semibold">
                          {detail.quantity} <span className="text-[11px] font-normal text-muted-foreground">{detail.unit}</span>
                        </div>
                      </div>
                      <div>
                        <div className="text-[10px] tracking-wide text-muted-foreground uppercase">购入价</div>
                        <div className="num mt-1 text-lg font-semibold">{formatMoney(detail.purchasePrice)}</div>
                      </div>
                      <div>
                        <div className="text-[10px] tracking-wide text-muted-foreground uppercase">当前估值</div>
                        <div className="num mt-1 text-lg font-semibold">{formatMoney(detail.currentValue)}</div>
                      </div>
                      <div>
                        <div className="text-[10px] tracking-wide text-muted-foreground uppercase">到期 / 保修</div>
                        <div className="mt-1 text-[12px] font-medium">
                          {formatDate(detail.expireDate)} / {formatDate(detail.warrantyEnd)}
                        </div>
                      </div>
                    </div>

                    <KeyValueGrid>
                      <InfoRow label="品牌">{detail.brand || "—"}</InfoRow>
                      <InfoRow label="型号">{detail.model || "—"}</InfoRow>
                      <InfoRow label="规格">{detail.spec || "—"}</InfoRow>
                      <InfoRow label="序列号">{detail.sn || "—"}</InfoRow>
                      <InfoRow label="条码">{detail.barcode || "—"}</InfoRow>
                      <InfoRow label="购买渠道">{detail.purchaseChannel || "—"}</InfoRow>
                      <InfoRow label="购买日期">{formatDate(detail.purchaseDate)}</InfoRow>
                      <InfoRow label="币种">{detail.currency}</InfoRow>
                      <InfoRow label="预警数量">{detail.warnQuantity ?? "—"}</InfoRow>
                      <InfoRow label="标签">{detail.tags || "—"}</InfoRow>
                      <InfoRow label="创建时间">{formatDateTime(detail.createTime)}</InfoRow>
                      <InfoRow label="备注">{detail.remark || "—"}</InfoRow>
                    </KeyValueGrid>
                  </div>
                ) : null}
              </TabsContent>

              <TabsContent value="logs">
                {logsQuery.isLoading ? (
                  <div className="grid gap-2">
                    {Array.from({ length: 4 }).map((_, index) => (
                      <Skeleton key={index} className="h-14 w-full" />
                    ))}
                  </div>
                ) : (logsQuery.data ?? []).length === 0 ? (
                  <EmptyState icon={FileText} title="暂无库存流水" description="创建、修改数量或变更状态后会生成流水。" />
                ) : (
                  <div className="relative grid gap-0">
                    <div className="absolute top-3 bottom-3 left-[7px] w-px bg-border" />
                    {(logsQuery.data ?? []).map((log) => (
                      <StockLogRow key={log.id} log={log} />
                    ))}
                  </div>
                )}
              </TabsContent>

              <TabsContent value="attachments">
                <div className="grid gap-4">
                  <div className="flex flex-wrap items-center justify-between gap-3">
                    <div className="text-[12px] text-muted-foreground">单文件最大 2GB</div>
                    {canUpload && (
                      <>
                        <input
                          ref={fileInput}
                          type="file"
                          className="hidden"
                          onChange={(event) => {
                            const file = event.target.files?.[0]
                            if (file) void handleUpload(file)
                          }}
                        />
                        <Button size="sm" disabled={Boolean(uploadState)} onClick={() => fileInput.current?.click()}>
                          {uploadState ? <Loader2 className="animate-spin" /> : <Upload />}
                          上传附件
                        </Button>
                      </>
                    )}
                  </div>

                  {uploadState && (
                    <div className="rounded-lg border border-border bg-muted/25 p-3">
                      <div className="mb-2 flex items-center justify-between text-[11px]">
                        <span className="text-muted-foreground">{uploadState.label}</span>
                        <span className="num">{uploadState.percent}%</span>
                      </div>
                      <Progress value={uploadState.percent} />
                    </div>
                  )}

                  {attachmentsQuery.isLoading ? (
                    <div className="grid gap-2">
                      {Array.from({ length: 3 }).map((_, index) => (
                        <Skeleton key={index} className="h-14 w-full" />
                      ))}
                    </div>
                  ) : (attachmentsQuery.data ?? []).length === 0 ? (
                    <EmptyState icon={Paperclip} title="暂无附件" description="上传发票、照片或说明书，文件会以预签名地址访问。" />
                  ) : (
                    <div className="divide-y divide-border rounded-xl border border-border">
                      {(attachmentsQuery.data ?? []).map((attachment) => {
                        const isImage = isImageAttachment(attachment)
                        return (
                          <div key={attachment.id} className="flex items-center gap-3 px-4 py-3">
                            {isImage && attachment.url ? (
                              <button
                                type="button"
                                className="size-10 shrink-0 overflow-hidden rounded-lg border border-border bg-muted outline-none focus-visible:ring-2 focus-visible:ring-ring"
                                title="预览图片"
                                onClick={() => setPreviewing(attachment)}
                              >
                                <img
                                  src={attachment.url}
                                  alt={attachment.fileName}
                                  loading="lazy"
                                  className="size-full object-cover"
                                />
                              </button>
                            ) : (
                              <span className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground">
                                <Paperclip className="size-4" />
                              </span>
                            )}
                            <div className="min-w-0 flex-1">
                              <div className="truncate text-[13px] font-medium">{attachment.fileName}</div>
                              <div className="mt-0.5 text-[10px] text-muted-foreground">
                                {formatBytes(attachment.fileSize)} · {formatDateTime(attachment.createTime)}
                              </div>
                            </div>
                            <div className="flex items-center gap-1">
                              {isImage && attachment.url ? (
                                <Button
                                  variant="ghost"
                                  size="icon-sm"
                                  title="预览"
                                  onClick={() => setPreviewing(attachment)}
                                >
                                  <Eye />
                                </Button>
                              ) : attachment.url ? (
                                <Button variant="ghost" size="icon-sm" asChild title="打开">
                                  <a href={attachment.url} target="_blank" rel="noreferrer">
                                    <ExternalLink />
                                  </a>
                                </Button>
                              ) : null}
                              {attachment.downloadUrl && (
                                <Button variant="ghost" size="icon-sm" asChild title="下载">
                                  <a href={attachment.downloadUrl} target="_blank" rel="noreferrer">
                                    <Download />
                                  </a>
                                </Button>
                              )}
                              {canDeleteAttachment && (
                                <Button
                                  variant="ghost"
                                  size="icon-sm"
                                  className="text-muted-foreground hover:text-destructive"
                                  title="删除"
                                  onClick={() => void handleAttachmentDelete(attachment)}
                                >
                                  <Trash2 />
                                </Button>
                              )}
                            </div>
                          </div>
                        )
                      })}
                    </div>
                  )}
                </div>
              </TabsContent>
            </Tabs>
          </div>
        </DialogContent>
      </Dialog>

      <Dialog open={statusOpen} onOpenChange={setStatusOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>变更资产状态</DialogTitle>
            <DialogDescription>状态变更会写入库存流水，并影响临期、借出等统计。</DialogDescription>
          </DialogHeader>
          <div className="grid gap-4">
            <Select value={status} onValueChange={setStatus}>
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {assetStatusOptions.map((option) => (
                  <SelectItem key={option.value} value={option.value}>
                    {option.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <Textarea
              value={statusRemark}
              onChange={(event) => setStatusRemark(event.target.value)}
              placeholder="备注（可选），例如借出给谁、送修原因"
            />
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setStatusOpen(false)}>
              取消
            </Button>
            <Button onClick={() => statusMutation.mutate()} disabled={statusMutation.isPending}>
              {statusMutation.isPending ? "保存中…" : "确认变更"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={Boolean(previewing)} onOpenChange={(open) => (!open ? setPreviewing(null) : undefined)}>
        <DialogContent className="max-h-[calc(100dvh-2rem)] gap-0 overflow-hidden p-0 sm:max-w-5xl">
          <DialogHeader className="border-b border-border px-5 py-4 pr-12">
            <DialogTitle className="truncate text-[15px]">{previewing?.fileName}</DialogTitle>
          </DialogHeader>
          <div className="grid min-h-[280px] place-items-center overflow-auto bg-muted/30 p-4">
            {previewing?.url && (
              <img
                src={previewing.url}
                alt={previewing.fileName}
                className="max-h-[70vh] max-w-full rounded-md object-contain"
              />
            )}
          </div>
          <DialogFooter className="border-t border-border px-5 py-3">
            {previewing?.downloadUrl && (
              <Button variant="outline" asChild>
                <a href={previewing.downloadUrl} target="_blank" rel="noreferrer">
                  <Download /> 下载
                </a>
              </Button>
            )}
            <Button onClick={() => setPreviewing(null)}>关闭</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}

function isImageAttachment(attachment: AttachmentVO) {
  const contentType = attachment.contentType?.toLowerCase() ?? ""
  if (contentType.startsWith("image/")) return true
  return /\.(avif|bmp|gif|jpe?g|png|svg|webp)$/i.test(attachment.fileName)
}

function StockLogRow({ log }: { log: StockLogVO }) {
  const change = Number(log.changeQuantity)
  const positive = change > 0
  const statusChanged = log.beforeStatus !== log.afterStatus
  return (
    <div className="relative flex gap-3 py-3">
      <span className="relative z-10 mt-1 flex size-4 shrink-0 items-center justify-center rounded-full border-2 border-background bg-card">
        <span className={`size-1.5 rounded-full ${positive ? "bg-emerald-500" : change < 0 ? "bg-destructive" : "bg-primary"}`} />
      </span>
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="secondary">{stockBizLabels[log.bizType] ?? log.bizType}</Badge>
            {change !== 0 && (
              <span className={`num text-[12px] font-medium ${positive ? "text-emerald-600" : "text-destructive"}`}>
                {positive ? "+" : ""}
                {change}
              </span>
            )}
            {statusChanged && (
              <span className="text-[11px] text-muted-foreground">
                {assetStatusLabels[log.beforeStatus ?? ""] ?? "—"} →{" "}
                {assetStatusLabels[log.afterStatus ?? ""] ?? "—"}
              </span>
            )}
            <span className="text-[11px] text-muted-foreground">
              存量 {log.beforeQuantity} → {log.afterQuantity}
            </span>
          </div>
          <span className="text-[10px] text-muted-foreground">{formatDateTime(log.operTime)}</span>
        </div>
        {log.remark && <div className="mt-1 text-[11px] text-muted-foreground">{log.remark}</div>}
      </div>
    </div>
  )
}
