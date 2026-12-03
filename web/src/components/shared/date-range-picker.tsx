import { useMemo, useState } from "react"
import { Calendar as CalendarIcon, X } from "lucide-react"

import { DatePicker } from "@/components/shared/date-picker"
import { Button } from "@/components/ui/button"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { cn } from "@/lib/utils"

export type DateRangePresetKey = "all" | "today" | "7d" | "week" | "30d" | "month" | "custom"

export interface DateRangeValue {
  preset: DateRangePresetKey
  from: string
  to: string
}

export interface DateRangePresetOption {
  key: Exclude<DateRangePresetKey, "custom">
  label: string
}

const defaultPresets: DateRangePresetOption[] = [
  { key: "today", label: "今天" },
  { key: "7d", label: "7 天" },
  { key: "week", label: "本周" },
  { key: "30d", label: "30 天" },
  { key: "month", label: "本月" },
  { key: "all", label: "全部" },
]

function toLocalISODate(date: Date): string {
  const offset = date.getTimezoneOffset() * 60_000
  return new Date(date.getTime() - offset).toISOString().slice(0, 10)
}

export function resolvePresetRange(preset: Exclude<DateRangePresetKey, "custom">): { from: string; to: string } {
  const now = new Date()
  const today = toLocalISODate(now)
  switch (preset) {
    case "all":
      return { from: "", to: "" }
    case "today":
      return { from: today, to: today }
    case "7d": {
      const start = new Date(now)
      start.setDate(now.getDate() - 6)
      return { from: toLocalISODate(start), to: today }
    }
    case "week": {
      const start = new Date(now)
      const day = now.getDay() || 7
      start.setDate(now.getDate() - (day - 1))
      return { from: toLocalISODate(start), to: today }
    }
    case "30d": {
      const start = new Date(now)
      start.setDate(now.getDate() - 29)
      return { from: toLocalISODate(start), to: today }
    }
    case "month": {
      const start = new Date(now.getFullYear(), now.getMonth(), 1)
      return { from: toLocalISODate(start), to: today }
    }
  }
}

export function createPresetDateRange(
  preset: Exclude<DateRangePresetKey, "custom"> = "month",
): DateRangeValue {
  const { from, to } = resolvePresetRange(preset)
  return { preset, from, to }
}

export function DateRangePicker({
  value,
  onChange,
  presets = defaultPresets,
  clearable = false,
  className,
}: {
  value: DateRangeValue
  onChange: (next: DateRangeValue) => void
  presets?: DateRangePresetOption[]
  clearable?: boolean
  className?: string
}) {
  const [open, setOpen] = useState(false)
  const [draft, setDraft] = useState<DateRangeValue>(value)

  const handleOpenChange = (nextOpen: boolean) => {
    if (nextOpen) {
      setDraft(value)
    }
    setOpen(nextOpen)
  }

  const displayLabel = useMemo(() => {
    if (value.preset === "all") return "全部时间"
    if (value.from && value.to) {
      const presetItem = presets.find((p) => p.key === value.preset)
      if (presetItem && value.preset !== "today") {
        return `${presetItem.label}（${value.from} ~ ${value.to}）`
      }
      if (value.from === value.to) {
        return `${value.from}（今天）`
      }
      return `${value.from} ~ ${value.to}`
    }
    if (value.from) return `${value.from} 起`
    if (value.to) return `截至 ${value.to}`
    return "选择时间范围"
  }, [value, presets])

  const applyPreset = (key: Exclude<DateRangePresetKey, "custom">) => {
    const range = resolvePresetRange(key)
    setDraft({ preset: key, from: range.from, to: range.to })
  }

  const handleConfirm = () => {
    let next = { ...draft }
    if (next.from && next.to && next.from > next.to) {
      next = { ...next, from: next.to, to: next.from }
    }
    onChange(next)
    setOpen(false)
  }

  return (
    <div className={cn("relative inline-flex items-center", className)}>
      <Popover open={open} onOpenChange={handleOpenChange}>
        <PopoverTrigger asChild>
          <Button
            type="button"
            variant="outline"
            size="sm"
            className={cn(
              "h-8 justify-start gap-2 rounded-full border-border bg-card px-3 text-[12px] font-normal shadow-xs hover:bg-accent/50",
              clearable && value.preset !== "all" && "pr-8 has-[>svg]:pr-8",
            )}
          >
            <CalendarIcon className="size-3.5 shrink-0 text-muted-foreground" />
            <span className="num truncate">{displayLabel}</span>
          </Button>
        </PopoverTrigger>
        <PopoverContent align="end" className="w-[calc(100vw-2rem)] rounded-xl p-4 shadow-lg sm:w-[380px]">
          <div className="grid gap-3">
            <div className="grid grid-cols-[1fr_auto_1fr] items-end gap-2">
              <div className="grid gap-1.5">
                <span className="text-[11px] font-medium text-muted-foreground">起始时间</span>
                <DatePicker
                  value={draft.from}
                  onChange={(nextFrom) =>
                    setDraft((prev) => ({ ...prev, preset: "custom", from: nextFrom }))
                  }
                  placeholder="开始日期"
                  clearable
                />
              </div>
              <span className="pb-2 text-[12px] text-muted-foreground">~</span>
              <div className="grid gap-1.5">
                <span className="text-[11px] font-medium text-muted-foreground">结束时间</span>
                <DatePicker
                  value={draft.to}
                  onChange={(nextTo) =>
                    setDraft((prev) => ({ ...prev, preset: "custom", to: nextTo }))
                  }
                  placeholder="结束日期"
                  clearable
                />
              </div>
            </div>

            <div className="flex flex-wrap gap-1.5">
              {presets.map((item) => {
                const active = draft.preset === item.key
                return (
                  <button
                    key={item.key}
                    type="button"
                    onClick={() => applyPreset(item.key)}
                    className={cn(
                      "rounded-full border px-3 py-1 text-[11px] font-medium transition-colors",
                      active
                        ? "border-primary bg-primary/10 text-primary"
                        : "border-border bg-muted/40 text-foreground/80 hover:bg-muted",
                    )}
                  >
                    {item.label}
                  </button>
                )
              })}
            </div>

            <div className="flex items-center justify-end gap-2 pt-1">
              <Button type="button" variant="ghost" size="sm" onClick={() => setOpen(false)}>
                取消
              </Button>
              <Button type="button" size="sm" className="rounded-full px-4" onClick={handleConfirm}>
                确认
              </Button>
            </div>
          </div>
        </PopoverContent>
      </Popover>

      {clearable && value.preset !== "all" && (
        <button
          type="button"
          aria-label="重置为全部"
          className="absolute top-1/2 right-2.5 z-10 -translate-y-1/2 rounded-full p-0.5 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
          onClick={() => onChange({ preset: "all", from: "", to: "" })}
        >
          <X className="size-3.5" />
        </button>
      )}
    </div>
  )
}
