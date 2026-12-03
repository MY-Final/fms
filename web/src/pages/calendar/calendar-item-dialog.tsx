import { useEffect, useState } from "react"
import { toast } from "sonner"

import { createCalendarItem, updateCalendarItem } from "@/api/calendar"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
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
import { Textarea } from "@/components/ui/textarea"
import { Field, FormGrid, FormSection } from "@/components/shared/form"
import { DateTimePicker } from "@/components/shared/date-picker"
import {
  calendarPriorityLabels,
  calendarStatusLabels,
  calendarTypeLabels,
} from "@/lib/constants"
import { datetimeInputValue, nowLocalInput } from "@/lib/format"
import { cn } from "@/lib/utils"
import type { CalendarItemVO, CalendarItemPayload } from "@/types/calendar"

const colors = ["#2563EB", "#0EA5E9", "#10B981", "#F59E0B", "#EF4444", "#8B5CF6", "#64748B"]

/** 从业务事件一键转为日程/任务时的预填内容 */
export interface CalendarItemPrefill {
  title: string
  description?: string
  date?: string
  itemType?: "EVENT" | "TASK"
  color?: string
}

type FormState = {
  itemType: "EVENT" | "TASK"
  title: string
  description: string
  startTime: string
  endTime: string
  allDay: boolean
  status: string
  priority: string
  color: string
}

const emptyForm: FormState = {
  itemType: "EVENT",
  title: "",
  description: "",
  startTime: nowLocalInput(),
  endTime: "",
  allDay: false,
  status: "OPEN",
  priority: "NORMAL",
  color: colors[0],
}

export function CalendarItemDialog({
  open,
  onOpenChange,
  item,
  defaultDate,
  defaultType = "EVENT",
  prefill,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  item?: CalendarItemVO | null
  defaultDate?: string
  defaultType?: "EVENT" | "TASK"
  prefill?: CalendarItemPrefill | null
  onSaved: () => void
}) {
  const [form, setForm] = useState<FormState>(emptyForm)
  const [submitting, setSubmitting] = useState(false)
  const editing = Boolean(item)

  useEffect(() => {
    if (!open) return
    if (item) {
      setForm({
        itemType: item.itemType,
        title: item.title,
        description: item.description ?? "",
        startTime: datetimeInputValue(item.startTime),
        endTime: datetimeInputValue(item.endTime),
        allDay: item.allDay,
        status: item.status,
        priority: item.priority,
        color: item.color ?? colors[0],
      })
      return
    }
    const date = prefill?.date ?? defaultDate ?? nowLocalInput().slice(0, 10)
    const itemType = prefill?.itemType ?? defaultType
    setForm({
      ...emptyForm,
      itemType,
      title: prefill?.title ?? "",
      description: prefill?.description ?? "",
      startTime: `${date}T${itemType === "TASK" ? "18:00" : "09:00"}`,
      endTime: `${date}T${itemType === "TASK" ? "19:00" : "10:00"}`,
      color: prefill?.color ?? colors[0],
    })
  }, [open, item, defaultDate, defaultType, prefill])

  const update = <K extends keyof FormState>(key: K, value: FormState[K]) =>
    setForm((current) => ({ ...current, [key]: value }))

  const handleSubmit = async () => {
    if (!form.title.trim()) {
      toast.error("请输入标题")
      return
    }
    if (!form.startTime) {
      toast.error("请选择开始时间")
      return
    }
    if (form.endTime && form.endTime < form.startTime) {
      toast.error("结束时间不能早于开始时间")
      return
    }
    setSubmitting(true)
    try {
      const payload = {
        itemType: form.itemType,
        title: form.title.trim(),
        description: form.description.trim(),
        startTime: form.allDay ? `${form.startTime.slice(0, 10)}T00:00` : form.startTime,
        endTime: form.endTime
          ? form.allDay
            ? `${form.endTime.slice(0, 10)}T23:59`
            : form.endTime
          : null,
        allDay: form.allDay,
        status: form.status as CalendarItemPayload["status"],
        priority: form.priority as CalendarItemPayload["priority"],
        color: form.color || null,
      }
      if (editing && item) {
        await updateCalendarItem(item.id, payload)
        toast.success("已保存")
      } else {
        await createCalendarItem(payload)
        toast.success(form.itemType === "TASK" ? "任务已创建" : "日程已创建")
      }
      onOpenChange(false)
      onSaved()
    } catch {
      // http 已提示，保留弹窗让用户重试
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{editing ? "编辑" : "新建"}{form.itemType === "TASK" ? "任务" : "日程"}</DialogTitle>
        </DialogHeader>

        <div className="grid gap-5">
          <FormSection title="基本信息">
            <FormGrid>
              <Field label="类型" required>
                <Select
                  value={form.itemType}
                  onValueChange={(value) => update("itemType", value as FormState["itemType"])}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {Object.entries(calendarTypeLabels).map(([value, label]) => (
                      <SelectItem key={value} value={value}>
                        {label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </Field>
              <Field label="状态">
                <Select value={form.status} onValueChange={(value) => update("status", value)}>
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {Object.entries(calendarStatusLabels).map(([value, label]) => (
                      <SelectItem key={value} value={value}>
                        {label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </Field>
              <Field label="标题" required className="sm:col-span-2">
                <Input
                  autoFocus
                  value={form.title}
                  onChange={(event) => update("title", event.target.value)}
                  placeholder={form.itemType === "TASK" ? "例如 更换净水器滤芯" : "例如 家庭聚餐"}
                />
              </Field>
              <Field label="描述" className="sm:col-span-2">
                <Textarea
                  value={form.description}
                  onChange={(event) => update("description", event.target.value)}
                  placeholder="可选"
                />
              </Field>
            </FormGrid>
          </FormSection>

          <FormSection title="时间">
            <FormGrid>
              <Field label="开始时间" required>
                <DateTimePicker value={form.startTime} onChange={(value) => update("startTime", value)} />
              </Field>
              <Field label="结束时间">
                <DateTimePicker value={form.endTime} onChange={(value) => update("endTime", value)} />
              </Field>
              <Field label="全天">
                <div className="flex h-9 items-center gap-2 rounded-md border border-input bg-card px-3">
                  <Switch checked={form.allDay} onCheckedChange={(value) => update("allDay", value)} />
                  <span className="text-[12px] text-muted-foreground">{form.allDay ? "全天" : "指定时间"}</span>
                </div>
              </Field>
              <Field label="优先级">
                <Select value={form.priority} onValueChange={(value) => update("priority", value)}>
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {Object.entries(calendarPriorityLabels).map(([value, label]) => (
                      <SelectItem key={value} value={value}>
                        {label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </Field>
            </FormGrid>
            <div className="grid gap-2">
              <div className="text-[12px] font-medium">颜色</div>
              <div className="flex flex-wrap gap-2">
                {colors.map((color) => (
                  <button
                    key={color}
                    type="button"
                    className={cn(
                      "size-7 rounded-full border-2 transition",
                      form.color === color ? "border-foreground/70 scale-105" : "border-transparent",
                    )}
                    style={{ background: color }}
                    onClick={() => update("color", color)}
                    aria-label={color}
                  />
                ))}
              </div>
            </div>
          </FormSection>
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting}>
            {submitting ? "保存中…" : "保存"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
