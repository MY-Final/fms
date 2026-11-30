const currencyFormatter = new Intl.NumberFormat("zh-CN", {
  style: "currency",
  currency: "CNY",
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})

// 非 ISO 货币代码（例如把「🥚」当计量单位填进 currency 字段）不能交给 Intl，
// 退化成「数字 + 原文」，既能正常展示也不会抛 RangeError。
const plainTwoDecimals = new Intl.NumberFormat("zh-CN", {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})

const isoCurrencyPattern = /^[A-Za-z]{3}$/
const currencyFormatters = new Map<string, Intl.NumberFormat>()

const compactFormatter = new Intl.NumberFormat("zh-CN", {
  notation: "compact",
  maximumFractionDigits: 1,
})

const numberFormatter = new Intl.NumberFormat("zh-CN", {
  maximumFractionDigits: 3,
})

function currencyFormatterFor(code: string) {
  const upper = code.toUpperCase()
  let formatter = currencyFormatters.get(upper)
  if (!formatter) {
    formatter = new Intl.NumberFormat("zh-CN", {
      style: "currency",
      currency: upper,
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    })
    currencyFormatters.set(upper, formatter)
  }
  return formatter
}

export function formatMoney(value: number | string | null | undefined, currency = "CNY") {
  const amount = toNumber(value)
  const code = (currency ?? "").trim()
  if (!code || code.toUpperCase() === "CNY") return currencyFormatter.format(amount)
  if (!isoCurrencyPattern.test(code)) return `${plainTwoDecimals.format(amount)} ${code}`
  return currencyFormatterFor(code).format(amount)
}

export function formatAmount(value: number | string | null | undefined) {
  return numberFormatter.format(toNumber(value))
}

export function formatCompact(value: number | string | null | undefined) {
  return compactFormatter.format(toNumber(value))
}

export function toNumber(value: number | string | null | undefined) {
  if (value == null) return 0
  if (typeof value === "number") return Number.isFinite(value) ? value : 0
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : 0
}

export function formatDate(value?: string | null) {
  if (!value) return "—"
  return value.slice(0, 10).replaceAll("-", ".")
}

export function formatDateTime(value?: string | null) {
  if (!value) return "—"
  return value.slice(0, 16).replaceAll("-", ".")
}

export function formatTime(value?: string | null) {
  if (!value) return "—"
  return value.slice(11, 16)
}

export function daysUntil(value?: string | null) {
  if (!value) return null
  const target = new Date(`${value.slice(0, 10)}T00:00:00`)
  if (Number.isNaN(target.getTime())) return null
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  return Math.round((target.getTime() - today.getTime()) / 86_400_000)
}

export function dueLabel(value?: string | null) {
  const days = daysUntil(value)
  if (days == null) return { text: "—", tone: "muted" as const }
  if (days < 0) return { text: `逾期 ${Math.abs(days)} 天`, tone: "danger" as const }
  if (days === 0) return { text: "今天到期", tone: "warning" as const }
  if (days <= 7) return { text: `${days} 天后到期`, tone: "warning" as const }
  return { text: `${days} 天后到期`, tone: "muted" as const }
}

export function todayIso() {
  const now = new Date()
  const offset = now.getTimezoneOffset() * 60_000
  return new Date(now.getTime() - offset).toISOString().slice(0, 10)
}

export function nowLocalInput() {
  const now = new Date()
  const offset = now.getTimezoneOffset() * 60_000
  return new Date(now.getTime() - offset).toISOString().slice(0, 16)
}

export function addMonths(date: Date, months: number) {
  const result = new Date(date)
  const day = result.getDate()
  result.setDate(1)
  result.setMonth(result.getMonth() + months)
  const lastDay = new Date(result.getFullYear(), result.getMonth() + 1, 0).getDate()
  result.setDate(Math.min(day, lastDay))
  return result
}

export function dateInputValue(value?: string | null) {
  if (!value) return ""
  return value.slice(0, 10)
}

export function datetimeInputValue(value?: string | null) {
  if (!value) return ""
  return value.slice(0, 16).replace(" ", "T")
}

export function dateToApi(value: string | null | undefined) {
  return value ? value.slice(0, 10) : null
}

export function datetimeToApi(value: string | null | undefined) {
  if (!value) return null
  const normalized = value.replace("T", " ")
  return normalized.length === 16 ? `${normalized}:00` : normalized
}

export function initialsOf(name?: string | null) {
  return (name ?? "?").trim().slice(0, 1).toUpperCase()
}

export function formatBytes(bytes: number | null | undefined) {
  const value = Number(bytes ?? 0)
  if (!Number.isFinite(value) || value <= 0) return "0 B"
  const units = ["B", "KB", "MB", "GB"]
  const index = Math.min(units.length - 1, Math.floor(Math.log(value) / Math.log(1024)))
  return `${(value / 1024 ** index).toFixed(index === 0 ? 0 : 1)} ${units[index]}`
}
