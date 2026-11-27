import { NavLink } from "react-router-dom"

import { BrandMark } from "@/components/layout/brand-mark"
import { navGroups } from "@/lib/constants"
import { useAuth } from "@/lib/auth"
import { cn } from "@/lib/utils"

export function SidebarContent({ onNavigate }: { onNavigate?: () => void }) {
  const { hasPermission } = useAuth()

  return (
    <div className="flex h-full flex-col">
      <div className="flex h-14 shrink-0 items-center border-b border-sidebar-border px-5">
        <BrandMark />
      </div>

      <nav className="scrollbar-thin flex-1 overflow-y-auto px-3 py-4">
        {navGroups.map((group) => {
          const items = group.items.filter((item) => hasPermission(item.permission))
          if (items.length === 0) return null
          return (
            <div key={group.label} className="mb-5">
              <div className="px-2.5 pb-1.5 text-[10px] font-semibold tracking-[0.09em] text-muted-foreground/75 uppercase">
                {group.label}
              </div>
              <div className="grid gap-0.5">
                {items.map((item) => (
                  <NavLink
                    key={item.to}
                    to={item.to}
                    onClick={onNavigate}
                    className={({ isActive }) =>
                      cn(
                        "group relative flex h-8 items-center gap-2.5 rounded-md px-2.5 text-[13px] text-sidebar-foreground/85 transition-colors",
                        "hover:bg-sidebar-accent/70 hover:text-sidebar-accent-foreground",
                        isActive &&
                          "bg-sidebar-accent font-medium text-sidebar-accent-foreground hover:bg-sidebar-accent",
                      )
                    }
                  >
                    {({ isActive }) => (
                      <>
                        <span
                          className={cn(
                            "absolute top-1.5 bottom-1.5 left-0 w-[2px] rounded-full bg-primary opacity-0 transition-opacity",
                            isActive && "opacity-100",
                          )}
                        />
                        <item.icon className="size-4 shrink-0" />
                        <span className="truncate">{item.label}</span>
                      </>
                    )}
                  </NavLink>
                ))}
              </div>
            </div>
          )
        })}
      </nav>

      <div className="shrink-0 border-t border-sidebar-border px-5 py-3.5">
        <div className="flex items-center justify-between text-[10px] text-muted-foreground/70">
          <span>FMS v0.1.0</span>
          <span>React · shadcn/ui</span>
        </div>
      </div>
    </div>
  )
}
