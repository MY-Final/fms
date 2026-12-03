import { ChevronLeft, ChevronRight } from "lucide-react"

import { Button } from "@/components/ui/button"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"

export function TablePagination({
  total,
  current,
  size,
  pages,
  onPageChange,
  onSizeChange,
}: {
  total: number
  current: number
  size: number
  pages: number
  onPageChange: (page: number) => void
  onSizeChange?: (size: number) => void
}) {
  if (total === 0) return null
  const start = (current - 1) * size + 1
  const end = Math.min(total, current * size)
  const sizeOptions = Array.from(new Set([10, 20, 50, 100, 200, size])).sort((a, b) => a - b)

  return (
    <div className="flex flex-col gap-3 border-t border-border px-5 py-3 sm:flex-row sm:items-center sm:justify-between">
      <div className="text-[12px] text-muted-foreground">
        共 <span className="num font-medium text-foreground">{total}</span> 条 · 当前 {start}-{end}
      </div>
      <div className="flex items-center gap-2">
        {onSizeChange && (
          <Select value={String(size)} onValueChange={(value) => onSizeChange(Number(value))}>
            <SelectTrigger size="sm" className="h-8 w-[92px] text-xs">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {sizeOptions.map((value) => (
                <SelectItem key={value} value={String(value)}>
                  {value} 条/页
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )}
        <Button
          variant="outline"
          size="icon-sm"
          disabled={current <= 1}
          onClick={() => onPageChange(current - 1)}
          aria-label="上一页"
        >
          <ChevronLeft />
        </Button>
        <span className="num min-w-14 text-center text-[12px] text-muted-foreground">
          {current} / {Math.max(pages, 1)}
        </span>
        <Button
          variant="outline"
          size="icon-sm"
          disabled={current >= pages}
          onClick={() => onPageChange(current + 1)}
          aria-label="下一页"
        >
          <ChevronRight />
        </Button>
      </div>
    </div>
  )
}
