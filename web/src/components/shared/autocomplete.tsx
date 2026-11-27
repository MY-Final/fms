import { useMemo, useState } from "react"
import type * as React from "react"
import { Check } from "lucide-react"

import { Input } from "@/components/ui/input"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { cn } from "@/lib/utils"

export type AutocompleteOption = {
  value: string
  label?: string
}

type AutocompleteProps = Omit<React.ComponentProps<"input">, "value" | "onChange" | "list"> & {
  value: string
  onChange: (value: string) => void
  options: Array<string | AutocompleteOption>
  maxItems?: number
}

export function Autocomplete({
  value,
  onChange,
  options,
  maxItems = 8,
  placeholder,
  disabled,
  className,
  onFocus,
  onKeyDown,
  ...props
}: AutocompleteProps) {
  const [open, setOpen] = useState(false)
  const [highlight, setHighlight] = useState(0)

  const normalized = useMemo(
    () =>
      options
        .map((option) => (typeof option === "string" ? { value: option, label: option } : option))
        .filter((option) => option.value),
    [options],
  )

  const query = value.trim().toLowerCase()
  const filtered = useMemo(() => {
    if (!query) return normalized.slice(0, maxItems)
    return normalized
      .filter(
        (option) =>
          option.value.toLowerCase().includes(query) ||
          (option.label ?? "").toLowerCase().includes(query),
      )
      .slice(0, maxItems)
  }, [maxItems, normalized, query])

  const choose = (next: string) => {
    onChange(next)
    setOpen(false)
    setHighlight(0)
  }

  return (
    <Popover open={open && !disabled} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Input
          {...props}
          type="text"
          role="combobox"
          aria-autocomplete="list"
          aria-expanded={open}
          autoComplete="off"
          disabled={disabled}
          placeholder={placeholder}
          className={cn("text-left", className)}
          value={value}
          onFocus={(event) => {
            onFocus?.(event)
          }}
          onChange={(event) => {
            onChange(event.target.value)
            setOpen(true)
            setHighlight(0)
          }}
          onKeyDown={(event) => {
            if (event.key === "ArrowDown") {
              event.preventDefault()
              setOpen(true)
              setHighlight((current) => (filtered.length ? (current + 1) % filtered.length : 0))
            } else if (event.key === "ArrowUp") {
              event.preventDefault()
              setOpen(true)
              setHighlight((current) =>
                filtered.length ? (current - 1 + filtered.length) % filtered.length : 0,
              )
            } else if (event.key === "Enter" && open && filtered[highlight]) {
              event.preventDefault()
              choose(filtered[highlight].value)
            } else if (event.key === "Escape") {
              setOpen(false)
            }
            onKeyDown?.(event)
          }}
        />
      </PopoverTrigger>
      <PopoverContent
        align="start"
        className="w-[var(--radix-popover-trigger-width)] p-1"
        onOpenAutoFocus={(event) => event.preventDefault()}
      >
        {filtered.length === 0 ? (
          <div className="px-2 py-2 text-[11px] text-muted-foreground">没有匹配项，可继续直接输入</div>
        ) : (
          <div role="listbox" className="grid max-h-56 gap-0.5 overflow-y-auto">
            {filtered.map((option, index) => (
              <button
                key={option.value}
                type="button"
                role="option"
                aria-selected={option.value === value}
                className={cn(
                  "flex w-full items-center gap-2 rounded-sm px-2 py-1.5 text-left text-[12px] outline-none",
                  index === highlight ? "bg-accent text-accent-foreground" : "hover:bg-accent/60",
                )}
                onMouseDown={(event) => event.preventDefault()}
                onMouseEnter={() => setHighlight(index)}
                onClick={() => choose(option.value)}
              >
                <span className="truncate">{option.label || option.value}</span>
                {option.value === value && <Check className="ml-auto size-3.5 shrink-0 text-primary" />}
              </button>
            ))}
          </div>
        )}
      </PopoverContent>
    </Popover>
  )
}
