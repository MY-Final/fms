import type { LucideIcon } from "lucide-react"
import type { ReactNode } from "react"

import { Skeleton } from "@/components/ui/skeleton"
import { cn } from "@/lib/utils"

type SummaryItem = {
  label: string
  value: ReactNode
  hint?: ReactNode
  icon?: LucideIcon
  onClick?: () => void
  tone?: "default" | "warning" | "danger" | "success"
}

export function SummaryStrip({
  items,
  loading = false,
  className,
}: {
  items: SummaryItem[]
  loading?: boolean
  className?: string
}) {
  return (
    <section
      className={cn(
        "grid overflow-hidden rounded-xl border border-border bg-card shadow-[0_1px_2px_rgba(15,23,42,0.03)]",
        "grid-cols-2 lg:grid-cols-4",
        className,
      )}
    >
      {items.map((item, index) => {
        const Icon = item.icon
        const content = loading ? (
          <div className="space-y-2.5">
            <div className="flex items-center justify-between gap-2">
              <Skeleton className="h-3 w-16" />
              {Icon && <Skeleton className="size-4 rounded" />}
            </div>
            <Skeleton className="h-7 w-24" />
            <Skeleton className="h-3 w-28" />
          </div>
        ) : (
          <div className="animate-content-enter">
            <div className="flex items-center justify-between gap-2">
              <span className="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
                {item.label}
              </span>
              {Icon && <Icon className="size-4 text-muted-foreground/60" />}
            </div>
            <div
              className={cn(
                "num mt-2 text-xl font-semibold tracking-tight",
                item.tone === "warning" && "text-amber-600",
                item.tone === "danger" && "text-destructive",
                item.tone === "success" && "text-emerald-600",
              )}
            >
              {item.value}
            </div>
            {item.hint && <div className="mt-0.5 truncate text-[11px] text-muted-foreground">{item.hint}</div>}
          </div>
        )
        const classes = cn(
          "min-w-0 px-5 py-4 text-left",
          index % 2 === 1 && "border-l border-border",
          index > 0 && "lg:border-l lg:border-border",
          index >= 2 && "border-t border-border lg:border-t-0",
          item.onClick && "transition-colors hover:bg-muted/35",
        )
        return item.onClick ? (
          <button key={item.label} type="button" className={classes} onClick={item.onClick}>
            {content}
          </button>
        ) : (
          <div key={item.label} className={classes}>
            {content}
          </div>
        )
      })}
    </section>
  )
}
