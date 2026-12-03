import { createPresetDateRange, type DateRangeValue } from "@/components/shared/date-range-picker"

const datePattern = /^\d{4}-\d{2}-\d{2}$/

/**
 * 读取 URL 上的 ?date=YYYY-MM-DD 作为初始日期范围。
 * 日历页点击业务事件跳转到对应模块时使用，让页面直接定位到当天；
 * 没有该参数时退回默认的「本月」预设。
 */
export function dateRangeFromUrl(
  defaultPreset: "month" | "all" = "month",
): DateRangeValue {
  if (typeof window === "undefined") return createPresetDateRange(defaultPreset)
  const date = new URLSearchParams(window.location.search).get("date")
  if (date && datePattern.test(date)) {
    return { preset: "custom", from: date, to: date }
  }
  return createPresetDateRange(defaultPreset)
}
