import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { FileClock, LogIn, SearchX } from "lucide-react"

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
import { SearchInput } from "@/components/shared/search-input"
import { DatePicker } from "@/components/shared/date-picker"
import { TablePagination } from "@/components/shared/table-pagination"
import { useAuth } from "@/lib/auth"
import { logModuleLabels, permissionCodes } from "@/lib/constants"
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
  const [opFrom, setOpFrom] = useState("")
  const [opTo, setOpTo] = useState("")
  const [opPage, setOpPage] = useState(1)
  const [opSize, setOpSize] = useState(20)
  const [selectedOp, setSelectedOp] = useState<OperationLogVO | null>(null)

  const [loginKeyword, setLoginKeyword] = useState("")
  const debouncedLoginKeyword = useDebouncedValue(loginKeyword, 300)
  const [loginSuccess, setLoginSuccess] = useState("")
  const [loginFrom, setLoginFrom] = useState("")
  const [loginTo, setLoginTo] = useState("")
  const [loginPage, setLoginPage] = useState(1)
  const [loginSize, setLoginSize] = useState(20)
  const [selectedLogin, setSelectedLogin] = useState<LoginLogVO | null>(null)

  const canOperations = hasPermission(permissionCodes.logOperation)
  const canLogins = hasPermission(permissionCodes.logLogin)

  const operationsQuery = useQuery({
    queryKey: ["logs", "operations", opPage, opSize, debouncedOpKeyword, opModule, opSuccess, opFrom, opTo],
    queryFn: () =>
      fetchOperationLogs({
        current: opPage,
        size: opSize,
        keyword: debouncedOpKeyword || undefined,
        module: opModule || undefined,
        success: opSuccess === "" ? undefined : Number(opSuccess),
        fromDate: opFrom || undefined,
        toDate: opTo || undefined,
      }),
    enabled: canOperations,
    placeholderData: (previous) => previous,
  })

  const loginsQuery = useQuery({
    queryKey: ["logs", "logins", loginPage, loginSize, debouncedLoginKeyword, loginSuccess, loginFrom, loginTo],
    queryFn: () =>
      fetchLoginLogs({
        current: loginPage,
        size: loginSize,
        keyword: debouncedLoginKeyword || undefined,
        success: loginSuccess === "" ? undefined : Number(loginSuccess),
        fromDate: loginFrom || undefined,
        toDate: loginTo || undefined,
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
      />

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
                <DatePicker
                  value={opFrom}
                  onChange={(value) => { setOpFrom(value); setOpPage(1) }}
                  className="w-[140px]"
                  title="开始日期"
                />
                <span className="text-[11px] text-muted-foreground">至</span>
                <DatePicker
                  value={opTo}
                  onChange={(value) => { setOpTo(value); setOpPage(1) }}
                  className="w-[140px]"
                  title="结束日期"
                />
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => {
                    setOpKeyword("")
                    setOpModule("")
                    setOpSuccess("")
                    setOpFrom("")
                    setOpTo("")
                  }}
                >
                  <SearchX /> 清空
                </Button>
              </div>

              {operationsQuery.isLoading ? (
                <SkeletonRows />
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
                <DatePicker
                  value={loginFrom}
                  onChange={(value) => { setLoginFrom(value); setLoginPage(1) }}
                  className="w-[140px]"
                  title="开始日期"
                />
                <span className="text-[11px] text-muted-foreground">至</span>
                <DatePicker
                  value={loginTo}
                  onChange={(value) => { setLoginTo(value); setLoginPage(1) }}
                  className="w-[140px]"
                  title="结束日期"
                />
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => {
                    setLoginKeyword("")
                    setLoginSuccess("")
                    setLoginFrom("")
                    setLoginTo("")
                  }}
                >
                  <SearchX /> 清空
                </Button>
              </div>

              {loginsQuery.isLoading ? (
                <SkeletonRows />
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
