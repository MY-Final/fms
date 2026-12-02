import type { ReactNode } from "react"

import { cn } from "@/lib/utils"

/**
 * 移动端数据卡片：用于在窄屏替代宽表格。
 * 约定：标题一行（含右侧状态/操作），下面最多 4 个「标签 + 值」，再往下是次要信息。
 */
export function MobileCard({
  title,
  subtitle,
  badges,
  fields,
  footer,
  onClick,
  className,
}: {
  title: ReactNode
  subtitle?: ReactNode
  badges?: ReactNode
  fields?: Array<{ label: string; value: ReactNode; emphasis?: boolean }>
  footer?: ReactNode
  onClick?: () => void
  className?: string
}) {
  const content = (
    <div className="grid gap-2 p-3">
      <div className="flex items-start justify-between gap-2">
        <div className="min-w-0">
          <div className="truncate text-[13px] font-medium">{title}</div>
          {subtitle && (
            <div className="mt-0.5 truncate text-[10px] text-muted-foreground">{subtitle}</div>
          )}
        </div>
        {badges && <div className="flex shrink-0 flex-wrap items-center justify-end gap-1">{badges}</div>}
      </div>

      {fields && fields.length > 0 && (
        <div className="grid grid-cols-2 gap-x-3 gap-y-1.5">
          {fields.map((field) => (
            <div key={field.label} className="min-w-0">
              <div className="text-[10px] text-muted-foreground">{field.label}</div>
              <div
                className={cn(
                  "num truncate text-[12px]",
                  field.emphasis && "font-semibold text-foreground",
                )}
              >
                {field.value}
              </div>
            </div>
          ))}
        </div>
      )}

      {footer && <div className="flex items-center justify-between gap-2">{footer}</div>}
    </div>
  )

  if (!onClick) {
    return (
      <div className={cn("rounded-xl border border-border bg-card", className)}>{content}</div>
    )
  }
  // 用 div + role="button" 而不是 <button>：卡片里可能嵌套复选框、下拉菜单等交互元素。
  return (
    <div
      role="button"
      tabIndex={0}
      onClick={(event) => {
        const interactive =
          event.target instanceof Element
            ? event.target.closest(
                'button, a, input, select, textarea, [role="button"], [role="checkbox"], [role="switch"]',
              )
            : null
        if (interactive && interactive !== event.currentTarget) return
        onClick()
      }}
      onKeyDown={(event) => {
        if (
          event.target === event.currentTarget &&
          (event.key === "Enter" || event.key === " ")
        ) {
          event.preventDefault()
          onClick()
        }
      }}
      className={cn(
        "cursor-pointer rounded-xl border border-border bg-card text-left transition hover:border-primary/40 hover:bg-primary/[0.03] focus-visible:outline-2 focus-visible:outline-primary",
        className,
      )}
    >
      {content}
    </div>
  )
}

/** 移动端卡片列表容器；宽屏隐藏，表格在宽屏显示。 */
export function MobileList({ children, className }: { children: ReactNode; className?: string }) {
  return <div className={cn("grid gap-2 p-3 md:hidden", className)}>{children}</div>
}
