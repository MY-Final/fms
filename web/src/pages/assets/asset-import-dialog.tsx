import { useState } from "react"
import { Download, FileSpreadsheet, Upload } from "lucide-react"
import { toast } from "sonner"

import { api } from "@/api/http"
import { Field } from "@/components/shared/form"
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { downloadFile } from "@/lib/download"

export interface AssetImportResult {
  total: number
  success: number
  skipped: number
  failed: number
  warnings?: Array<{ row: number; message: string }>
  errors: Array<{ row: number; message: string }>
}

export function AssetImportDialog({
  open,
  onOpenChange,
  onImported,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onImported: () => void
}) {
  const [file, setFile] = useState<File | null>(null)
  const [mode, setMode] = useState<"skip" | "strict">("skip")
  const [uploading, setUploading] = useState(false)
  const [result, setResult] = useState<AssetImportResult | null>(null)

  const handleOpenChange = (next: boolean) => {
    if (!next) {
      setFile(null)
      setResult(null)
    }
    onOpenChange(next)
  }

  const handleDownloadTemplate = async (format: "xlsx" | "csv") => {
    try {
      await downloadFile("/asset/items/import/template", {
        params: { format },
        fallbackFilename: `asset-import-template.${format}`,
      })
    } catch {
      // 已提示
    }
  }

  const handleSubmit = async () => {
    if (!file) {
      toast.error("请先选择 CSV 或 XLSX 文件")
      return
    }
    const formData = new FormData()
    formData.append("file", file)
    formData.append("mode", mode)

    setUploading(true)
    try {
      const res = await api.post<AssetImportResult>("/asset/items/import", formData)
      setResult(res)
      if (res.success > 0) {
        toast.success(`成功导入 ${res.success} 条资产`)
        onImported()
      } else if (res.failed > 0) {
        toast.warning("导入未写入数据，请查看错误行详情")
      }
    } finally {
      setUploading(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="sm:max-w-[600px]">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <FileSpreadsheet className="size-4 text-primary" /> 批量导入资产
          </DialogTitle>
          <DialogDescription>
            支持 `.xlsx` 或 `.csv` 文件（最大 10MB，最多 5000 行）。分类与位置按名称精确匹配现有条目。
          </DialogDescription>
        </DialogHeader>

        <div className="grid gap-4">
          <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border bg-muted/25 px-3 py-2.5">
            <span className="text-[12px] text-muted-foreground">首次导入建议先下载标准模板：</span>
            <div className="flex items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => void handleDownloadTemplate("xlsx")}
              >
                <Download className="size-3.5" /> XLSX 模板
              </Button>
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => void handleDownloadTemplate("csv")}
              >
                <Download className="size-3.5" /> CSV 模板
              </Button>
            </div>
          </div>

          <Field label="选择文件（.xlsx / .csv）">
            <Input
              type="file"
              accept=".xlsx,.csv"
              onChange={(e) => {
                const picked = e.target.files?.[0] ?? null
                setFile(picked)
                setResult(null)
              }}
            />
            {file && (
              <div className="mt-1 text-[11px] text-muted-foreground">
                已选择：{file.name}（{(file.size / 1024).toFixed(1)} KB）
              </div>
            )}
          </Field>

          <Field label="错误处理模式">
            <Select value={mode} onValueChange={(v) => setMode(v as "skip" | "strict")}>
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="skip">跳过错误行（导入其余合法数据）</SelectItem>
                <SelectItem value="strict">严格模式（任意一行失败则整批不导入）</SelectItem>
              </SelectContent>
            </Select>
          </Field>

          {result && (
            <div className="grid gap-3 rounded-lg border border-border p-3">
              <div className="flex flex-wrap items-center gap-2 text-[12px]">
                <Badge variant="muted">总行数 {result.total}</Badge>
                <Badge variant="success">成功 {result.success}</Badge>
                <Badge variant="muted">跳过 {result.skipped}</Badge>
                <Badge variant={result.failed > 0 ? "destructive" : "muted"}>
                  失败 {result.failed}
                </Badge>
              </div>

              {result.errors.length > 0 && (
                <div className="max-h-[180px] overflow-y-auto rounded-md border border-border">
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead className="w-20">行号</TableHead>
                        <TableHead>错误信息</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {result.errors.map((err, i) => (
                        <TableRow key={`${err.row}-${i}`}>
                          <TableCell className="num">第 {err.row} 行</TableCell>
                          <TableCell className="text-[12px] text-destructive">{err.message}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </div>
              )}
            </div>
          )}
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => handleOpenChange(false)}>
            关闭
          </Button>
          <Button type="button" disabled={uploading || !file} onClick={() => void handleSubmit()}>
            <Upload className="size-3.5" /> {uploading ? "导入中…" : "开始导入"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
