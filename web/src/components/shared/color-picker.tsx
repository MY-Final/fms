import { useState } from "react"
import { Check } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { cn } from "@/lib/utils"

const presetColors = [
  "#2563EB",
  "#0EA5E9",
  "#10B981",
  "#14B8A6",
  "#F59E0B",
  "#EF4444",
  "#EC4899",
  "#8B5CF6",
  "#64748B",
  "#111827",
]

function isValidHex(value: string) {
  return /^#[0-9a-f]{6}$/i.test(value)
}

export function ColorPicker({
  value,
  onChange,
  className,
}: {
  value: string
  onChange: (value: string) => void
  className?: string
}) {
  const [open, setOpen] = useState(false)
  const color = isValidHex(value) ? value : "#2563EB"

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          type="button"
          variant="outline"
          className={cn("h-9 w-full justify-start gap-2 border-input px-2 font-normal shadow-xs", className)}
        >
          <span
            className="size-5 shrink-0 rounded border border-border"
            style={{ background: isValidHex(value) ? value : "transparent" }}
          />
          <span className="font-mono text-[12px]">{value || "选择颜色"}</span>
        </Button>
      </PopoverTrigger>
      <PopoverContent align="start" className="w-56 p-3">
        <div className="grid grid-cols-5 gap-2">
          {presetColors.map((preset) => {
            const selected = preset.toLowerCase() === color.toLowerCase()
            return (
              <button
                key={preset}
                type="button"
                aria-label={preset}
                className={cn(
                  "flex size-7 items-center justify-center rounded-md border border-border/70 transition",
                  selected && "ring-2 ring-ring ring-offset-2 ring-offset-popover",
                )}
                style={{ background: preset }}
                onClick={() => {
                  onChange(preset)
                  setOpen(false)
                }}
              >
                {selected && <Check className="size-3.5 text-white drop-shadow-[0_1px_1px_rgba(0,0,0,0.5)]" />}
              </button>
            )
          })}
        </div>
        <div className="mt-3 flex items-center gap-2">
          <span className="text-[10px] tracking-wide text-muted-foreground uppercase">HEX</span>
          <Input
            value={value}
            maxLength={7}
            placeholder="#2563EB"
            className="h-8 font-mono text-[11px]"
            onChange={(event) => onChange(event.target.value.toUpperCase())}
          />
        </div>
      </PopoverContent>
    </Popover>
  )
}
