import type { ReactNode } from "react"

import { cn } from "@/lib/utils"

export function MicroLabel({ children, className }: { children: ReactNode; className?: string }) {
  return (
    <span
      className={cn(
        "text-[10px] font-semibold tracking-[0.08em] text-muted-foreground uppercase",
        className,
      )}
    >
      {children}
    </span>
  )
}
