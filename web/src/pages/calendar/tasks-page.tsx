import { useEffect, useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  Check,
  CheckSquare,
  MoreHorizontal,
  Pencil,
  Plus,
  RotateCcw,
  SearchX,
  Trash2,
  X,
} from "lucide-react"
import { useSearchParams } from "react-router-dom"
import { toast } from "sonner"

import { deleteCalendarItem, fetchCalendarItems, updateCalendarStatus } from "@/api/calendar"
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
import { Skeleton } from "@/components/ui/skeleton"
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
import { PageHeader } from "@/components/shared/page-header"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { SearchInput } from "@/components/shared/search-input"
import { createPresetDateRange, DateRangePicker, type DateRangeValue } from "@/components/shared/date-range-picker"
import { SummaryStrip } from "@/components/shared/summary-strip"
import { CalendarItemDialog } from "@/pages/calendar/calendar-item-dialog"
import { useAuth } from "@/lib/auth"
import { calendarStatusTone, priorityTone } from "@/lib/badges"
import {
  calendarPriorityLabels,
  calendarStatusLabels,
  permissionCodes,
} from "@/lib/constants"
import { formatDateTime } from "@/lib/format"
import type { CalendarItemVO } from "@/types/calendar"

export function TasksPage() {
  const { hasPermission } = useAuth()
  const queryClient = useQueryClient()
  const confirm = useConfirm()
  const [searchParams, setSearchParams] = useSearchParams()
  const [keyword, setKeyword] = useState(() => searchParams.get("q") ?? "")
  const [status, setStatus] = useState("")
  const [dateRange, setDateRange] = useState<DateRangeValue>(() => createPresetDateRange("month"))
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<CalendarItemVO | null>(null)
  const [defaultDate, setDefaultDate] = useState<string | undefined>()

  const canAdd = hasPermission(permissionCodes.calendarAdd)
  const canEdit = hasPermission(permissionCodes.calendarEdit)
  const canDelete = hasPermission(permissionCodes.calendarDelete)

  useEffect(() => {
    if (searchParams.get("new") === "1" && canAdd) {
      setEditing(null)
      setDialogOpen(true)
      setSearchParams({}, { replace: true })
    }
  }, [searchParams, setSearchParams, canAdd])

  useEffect(() => {
    const q = searchParams.get("q")
    if (q !== null) setKeyword(q)
  }, [searchParams])

  const tasksQuery = useQuery({
    queryKey: ["tasks", dateRange.from, dateRange.to],
    queryFn: () =>
      fetchCalendarItems({
        itemType: "TASK",
        startDate: dateRange.from || undefined,
        endDate: dateRange.to || undefined,
      }),
  })

  const tasks = tasksQuery.data ?? []
  const stats = useMemo(
    () => ({
      open: tasks.filter((item) => item.status === "OPEN").length,
      high: tasks.filter((item) => item.priority === "HIGH" && item.status === "OPEN").length,
      done: tasks.filter((item) => item.status === "DONE").length,
      cancelled: tasks.filter((item) => item.status === "CANCELLED").length,
    }),
    [tasks],
  )

  const filtered = useMemo(() => {
    const text = keyword.trim().toLowerCase()
    return tasks
      .filter((item) => (status ? item.status === status : true))
      .filter((item) =>
        text ? `${item.title} ${item.description ?? ""}`.toLowerCase().includes(text) : true,
      )
      .sort((a, b) => a.startTime.localeCompare(b.startTime))
  }, [tasks, status, keyword])

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ["tasks"] })
    void queryClient.invalidateQueries({ queryKey: ["calendar"] })
    void queryClient.invalidateQueries({ queryKey: ["overview"] })
  }

  const statusMutation = useMutation({
    mutationFn: ({ id, next }: { id: string; next: string }) => updateCalendarStatus(id, next as never),
    onSuccess: () => {
      toast.success("任务状态已更新")
      refresh()
    },
  })

  const deleteMutation = useMutation({
    mutationFn: deleteCalendarItem,
    onSuccess: () => {
      toast.success("任务已删除")
      refresh()
    },
  })

  const handleDelete = async (task: CalendarItemVO) => {
    const ok = await confirm({
      title: `删除任务「${task.title}」？`,
      description: "任务会逻辑删除。",
      confirmText: "删除任务",
    })
    if (ok) deleteMutation.mutate(task.id)
  }

  return (
    <div className="grid gap-5">
      <PageHeader
        title="任务"
        actions={
          canAdd ? (
            <Button
              size="sm"
              onClick={() => {
                setEditing(null)
                setDefaultDate(undefined)
                setDialogOpen(true)
              }}
            >
              <Plus /> 新建任务
            </Button>
          ) : undefined
        }
      />

      <SummaryStrip
        items={[
          { label: "待办", value: stats.open, hint: "状态为待办的任务", icon: CheckSquare },
          { label: "高优先级", value: stats.high, hint: "待办中的高优先级", tone: stats.high > 0 ? "danger" : "default" },
          { label: "已完成", value: stats.done, hint: "累计完成", tone: "success" },
          { label: "已取消", value: stats.cancelled, hint: "不再执行的任务" },
        ]}
      />

      {tasksQuery.isError && (
        <QueryErrorState
          compact
          title="任务列表加载失败"
          onRetry={() => void tasksQuery.refetch()}
        />
      )}

      <div className="flex flex-wrap items-center gap-2">
        <SearchInput
          value={keyword}
          onChange={setKeyword}
          placeholder="搜索任务标题或描述…"
          className="w-full sm:w-[300px]"
        />
        <Select value={status || "all"} onValueChange={(value) => setStatus(value === "all" ? "" : value)}>
          <SelectTrigger className="w-[130px]">
            <SelectValue placeholder="全部状态" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部状态</SelectItem>
            {Object.entries(calendarStatusLabels).map(([value, label]) => (
              <SelectItem key={value} value={value}>
                {label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <DateRangePicker value={dateRange} onChange={setDateRange} />
        {(keyword || status || dateRange.from || dateRange.to) && (
          <Button
            variant="ghost"
            size="sm"
            onClick={() => {
              setKeyword("")
              setStatus("")
              setDateRange({ preset: "all", from: "", to: "" })
            }}
          >
            <SearchX /> 清空
          </Button>
        )}
      </div>

      <Card className="gap-0 py-0">
        {tasksQuery.isLoading ? (
          <div className="grid gap-2 p-4">
            {Array.from({ length: 5 }).map((_, index) => (
              <Skeleton key={index} className="h-11 w-full" />
            ))}
          </div>
        ) : tasksQuery.isError && !tasksQuery.data ? (
          <QueryErrorState
            title="任务列表加载失败"
            description="暂时无法读取任务记录，请稍后重试。"
            onRetry={() => void tasksQuery.refetch()}
          />
        ) : filtered.length === 0 ? (
          <EmptyState
            icon={CheckSquare}
            title={tasks.length === 0 ? "还没有任务" : "没有匹配的任务"}
            description={
              tasks.length === 0
                ? "把要记得做的事写成任务，设置优先级和到期时间。"
                : "调整搜索或状态筛选再试试。"
            }
            action={
              canAdd ? (
                <Button
                  size="sm"
                  onClick={() => {
                    setEditing(null)
                    setDefaultDate(undefined)
                    setDialogOpen(true)
                  }}
                >
                  <Plus /> 新建任务
                </Button>
              ) : undefined
            }
          />
        ) : (
          <Table>
            <TableHeader>
              <TableRow className="hover:bg-transparent">
                <TableHead className="w-10 pl-4" />
                <TableHead>任务</TableHead>
                <TableHead>到期时间</TableHead>
                <TableHead>优先级</TableHead>
                <TableHead>状态</TableHead>
                <TableHead className="w-12 pr-4 text-right">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {filtered.map((task) => (
                <TableRow key={task.id}>
                  <TableCell className="pl-4">
                    <button
                      type="button"
                      className={[
                        "flex size-5 items-center justify-center rounded-full border transition",
                        task.status === "DONE"
                          ? "border-emerald-500 bg-emerald-500 text-white"
                          : "border-border text-transparent hover:border-primary",
                      ].join(" ")}
                      onClick={() =>
                        statusMutation.mutate({
                          id: task.id,
                          next: task.status === "DONE" ? "OPEN" : "DONE",
                        })
                      }
                      aria-label={task.status === "DONE" ? "恢复待办" : "标记完成"}
                    >
                      <Check className="size-3" />
                    </button>
                  </TableCell>
                  <TableCell>
                    <button
                      type="button"
                      className="group block max-w-[420px] text-left"
                      onClick={() => {
                        if (!canEdit) return
                        setEditing(task)
                        setDefaultDate(undefined)
                        setDialogOpen(true)
                      }}
                    >
                      <div
                        className={[
                          "truncate text-[13px] font-medium group-hover:text-primary",
                          task.status === "DONE" && "text-muted-foreground line-through",
                        ].join(" ")}
                      >
                        {task.title}
                      </div>
                      {task.description && (
                        <div className="mt-0.5 line-clamp-1 text-[11px] text-muted-foreground">
                          {task.description}
                        </div>
                      )}
                    </button>
                  </TableCell>
                  <TableCell>
                    <div className="text-[12px]">{formatDateTime(task.startTime)}</div>
                    <div className="text-[10px] text-muted-foreground">
                      {task.allDay ? "全天" : `${task.startTime.slice(11, 16)} - ${task.endTime?.slice(11, 16) ?? ""}`}
                    </div>
                  </TableCell>
                  <TableCell>
                    <Badge variant={priorityTone(task.priority)}>{calendarPriorityLabels[task.priority]}</Badge>
                  </TableCell>
                  <TableCell>
                    <Badge variant={calendarStatusTone(task.status)}>{calendarStatusLabels[task.status]}</Badge>
                  </TableCell>
                  <TableCell className="pr-4 text-right">
                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <Button variant="ghost" size="icon-sm" aria-label="任务操作">
                          <MoreHorizontal />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end">
                        {canEdit && (
                          <DropdownMenuItem
                            onSelect={() => {
                              setEditing(task)
                              setDefaultDate(undefined)
                              setDialogOpen(true)
                            }}
                          >
                            <Pencil /> 编辑
                          </DropdownMenuItem>
                        )}
                        {canEdit && task.status === "OPEN" && (
                          <DropdownMenuItem onSelect={() => statusMutation.mutate({ id: task.id, next: "DONE" })}>
                            <Check /> 标记完成
                          </DropdownMenuItem>
                        )}
                        {canEdit && task.status === "DONE" && (
                          <DropdownMenuItem onSelect={() => statusMutation.mutate({ id: task.id, next: "OPEN" })}>
                            <RotateCcw /> 恢复待办
                          </DropdownMenuItem>
                        )}
                        {canEdit && task.status !== "CANCELLED" && (
                          <DropdownMenuItem onSelect={() => statusMutation.mutate({ id: task.id, next: "CANCELLED" })}>
                            <X /> 取消任务
                          </DropdownMenuItem>
                        )}
                        {canDelete && (
                          <>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem variant="destructive" onSelect={() => void handleDelete(task)}>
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

      <CalendarItemDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        item={editing}
        defaultDate={defaultDate}
        defaultType="TASK"
        onSaved={refresh}
      />
    </div>
  )
}
