import { useEffect, useMemo, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import {
  ArrowLeftRight,
  ArrowRight,
  Box,
  CalendarCheck,
  CalendarDays,
  CalendarPlus,
  CreditCard,
  Moon,
  NotebookPen,
  Plus,
  Search,
  Server,
  ShoppingCart,
  Stethoscope,
  Sun,
  TrendingUp,
  Wallet,
} from "lucide-react"
import { useNavigate } from "react-router-dom"

import { globalSearch } from "@/api/search"
import { DetailDialog } from "@/components/shared/detail-dialog"
import { DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { useAuth } from "@/lib/auth"
import { navGroups, permissionCodes } from "@/lib/constants"
import { useTheme } from "@/lib/theme"
import { useDebouncedValue } from "@/lib/use-debounced-value"
import { cn } from "@/lib/utils"

type CommandItem = {
  id: string
  group: string
  label: string
  hint?: string
  keywords?: string
  icon: React.ComponentType<{ className?: string }>
  onSelect: () => void
}

export function CommandPalette({
  open,
  onOpenChange,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const navigate = useNavigate()
  const { hasPermission } = useAuth()
  const { resolvedTheme, setTheme } = useTheme()
  const [query, setQuery] = useState("")
  const debouncedQuery = useDebouncedValue(query.trim(), 250)
  const [activeIndex, setActiveIndex] = useState(0)

  const searchQuery = useQuery({
    queryKey: ["global-search", debouncedQuery],
    queryFn: () => globalSearch(debouncedQuery, 5),
    enabled: open && debouncedQuery.length > 0,
    staleTime: 10_000,
    retry: 0,
  })

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
        if (!open && document.querySelector('[role="dialog"][data-state="open"], [role="alertdialog"][data-state="open"]')) {
          return
        }
        event.preventDefault()
        onOpenChange(!open)
      }
    }
    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [open, onOpenChange])

  useEffect(() => {
    if (open) {
      setQuery("")
      setActiveIndex(0)
    }
  }, [open])

  const items = useMemo<CommandItem[]>(() => {
    const list: CommandItem[] = []

    if (hasPermission(permissionCodes.assetAdd)) {
      list.push({
        id: "quick-asset",
        group: "快捷新建",
        label: "新增资产",
        hint: "资产台账",
        keywords: "asset new add 资产 新增",
        icon: Box,
        onSelect: () => navigate("/assets?new=1"),
      })
    }
    if (hasPermission(permissionCodes.subscriptionAdd)) {
      list.push({
        id: "quick-sub",
        group: "快捷新建",
        label: "新增订阅",
        hint: "会员订阅",
        keywords: "subscription new add 订阅",
        icon: CreditCard,
        onSelect: () => navigate("/subscriptions?new=1"),
      })
    }
    if (hasPermission(permissionCodes.billAdd)) {
      list.push({
        id: "quick-bill",
        group: "快捷新建",
        label: "新增周期账单",
        hint: "周期账单",
        keywords: "bill new add 账单",
        icon: Wallet,
        onSelect: () => navigate("/bills?new=1"),
      })
    }
    if (hasPermission(permissionCodes.shoppingAdd)) {
      list.push({
        id: "quick-shopping",
        group: "快捷新建",
        label: "添加购物清单",
        hint: "购物清单",
        keywords: "shopping new add 购物 待买",
        icon: ShoppingCart,
        onSelect: () => navigate("/shopping?new=1"),
      })
    }
    if (hasPermission(permissionCodes.noteAdd)) {
      list.push({
        id: "quick-note",
        group: "快捷新建",
        label: "新建笔记",
        hint: "记事本",
        keywords: "note new add 笔记 markdown",
        icon: NotebookPen,
        onSelect: () => navigate("/notes?new=1"),
      })
    }
    if (hasPermission(permissionCodes.calendarAdd)) {
      list.push({
        id: "quick-calendar",
        group: "快捷新建",
        label: "前往日程新建",
        hint: "日程",
        keywords: "calendar event task 日程 任务",
        icon: CalendarPlus,
        onSelect: () => navigate("/calendar"),
      })
    }

    for (const group of navGroups) {
      for (const nav of group.items) {
        if (!hasPermission(nav.permission)) continue
        list.push({
          id: `nav-${nav.to}`,
          group: "页面跳转",
          label: nav.label,
          hint: group.label,
          keywords: `${nav.label} ${nav.to} ${group.label}`,
          icon: nav.icon,
          onSelect: () => navigate(nav.to),
        })
      }
    }

    list.push({
      id: "toggle-theme",
      group: "外观",
      label: resolvedTheme === "dark" ? "切换到浅色模式" : "切换到深色模式",
      hint: "主题外观",
      keywords: "theme dark light 暗色 浅色 主题",
      icon: resolvedTheme === "dark" ? Sun : Moon,
      onSelect: () => setTheme(resolvedTheme === "dark" ? "light" : "dark"),
    })

    return list
  }, [hasPermission, navigate, resolvedTheme, setTheme])

  const moduleIcons: Record<string, React.ComponentType<{ className?: string }>> = {
    asset: Box,
    note: NotebookPen,
    subscription: CreditCard,
    bill: Wallet,
    medical: Stethoscope,
    relay: ArrowLeftRight,
    revenue: TrendingUp,
    checkin: CalendarCheck,
    cost: Server,
    shopping: ShoppingCart,
    calendar: CalendarDays,
  }

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    const localFiltered = !q
      ? items
      : items.filter(
          (item) =>
            item.label.toLowerCase().includes(q) ||
            item.hint?.toLowerCase().includes(q) ||
            item.keywords?.toLowerCase().includes(q),
        )

    if (!q || !searchQuery.data?.groups?.length) {
      return localFiltered
    }

    const remoteItems: CommandItem[] = []
    for (const group of searchQuery.data.groups) {
      const icon = moduleIcons[group.module] ?? Search
      for (const item of group.items) {
        remoteItems.push({
          id: `remote-${group.module}-${item.id}`,
          group: group.label,
          label: item.title,
          hint: item.subtitle,
          icon,
          onSelect: () => navigate(item.url),
        })
      }
    }

    const quickItems = localFiltered.filter((i) => i.group === "快捷新建")
    const otherLocal = localFiltered.filter((i) => i.group !== "快捷新建")
    return [...quickItems, ...remoteItems, ...otherLocal]
  }, [items, query, searchQuery.data, navigate])

  useEffect(() => {
    setActiveIndex(0)
  }, [query, filtered.length])

  const runItem = (item?: CommandItem) => {
    if (!item) return
    onOpenChange(false)
    item.onSelect()
  }

  return (
    <DetailDialog open={open} onOpenChange={onOpenChange} size="command" showCloseButton={false}>
      <DialogTitle className="sr-only">全局命令面板</DialogTitle>
      <div className="flex shrink-0 items-center gap-2 border-b border-border px-3.5 py-2.5">
          <Search className="size-4 shrink-0 text-muted-foreground" />
          <Input
            autoFocus
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === "ArrowDown") {
                event.preventDefault()
                setActiveIndex((prev) => (filtered.length === 0 ? 0 : (prev + 1) % filtered.length))
              } else if (event.key === "ArrowUp") {
                event.preventDefault()
                setActiveIndex((prev) =>
                  filtered.length === 0 ? 0 : (prev - 1 + filtered.length) % filtered.length,
                )
              } else if (event.key === "Enter") {
                event.preventDefault()
                runItem(filtered[activeIndex])
              }
            }}
            placeholder="搜索资产、订阅、账单、充值、收入、购物、日程或跳转页面…"
            className="h-8 border-0 bg-transparent px-0 text-[13px] shadow-none focus-visible:ring-0"
          />
          <kbd className="hidden rounded border border-border bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground sm:inline-block">
            ESC
          </kbd>
        </div>

        <div className="scrollbar-thin min-h-0 flex-1 overflow-y-auto p-1.5">
          {query.trim().length > 0 && searchQuery.isFetching && (
            <div className="px-2.5 py-1.5 text-[11px] text-muted-foreground">搜索中…</div>
          )}
          {filtered.length === 0 ? (
            <div className="flex h-full items-center justify-center px-2.5 text-center text-[12px] text-muted-foreground">
              {searchQuery.isFetching ? "搜索中…" : "没有找到相关记录"}
            </div>
          ) : (
            filtered.map((item, index) => {
              const Icon = item.icon
              const isActive = index === activeIndex
              const showGroup = index === 0 || filtered[index - 1].group !== item.group
              return (
                <div key={item.id}>
                  {showGroup && (
                    <div className="px-2.5 pt-2 pb-1 text-[10px] font-semibold tracking-wider text-muted-foreground uppercase">
                      {item.group}
                    </div>
                  )}
                  <button
                    type="button"
                    onMouseEnter={() => setActiveIndex(index)}
                    onClick={() => runItem(item)}
                    className={cn(
                      "flex w-full items-center gap-2.5 rounded-md px-2.5 py-2 text-left text-[13px] transition-colors",
                      isActive
                        ? "bg-accent text-accent-foreground"
                        : "text-foreground hover:bg-muted/60",
                    )}
                  >
                    <Icon className="size-4 shrink-0 text-muted-foreground" />
                    <span className="min-w-0 flex-1 truncate font-medium">{item.label}</span>
                    {item.hint && (
                      <span className="max-w-[45%] shrink-0 truncate text-[11px] text-muted-foreground">
                        {item.hint}
                      </span>
                    )}
                    {item.group === "快捷新建" ? (
                      <Plus className="size-3.5 text-muted-foreground/70" />
                    ) : (
                      <ArrowRight className="size-3.5 text-muted-foreground/50" />
                    )}
                  </button>
                </div>
              )
            })
          )}
        </div>

        <div className="flex shrink-0 items-center justify-between border-t border-border bg-muted/30 px-3.5 py-2 text-[11px] text-muted-foreground">
          <span>↑↓ 选择 · Enter 确认</span>
          <span>Ctrl/⌘ + K</span>
        </div>
    </DetailDialog>
  )
}
