import { useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  Bell,
  BellPlus,
  CheckCheck,
  Clock,
  Inbox,
  Pencil,
  Trash2,
} from "lucide-react"
import { useNavigate, useSearchParams } from "react-router-dom"
import { toast } from "sonner"

import {
  createReminder,
  deleteInboxItem,
  deleteReminder,
  fetchInbox,
  fetchInboxUnreadCount,
  fetchReminders,
  markAllInboxRead,
  markInboxRead,
  toggleReminder,
  updateReminder,
} from "@/api/notification"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { DatePicker, DateTimePicker } from "@/components/shared/date-picker"
import { createPresetDateRange, DateRangePicker, type DateRangeValue } from "@/components/shared/date-range-picker"
import { EmptyState } from "@/components/shared/empty-state"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { Field, FormGrid } from "@/components/shared/form"
import { PageHeader } from "@/components/shared/page-header"
import { SearchInput } from "@/components/shared/search-input"
import { SummaryStrip } from "@/components/shared/summary-strip"
import { TablePagination } from "@/components/shared/table-pagination"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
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
import { Switch } from "@/components/ui/switch"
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
import { Textarea } from "@/components/ui/textarea"
import { useAuth } from "@/lib/auth"
import { permissionCodes } from "@/lib/constants"
import { formatDateTime } from "@/lib/format"
import type {
  InboxItemVO,
  ReminderNotifyScope,
  ReminderPayload,
  ReminderRepeatType,
  ReminderVO,
} from "@/types/notification"

export function resolveNotificationTarget(item: InboxItemVO): string | null {
  switch (item.bizType) {
    case "ASSET":
      return item.bizId ? `/assets?detail=${item.bizId}` : "/assets"
    case "SUBSCRIPTION":
      return "/subscriptions"
    case "BILL":
      return "/bills"
    case "OPERATING_COST":
      return "/relay/costs"
    case "MEDICAL_VISIT":
      return "/medical/visits"
    case "REMINDER":
      return "/notifications?tab=reminders"
    default:
      return null
  }
}

const repeatLabels: Record<ReminderRepeatType, string> = {
  NONE: "仅一次",
  DAILY: "每天",
  WEEKLY: "每周",
  MONTHLY: "每月",
  YEARLY: "每年",
}

const scopeLabels: Record<ReminderNotifyScope, string> = {
  SELF: "仅自己",
  TENANT: "全空间成员",
}

const eventTypeOptions = [
  { value: "ALL", label: "全部类型" },
  { value: "ASSET_EXPIRING", label: "资产到期" },
  { value: "SUBSCRIPTION_EXPIRING", label: "订阅到期" },
  { value: "BILL_DUE", label: "账单缴费" },
  { value: "OPERATING_COST_EXPIRING", label: "运营成本到期" },
  { value: "MEDICAL_FOLLOW_UP", label: "复诊提醒" },
  { value: "CUSTOM_REMINDER", label: "自定义提醒" },
]

function toPickerValue(apiTime: string | null | undefined): string {
  if (!apiTime) return ""
  const trimmed = apiTime.trim().replace(" ", "T")
  return trimmed.slice(0, 16)
}

function toApiDateTime(pickerVal: string): string {
  const trimmed = pickerVal.trim()
  if (!trimmed) return ""
  const normalized = trimmed.replace("T", " ")
  return normalized.length === 16 ? `${normalized}:00` : normalized
}

export function NotificationsPage() {
  const { hasPermission } = useAuth()
  const confirm = useConfirm()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [searchParams, setSearchParams] = useSearchParams()

  const activeTab = searchParams.get("tab") === "reminders" ? "reminders" : "inbox"
  const canInboxEdit = hasPermission(permissionCodes.inboxEdit)
  const canReminderQuery = hasPermission(permissionCodes.reminderQuery)
  const canReminderAdd = hasPermission(permissionCodes.reminderAdd)
  const canReminderEdit = hasPermission(permissionCodes.reminderEdit)
  const canReminderDelete = hasPermission(permissionCodes.reminderDelete)
  const canReminderTenant = hasPermission(permissionCodes.reminderTenant)

  const [inboxStatus, setInboxStatus] = useState<"all" | "unread">("all")
  const [inboxEventType, setInboxEventType] = useState<string>("ALL")
  const [inboxKeyword, setInboxKeyword] = useState("")
  const [inboxRange, setInboxRange] = useState<DateRangeValue>(() => createPresetDateRange("month"))
  const [inboxPage, setInboxPage] = useState(1)
  const [inboxSize, setInboxSize] = useState(15)

  const [remKeyword, setRemKeyword] = useState("")
  const [remPage, setRemPage] = useState(1)
  const [remSize, setRemSize] = useState(15)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<ReminderVO | null>(null)

  const unreadQuery = useQuery({
    queryKey: ["inbox-unread"],
    queryFn: fetchInboxUnreadCount,
  })

  const inboxQuery = useQuery({
    queryKey: ["inbox", inboxStatus, inboxEventType, inboxKeyword, inboxRange.from, inboxRange.to, inboxPage, inboxSize],
    queryFn: () =>
      fetchInbox({
        current: inboxPage,
        size: inboxSize,
        status: inboxStatus,
        keyword: inboxKeyword || undefined,
        eventType: inboxEventType === "ALL" ? undefined : inboxEventType,
        fromDate: inboxRange.from || undefined,
        toDate: inboxRange.to || undefined,
      }),
    refetchInterval: 30_000,
  })

  const remindersQuery = useQuery({
    queryKey: ["reminders", remKeyword, remPage, remSize],
    queryFn: () =>
      fetchReminders({
        current: remPage,
        size: remSize,
        keyword: remKeyword || undefined,
      }),
    enabled: canReminderQuery,
    refetchInterval: 30_000,
  })

  const invalidateAll = () => {
    void queryClient.invalidateQueries({ queryKey: ["inbox"] })
    void queryClient.invalidateQueries({ queryKey: ["inbox-unread"] })
    void queryClient.invalidateQueries({ queryKey: ["reminders"] })
  }

  const readMutation = useMutation({
    mutationFn: markInboxRead,
    onSuccess: invalidateAll,
  })

  const readAllMutation = useMutation({
    mutationFn: markAllInboxRead,
    onSuccess: () => {
      toast.success("已全部标记为已读")
      invalidateAll()
    },
  })

  const deleteInboxMutation = useMutation({
    mutationFn: deleteInboxItem,
    onSuccess: () => {
      toast.success("通知已删除")
      invalidateAll()
    },
  })

  const toggleRemMutation = useMutation({
    mutationFn: ({ id, enabled }: { id: string; enabled: boolean }) => toggleReminder(id, enabled),
    onSuccess: invalidateAll,
  })

  const deleteRemMutation = useMutation({
    mutationFn: deleteReminder,
    onSuccess: () => {
      toast.success("提醒已删除")
      invalidateAll()
    },
  })

  const handleOpenInboxItem = async (item: InboxItemVO) => {
    if (!item.read && canInboxEdit) {
      try {
        await readMutation.mutateAsync(item.id)
      } catch {
        // 标记已读失败也允许继续打开业务记录
      }
    }
    const target = resolveNotificationTarget(item)
    if (target) {
      navigate(target)
    }
  }

  const handleDeleteInbox = async (item: InboxItemVO) => {
    const ok = await confirm({
      title: "删除通知",
      description: `确认删除「${item.title}」吗？`,
      destructive: true,
      confirmText: "删除",
    })
    if (!ok) return
    deleteInboxMutation.mutate(item.id)
  }

  const handleDeleteReminder = async (item: ReminderVO) => {
    const ok = await confirm({
      title: "删除自定义提醒",
      description: `确认删除提醒「${item.title}」吗？`,
      destructive: true,
      confirmText: "删除",
    })
    if (!ok) return
    deleteRemMutation.mutate(item.id)
  }

  const unreadCount = unreadQuery.data?.count ?? 0
  const inboxTotal = inboxQuery.data?.total ?? 0
  const remindersTotal = remindersQuery.data?.total ?? 0
  const activeRemindersCount = (remindersQuery.data?.records ?? []).filter((r) => r.enabled).length

  return (
    <div className="grid gap-5">
      <PageHeader
        title="通知与提醒"
        description="查看到期预警、复诊提醒及自定义定时提醒。"
        actions={
          canReminderAdd && (
            <Button
              onClick={() => {
                setEditing(null)
                setDialogOpen(true)
              }}
            >
              <BellPlus /> 新建提醒
            </Button>
          )
        }
      />

      <SummaryStrip
        loading={
          unreadQuery.isLoading ||
          (activeTab === "inbox" && inboxQuery.isLoading) ||
          (activeTab === "reminders" && remindersQuery.isLoading)
        }
        items={[
          {
            label: "未读通知",
            value: `${unreadCount} 条`,
            hint: `当前列表共 ${inboxTotal} 条`,
            icon: Bell,
            tone: unreadCount > 0 ? "warning" : "default",
          },
          {
            label: "自定义提醒",
            value: `${remindersTotal} 条`,
            hint: `启用中 ${activeRemindersCount} 条`,
            icon: Clock,
          },
        ]}
      />

      {unreadQuery.isError && (
        <QueryErrorState
          compact
          title="未读通知数量加载失败"
          onRetry={() => void unreadQuery.refetch()}
        />
      )}

      <Tabs
        value={activeTab}
        onValueChange={(value) => {
          setSearchParams((prev) => {
            const next = new URLSearchParams(prev)
            if (value === "reminders") next.set("tab", "reminders")
            else next.delete("tab")
            return next
          })
        }}
      >
        <TabsList>
          <TabsTrigger value="inbox">
            <Inbox className="size-3.5" /> 站内收件箱
            {unreadCount > 0 && (
              <Badge variant="warning" className="ml-1 px-1.5 py-0 text-[10px]">
                {unreadCount > 99 ? "99+" : unreadCount}
              </Badge>
            )}
          </TabsTrigger>
          {canReminderQuery && (
            <TabsTrigger value="reminders">
              <Clock className="size-3.5" /> 自定义提醒
            </TabsTrigger>
          )}
        </TabsList>

        <TabsContent value="inbox">
          <Card>
            <CardContent className="grid gap-4 pt-5">
              <div className="flex flex-wrap items-center gap-2">
                <div className="flex rounded-md border border-border bg-muted/30 p-0.5">
                  <Button
                    type="button"
                    size="sm"
                    variant={inboxStatus === "all" ? "secondary" : "ghost"}
                    className="h-7 px-3 text-[12px]"
                    onClick={() => {
                      setInboxStatus("all")
                      setInboxPage(1)
                    }}
                  >
                    全部
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    variant={inboxStatus === "unread" ? "secondary" : "ghost"}
                    className="h-7 px-3 text-[12px]"
                    onClick={() => {
                      setInboxStatus("unread")
                      setInboxPage(1)
                    }}
                  >
                    仅未读
                  </Button>
                </div>

                <Select
                  value={inboxEventType}
                  onValueChange={(value) => {
                    setInboxEventType(value)
                    setInboxPage(1)
                  }}
                >
                  <SelectTrigger className="h-9 w-[160px]">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {eventTypeOptions.map((opt) => (
                      <SelectItem key={opt.value} value={opt.value}>
                        {opt.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>

                <SearchInput
                  value={inboxKeyword}
                  onChange={(val) => {
                    setInboxKeyword(val)
                    setInboxPage(1)
                  }}
                  placeholder="搜索标题或内容…"
                  className="w-full sm:w-[240px]"
                />
                <DateRangePicker
                  value={inboxRange}
                  onChange={(next) => {
                    setInboxRange(next)
                    setInboxPage(1)
                  }}
                />

                {canInboxEdit && unreadCount > 0 && (
                  <Button
                    variant="outline"
                    size="sm"
                    className="ml-auto"
                    disabled={readAllMutation.isPending}
                    onClick={() => readAllMutation.mutate()}
                  >
                    <CheckCheck className="size-3.5" /> 全部已读
                  </Button>
                )}
              </div>

              {inboxQuery.isLoading ? (
                <div className="grid gap-2 py-2">
                  {Array.from({ length: 4 }).map((_, index) => (
                    <Skeleton key={index} className="h-16 w-full" />
                  ))}
                </div>
              ) : inboxQuery.isError ? (
                <QueryErrorState
                  title="站内通知加载失败"
                  description="暂时无法读取通知列表，请稍后重试。"
                  onRetry={() => void inboxQuery.refetch()}
                />
              ) : (inboxQuery.data?.records.length ?? 0) === 0 ? (
                <EmptyState
                  icon={Inbox}
                  title={inboxStatus === "unread" ? "暂无未读通知" : "暂无站内通知"}
                  description="系统每日 09:00 会自动检查即将到期的资产、订阅、账单、运营成本与复诊安排。"
                />
              ) : (
                <div className="divide-y divide-border rounded-lg border border-border">
                  {inboxQuery.data?.records.map((item) => {
                    const target = resolveNotificationTarget(item)
                    return (
                      <div
                        key={item.id}
                        className="flex items-start gap-3 px-4 py-3 transition-colors hover:bg-muted/30"
                      >
                        <span
                          className={`mt-2 size-2 shrink-0 rounded-full ${
                            item.read ? "bg-transparent" : "bg-primary"
                          }`}
                        />
                        <div
                          className={`min-w-0 flex-1 ${target ? "cursor-pointer" : ""}`}
                          onClick={() => void handleOpenInboxItem(item)}
                        >
                          <div className="flex flex-wrap items-center gap-2">
                            <Badge variant={item.read ? "muted" : "default"}>{item.eventLabel}</Badge>
                            <span
                              className={`text-[13px] ${
                                item.read ? "font-normal text-foreground/80" : "font-semibold text-foreground"
                              }`}
                            >
                              {item.title}
                            </span>
                            <span className="ml-auto text-[11px] text-muted-foreground">
                              {formatDateTime(item.createTime)}
                            </span>
                          </div>
                          <p className="mt-1 line-clamp-2 text-[12px] text-muted-foreground">
                            {item.content}
                          </p>
                        </div>
                        {canInboxEdit && (
                          <div className="flex shrink-0 items-center gap-1">
                            {!item.read && (
                              <Button
                                type="button"
                                variant="ghost"
                                size="icon-sm"
                                title="标记已读"
                                onClick={() => readMutation.mutate(item.id)}
                              >
                                <CheckCheck className="size-3.5" />
                              </Button>
                            )}
                            <Button
                              type="button"
                              variant="ghost"
                              size="icon-sm"
                              title="删除"
                              onClick={() => void handleDeleteInbox(item)}
                            >
                              <Trash2 className="size-3.5 text-destructive" />
                            </Button>
                          </div>
                        )}
                      </div>
                    )
                  })}
                </div>
              )}

              {inboxTotal > 0 && (
                <TablePagination
                  total={inboxTotal}
                  current={inboxQuery.data?.current ?? inboxPage}
                  size={inboxQuery.data?.size ?? inboxSize}
                  pages={inboxQuery.data?.pages ?? 1}
                  onPageChange={setInboxPage}
                  onSizeChange={(s) => {
                    setInboxSize(s)
                    setInboxPage(1)
                  }}
                />
              )}
            </CardContent>
          </Card>
        </TabsContent>

        {canReminderQuery && (
          <TabsContent value="reminders">
            <Card>
              <CardContent className="grid gap-4 pt-5">
                <div className="flex flex-wrap items-center gap-2">
                  <SearchInput
                    value={remKeyword}
                    onChange={(val) => {
                      setRemKeyword(val)
                      setRemPage(1)
                    }}
                    placeholder="搜索提醒标题或内容…"
                    className="w-full sm:w-[260px]"
                  />
                </div>

                {remindersQuery.isLoading ? (
                  <div className="grid gap-2 py-2">
                    {Array.from({ length: 4 }).map((_, index) => (
                      <Skeleton key={index} className="h-12 w-full" />
                    ))}
                  </div>
                ) : remindersQuery.isError ? (
                  <QueryErrorState
                    title="自定义提醒加载失败"
                    description="暂时无法读取提醒规则，请稍后重试。"
                    onRetry={() => void remindersQuery.refetch()}
                  />
                ) : (remindersQuery.data?.records.length ?? 0) === 0 ? (
                  <EmptyState
                    icon={Clock}
                    title="暂无自定义提醒"
                    description="支持一次性或按天/周/月/年循环触发，到时自动写入站内通知并推送到已开启的外部渠道。"
                  />
                ) : (
                  <div className="overflow-x-auto rounded-lg border border-border">
                    <Table>
                      <TableHeader>
                        <TableRow>
                          <TableHead>标题</TableHead>
                          <TableHead>下次触发</TableHead>
                          <TableHead>重复规则</TableHead>
                          <TableHead>通知范围</TableHead>
                          <TableHead>启用</TableHead>
                          <TableHead className="text-right">操作</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {remindersQuery.data?.records.map((item) => (
                          <TableRow key={item.id}>
                            <TableCell>
                              <div className="font-medium text-foreground">{item.title}</div>
                              {item.content && (
                                <div className="mt-0.5 line-clamp-1 text-[11px] text-muted-foreground">
                                  {item.content}
                                </div>
                              )}
                            </TableCell>
                            <TableCell className="whitespace-nowrap text-[12px]">
                              {formatDateTime(item.nextFireAt)}
                              {item.repeatUntil && (
                                <div className="text-[10px] text-muted-foreground">
                                  截止 {item.repeatUntil}
                                </div>
                              )}
                            </TableCell>
                            <TableCell>
                              <Badge variant="muted">{repeatLabels[item.repeatType]}</Badge>
                            </TableCell>
                            <TableCell>
                              <Badge variant={item.notifyScope === "TENANT" ? "default" : "muted"}>
                                {scopeLabels[item.notifyScope]}
                              </Badge>
                            </TableCell>
                            <TableCell>
                              <Switch
                                checked={item.enabled}
                                disabled={!canReminderEdit}
                                onCheckedChange={(checked) =>
                                  toggleRemMutation.mutate({ id: item.id, enabled: checked })
                                }
                              />
                            </TableCell>
                            <TableCell className="text-right">
                              <div className="flex justify-end gap-1">
                                {canReminderEdit && (
                                  <Button
                                    type="button"
                                    variant="ghost"
                                    size="icon-sm"
                                    onClick={() => {
                                      setEditing(item)
                                      setDialogOpen(true)
                                    }}
                                  >
                                    <Pencil className="size-3.5" />
                                  </Button>
                                )}
                                {canReminderDelete && (
                                  <Button
                                    type="button"
                                    variant="ghost"
                                    size="icon-sm"
                                    onClick={() => void handleDeleteReminder(item)}
                                  >
                                    <Trash2 className="size-3.5 text-destructive" />
                                  </Button>
                                )}
                              </div>
                            </TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  </div>
                )}

                {remindersTotal > 0 && (
                  <TablePagination
                    total={remindersTotal}
                    current={remindersQuery.data?.current ?? remPage}
                    size={remindersQuery.data?.size ?? remSize}
                    pages={remindersQuery.data?.pages ?? 1}
                    onPageChange={setRemPage}
                    onSizeChange={(s) => {
                      setRemSize(s)
                      setRemPage(1)
                    }}
                  />
                )}
              </CardContent>
            </Card>
          </TabsContent>
        )}
      </Tabs>

      <ReminderFormDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        editing={editing}
        canTenant={canReminderTenant}
        onSaved={() => {
          invalidateAll()
          setSearchParams((prev) => {
            const next = new URLSearchParams(prev)
            next.set("tab", "reminders")
            return next
          })
        }}
      />
    </div>
  )
}

function ReminderFormDialog({
  open,
  onOpenChange,
  editing,
  canTenant,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  editing: ReminderVO | null
  canTenant: boolean
  onSaved: () => void
}) {
  const [title, setTitle] = useState("")
  const [content, setContent] = useState("")
  const [nextFireAt, setNextFireAt] = useState("")
  const [repeatType, setRepeatType] = useState<ReminderRepeatType>("NONE")
  const [repeatUntil, setRepeatUntil] = useState("")
  const [notifyScope, setNotifyScope] = useState<ReminderNotifyScope>("SELF")
  const [enabled, setEnabled] = useState(true)

  const [prevOpen, setPrevOpen] = useState(false)
  if (open && !prevOpen) {
    setPrevOpen(true)
    if (editing) {
      setTitle(editing.title)
      setContent(editing.content ?? "")
      setNextFireAt(toPickerValue(editing.nextFireAt))
      setRepeatType(editing.repeatType)
      setRepeatUntil(editing.repeatUntil ?? "")
      setNotifyScope(editing.notifyScope)
      setEnabled(editing.enabled)
    } else {
      setTitle("")
      setContent("")
      setNextFireAt("")
      setRepeatType("NONE")
      setRepeatUntil("")
      setNotifyScope("SELF")
      setEnabled(true)
    }
  } else if (!open && prevOpen) {
    setPrevOpen(false)
  }

  const mutation = useMutation({
    mutationFn: async (payload: ReminderPayload) => {
      if (editing) {
        await updateReminder(editing.id, payload)
      } else {
        await createReminder(payload)
      }
    },
    onSuccess: () => {
      toast.success(editing ? "提醒已更新" : "提醒已创建")
      onOpenChange(false)
      onSaved()
    },
  })

  const handleSubmit = (event: React.FormEvent) => {
    event.preventDefault()
    if (!title.trim()) {
      toast.error("请输入提醒标题")
      return
    }
    if (!nextFireAt.trim()) {
      toast.error("请选择触发时间")
      return
    }
    mutation.mutate({
      title: title.trim(),
      content: content.trim(),
      nextFireAt: toApiDateTime(nextFireAt),
      repeatType,
      repeatUntil: repeatType === "NONE" ? undefined : repeatUntil || undefined,
      notifyScope: canTenant ? notifyScope : "SELF",
      enabled,
    })
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{editing ? "编辑自定义提醒" : "新建自定义提醒"}</DialogTitle>
          <DialogDescription>到点后自动写入站内收件箱，并按全局规则推送到外部渠道。</DialogDescription>
        </DialogHeader>
        <form onSubmit={handleSubmit} className="grid gap-4">
          <Field label="提醒标题" required>
            <Input
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="例如：交水电费 / 体检预约"
              maxLength={120}
            />
          </Field>

          <Field label="提醒内容">
            <Textarea
              value={content}
              onChange={(e) => setContent(e.target.value)}
              placeholder="补充说明（可选）"
              rows={3}
              maxLength={1000}
            />
          </Field>

          <FormGrid>
            <Field label="触发时间" required>
              <DateTimePicker value={nextFireAt} onChange={setNextFireAt} />
            </Field>
            <Field label="重复规则">
              <Select
                value={repeatType}
                onValueChange={(v) => setRepeatType(v as ReminderRepeatType)}
              >
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="NONE">仅一次</SelectItem>
                  <SelectItem value="DAILY">每天</SelectItem>
                  <SelectItem value="WEEKLY">每周</SelectItem>
                  <SelectItem value="MONTHLY">每月</SelectItem>
                  <SelectItem value="YEARLY">每年</SelectItem>
                </SelectContent>
              </Select>
            </Field>
            {repeatType !== "NONE" && (
              <Field label="重复截止日期">
                <DatePicker value={repeatUntil} onChange={setRepeatUntil} clearable />
              </Field>
            )}
            <Field label="通知范围">
              <Select
                value={canTenant ? notifyScope : "SELF"}
                onValueChange={(v) => setNotifyScope(v as ReminderNotifyScope)}
                disabled={!canTenant}
              >
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="SELF">仅自己</SelectItem>
                  {canTenant && <SelectItem value="TENANT">全空间成员</SelectItem>}
                </SelectContent>
              </Select>
            </Field>
            <Field label="启用状态">
              <div className="flex h-9 items-center gap-2 rounded-md border border-input bg-card px-3">
                <Switch checked={enabled} onCheckedChange={setEnabled} />
                <span className="text-[12px] text-muted-foreground">{enabled ? "启用" : "停用"}</span>
              </div>
            </Field>
          </FormGrid>

          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              取消
            </Button>
            <Button type="submit" disabled={mutation.isPending}>
              {mutation.isPending ? "保存中…" : "保存"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
