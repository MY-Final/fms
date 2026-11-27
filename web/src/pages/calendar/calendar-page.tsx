import { useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  CalendarDays,
  Check,
  ChevronLeft,
  ChevronRight,
  Clock3,
  MoreHorizontal,
  Pencil,
  Plus,
  Trash2,
} from "lucide-react"
import { toast } from "sonner"

import { deleteCalendarItem, fetchCalendarItems, updateCalendarStatus } from "@/api/calendar"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Skeleton } from "@/components/ui/skeleton"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { EmptyState } from "@/components/shared/empty-state"
import { PageHeader } from "@/components/shared/page-header"
import { CalendarItemDialog } from "@/pages/calendar/calendar-item-dialog"
import { useAuth } from "@/lib/auth"
import { calendarStatusTone, priorityTone } from "@/lib/badges"
import {
  calendarPriorityLabels,
  calendarStatusLabels,
  calendarTypeLabels,
  permissionCodes,
} from "@/lib/constants"
import { formatTime } from "@/lib/format"
import { cn } from "@/lib/utils"
import type { CalendarItemVO } from "@/types/calendar"

const weekdays = ["一", "二", "三", "四", "五", "六", "日"]

function isoDate(date: Date) {
  const offset = date.getTimezoneOffset() * 60_000
  return new Date(date.getTime() - offset).toISOString().slice(0, 10)
}

function buildGrid(month: Date) {
  const first = new Date(month.getFullYear(), month.getMonth(), 1)
  const offset = (first.getDay() + 6) % 7
  const start = new Date(first)
  start.setDate(first.getDate() - offset)
  return Array.from({ length: 42 }).map((_, index) => {
    const date = new Date(start)
    date.setDate(start.getDate() + index)
    return date
  })
}

export function CalendarPage() {
  const { hasPermission } = useAuth()
  const queryClient = useQueryClient()
  const confirm = useConfirm()
  const today = useMemo(() => new Date(), [])
  const [month, setMonth] = useState(() => new Date(today.getFullYear(), today.getMonth(), 1))
  const [selectedDate, setSelectedDate] = useState(isoDate(today))
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<CalendarItemVO | null>(null)
  const [defaultType, setDefaultType] = useState<"EVENT" | "TASK">("EVENT")

  const canAdd = hasPermission(permissionCodes.calendarAdd)
  const canEdit = hasPermission(permissionCodes.calendarEdit)
  const canDelete = hasPermission(permissionCodes.calendarDelete)

  const range = useMemo(() => {
    const first = new Date(month.getFullYear(), month.getMonth(), 1)
    const last = new Date(month.getFullYear(), month.getMonth() + 1, 0)
    return { start: isoDate(first), end: isoDate(last) }
  }, [month])

  const itemsQuery = useQuery({
    queryKey: ["calendar", range.start, range.end],
    queryFn: () => fetchCalendarItems({ startDate: range.start, endDate: range.end }),
  })

  const items = itemsQuery.data ?? []
  const byDate = useMemo(() => {
    const map = new Map<string, CalendarItemVO[]>()
    for (const item of items) {
      const key = item.startTime.slice(0, 10)
      const list = map.get(key) ?? []
      list.push(item)
      map.set(key, list)
    }
    for (const list of map.values()) {
      list.sort((a, b) => a.startTime.localeCompare(b.startTime))
    }
    return map
  }, [items])

  const grid = useMemo(() => buildGrid(month), [month])
  const selectedItems = byDate.get(selectedDate) ?? []

  const changeMonth = (delta: number) => {
    const next = new Date(month.getFullYear(), month.getMonth() + delta, 1)
    setMonth(next)
    setSelectedDate(isoDate(next))
  }

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ["calendar"] })
    void queryClient.invalidateQueries({ queryKey: ["tasks"] })
    void queryClient.invalidateQueries({ queryKey: ["overview"] })
  }

  const deleteMutation = useMutation({
    mutationFn: deleteCalendarItem,
    onSuccess: () => {
      toast.success("已删除")
      refresh()
    },
  })

  const statusMutation = useMutation({
    mutationFn: ({ id, status }: { id: string; status: string }) =>
      updateCalendarStatus(id, status as never),
    onSuccess: () => {
      toast.success("状态已更新")
      refresh()
    },
  })

  const openCreate = (type: "EVENT" | "TASK", date?: string) => {
    setEditing(null)
    setDefaultType(type)
    if (date) setSelectedDate(date)
    setDialogOpen(true)
  }

  const openEdit = (item: CalendarItemVO) => {
    setEditing(item)
    setDefaultType(item.itemType)
    setDialogOpen(true)
  }

  const handleDelete = async (item: CalendarItemVO) => {
    const ok = await confirm({
      title: `删除「${item.title}」？`,
      description: "日程或任务会逻辑删除。",
      confirmText: "删除",
    })
    if (ok) deleteMutation.mutate(item.id)
  }

  const monthTitle = `${month.getFullYear()} 年 ${month.getMonth() + 1} 月`

  return (
    <div className="grid gap-5">
      <PageHeader
        title="日程"
        actions={
          <>
            {canAdd && (
              <Button
                variant="outline"
                size="sm"
                onClick={() => openCreate("TASK", selectedDate)}
              >
                <Check /> 新建任务
              </Button>
            )}
            {canAdd && (
              <Button size="sm" onClick={() => openCreate("EVENT", selectedDate)}>
                <Plus /> 新建日程
              </Button>
            )}
          </>
        }
      />

      <div className="grid gap-4 xl:grid-cols-[1fr_300px]">
        <Card className="gap-0 py-0">
          <div className="flex flex-wrap items-center justify-between gap-3 border-b border-border p-4">
            <div className="flex items-center gap-1.5">
              <Button
                variant="ghost"
                size="icon-sm"
                onClick={() => changeMonth(-1)}
                aria-label="上个月"
              >
                <ChevronLeft />
              </Button>
              <div className="min-w-[120px] text-center text-[14px] font-semibold">{monthTitle}</div>
              <Button
                variant="ghost"
                size="icon-sm"
                onClick={() => changeMonth(1)}
                aria-label="下个月"
              >
                <ChevronRight />
              </Button>
              <Button
                variant="outline"
                size="sm"
                className="ml-1"
                onClick={() => {
                  setMonth(new Date(today.getFullYear(), today.getMonth(), 1))
                  setSelectedDate(isoDate(today))
                }}
              >
                今天
              </Button>
            </div>
            <div className="flex flex-wrap items-center gap-3 text-[11px] text-muted-foreground">
              <span className="inline-flex items-center gap-1.5">
                <span className="size-2 rounded-full bg-primary" /> 日程
              </span>
              <span className="inline-flex items-center gap-1.5">
                <span className="size-2 rounded-full bg-emerald-500" /> 任务
              </span>
              <span className="inline-flex items-center gap-1.5">
                <span className="size-2 rounded-full bg-muted-foreground/40" /> 已完成
              </span>
            </div>
          </div>

          <div>
            <div className="grid grid-cols-7 border-b border-border bg-muted/25">
              {weekdays.map((day) => (
                <div key={day} className="px-1 py-1.5 text-center text-[10px] font-medium text-muted-foreground sm:px-2">
                  周{day}
                </div>
              ))}
            </div>
            <div className="grid grid-cols-7">
              {grid.map((date) => {
                const key = isoDate(date)
                const inMonth = date.getMonth() === month.getMonth()
                const isToday = key === isoDate(today)
                const isSelected = key === selectedDate
                const dayItems = byDate.get(key) ?? []
                return (
                  <div
                    key={key}
                    role="button"
                    tabIndex={0}
                    onClick={() => setSelectedDate(key)}
                    onDoubleClick={() => canAdd && openCreate("EVENT", key)}
                    onKeyDown={(event) => {
                      if (event.key === "Enter" || event.key === " ") {
                        event.preventDefault()
                        setSelectedDate(key)
                      }
                    }}
                    className={cn(
                      "group relative min-h-[56px] cursor-pointer border-r border-b border-border/70 p-1 text-left align-top transition-colors focus-visible:outline-2 focus-visible:outline-primary sm:min-h-[98px] sm:p-1.5",
                      !inMonth && "bg-muted/20 text-muted-foreground/55",
                      isSelected && "bg-primary/[0.06] ring-1 ring-inset ring-primary/30",
                      "hover:bg-muted/35",
                    )}
                  >
                    <div className="mb-1 flex items-center justify-between">
                      <span
                        className={cn(
                          "flex size-5 items-center justify-center rounded-full text-[11px]",
                          isToday && "bg-primary font-semibold text-primary-foreground",
                        )}
                      >
                        {date.getDate()}
                      </span>
                      {canAdd && (
                        <button
                          type="button"
                          onClick={(event) => {
                            event.stopPropagation()
                            openCreate("EVENT", key)
                          }}
                          aria-label={`在 ${key} 新建日程`}
                          className="hidden size-4 items-center justify-center rounded text-muted-foreground opacity-0 transition hover:bg-muted hover:text-foreground group-hover:opacity-100 sm:flex"
                        >
                          <Plus className="size-3" />
                        </button>
                      )}
                    </div>
                    {dayItems.length > 0 && (
                      <div className="flex flex-wrap gap-0.5 sm:hidden">
                        {dayItems.slice(0, 4).map((item) => (
                          <span
                            key={item.id}
                            className="size-1.5 rounded-full"
                            style={{ background: item.color ?? "var(--primary)" }}
                          />
                        ))}
                      </div>
                    )}
                    <div className="hidden gap-0.5 sm:grid">
                      {dayItems.slice(0, 3).map((item) => (
                        <div
                          key={item.id}
                          className={cn(
                            "truncate rounded px-1 py-0.5 text-[10px] leading-4",
                            item.status === "DONE" && "text-muted-foreground line-through opacity-70",
                          )}
                          style={{
                            background: item.color ? `${item.color}14` : "var(--muted)",
                            color: item.color ?? "var(--foreground)",
                          }}
                        >
                          {item.itemType === "TASK" ? "✓ " : ""}
                          {item.allDay ? "" : formatTime(item.startTime)} {item.title}
                        </div>
                      ))}
                      {dayItems.length > 3 && (
                        <div className="px-1 text-[9px] text-muted-foreground">+{dayItems.length - 3} 更多</div>
                      )}
                    </div>
                  </div>
                )
              })}
            </div>
          </div>
        </Card>

        <Card className="gap-0 py-0">
          <CardHeader className="border-b border-border p-4">
            <CardTitle className="flex items-center justify-between gap-2">
              <span>{selectedDate.slice(5).replace("-", " 月 ")} 日</span>
              <div className="flex items-center gap-1.5">
                <Badge variant="muted">{selectedItems.length} 项</Badge>
                {canAdd && (
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    onClick={() => openCreate("EVENT", selectedDate)}
                    aria-label="在选中日期新建日程"
                  >
                    <Plus className="size-4" />
                  </Button>
                )}
              </div>
            </CardTitle>
          </CardHeader>
          <CardContent className="scrollbar-thin max-h-[560px] overflow-y-auto p-2">
            {itemsQuery.isLoading ? (
              <div className="grid gap-2 p-2">
                {Array.from({ length: 3 }).map((_, index) => (
                  <Skeleton key={index} className="h-16 w-full" />
                ))}
              </div>
            ) : selectedItems.length === 0 ? (
              <EmptyState
                icon={CalendarDays}
                title="当天没有安排"
                description="双击日历格子，或点击右上角新建日程。"
                className="py-10"
                action={
                  canAdd ? (
                    <Button size="sm" variant="outline" onClick={() => openCreate("EVENT", selectedDate)}>
                      <Plus /> 新建
                    </Button>
                  ) : undefined
                }
              />
            ) : (
              <div className="grid gap-1">
                {selectedItems.map((item) => (
                  <div
                    key={item.id}
                    className="group rounded-lg border border-transparent px-2.5 py-2 transition hover:border-border hover:bg-muted/30"
                  >
                    <div className="flex items-start gap-2">
                      <span
                        className="mt-1.5 size-2 shrink-0 rounded-full"
                        style={{ background: item.color ?? "var(--primary)" }}
                      />
                      <div className="min-w-0 flex-1">
                        <div
                          className={cn(
                            "text-[12px] font-medium leading-5",
                            item.status === "DONE" && "text-muted-foreground line-through",
                          )}
                        >
                          {item.title}
                        </div>
                        <div className="mt-0.5 flex flex-wrap items-center gap-1.5 text-[10px] text-muted-foreground">
                          <Clock3 className="size-3" />
                          {item.allDay ? "全天" : `${formatTime(item.startTime)} - ${formatTime(item.endTime)}`}
                          <Badge variant={item.itemType === "TASK" ? "success" : "info"}>
                            {calendarTypeLabels[item.itemType]}
                          </Badge>
                          <Badge variant={priorityTone(item.priority)}>
                            {calendarPriorityLabels[item.priority]}
                          </Badge>
                        </div>
                      </div>
                      <DropdownMenu>
                        <DropdownMenuTrigger asChild>
                          <Button variant="ghost" size="icon-sm" className="opacity-50 group-hover:opacity-100">
                            <MoreHorizontal />
                          </Button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end">
                          {canEdit && (
                            <DropdownMenuItem onSelect={() => openEdit(item)}>
                              <Pencil /> 编辑
                            </DropdownMenuItem>
                          )}
                          {canEdit && item.status !== "DONE" && (
                            <DropdownMenuItem
                              onSelect={() => statusMutation.mutate({ id: item.id, status: "DONE" })}
                            >
                              <Check /> 标记完成
                            </DropdownMenuItem>
                          )}
                          {canEdit && item.status === "DONE" && (
                            <DropdownMenuItem
                              onSelect={() => statusMutation.mutate({ id: item.id, status: "OPEN" })}
                            >
                              恢复待办
                            </DropdownMenuItem>
                          )}
                          {canDelete && (
                            <>
                              <DropdownMenuSeparator />
                              <DropdownMenuItem variant="destructive" onSelect={() => void handleDelete(item)}>
                                <Trash2 /> 删除
                              </DropdownMenuItem>
                            </>
                          )}
                        </DropdownMenuContent>
                      </DropdownMenu>
                    </div>
                    {item.description && (
                      <div className="mt-1 line-clamp-2 pl-4 text-[10px] text-muted-foreground">
                        {item.description}
                      </div>
                    )}
                    <div className="mt-1 pl-4">
                      <Badge variant={calendarStatusTone(item.status)}>{calendarStatusLabels[item.status]}</Badge>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      <CalendarItemDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        item={editing}
        defaultDate={selectedDate}
        defaultType={defaultType}
        onSaved={refresh}
      />
    </div>
  )
}
