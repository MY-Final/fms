import { AlertCircle, RefreshCw } from "lucide-react"

import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"

export function QueryErrorState({
  title = "数据加载失败",
  description = "请检查网络或后端服务后重试。",
  onRetry,
  compact = false,
  className,
}: {
  title?: string
  description?: string
  onRetry?: () => void
  compact?: boolean
  className?: string
}) {
  if (compact) {
    return (
      <div
        role="alert"
        className={cn(
          "flex items-center gap-3 rounded-lg border border-destructive/30 bg-destructive/5 px-3 py-2 text-left",
          className,
        )}
      >
        <AlertCircle className="size-4 shrink-0 text-destructive" />
        <div className="min-w-0 flex-1">
          <div className="text-[13px] font-medium text-foreground">{title}</div>
          {description && <div className="text-[11px] text-muted-foreground">{description}</div>}
        </div>
        {onRetry && (
          <Button variant="ghost" size="sm" onClick={onRetry}>
            <RefreshCw /> 重试
          </Button>
        )}
      </div>
    )
  }

  return (
    <div
      role="alert"
      className={cn("flex flex-col items-center justify-center gap-3 px-6 py-10 text-center", className)}
    >
      <div className="rounded-full bg-destructive/10 p-3 text-destructive">
        <AlertCircle className="size-5" />
      </div>
      <div className="space-y-1">
        <div className="text-sm font-medium text-foreground">{title}</div>
        <div className="text-[12px] text-muted-foreground">{description}</div>
      </div>
      {onRetry && (
        <Button variant="outline" size="sm" onClick={onRetry}>
          <RefreshCw /> 重试
        </Button>
      )}
    </div>
  )
}
