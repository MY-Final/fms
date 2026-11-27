import { cn } from "@/lib/utils"

export function BrandMark({
  compact = false,
  className,
}: {
  compact?: boolean
  className?: string
}) {
  return (
    <div className={cn("flex items-center gap-2.5", className)}>
      <div className="relative flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary text-primary-foreground shadow-sm shadow-primary/20">
        <svg viewBox="0 0 24 24" className="size-4" fill="none" aria-hidden="true">
          <path
            d="M4 8.2 12 4l8 4.2v7.6L12 20l-8-4.2V8.2Z"
            stroke="currentColor"
            strokeWidth="1.6"
            strokeLinejoin="round"
          />
          <path d="M4.8 8.6 12 12.6l7.2-4" stroke="currentColor" strokeWidth="1.4" />
          <path d="M12 12.6V19" stroke="currentColor" strokeWidth="1.4" />
        </svg>
      </div>
      {!compact && (
        <div className="leading-tight">
          <div className="text-[15px] font-semibold tracking-tight text-foreground">FMS</div>
          <div className="text-[10px] tracking-[0.12em] text-muted-foreground uppercase">
            Family space
          </div>
        </div>
      )}
    </div>
  )
}
