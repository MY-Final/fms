import { useState } from "react"
import { format, isValid, parseISO } from "date-fns"
import { CalendarClock, CalendarDays, Clock3, X } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Calendar } from "@/components/ui/calendar"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { nowLocalInput } from "@/lib/format"
import { cn } from "@/lib/utils"

type PickerBaseProps = {
  value?: string | null
  onChange?: (value: string) => void
  placeholder?: string
  disabled?: boolean
  clearable?: boolean
  className?: string
  title?: string
  fromYear?: number
  toYear?: number
}

function parseDate(value?: string | null) {
  if (!value) return undefined
  const date = parseISO(value.slice(0, 10))
  return isValid(date) ? date : undefined
}

export function DatePicker({
  value,
  onChange,
  placeholder = "选择日期",
  disabled = false,
  clearable = true,
  className,
  title,
  fromYear = 1970,
  toYear = 2100,
}: PickerBaseProps) {
  const [open, setOpen] = useState(false)
  const selected = parseDate(value)

  const pick = (date: Date | undefined) => {
    if (!date) return
    onChange?.(format(date, "yyyy-MM-dd"))
    setOpen(false)
  }

  return (
    <div className={cn("relative", className)}>
      <Popover open={open} onOpenChange={setOpen}>
        <PopoverTrigger asChild>
          <Button
            type="button"
            variant="outline"
            disabled={disabled}
            title={title}
            className={cn(
              "h-9 w-full justify-start gap-2 border-input px-3 text-left text-sm font-normal shadow-xs",
              clearable && value && "pr-8 has-[>svg]:pr-8",
              !selected && "text-muted-foreground/70",
            )}
          >
            <CalendarDays className="size-4 shrink-0 text-muted-foreground" />
            <span className="truncate">{selected ? format(selected, "yyyy-MM-dd") : placeholder}</span>
          </Button>
        </PopoverTrigger>
        <PopoverContent align="start" className="w-auto p-0">
          <Calendar
            mode="single"
            selected={selected}
            onSelect={pick}
            defaultMonth={selected ?? new Date()}
            startMonth={new Date(fromYear, 0, 1)}
            endMonth={new Date(toYear, 11, 31)}
          />
          <div className="flex items-center justify-between border-t border-border px-3 py-2">
            <Button
              type="button"
              variant="ghost"
              size="sm"
              disabled={!value}
              onClick={() => {
                onChange?.("")
                setOpen(false)
              }}
            >
              清除
            </Button>
            <Button type="button" variant="ghost" size="sm" onClick={() => pick(new Date())}>
              今天
            </Button>
          </div>
        </PopoverContent>
      </Popover>
      {clearable && value && !disabled && (
        <button
          type="button"
          aria-label="清除日期"
          className="absolute top-1/2 right-2.5 z-10 -translate-y-1/2 rounded-sm text-muted-foreground transition-opacity hover:text-foreground"
          onClick={() => onChange?.("")}
        >
          <X className="size-3.5" />
        </button>
      )}
    </div>
  )
}

export function DateTimePicker({
  value,
  onChange,
  placeholder = "选择日期时间",
  disabled = false,
  clearable = true,
  className,
  title,
  fromYear = 1970,
  toYear = 2100,
}: PickerBaseProps) {
  const [open, setOpen] = useState(false)
  const normalized = (value ?? "").replace(" ", "T")
  const datePart = normalized.slice(0, 10)
  const timePart = normalized.slice(11, 16)
  const selected = parseDate(datePart)
  const [hour, minute] = (timePart || "00:00").split(":")
  const hours = Array.from({ length: 24 }, (_, index) => String(index).padStart(2, "0"))
  const minutes = Array.from({ length: 60 }, (_, index) => String(index).padStart(2, "0"))

  const updateTime = (nextHour: string, nextMinute: string) => {
    const nextDate = datePart || format(new Date(), "yyyy-MM-dd")
    onChange?.(`${nextDate}T${nextHour}:${nextMinute}`)
  }

  return (
    <div className={cn("relative", className)}>
      <Popover open={open} onOpenChange={setOpen}>
        <PopoverTrigger asChild>
          <Button
            type="button"
            variant="outline"
            disabled={disabled}
            title={title}
            className={cn(
              "h-9 w-full justify-start gap-2 border-input px-3 text-left text-sm font-normal shadow-xs",
              clearable && value && "pr-8 has-[>svg]:pr-8",
              !selected && "text-muted-foreground/70",
            )}
          >
            <CalendarClock className="size-4 shrink-0 text-muted-foreground" />
            <span className="truncate">
              {selected ? `${format(selected, "yyyy-MM-dd")} ${timePart || "00:00"}` : placeholder}
            </span>
          </Button>
        </PopoverTrigger>
        <PopoverContent align="start" className="w-auto p-0">
          <Calendar
            mode="single"
            selected={selected}
            onSelect={(date) => {
              if (!date) return
              onChange?.(`${format(date, "yyyy-MM-dd")}T${timePart || "00:00"}`)
            }}
            defaultMonth={selected ?? new Date()}
            startMonth={new Date(fromYear, 0, 1)}
            endMonth={new Date(toYear, 11, 31)}
          />
          <div className="flex items-center gap-2 border-t border-border px-3 py-2">
            <Clock3 className="size-3.5 text-muted-foreground" />
            <span className="text-[11px] text-muted-foreground">时间</span>
            <Select value={hour} onValueChange={(next) => updateTime(next, minute)}>
              <SelectTrigger className="ml-auto h-8 w-[68px]">
                <SelectValue />
              </SelectTrigger>
              <SelectContent className="z-[90] max-h-64">
                {hours.map((item) => (
                  <SelectItem key={item} value={item}>
                    {item}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <span className="text-[12px] text-muted-foreground">:</span>
            <Select value={minute} onValueChange={(next) => updateTime(hour, next)}>
              <SelectTrigger className="h-8 w-[68px]">
                <SelectValue />
              </SelectTrigger>
              <SelectContent className="z-[90] max-h-64">
                {minutes.map((item) => (
                  <SelectItem key={item} value={item}>
                    {item}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <div className="flex items-center justify-between border-t border-border px-3 py-2">
            <Button
              type="button"
              variant="ghost"
              size="sm"
              disabled={!value}
              onClick={() => {
                onChange?.("")
                setOpen(false)
              }}
            >
              清除
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={() => {
                onChange?.(nowLocalInput())
                setOpen(false)
              }}
            >
              现在
            </Button>
          </div>
        </PopoverContent>
      </Popover>
      {clearable && value && !disabled && (
        <button
          type="button"
          aria-label="清除日期时间"
          className="absolute top-1/2 right-2.5 z-10 -translate-y-1/2 rounded-sm text-muted-foreground transition-opacity hover:text-foreground"
          onClick={() => onChange?.("")}
        >
          <X className="size-3.5" />
        </button>
      )}
    </div>
  )
}
