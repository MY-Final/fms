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
  MoreHorizontal,
  Pencil,
  Plus,
  Trash2,
} from "lucide-react"
import { toast } from "sonner"

import { deleteCalendarItem, fetchCalendarItems, fetchTimeline, updateCalendarStatus } from "@/api/calendar"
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
import { Switch } from "@/components/ui/switch"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { EmptyState } from "@/components/shared/empty-state"
import { PageHeader } from "@/components/shared/page-header"
import { CalendarItemDialog, type CalendarItemPrefill } from "@/pages/calendar/calendar-item-dialog"
import { useAuth } from "@/lib/auth"
import { calendarStatusTone, priorityTone } from "@/lib/badges"
import {
  calendarPriorityLabels,
  calendarStatusLabels,
  calendarTypeLabels,
  permissionCodes,
  timelineKindLabels,
  timelineModuleColors,
  timelineModuleLabels,
  timelineUpcomingKinds,
} from "@/lib/constants"
import { formatMoney, formatTime } from "@/lib/format"
import { cn } from "@/lib/utils"
import type { CalendarItemVO } from "@/types/calendar"
import type { TimelineEvent, TimelineModule } from "@/types/calendar"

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
  const navigate = useNavigate()
  const today = useMemo(() => new Date(), [])
  const [month, setMonth] = useState(() => new Date(today.getFullYear(), today.getMonth(), 1))
  const [selectedDate, setSelectedDate] = useState(isoDate(today))
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<CalendarItemVO | null>(null)
  const [defaultType, setDefaultType] = useState<"EVENT" | "TASK">("EVENT")
  const [prefill, setPrefill] = useState<CalendarItemPrefill | null>(null)
  const [showEvents, setShowEvents] = useState(true)
  const [activeModules, setActiveModules] = useState<TimelineModule[]>([])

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
    return map
  }, [events])

  const grid = useMemo(() => buildGrid(month), [month])
  const selectedItems = itemsByDate.get(selectedDate) ?? []
  const selectedEvents = eventsByDate.get(selectedDate) ?? []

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

      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-3">
          <label className="flex items-center gap-2 text-[12px] text-muted-foreground">
            <Switch checked={showEvents} onCheckedChange={setShowEvents} />
            业务事件
            {showEvents && (
              <Badge variant="muted">
                {events.length} 条{upcomingCount > 0 && ` · ${upcomingCount} 待关注`}
              </Badge>
            )}
          </label>
          {showLegend && (
            <div className="flex flex-wrap items-center gap-1.5">
              {moduleOptions.map((option) => {
                const active = activeModules.length === 0 || activeModules.includes(option.module)
                return (
                  <button
                    key={option.module}
                    type="button"
                    onClick={() => toggleModule(option.module)}
                    className={cn(
                      "inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-[11px] transition",
                      active
                        ? "border-border bg-card text-foreground"
                        : "border-transparent bg-muted/50 text-muted-foreground line-through",
                    )}
                  >
                    <span
                      className="size-2 rounded-full"
                      style={{ background: timelineModuleColors[option.module] ?? "var(--primary)" }}
                    />
                    {option.label}
                    <span className="text-muted-foreground">{option.count}</span>
                  </button>
                )
              })}
            </div>
          )}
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
                const dayItems = itemsByDate.get(key) ?? []
                const dayEvents = eventsByDate.get(key) ?? []
                const visible = [...dayItems, ...dayEvents].slice(0, 3)
                const hidden = dayItems.length + dayEvents.length - visible.length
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
                    {(dayItems.length > 0 || dayEvents.length > 0) && (
                      <div className="flex flex-wrap gap-0.5 sm:hidden">
                        {dayItems.map((item) => (
                          <span
                            key={item.id}
                            className="size-1.5 rounded-full"
                            style={{ background: item.color ?? "var(--primary)" }}
                          />
                        ))}
                        {dayEvents.map((event) => (
                          <span
                            key={event.sourceId + event.kind}
                            className="size-1.5 rounded-full"
                            style={{ background: timelineModuleColors[event.module] }}
                          />
                        ))}
                      </div>
                    )}
                    <div className="hidden gap-0.5 sm:grid">
                      {visible.map((entry) => {
                        const isItem = "itemType" in entry
                        const color = isItem
                          ? (entry as CalendarItemVO).color ?? undefined
                          : timelineModuleColors[(entry as TimelineEvent).module]
                        const done = isItem && (entry as CalendarItemVO).status === "DONE"
                        const label = isItem
                          ? `${(entry as CalendarItemVO).itemType === "TASK" ? "✓ " : ""}${formatTime(
                              (entry as CalendarItemVO).startTime,
                            )} ${(entry as CalendarItemVO).title}`
                          : (entry as TimelineEvent).title
                        return (
                          <div
                            key={isItem ? (entry as CalendarItemVO).id : `${(entry as TimelineEvent).sourceId}-${(entry as TimelineEvent).kind}`}
                            className={cn(
                              "truncate rounded px-1 py-0.5 text-[10px] leading-4",
                              done && "text-muted-foreground line-through opacity-70",
                            )}
                            style={{
                              background: color ? `${color}14` : "var(--muted)",
                              color: color ?? "var(--foreground)",
                            }}
                            title={label}
                          >
                            {label}
                          </div>
                        )
                      })}
                      {hidden > 0 && (
                        <div className="px-1 text-[9px] text-muted-foreground">+{hidden} 更多</div>
                      )}
                    </div>
                  </div>
                )
              })}
            </div>
          </div>
        </Card>

        <Card className="gap-0 self-start py-0">
          <CardHeader className="border-b border-border p-4">
            <CardTitle className="flex items-center justify-between gap-2">
              <span>{selectedDate.slice(5).replace("-", " 月 ")} 日</span>
              <div className="flex items-center gap-1.5">
                <Badge variant="muted">{selectedItems.length + selectedEvents.length} 项</Badge>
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
            {itemsQuery.isLoading || (showEvents && timelineQuery.isLoading) ? (
              <div className="grid gap-2 p-2">
                {Array.from({ length: 3 }).map((_, index) => (
                  <Skeleton key={index} className="h-16 w-full" />
                ))}
              </div>
            ) : selectedItems.length === 0 && selectedEvents.length === 0 ? (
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
              <div className="grid gap-3">
                {selectedItems.length > 0 && (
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

                {selectedEvents.length > 0 && (
                  <div className="grid gap-1.5">
                    <div className="px-1 text-[10px] font-medium tracking-wide text-muted-foreground">
                      业务事件
                    </div>
                    {selectedEvents.map((event) => (
                      <div
                        key={`${event.sourceId}-${event.kind}`}
                        className="group rounded-lg border border-border/60 px-2.5 py-2 transition hover:bg-muted/30"
                      >
                        <div className="flex items-start gap-2">
                          <span
                            className="mt-1.5 size-2 shrink-0 rounded-full"
                            style={{ background: timelineModuleColors[event.module] }}
                          />
                          <button
                            type="button"
                            className="min-w-0 flex-1 text-left"
                            onClick={() => navigate(event.linkPath)}
                          >
                            <div className="flex items-center gap-1.5">
                              <span className="truncate text-[12px] font-medium leading-5 group-hover:text-primary">
                                {event.title}
                              </span>
                              {timelineUpcomingKinds.has(event.kind) && !event.past && (
                                <Badge variant="warning">待关注</Badge>
                              )}
                            </div>
                            <div className="mt-0.5 flex flex-wrap items-center gap-1.5 text-[10px] text-muted-foreground">
                              <span style={{ color: timelineModuleColors[event.module] }}>
                                {timelineModuleLabels[event.module]}
                              </span>
                              <span>· {timelineKindLabels[event.kind] ?? event.kind}</span>
                              {event.time && <span>· {formatTime(event.time)}</span>}
                              {event.amount != null && (
                                <span className="num">· {formatMoney(event.amount, event.currency ?? "CNY")}</span>
                              )}
                            </div>
                            {event.subtitle && (
                              <div className="mt-0.5 line-clamp-1 text-[10px] text-muted-foreground">
                                {event.subtitle}
                              </div>
                            )}
                          </button>
                          {canAdd && (
                            <DropdownMenu>
                              <DropdownMenuTrigger asChild>
                                <Button variant="ghost" size="icon-sm" className="opacity-50 group-hover:opacity-100">
                                  <MoreHorizontal />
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
                                <DropdownMenuItem onSelect={() => navigate(event.linkPath)}>
                                  查看来源
                                </DropdownMenuItem>
                              </DropdownMenuContent>
                            </DropdownMenu>
                          )}
                        </div>
                      </div>
                    ))}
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
    </div>
  )
}
