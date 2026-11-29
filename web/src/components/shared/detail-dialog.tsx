import type { ReactNode } from "react"
import { Dialog, DialogContent, DialogHeader } from "@/components/ui/dialog"
import { cn } from "@/lib/utils"

type DetailDialogSize = "detail" | "md"

const sizeClassMap: Record<DetailDialogSize, string> = {
  detail: "h-[min(46rem,calc(100dvh-2rem))] sm:max-w-4xl",
  md: "h-[min(42rem,calc(100dvh-2rem))] sm:max-w-2xl",
}

interface DetailDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  size?: DetailDialogSize
  className?: string
  children: ReactNode
}

export function DetailDialog({
  open,
  onOpenChange,
  size = "detail",
  className,
  children,
}: DetailDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        className={cn(
          "flex flex-col overflow-hidden p-0",
          sizeClassMap[size],
          className,
        )}
      >
        {children}
      </DialogContent>
    </Dialog>
  )
}

interface DetailDialogHeaderProps {
  bordered?: boolean
  className?: string
  children: ReactNode
}

export function DetailDialogHeader({
  bordered = true,
  className,
  children,
}: DetailDialogHeaderProps) {
  return (
    <DialogHeader
      className={cn(
        "shrink-0 px-6 py-5",
        bordered && "border-b border-border",
        className,
      )}
    >
      {children}
    </DialogHeader>
  )
}

interface DetailDialogBodyProps {
  scrollable?: boolean
  className?: string
  children: ReactNode
}

export function DetailDialogBody({
  scrollable = true,
  className,
  children,
}: DetailDialogBodyProps) {
  return (
    <div
      className={cn(
        "min-h-0 flex-1 px-6 pb-6",
        scrollable ? "overflow-y-auto" : "flex flex-col",
        className,
      )}
    >
      {children}
    </div>
  )
}
