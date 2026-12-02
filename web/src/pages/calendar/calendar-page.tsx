import { useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { useNavigate } from "react-router-dom"
import {
  CalendarDays,
  CalendarPlus,
  Check,
  ChevronLeft,
  ChevronRight,
  Clock3,
  ExternalLink,
  MoreHorizontal,
  Pencil,
  Plus,
  RotateCcw,
  Trash2,
} from "lucide-react"
import { toast } from "sonner"

import { deleteCalendarItem, fetchCalendarItems, fetchTimeline, updateCalendarStatus } from "@/api/calendar"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Skeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { EmptyState } from "@/components/shared/empty-state"
import { PageHeader } from "@/components/shared/page-header"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { CalendarItemDialog, type CalendarItemPrefill } from "@/pages/calendar/calendar-item-dialog"
import { useAuth } from "@/lib/auth"
import { priorityTone } from "@/lib/badges"
import {
  calendarPriorityLabels,
  calendarTypeLabels,
  permissionCodes,
  timelineKindLabels,
  timelineModuleColors,
  timelineModuleLabels,
  timelineUpcomingKinds,
} from "@/lib/constants"
import { formatMoney, formatTime } from "@/lib/format"
import { cn } from "@/lib/utils"
import type { CalendarItemVO, TimelineEvent, TimelineModule } from "@/types/calendar"

const weekdays = ["一", "二", "三", "四", "五", "六", "日"]

interface GridPill {
  key: string
  label: string
  color: string
  done?: boolean
  isAggregate?: boolean
}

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

function formatSelectedHeader(dateStr: string) {
  const [y, m, d] = dateStr.split("-").map(Number)
  const date = new Date(y, (m ?? 1) - 1, d ?? 1)
  const weekdayIndex = (date.getDay() + 6) % 7
  return {
    title: `${m} 月 ${d} 日`,
    weekday: `周${weekdays[weekdayIndex]}`,
  }
}

function isPriorityEvent(event: TimelineEvent) {
  return timelineUpcomingKinds.has(event.kind) || event.module === "MEDICAL"
}

/**
 * 构建月历格子内的紧凑展示条目：
 * 1. 个人日程/任务与重要业务事件（待关注、医疗）优先单条展示；
 * 2. 同日同模块的多条高频流水事件（如站点收入、中转充值）聚合为一条摘要，避免刷屏。
 */
function buildDayGridPills(dayItems: CalendarItemVO[], dayEvents: TimelineEvent[]): GridPill[] {
  const pills: GridPill[] = []

  for (const item of dayItems) {
    const timePrefix = !item.allDay && item.startTime ? `${formatTime(item.startTime)} ` : ""
    const taskPrefix = item.itemType === "TASK" ? "✓ " : ""
    pills.push({
      key: `item-${item.id}`,
      label: `${taskPrefix}${timePrefix}${item.title}`,
      color: item.color ?? (item.itemType === "TASK" ? "#10b981" : "var(--primary)"),
      done: item.status === "DONE",
    })
  }

  const priorityEvents: TimelineEvent[] = []
  const routineByModule = new Map<TimelineModule, TimelineEvent[]>()

  for (const event of dayEvents) {
    if (isPriorityEvent(event)) {
      priorityEvents.push(event)
    } else {
      const list = routineByModule.get(event.module) ?? []
      list.push(event)
      routineByModule.set(event.module, list)
    }
  }

  for (const event of priorityEvents) {
    pills.push({
      key: `event-${event.sourceId}-${event.kind}`,
      label: event.title,
      color: timelineModuleColors[event.module] ?? "var(--primary)",
    })
  }

  for (const [module, list] of routineByModule.entries()) {
    const color = timelineModuleColors[module] ?? "var(--primary)"
    if (list.length === 1) {
      const only = list[0]
      pills.push({
        key: `event-${only.sourceId}-${only.kind}`,
        label: only.title,
        color,
      })
    } else {
      pills.push({
        key: `agg-${module}`,
        label: `${timelineModuleLabels[module] ?? module} · ${list.length} 笔`,
        color,
        isAggregate: true,
      })
    }
  }

  return pills
}

export function CalendarPage() {
  const { hasPermission } = useAuth()
  const queryClient = useQueryClient()
  const confirm = useConfirm()
  const navigate = useNavigate()
  const today = useMemo(() => new Date(), [])
  const todayIso = useMemo(() => isoDate(today), [today])
  const [month, setMonth] = useState(() => new Date(today.getFullYear(), today.getMonth(), 1))
  const [selectedDate, setSelectedDate] = useState(todayIso)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<CalendarItemVO | null>(null)
  const [defaultType, setDefaultType] = useState<"EVENT" | "TASK">("EVENT")
  const [prefill, setPrefill] = useState<CalendarItemPrefill | null>(null)
  const [showEvents, setShowEvents] = useState(true)
  const [activeModules, setActiveModules] = useState<TimelineModule[]>([])
  const [selectedEvent, setSelectedEvent] = useState<TimelineEvent | null>(null)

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

  const timelineQuery = useQuery({
    queryKey: ["calendar", "timeline", range.start, range.end],
    queryFn: () => fetchTimeline({ startDate: range.start, endDate: range.end }),
    enabled: showEvents,
  })

  const items = itemsQuery.data ?? []
  const timeline = timelineQuery.data
  const events = useMemo(() => {
    const rows = timeline?.items ?? []
    if (activeModules.length === 0) return rows
    return rows.filter((event) => activeModules.includes(event.module))
  }, [timeline, activeModules])

  const itemsByDate = useMemo(() => {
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

  const eventsByDate = useMemo(() => {
    const map = new Map<string, TimelineEvent[]>()
    for (const event of events) {
      const list = map.get(event.date) ?? []
      list.push(event)
      map.set(event.date, list)
    }
    for (const list of map.values()) {
      // 待关注与重要事件置顶
      list.sort((a, b) => {
        const aUrgent = timelineUpcomingKinds.has(a.kind) && !a.past ? 1 : 0
        const bUrgent = timelineUpcomingKinds.has(b.kind) && !b.past ? 1 : 0
        if (aUrgent !== bUrgent) return bUrgent - aUrgent
        return (isPriorityEvent(b) ? 1 : 0) - (isPriorityEvent(a) ? 1 : 0)
      })
    }
    return map
  }, [events])

  const grid = useMemo(() => buildGrid(month), [month])
  const selectedItems = itemsByDate.get(selectedDate) ?? []
  const selectedEvents = eventsByDate.get(selectedDate) ?? []
  const selectedHeader = useMemo(() => formatSelectedHeader(selectedDate), [selectedDate])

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
    setPrefill(null)
    setDefaultType(type)
    if (date) setSelectedDate(date)
    setDialogOpen(true)
  }

  const openEdit = (item: CalendarItemVO) => {
    setEditing(item)
    setPrefill(null)
    setDefaultType(item.itemType)
    setDialogOpen(true)
  }

  // 一键把业务事件转成日程/任务：标题、日期、颜色预填，保存后就是普通日程条目。
  const convertEvent = (event: TimelineEvent, type: "EVENT" | "TASK") => {
    setEditing(null)
    setPrefill({
      title: event.title,
      description: [timelineKindLabels[event.kind], event.subtitle].filter(Boolean).join(" · "),
      date: event.date,
      itemType: type,
      color: timelineModuleColors[event.module],
    })
    setDefaultType(type)
    setSelectedDate(event.date)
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
  const upcomingCount = events.filter((event) => !event.past && timelineUpcomingKinds.has(event.kind)).length
  const moduleOptions = timeline?.modules ?? []
  const showLegend = showEvents && moduleOptions.length > 0

  const toggleModule = (module: TimelineModule) => {
    setActiveModules((current) =>
      current.includes(module) ? current.filter((item) => item !== module) : [...current, module],
    )
  }

  return (
    <div className="grid gap-5">
      <PageHeader
        title="日程"
        description="日程、任务与各模块的到期、缴费、就诊、充值、收入等事件合并展示。"
        actions={
          <>
            {canAdd && (
              <Button variant="outline" size="sm" onClick={() => openCreate("TASK", selectedDate)}>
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

      {(itemsQuery.isError || (showEvents && timelineQuery.isError)) && (
        <QueryErrorState
          compact
          title={itemsQuery.isError ? "日程加载失败" : "业务事件加载失败"}
          onRetry={() => {
            if (itemsQuery.isError) void itemsQuery.refetch()
            if (showEvents && timelineQuery.isError) void timelineQuery.refetch()
          }}
        />
      )}

      <div className="grid gap-4 xl:grid-cols-[minmax(0,1fr)_360px]">
        <Card className="min-w-0 gap-0 overflow-hidden py-0">
          <div className="border-b border-border">
            <div className="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
              <div className="flex items-center gap-1.5">
                <Button
                  variant="ghost"
                  size="icon-sm"
                  onClick={() => changeMonth(-1)}
                  aria-label="上个月"
                >
                  <ChevronLeft />
                </Button>
                <div className="min-w-[112px] text-center text-[15px] font-semibold tracking-tight tabular-nums">
                  {monthTitle}
                </div>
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
                  className="ml-1.5 h-7 px-2.5 text-[12px]"
                  onClick={() => {
                    setMonth(new Date(today.getFullYear(), today.getMonth(), 1))
                    setSelectedDate(todayIso)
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

            <div className="flex flex-wrap items-center justify-between gap-2 border-t border-border/60 bg-muted/20 px-4 py-2">
              <div className="flex flex-wrap items-center gap-2.5">
                <label className="flex cursor-pointer items-center gap-2 text-[12px] font-medium text-foreground/85">
                  <Switch checked={showEvents} onCheckedChange={setShowEvents} />
                  <span>业务事件</span>
                  {showEvents && (
                    <Badge variant="muted" className="tabular-nums font-normal">
                      {events.length} 条{upcomingCount > 0 && ` · ${upcomingCount} 待关注`}
                    </Badge>
                  )}
                </label>

                {showLegend && (
                  <>
                    <span className="hidden h-3.5 w-px bg-border sm:inline-block" />
                    <div className="flex flex-wrap items-center gap-1.5">
                      {moduleOptions.map((option) => {
                        const isFiltering = activeModules.length > 0
                        const active = !isFiltering || activeModules.includes(option.module)
                        const color = timelineModuleColors[option.module] ?? "var(--primary)"
                        return (
                          <button
                            key={option.module}
                            type="button"
                            onClick={() => toggleModule(option.module)}
                            className={cn(
                              "inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-[11px] transition",
                              active
                                ? "border-border/80 bg-card text-foreground shadow-[0_1px_1px_rgba(0,0,0,0.02)] hover:border-border"
                                : "border-transparent bg-transparent text-muted-foreground/60 line-through hover:bg-muted/60",
                            )}
                          >
                            <span
                              className={cn("size-1.5 rounded-full transition-opacity", !active && "opacity-40")}
                              style={{ background: color }}
                            />
                            <span>{option.label}</span>
                            <span className="tabular-nums text-muted-foreground">{option.count}</span>
                          </button>
                        )
                      })}
                      {activeModules.length > 0 && (
                        <button
                          type="button"
                          onClick={() => setActiveModules([])}
                          className="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] text-muted-foreground transition hover:bg-muted hover:text-foreground"
                        >
                          <RotateCcw className="size-2.5" /> 全部
                        </button>
                      )}
                    </div>
                  </>
                )}
              </div>
            </div>
          </div>

          <div>
            <div className="grid grid-cols-7 border-b border-border bg-muted/30">
              {weekdays.map((day, idx) => (
                <div
                  key={day}
                  className={cn(
                    "px-1 py-2 text-center text-[11px] font-medium text-muted-foreground sm:px-2",
                    idx >= 5 && "text-muted-foreground/75",
                  )}
                >
                  周{day}
                </div>
              ))}
            </div>
            <div className="grid grid-cols-7">
              {grid.map((date, index) => {
                const key = isoDate(date)
                const inMonth = date.getMonth() === month.getMonth()
                const isWeekend = index % 7 >= 5
                const isToday = key === todayIso
                const isSelected = key === selectedDate
                const dayItems = itemsByDate.get(key) ?? []
                const dayEvents = eventsByDate.get(key) ?? []
                const allPills = buildDayGridPills(dayItems, dayEvents)
                const visible = allPills.slice(0, 3)
                const hidden = allPills.length - visible.length
                const totalCount = dayItems.length + dayEvents.length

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
                      "group relative min-h-[60px] cursor-pointer border-r border-b border-border/60 p-1.5 text-left align-top transition-colors focus-visible:z-10 focus-visible:outline-2 focus-visible:outline-primary sm:min-h-[112px] sm:p-2",
                      "[&:nth-child(7n)]:border-r-0 [&:nth-last-child(-n+7)]:border-b-0",
                      isWeekend && inMonth && "bg-muted/[0.18]",
                      !inMonth && "bg-muted/25 text-muted-foreground/45",
                      isSelected && "z-[1] bg-primary/[0.045] ring-1 ring-inset ring-primary/45",
                      !isSelected && "hover:bg-muted/35",
                    )}
                  >
                    <div className="mb-1.5 flex items-center justify-between gap-1">
                      <span
                        className={cn(
                          "inline-flex size-6 items-center justify-center rounded-full text-[11px] font-medium tabular-nums transition-colors",
                          isToday && "bg-primary font-semibold text-primary-foreground shadow-xs",
                          !isToday && isSelected && "bg-primary/12 font-semibold text-primary",
                        )}
                      >
                        {date.getDate()}
                      </span>
                      <div className="flex items-center gap-1">
                        {totalCount > 0 && (
                          <span className="hidden text-[10px] tabular-nums text-muted-foreground/60 group-hover:hidden sm:inline">
                            {totalCount}
                          </span>
                        )}
                        {canAdd && (
                          <button
                            type="button"
                            onClick={(event) => {
                              event.stopPropagation()
                              openCreate("EVENT", key)
                            }}
                            aria-label={`在 ${key} 新建日程`}
                            className="hidden size-5 items-center justify-center rounded-md text-muted-foreground opacity-0 transition hover:bg-muted hover:text-foreground group-hover:opacity-100 sm:flex"
                          >
                            <Plus className="size-3.5" />
                          </button>
                        )}
                      </div>
                    </div>

                    {totalCount > 0 && (
                      <div className="flex flex-wrap gap-0.5 sm:hidden">
                        {dayItems.slice(0, 4).map((item) => (
                          <span
                            key={item.id}
                            className="size-1.5 rounded-full"
                            style={{ background: item.color ?? "var(--primary)" }}
                          />
                        ))}
                        {dayEvents.slice(0, 4).map((event) => (
                          <span
                            key={event.sourceId + event.kind}
                            className="size-1.5 rounded-full"
                            style={{ background: timelineModuleColors[event.module] }}
                          />
                        ))}
                      </div>
                    )}

                    <div className="hidden min-w-0 gap-1 sm:grid">
                      {visible.map((pill) => (
                        <div
                          key={pill.key}
                          className={cn(
                            "flex min-w-0 items-center gap-1.5 rounded-md px-1.5 py-0.5 text-[10.5px] leading-4",
                            pill.isAggregate ? "bg-muted/45" : "bg-muted/65",
                            pill.done && "opacity-55",
                          )}
                          title={pill.label}
                        >
                          <span
                            className="size-1.5 shrink-0 rounded-full"
                            style={{ background: pill.color }}
                          />
                          <span
                            className={cn(
                              "min-w-0 flex-1 truncate font-medium text-foreground/90",
                              pill.isAggregate && "font-normal text-muted-foreground",
                              pill.done && "text-muted-foreground line-through",
                            )}
                          >
                            {pill.label}
                          </span>
                        </div>
                      ))}
                      {hidden > 0 && (
                        <div className="px-1 text-[10px] font-medium text-muted-foreground/80">
                          +{hidden} 更多
                        </div>
                      )}
                    </div>
                  </div>
                )
              })}
            </div>
          </div>
        </Card>

        <Card className="min-w-0 gap-0 self-start overflow-hidden py-0 xl:sticky xl:top-4">
          <CardHeader className="border-b border-border bg-muted/20 px-4 py-3.5">
            <CardTitle className="flex items-center justify-between gap-2">
              <div className="flex items-center gap-2">
                <span className="text-[15px] font-semibold tracking-tight tabular-nums">
                  {selectedHeader.title}
                </span>
                <span className="text-[12px] font-normal text-muted-foreground">
                  {selectedHeader.weekday}
                </span>
                {selectedDate === todayIso && (
                  <Badge variant="info" className="h-5 px-1.5 text-[10px]">
                    今天
                  </Badge>
                )}
              </div>
              <div className="flex items-center gap-1.5">
                <Badge variant="muted" className="tabular-nums">
                  {selectedItems.length + selectedEvents.length} 项
                </Badge>
                {canAdd && (
                  <Button
                    variant="outline"
                    size="icon-sm"
                    className="size-7"
                    onClick={() => openCreate("EVENT", selectedDate)}
                    aria-label="在选中日期新建日程"
                  >
                    <Plus className="size-3.5" />
                  </Button>
                )}
              </div>
            </CardTitle>
          </CardHeader>

          <CardContent className="scrollbar-thin max-h-[620px] overflow-x-hidden overflow-y-auto p-3">
            {itemsQuery.isLoading || (showEvents && timelineQuery.isLoading) ? (
              <div className="grid gap-2">
                {Array.from({ length: 4 }).map((_, index) => (
                  <Skeleton key={index} className="h-14 w-full rounded-lg" />
                ))}
              </div>
            ) : (itemsQuery.isError && !itemsQuery.data) || (showEvents && timelineQuery.isError && !timelineQuery.data) ? (
              <QueryErrorState
                title={itemsQuery.isError && !itemsQuery.data ? "日程加载失败" : "业务事件加载失败"}
                description="暂时无法读取当天安排，请稍后重试。"
                onRetry={() => {
                  if (itemsQuery.isError && !itemsQuery.data) void itemsQuery.refetch()
                  if (showEvents && timelineQuery.isError && !timelineQuery.data) void timelineQuery.refetch()
                }}
              />
            ) : selectedItems.length === 0 && selectedEvents.length === 0 ? (
              <EmptyState
                icon={CalendarDays}
                title="当天没有安排"
                description="双击日历格子，或点击右上角新建日程。"
                className="py-12"
                action={
                  canAdd ? (
                    <Button size="sm" variant="outline" onClick={() => openCreate("EVENT", selectedDate)}>
                      <Plus /> 新建日程
                    </Button>
                  ) : undefined
                }
              />
            ) : (
              <div className="grid min-w-0 gap-4">
                {selectedItems.length > 0 && (
                  <div className="grid min-w-0 gap-2">
                    <div className="flex items-center justify-between px-1 text-[11px] font-medium text-muted-foreground">
                      <span>日程与任务</span>
                      <span className="tabular-nums">{selectedItems.length}</span>
                    </div>
                    <div className="grid min-w-0 gap-1.5">
                      {selectedItems.map((item) => {
                        const done = item.status === "DONE"
                        const color = item.color ?? (item.itemType === "TASK" ? "#10b981" : "var(--primary)")
                        return (
                          <div
                            key={item.id}
                            className={cn(
                              "group rounded-lg border border-border/70 bg-card p-2.5 transition hover:border-border hover:shadow-xs",
                              done && "bg-muted/25 opacity-75",
                            )}
                          >
                            <div className="flex items-start gap-2.5">
                              {canEdit ? (
                                <button
                                  type="button"
                                  onClick={() =>
                                    statusMutation.mutate({
                                      id: item.id,
                                      status: done ? "OPEN" : "DONE",
                                    })
                                  }
                                  aria-label={done ? "恢复待办" : "标记完成"}
                                  className={cn(
                                    "mt-0.5 flex size-4 shrink-0 items-center justify-center rounded-full border transition",
                                    done
                                      ? "border-emerald-500 bg-emerald-500 text-white"
                                      : "border-muted-foreground/40 hover:border-primary",
                                  )}
                                >
                                  {done && <Check className="size-2.5 stroke-[3]" />}
                                </button>
                              ) : (
                                <span
                                  className="mt-1.5 size-2 shrink-0 rounded-full"
                                  style={{ background: color }}
                                />
                              )}

                              <div className="min-w-0 flex-1">
                                <div
                                  className={cn(
                                    "text-[12.5px] font-medium leading-5 text-foreground",
                                    done && "text-muted-foreground line-through",
                                  )}
                                >
                                  {item.title}
                                </div>
                                <div className="mt-1 flex flex-wrap items-center gap-1.5 text-[10.5px] text-muted-foreground">
                                  <span className="inline-flex items-center gap-1 tabular-nums">
                                    <Clock3 className="size-3" />
                                    {item.allDay
                                      ? "全天"
                                      : `${formatTime(item.startTime)}${item.endTime ? ` - ${formatTime(item.endTime)}` : ""}`}
                                  </span>
                                  <Badge variant={item.itemType === "TASK" ? "success" : "info"} className="h-4 px-1.5 text-[10px]">
                                    {calendarTypeLabels[item.itemType]}
                                  </Badge>
                                  {item.priority !== "NORMAL" && (
                                    <Badge variant={priorityTone(item.priority)} className="h-4 px-1.5 text-[10px]">
                                      {calendarPriorityLabels[item.priority]}
                                    </Badge>
                                  )}
                                </div>
                                {item.description && (
                                  <div className="mt-1.5 line-clamp-2 text-[11px] leading-4 text-muted-foreground">
                                    {item.description}
                                  </div>
                                )}
                              </div>

                              <DropdownMenu>
                                <DropdownMenuTrigger asChild>
                                  <Button
                                    variant="ghost"
                                    size="icon-sm"
                                    className="size-6 opacity-50 group-hover:opacity-100"
                                  >
                                    <MoreHorizontal className="size-3.5" />
                                  </Button>
                                </DropdownMenuTrigger>
                                <DropdownMenuContent align="end">
                                  {canEdit && (
                                    <DropdownMenuItem onSelect={() => openEdit(item)}>
                                      <Pencil /> 编辑
                                    </DropdownMenuItem>
                                  )}
                                  {canEdit && !done && (
                                    <DropdownMenuItem
                                      onSelect={() => statusMutation.mutate({ id: item.id, status: "DONE" })}
                                    >
                                      <Check /> 标记完成
                                    </DropdownMenuItem>
                                  )}
                                  {canEdit && done && (
                                    <DropdownMenuItem
                                      onSelect={() => statusMutation.mutate({ id: item.id, status: "OPEN" })}
                                    >
                                      <RotateCcw /> 恢复待办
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
                          </div>
                        )
                      })}
                    </div>
                  </div>
                )}

                {selectedEvents.length > 0 && (
                  <div className="grid min-w-0 gap-2">
                    <div className="flex items-center justify-between px-1 text-[11px] font-medium text-muted-foreground">
                      <span>业务事件</span>
                      <span className="tabular-nums">{selectedEvents.length}</span>
                    </div>
                    <div className="min-w-0 divide-y divide-border/60 overflow-hidden rounded-lg border border-border/70 bg-card">
                      {selectedEvents.map((event) => {
                        const moduleColor = timelineModuleColors[event.module] ?? "var(--primary)"
                        const isUrgent = timelineUpcomingKinds.has(event.kind) && !event.past
                        return (
                          <div
                            key={`${event.sourceId}-${event.kind}`}
                            className={cn(
                              "group flex min-w-0 items-start gap-2.5 px-3 py-2.5 transition-colors first:rounded-t-lg last:rounded-b-lg hover:bg-muted/35",
                              isUrgent && "bg-amber-500/[0.04]",
                            )}
                          >
                            <span
                              className="mt-1.5 size-2 shrink-0 rounded-full"
                              style={{ background: moduleColor }}
                            />
                            <button
                              type="button"
                              className="min-w-0 flex-1 text-left"
                              onClick={() => setSelectedEvent(event)}
                            >
                              <div className="flex min-w-0 items-baseline justify-between gap-2">
                                <span
                                  className="min-w-0 flex-1 truncate text-[12.5px] font-medium leading-5 text-foreground group-hover:text-primary"
                                  title={event.title}
                                >
                                  {event.title}
                                </span>
                                {event.amount != null && (
                                  <span className="shrink-0 text-[12px] font-semibold tabular-nums text-foreground">
                                    {formatMoney(event.amount, event.currency ?? "CNY")}
                                  </span>
                                )}
                              </div>
                              <div className="mt-0.5 flex flex-wrap items-center gap-1.5 text-[10.5px] text-muted-foreground">
                                <span className="font-medium" style={{ color: moduleColor }}>
                                  {timelineModuleLabels[event.module]}
                                </span>
                                <span>· {timelineKindLabels[event.kind] ?? event.kind}</span>
                                {event.time && <span className="tabular-nums">· {formatTime(event.time)}</span>}
                                {isUrgent && (
                                  <Badge variant="warning" className="h-4 px-1.5 text-[10px]">
                                    待关注
                                  </Badge>
                                )}
                              </div>
                              {event.subtitle && (
                                <div className="mt-0.5 line-clamp-1 text-[11px] text-muted-foreground">
                                  {event.subtitle}
                                </div>
                              )}
                            </button>
                            {canAdd && (
                              <DropdownMenu>
                                <DropdownMenuTrigger asChild>
                                  <Button
                                    variant="ghost"
                                    size="icon-sm"
                                    className="size-6 shrink-0 opacity-45 group-hover:opacity-100"
                                  >
                                    <MoreHorizontal className="size-3.5" />
                                  </Button>
                                </DropdownMenuTrigger>
                                <DropdownMenuContent align="end">
                                  <DropdownMenuItem onSelect={() => convertEvent(event, "TASK")}>
                                    <CalendarPlus /> 转为任务
                                  </DropdownMenuItem>
                                  <DropdownMenuItem onSelect={() => convertEvent(event, "EVENT")}>
                                    <CalendarPlus /> 转为日程
                                  </DropdownMenuItem>
                                  <DropdownMenuSeparator />
                                  <DropdownMenuItem
                                    onSelect={() =>
                                      navigate(event.linkPath, {
                                        state: { from: { label: "日程", to: "/calendar" } },
                                      })
                                    }
                                  >
                                    查看来源
                                  </DropdownMenuItem>
                                </DropdownMenuContent>
                              </DropdownMenu>
                            )}
                          </div>
                        )
                      })}
                    </div>
                  </div>
                )}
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
        prefill={prefill}
        onSaved={refresh}
      />

      <Dialog open={Boolean(selectedEvent)} onOpenChange={(open) => !open && setSelectedEvent(null)}>
        <DialogContent className="sm:max-w-md">
          {selectedEvent && (() => {
            const moduleColor = timelineModuleColors[selectedEvent.module] ?? "var(--primary)"
            const isUrgent = timelineUpcomingKinds.has(selectedEvent.kind) && !selectedEvent.past
            return (
              <>
                <DialogHeader>
                  <div className="flex items-center gap-2 text-[12px] text-muted-foreground">
                    <span className="size-2 rounded-full" style={{ background: moduleColor }} />
                    <span className="font-medium" style={{ color: moduleColor }}>
                      {timelineModuleLabels[selectedEvent.module] ?? selectedEvent.module}
                    </span>
                    <span>· {timelineKindLabels[selectedEvent.kind] ?? selectedEvent.kind}</span>
                    {isUrgent && (
                      <Badge variant="warning" className="h-4 px-1.5 text-[10px]">
                        待关注
                      </Badge>
                    )}
                  </div>
                  <DialogTitle className="pt-1 text-base leading-6">{selectedEvent.title}</DialogTitle>
                  <DialogDescription className="tabular-nums">
                    {selectedEvent.date}
                    {selectedEvent.time ? ` ${formatTime(selectedEvent.time)}` : ""}
                  </DialogDescription>
                </DialogHeader>

                <div className="grid gap-3 rounded-lg border border-border/70 bg-muted/25 p-3.5 text-[13px]">
                  {selectedEvent.amount != null && (
                    <div className="flex items-center justify-between gap-4">
                      <span className="text-muted-foreground">金额</span>
                      <span className="font-semibold tabular-nums">
                        {formatMoney(selectedEvent.amount, selectedEvent.currency ?? "CNY")}
                      </span>
                    </div>
                  )}
                  <div className="flex items-start justify-between gap-4">
                    <span className="shrink-0 text-muted-foreground">详情</span>
                    <span className="text-right text-foreground">
                      {selectedEvent.subtitle || "暂无补充说明"}
                    </span>
                  </div>
                </div>

                <DialogFooter className="gap-2 sm:justify-between">
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => {
                      const path = selectedEvent.linkPath
                      setSelectedEvent(null)
                      navigate(path, { state: { from: { label: "日程", to: "/calendar" } } })
                    }}
                  >
                    <ExternalLink className="size-3.5" /> 前往来源页面
                  </Button>
                  <div className="flex items-center gap-2">
                    {canAdd && (
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={() => {
                          const target = selectedEvent
                          setSelectedEvent(null)
                          convertEvent(target, "TASK")
                        }}
                      >
                        <CalendarPlus className="size-3.5" /> 转为任务
                      </Button>
                    )}
                    <Button size="sm" onClick={() => setSelectedEvent(null)}>
                      关闭
                    </Button>
                  </div>
                </DialogFooter>
              </>
            )
          })()}
        </DialogContent>
      </Dialog>
    </div>
  )
}
