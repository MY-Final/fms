import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { FileClock, Download, LogIn, SearchX } from "lucide-react"
import { toast } from "sonner"

import { fetchLoginLogs, fetchOperationLogs } from "@/api/log"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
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
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { EmptyState } from "@/components/shared/empty-state"
import { PageHeader } from "@/components/shared/page-header"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { SearchInput } from "@/components/shared/search-input"
import { createPresetDateRange, DateRangePicker, type DateRangeValue } from "@/components/shared/date-range-picker"
import { TablePagination } from "@/components/shared/table-pagination"
import { useAuth } from "@/lib/auth"
import { logModuleLabels, permissionCodes } from "@/lib/constants"
import { downloadFile } from "@/lib/download"
import { formatDateTime } from "@/lib/format"
import { useDebouncedValue } from "@/lib/use-debounced-value"
import type { LoginLogVO, OperationLogVO } from "@/types/log"

export function LogsPage() {
  const { hasPermission } = useAuth()
  const [tab, setTab] = useState("operations")

  const [opKeyword, setOpKeyword] = useState("")
  const debouncedOpKeyword = useDebouncedValue(opKeyword, 300)
  const [opModule, setOpModule] = useState("")
  const [opSuccess, setOpSuccess] = useState("")
  const [opRange, setOpRange] = useState<DateRangeValue>(() => createPresetDateRange("month"))
  const [opPage, setOpPage] = useState(1)
  const [opSize, setOpSize] = useState(20)
  const [selectedOp, setSelectedOp] = useState<OperationLogVO | null>(null)

  const [loginKeyword, setLoginKeyword] = useState("")
  const debouncedLoginKeyword = useDebouncedValue(loginKeyword, 300)
  const [loginSuccess, setLoginSuccess] = useState("")
  const [loginRange, setLoginRange] = useState<DateRangeValue>(() => createPresetDateRange("month"))
  const [loginPage, setLoginPage] = useState(1)
  const [loginSize, setLoginSize] = useState(20)
  const [selectedLogin, setSelectedLogin] = useState<LoginLogVO | null>(null)

  const canOperations = hasPermission(permissionCodes.logOperation)
  const canLogins = hasPermission(permissionCodes.logLogin)

  const [exportingKey, setExportingKey] = useState<string | null>(null)

  // 导出当前标签页 + 当前筛选条件，与列表页使用同一套参数
  const handleExport = async (format: "xlsx" | "csv") => {
    const isOps = tab === "operations" && canOperations
    const url = isOps ? "/system/logs/operations/export" : "/system/logs/logins/export"
    const params = isOps
      ? {
          format,
          keyword: debouncedOpKeyword || undefined,
          module: opModule || undefined,
          success: opSuccess === "" ? undefined : Number(opSuccess),
          fromDate: opRange.from || undefined,
          toDate: opRange.to || undefined,
        }
      : {
          format,
          keyword: debouncedLoginKeyword || undefined,
          success: loginSuccess === "" ? undefined : Number(loginSuccess),
          fromDate: loginRange.from || undefined,
          toDate: loginRange.to || undefined,
        }
    setExportingKey(format)
    try {
      await downloadFile(url, {
        params,
        fallbackFilename: `${isOps ? "operation-logs" : "login-logs"}.${format}`,
      })
      toast.success(`日志已导出（${format.toUpperCase()}）`)
    } catch {
      // downloadFile 已提示
    } finally {
      setExportingKey(null)
    }
  }

  const operationsQuery = useQuery({
    queryKey: ["logs", "operations", opPage, opSize, debouncedOpKeyword, opModule, opSuccess, opRange.from, opRange.to],
    queryFn: () =>
      fetchOperationLogs({
        current: opPage,
        size: opSize,
        keyword: debouncedOpKeyword || undefined,
        module: opModule || undefined,
        success: opSuccess === "" ? undefined : Number(opSuccess),
        fromDate: opRange.from || undefined,
        toDate: opRange.to || undefined,
      }),
    enabled: canOperations,
    placeholderData: (previous) => previous,
  })

  const loginsQuery = useQuery({
    queryKey: ["logs", "logins", loginPage, loginSize, debouncedLoginKeyword, loginSuccess, loginRange.from, loginRange.to],
    queryFn: () =>
      fetchLoginLogs({
        current: loginPage,
        size: loginSize,
        keyword: debouncedLoginKeyword || undefined,
        success: loginSuccess === "" ? undefined : Number(loginSuccess),
        fromDate: loginRange.from || undefined,
        toDate: loginRange.to || undefined,
      }),
    enabled: canLogins,
    placeholderData: (previous) => previous,
  })

  const operations = operationsQuery.data?.records ?? []
  const logins = loginsQuery.data?.records ?? []

  return (
    <div className="grid gap-5">
      <PageHeader
        title="操作日志"
        actions={
          (canOperations || canLogins) && (
            <>
              <Button
                variant="outline"
                size="sm"
                disabled={exportingKey === "xlsx"}
                onClick={() => void handleExport("xlsx")}
              >
                <Download /> {exportingKey === "xlsx" ? "导出中…" : "导出 XLSX"}
              </Button>
              <Button
                variant="outline"
                size="sm"
                disabled={exportingKey === "csv"}
                onClick={() => void handleExport("csv")}
              >
                <Download /> {exportingKey === "csv" ? "导出中…" : "导出 CSV"}
              </Button>
            </>
          )
        }
      />

      {(tab === "operations" ? operationsQuery.isError : loginsQuery.isError) && (
        <QueryErrorState
          compact
          title={tab === "operations" ? "操作日志加载失败" : "登录日志加载失败"}
          onRetry={() => void (tab === "operations" ? operationsQuery : loginsQuery).refetch()}
        />
      )}

      <Card className="gap-0 py-0">
        <Tabs value={tab} onValueChange={setTab} className="gap-0">
          <div className="flex flex-col gap-3 border-b border-border p-4">
            <TabsList>
              {canOperations && (
                <TabsTrigger value="operations">
                  <FileClock className="size-3.5" /> 操作日志
                </TabsTrigger>
              )}
              {canLogins && (
                <TabsTrigger value="logins">
                  <LogIn className="size-3.5" /> 登录日志
                </TabsTrigger>
              )}
            </TabsList>
          </div>

          {canOperations && (
            <TabsContent value="operations" className="m-0">
              <div className="flex flex-wrap items-center gap-2 border-b border-border p-4">
                <SearchInput
                  value={opKeyword}
                  onChange={(value) => {
                    setOpKeyword(value)
                    setOpPage(1)
                  }}
                  placeholder="搜索用户、模块、动作或路径…"
                  className="w-full sm:w-[260px]"
                />
                <Select
                  value={opModule || "all"}
                  onValueChange={(value) => {
                    setOpModule(value === "all" ? "" : value)
                    setOpPage(1)
                  }}
                >
                  <SelectTrigger className="w-[140px]">
                    <SelectValue placeholder="全部模块" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">全部模块</SelectItem>
                    {Object.keys(logModuleLabels).map((module) => (
                      <SelectItem key={module} value={module}>
                        {module}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Select
                  value={opSuccess}
                  onValueChange={(value) => {
                    setOpSuccess(value === "all" ? "" : value)
                    setOpPage(1)
                  }}
                >
                  <SelectTrigger className="w-[120px]">
                    <SelectValue placeholder="全部结果" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">全部结果</SelectItem>
                    <SelectItem value="1">成功</SelectItem>
                    <SelectItem value="0">失败</SelectItem>
                  </SelectContent>
                </Select>
                <DateRangePicker
                  value={opRange}
                  onChange={(next) => {
                    setOpRange(next)
                    setOpPage(1)
                  }}
                  clearable
                />
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => {
                    setOpKeyword("")
                    setOpModule("")
                    setOpSuccess("")
                    setOpRange({ preset: "all", from: "", to: "" })
                  }}
                >
                  <SearchX /> 清空
                </Button>
              </div>

              {operationsQuery.isLoading ? (
                <SkeletonRows />
              ) : operationsQuery.isError && !operationsQuery.data ? (
                <QueryErrorState title="操作日志加载失败" onRetry={() => void operationsQuery.refetch()} />
              ) : operations.length === 0 ? (
                <EmptyState icon={FileClock} title="没有操作日志" description="新增、修改、删除等写操作会记录在这里。" />
              ) : (
                <>
                  <Table>
                    <TableHeader>
                      <TableRow className="hover:bg-transparent">
                        <TableHead className="pl-4">时间</TableHead>
                        <TableHead>用户</TableHead>
                        <TableHead>模块 / 动作</TableHead>
                        <TableHead>请求</TableHead>
                        <TableHead>结果</TableHead>
                        <TableHead className="text-right">耗时</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {operations.map((log) => (
                        <TableRow
                          key={log.id}
                          className="cursor-pointer"
                          onClick={() => setSelectedOp(log)}
                        >
                          <TableCell className="pl-4 text-[11px] text-muted-foreground">{formatDateTime(log.operTime)}</TableCell>
                          <TableCell>
                            <div className="text-[12px]">{log.username ?? "系统"}</div>
                            <div className="text-[10px] text-muted-foreground">{log.ip ?? "—"}</div>
                          </TableCell>
                          <TableCell>
                            <div className="text-[12px] font-medium">{log.module}</div>
                            <div className="text-[10px] text-muted-foreground">{log.action}</div>
                          </TableCell>
                          <TableCell className="max-w-[300px]">
                            <div className="truncate font-mono text-[10px] text-muted-foreground">
                              <span className="text-foreground">{log.method}</span> {log.path}
                            </div>
                          </TableCell>
                          <TableCell>
                            <Badge variant={log.success === 1 ? "success" : "destructive"}>
                              {log.success === 1 ? "成功" : "失败"}
                            </Badge>
                          </TableCell>
                          <TableCell className="num text-right text-[11px] text-muted-foreground">
                            {log.durationMs} ms
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                  <TablePagination
                    total={operationsQuery.data?.total ?? 0}
                    current={operationsQuery.data?.current ?? opPage}
                    size={operationsQuery.data?.size ?? opSize}
                    pages={operationsQuery.data?.pages ?? 0}
                    onPageChange={setOpPage}
                    onSizeChange={(next) => { setOpSize(next); setOpPage(1) }}
                  />
                </>
              )}
            </TabsContent>
          )}

          {canLogins && (
            <TabsContent value="logins" className="m-0">
              <div className="flex flex-wrap items-center gap-2 border-b border-border p-4">
                <SearchInput
                  value={loginKeyword}
                  onChange={(value) => { setLoginKeyword(value); setLoginPage(1) }}
                  placeholder="搜索账号或 IP…"
                  className="w-full sm:w-[260px]"
                />
                <Select
                  value={loginSuccess}
                  onValueChange={(value) => { setLoginSuccess(value === "all" ? "" : value); setLoginPage(1) }}
                >
                  <SelectTrigger className="w-[120px]">
                    <SelectValue placeholder="全部结果" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">全部结果</SelectItem>
                    <SelectItem value="1">成功</SelectItem>
                    <SelectItem value="0">失败</SelectItem>
                  </SelectContent>
                </Select>
                <DateRangePicker
                  value={loginRange}
                  onChange={(next) => {
                    setLoginRange(next)
                    setLoginPage(1)
                  }}
                  clearable
                />
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => {
                    setLoginKeyword("")
                    setLoginSuccess("")
                    setLoginRange({ preset: "all", from: "", to: "" })
                  }}
                >
                  <SearchX /> 清空
                </Button>
              </div>

              {loginsQuery.isLoading ? (
                <SkeletonRows />
              ) : loginsQuery.isError && !loginsQuery.data ? (
                <QueryErrorState title="登录日志加载失败" onRetry={() => void loginsQuery.refetch()} />
              ) : logins.length === 0 ? (
                <EmptyState icon={LogIn} title="没有登录日志" description="登录成功与失败都会记录，含租户切换。" />
              ) : (
                <>
                  <Table>
                    <TableHeader>
                      <TableRow className="hover:bg-transparent">
                        <TableHead className="pl-4">时间</TableHead>
                        <TableHead>账号</TableHead>
                        <TableHead>方式</TableHead>
                        <TableHead>结果</TableHead>
                        <TableHead>IP</TableHead>
                        <TableHead>消息</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {logins.map((log) => (
                        <TableRow key={log.id} className="cursor-pointer" onClick={() => setSelectedLogin(log)}>
                          <TableCell className="pl-4 text-[11px] text-muted-foreground">{formatDateTime(log.loginTime)}</TableCell>
                          <TableCell>
                            <div className="text-[12px] font-medium">{log.username}</div>
                            <div className="text-[10px] text-muted-foreground">{log.userId ?? "—"}</div>
                          </TableCell>
                          <TableCell>{log.loginType}</TableCell>
                          <TableCell>
                            <Badge variant={log.success === 1 ? "success" : "destructive"}>
                              {log.success === 1 ? "成功" : "失败"}
                            </Badge>
                          </TableCell>
                          <TableCell className="text-[11px] text-muted-foreground">{log.ip ?? "—"}</TableCell>
                          <TableCell className="max-w-[260px] truncate text-[11px] text-muted-foreground">
                            {log.message || "—"}
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                  <TablePagination
                    total={loginsQuery.data?.total ?? 0}
                    current={loginsQuery.data?.current ?? loginPage}
                    size={loginsQuery.data?.size ?? loginSize}
                    pages={loginsQuery.data?.pages ?? 0}
                    onPageChange={setLoginPage}
                    onSizeChange={(next) => { setLoginSize(next); setLoginPage(1) }}
                  />
                </>
              )}
            </TabsContent>
          )}
        </Tabs>
      </Card>

      <Dialog open={Boolean(selectedOp)} onOpenChange={(open) => (!open ? setSelectedOp(null) : undefined)}>
        <DialogContent className="sm:max-w-2xl">
          <DialogHeader>
            <DialogTitle>操作日志详情</DialogTitle>
            <DialogDescription>
              {selectedOp ? `${selectedOp.method} ${selectedOp.path}` : ""}
            </DialogDescription>
          </DialogHeader>
          {selectedOp && (
            <div className="grid gap-3 text-[12px]">
              <div className="grid grid-cols-2 gap-3 rounded-lg border border-border p-3">
                <div>模块：{selectedOp.module}</div>
                <div>动作：{selectedOp.action}</div>
                <div>用户：{selectedOp.username ?? "系统"}</div>
                <div>耗时：{selectedOp.durationMs} ms</div>
                <div>IP：{selectedOp.ip ?? "—"}</div>
                <div>时间：{formatDateTime(selectedOp.operTime)}</div>
              </div>
              <div>
                <div className="mb-1 text-[11px] font-medium text-muted-foreground">请求摘要</div>
                <pre className="max-h-48 overflow-auto rounded-lg bg-muted/40 p-3 font-mono text-[10px] whitespace-pre-wrap">
                  {selectedOp.requestSummary || "—"}
                </pre>
              </div>
              {selectedOp.errorMessage && (
                <div>
                  <div className="mb-1 text-[11px] font-medium text-destructive">失败原因</div>
                  <div className="rounded-lg border border-destructive/20 bg-destructive/[0.04] p-3 text-destructive">
                    {selectedOp.errorMessage}
                  </div>
                </div>
              )}
              <div>
                <div className="mb-1 text-[11px] font-medium text-muted-foreground">User-Agent</div>
                <div className="break-all rounded-lg bg-muted/40 p-3 text-[10px] text-muted-foreground">
                  {selectedOp.userAgent || "—"}
                </div>
              </div>
            </div>
          )}
        </DialogContent>
      </Dialog>

      <Dialog open={Boolean(selectedLogin)} onOpenChange={(open) => (!open ? setSelectedLogin(null) : undefined)}>
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>登录日志详情</DialogTitle>
            <DialogDescription>{selectedLogin?.username}</DialogDescription>
          </DialogHeader>
          {selectedLogin && (
            <div className="grid gap-2 text-[12px]">
              <div>结果：{selectedLogin.success === 1 ? "成功" : "失败"}</div>
              <div>方式：{selectedLogin.loginType}</div>
              <div>IP：{selectedLogin.ip ?? "—"} {selectedLogin.ipLocation ? `（${selectedLogin.ipLocation}）` : ""}</div>
              <div>时间：{formatDateTime(selectedLogin.loginTime)}</div>
              <div>消息：{selectedLogin.message || "—"}</div>
              <div className="break-all text-[10px] text-muted-foreground">{selectedLogin.userAgent || "—"}</div>
            </div>
          )}
        </DialogContent>
      </Dialog>
    </div>
  )
}

function SkeletonRows() {
  return (
    <div className="grid gap-2 p-4">
      {Array.from({ length: 6 }).map((_, index) => (
        <Skeleton key={index} className="h-11 w-full" />
      ))}
    </div>
  )
}
