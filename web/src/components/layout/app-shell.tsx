import { Outlet, useLocation } from "react-router-dom"

import { ErrorBoundary } from "@/components/shared/error-boundary"
import { SidebarContent } from "@/components/layout/sidebar"
import { Topbar } from "@/components/layout/topbar"

export function AppShell() {
  const location = useLocation()

  return (
    <div className="min-h-dvh bg-background">
      <aside className="fixed inset-y-0 left-0 z-40 hidden w-[248px] border-r border-sidebar-border bg-sidebar lg:block">
        <SidebarContent />
      </aside>
      <div className="min-w-0 lg:pl-[248px]">
        <Topbar />
        <main className="mx-auto w-full min-w-0 max-w-[1480px] px-4 py-6 lg:px-7 lg:py-7">
          <div key={location.pathname} className="min-w-0 animate-content-enter">
            <ErrorBoundary>
              <Outlet />
            </ErrorBoundary>
          </div>
        </main>
      </div>
    </div>
  )
}
