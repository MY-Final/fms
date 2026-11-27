import type * as React from "react"

import { cn } from "@/lib/utils"

function Progress({
  value = 0,
  className,
  ...props
}: React.ComponentProps<"div"> & { value?: number }) {
  const percent = Math.max(0, Math.min(100, value))
  return (
    <div
      data-slot="progress"
      className={cn("relative h-1.5 w-full overflow-hidden rounded-full bg-muted", className)}
      {...props}
    >
      <div
        className="h-full w-full rounded-full bg-primary transition-transform duration-300 ease-out will-change-transform"
        style={{ transform: `translate3d(-${100 - percent}%, 0, 0)` }}
      />
    </div>
  )
}

export { Progress }
