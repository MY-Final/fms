import { useRef, useState } from "react"
import { useQueryClient } from "@tanstack/react-query"
import { Database, Download, FileJson, FileSpreadsheet, RotateCcw } from "lucide-react"
import { toast } from "sonner"

import { api } from "@/api/http"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { useAuth } from "@/lib/auth"
import { permissionCodes } from "@/lib/constants"
import { downloadFile } from "@/lib/download"

const exportModules = [
  {
    key: "assets",
    label: "资产台账",
    url: "/asset/items/export",
    perm: permissionCodes.assetQuery,
    prefix: "assets",
  },
  {
    key: "subscriptions",
    label: "会员订阅",
    url: "/subscription/items/export",
    perm: permissionCodes.subscriptionQuery,
    prefix: "subscriptions",
  },
  {
    key: "bills",
    label: "周期账单",
    url: "/bill/items/export",
    perm: permissionCodes.billQuery,
    prefix: "bills",
  },
  {
    key: "medical",
    label: "就诊记录",
    url: "/medical/visits/export",
    perm: "medical:visit:query",
    prefix: "medical-visits",
  },
  {
    key: "notes",
    label: "记事本",
    url: "/notes/export",
    perm: permissionCodes.noteQuery,
    prefix: "notes",
  },
] as const

export function DataManagementCard() {
  const { hasPermission } = useAuth()
  const canBackup = hasPermission(permissionCodes.backupExport)
  const canImport = hasPermission("system:backup:import")
  const [downloadingKey, setDownloadingKey] = useState<string | null>(null)
  const [importing, setImporting] = useState(false)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const confirm = useConfirm()
  const queryClient = useQueryClient()

  const visibleModules = exportModules.filter((m) => hasPermission(m.perm))

  const handleImportFile = async (file: File) => {
    const ok = await confirm({
      title: "恢复全量备份？",
      description:
        "恢复只支持导入到没有任何业务数据的空间，会保留原始 ID，因此同一份备份只能恢复一次。备份不含成员、角色与字典。",
      confirmText: "开始恢复",
    })
    if (!ok) return
    const form = new FormData()
    form.append("file", file)
    setImporting(true)
    try {
      const result = await api.post<{ total: number; tables: Record<string, number> }>(
        "/system/backup/import",
        form,
      )
      toast.success(`已恢复 ${result.total} 条记录，请刷新页面查看`)
      void queryClient.invalidateQueries()
    } catch {
      // http 拦截器已提示
    } finally {
      setImporting(false)
    }
  }

  const handleBackup = async () => {
    setDownloadingKey("backup")
    try {
      await downloadFile("/system/backup/export", {
        method: "POST",
        fallbackFilename: "fms-backup.json",
      })
      toast.success("全量 JSON 备份已开始下载")
    } catch {
      // downloadFile 已提示
    } finally {
      setDownloadingKey(null)
    }
  }

  const handleModuleExport = async (
    item: (typeof exportModules)[number],
    format: "xlsx" | "csv",
  ) => {
    const key = `${item.key}-${format}`
    setDownloadingKey(key)
    try {
      await downloadFile(item.url, {
        params: { format },
        fallbackFilename: `${item.prefix}.${format}`,
      })
      toast.success(`${item.label}（${format.toUpperCase()}）已导出`)
    } catch {
      // downloadFile 已提示
    } finally {
      setDownloadingKey(null)
    }
  }

  return (
    <div className="grid gap-4">
      {canBackup && (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Database className="size-4 text-primary" /> 全量数据备份（JSON）
            </CardTitle>
          </CardHeader>
          <CardContent className="grid gap-4">
            <div className="rounded-lg border border-border bg-muted/25 p-3 text-[12px] leading-relaxed text-muted-foreground">
              导出当前空间下的全部业务数据（包含资产、订阅、记事、日程、购物、账单、经营、健康、自定义提醒、字典及成员角色信息，含已软删除记录）。
              <br />
              注意：备份文件<strong>不包含附件二进制文件</strong>，且已自动排除密码、Token、密钥与操作/登录日志；需要回灌时用下方「从备份恢复」。
            </div>
            <div>
              <Button
                type="button"
                disabled={downloadingKey === "backup"}
                onClick={() => void handleBackup()}
              >
                <FileJson className="size-4" />
                {downloadingKey === "backup" ? "正在打包导出…" : "导出全量备份（JSON）"}
              </Button>
            </div>
          </CardContent>
        </Card>
      )}

      {canImport && (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <RotateCcw className="size-4 text-primary" /> 从备份恢复
            </CardTitle>
          </CardHeader>
          <CardContent className="grid gap-4">
            <div className="rounded-lg border border-amber-300/60 bg-amber-50/60 p-3 text-[12px] leading-relaxed text-amber-900 dark:border-amber-500/30 dark:bg-amber-950/25 dark:text-amber-200">
              仅支持恢复到<strong>空空间</strong>：当前空间已有业务数据时会被拒绝。
              恢复会保留原始 ID，所以同一份备份只能恢复一次，也无法用来复制空间。
              成员、角色、字典与附件文件不在恢复范围内。
            </div>
            <input
              ref={fileInputRef}
              type="file"
              accept="application/json,.json"
              className="hidden"
              onChange={(event) => {
                const file = event.target.files?.[0]
                event.target.value = ""
                if (file) void handleImportFile(file)
              }}
            />
            <div>
              <Button
                type="button"
                variant="outline"
                disabled={importing}
                onClick={() => fileInputRef.current?.click()}
              >
                <RotateCcw className="size-4" />
                {importing ? "正在恢复…" : "选择备份文件（JSON）"}
              </Button>
            </div>
          </CardContent>
        </Card>
      )}

      {visibleModules.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <FileSpreadsheet className="size-4 text-primary" /> 模块数据导出
            </CardTitle>
          </CardHeader>
          <CardContent className="grid gap-3 sm:grid-cols-2">
            {visibleModules.map((mod) => (
              <div
                key={mod.key}
                className="flex items-center justify-between gap-3 rounded-lg border border-border px-3.5 py-2.5"
              >
                <span className="text-[13px] font-medium">{mod.label}</span>
                <div className="flex items-center gap-1.5">
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    disabled={downloadingKey === `${mod.key}-xlsx`}
                    onClick={() => void handleModuleExport(mod, "xlsx")}
                  >
                    <Download className="size-3.5" /> XLSX
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    disabled={downloadingKey === `${mod.key}-csv`}
                    onClick={() => void handleModuleExport(mod, "csv")}
                  >
                    <Download className="size-3.5" /> CSV
                  </Button>
                </div>
              </div>
            ))}
          </CardContent>
        </Card>
      )}
    </div>
  )
}
