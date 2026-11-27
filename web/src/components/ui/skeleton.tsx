import type * as React from "react"

import { cn } from "@/lib/utils"

function Skeleton({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="skeleton"
      className={cn("skeleton-shimmer rounded-md", className)}
      {...props}
    />
  )
}

function ListItemSkeleton({ rows = 5 }: { rows?: number }) {
  return (
    <div className="divide-y divide-border/70">
      {Array.from({ length: rows }).map((_, index) => (
        <div key={index} className="flex items-center gap-3 px-5 py-3">
          <Skeleton className="size-8 shrink-0 rounded-lg" />
          <div className="min-w-0 flex-1 space-y-2">
            <Skeleton className="h-3.5 w-2/5 max-w-[180px]" />
            <Skeleton className="h-2.5 w-3/5 max-w-[260px]" />
          </div>
          <div className="hidden space-y-1.5 text-right sm:block">
            <Skeleton className="ml-auto h-3.5 w-16" />
            <Skeleton className="ml-auto h-2.5 w-12" />
          </div>
          <Skeleton className="h-5 w-14 rounded-full" />
        </div>
      ))}
    </div>
  )
}

function TableRowSkeleton({ rows = 6, columns = 6 }: { rows?: number; columns?: number }) {
  return (
    <div className="divide-y divide-border/70">
      {Array.from({ length: rows }).map((_, rowIndex) => (
        <div key={rowIndex} className="flex items-center gap-4 px-4 py-3.5">
          <div className="min-w-0 flex-[2] space-y-2">
            <Skeleton className="h-3.5 w-3/5 max-w-[180px]" />
            <Skeleton className="h-2.5 w-2/5 max-w-[120px]" />
          </div>
          {Array.from({ length: Math.max(1, columns - 2) }).map((_, colIndex) => (
            <div key={colIndex} className="hidden flex-1 sm:block">
              <Skeleton className="h-3.5 w-4/5 max-w-[96px]" />
            </div>
          ))}
          <Skeleton className="h-6 w-12 shrink-0 rounded-full" />
        </div>
      ))}
    </div>
  )
}

function NoteCardSkeleton({ count = 6 }: { count?: number }) {
  return (
    <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
      {Array.from({ length: count }).map((_, index) => (
        <div key={index} className="flex h-44 flex-col rounded-xl border border-border bg-card p-4">
          <div className="flex items-center justify-between gap-2">
            <Skeleton className="h-4 w-2/5" />
            <Skeleton className="size-6 rounded-md" />
          </div>
          <div className="mt-4 space-y-2">
            <Skeleton className="h-3 w-full" />
            <Skeleton className="h-3 w-5/6" />
            <Skeleton className="h-3 w-2/3" />
          </div>
          <div className="mt-auto flex items-center justify-between border-t border-border/60 pt-2.5">
            <Skeleton className="h-2.5 w-24" />
            <Skeleton className="h-4 w-10 rounded-full" />
          </div>
        </div>
      ))}
    </div>
  )
}

export { Skeleton, ListItemSkeleton, TableRowSkeleton, NoteCardSkeleton }
