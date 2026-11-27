import type { ReactNode } from "react"

import { Label } from "@/components/ui/label"
import { cn } from "@/lib/utils"

export function Field({
  label,
  required,
  hint,
  children,
  className,
}: {
  label: ReactNode
  required?: boolean
  hint?: ReactNode
  children: ReactNode
  className?: string
}) {
  return (
    <div className={cn("grid gap-1.5", className)}>
      <div className="flex min-h-5 items-center justify-between gap-2">
        <Label className="shrink-0">
          {label}
          {required && <span className="text-destructive">*</span>}
        </Label>
        {hint && (
          <span
            className="truncate text-[10px] leading-none font-normal text-muted-foreground"
            title={typeof hint === "string" ? hint : undefined}
          >
            {hint}
          </span>
        )}
      </div>
      {children}
    </div>
  )
}

export function FormGrid({
  children,
  className,
  cols = 2,
}: {
  children: ReactNode
  className?: string
  cols?: 1 | 2 | 3
}) {
  return (
    <div
      className={cn(
        "grid gap-4",
        cols === 2 && "sm:grid-cols-2",
        cols === 3 && "sm:grid-cols-2 lg:grid-cols-3",
        className,
      )}
    >
      {children}
    </div>
  )
}

export function FormSection({
  title,
  description,
  children,
}: {
  title: string
  description?: string
  children: ReactNode
}) {
  return (
    <section className="grid gap-3">
      <div>
        <div className="text-[12px] font-semibold tracking-wide text-foreground uppercase">{title}</div>
        {description && <div className="mt-0.5 text-[11px] text-muted-foreground">{description}</div>}
      </div>
      {children}
    </section>
  )
}
