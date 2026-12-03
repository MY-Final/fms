import { useState } from "react"
import { useIsFetching, useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  Bell,
  Building2,
  Check,
  ChevronDown,
  LogOut,
  Menu,
  Monitor,
  Moon,
  RefreshCw,
  Search,
  Settings,
  Sun,
  UserRound,
} from "lucide-react"
import { Link, useLocation, useNavigate } from "react-router-dom"
import { toast } from "sonner"

import { fetchInbox, fetchInboxUnreadCount, markInboxRead } from "@/api/notification"
import { resolveNotificationTarget } from "@/pages/notifications/notifications-page"
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Sheet, SheetContent, SheetTrigger } from "@/components/ui/sheet"
import { CommandPalette } from "@/components/layout/command-palette"
import { SidebarContent } from "@/components/layout/sidebar"
import { myTenants } from "@/api/auth"
import { navGroups, permissionCodes } from "@/lib/constants"
import { useAuth } from "@/lib/auth"
import { formatDateTime, initialsOf } from "@/lib/format"
import { useTheme } from "@/lib/theme"
import { cn } from "@/lib/utils"
import type { InboxItemVO } from "@/types/notification"

function currentRoute(pathname: string) {
  for (const group of navGroups) {
    for (const item of group.items) {
      if (pathname === item.to || pathname.startsWith(`${item.to}/`)) {
        return { group: group.label, item: item.label }
      }
    }
  }
  return { group: "FMS", item: "工作台" }
}

export function Topbar() {
  const { user, logout, switchTenant, hasPermission } = useAuth()
  const { theme, resolvedTheme, setTheme } = useTheme()
  const queryClient = useQueryClient()
  const isFetching = useIsFetching()
  const navigate = useNavigate()
  const location = useLocation()
  const route = currentRoute(location.pathname)
  const fromRoute = (location.state as { from?: { label: string; to: string } } | null)?.from
  const [mobileNavOpen, setMobileNavOpen] = useState(false)
  const [commandOpen, setCommandOpen] = useState(false)
  const [inboxMenuOpen, setInboxMenuOpen] = useState(false)

  const canInbox = Boolean(user?.tenantId) && hasPermission(permissionCodes.inboxQuery)
  const canInboxEdit = Boolean(user?.tenantId) && hasPermission(permissionCodes.inboxEdit)

  const unreadQuery = useQuery({
    queryKey: ["inbox-unread"],
    queryFn: fetchInboxUnreadCount,
    enabled: canInbox,
    refetchInterval: 30_000,
  })

  const recentInboxQuery = useQuery({
    queryKey: ["inbox", "topbar-recent"],
    queryFn: () => fetchInbox({ current: 1, size: 5, status: "all" }),
    enabled: canInbox && inboxMenuOpen,
    refetchInterval: 30_000,
  })

  const handleSelectInbox = async (item: InboxItemVO) => {
    if (!item.read && canInboxEdit) {
      try {
        await markInboxRead(item.id)
        void queryClient.invalidateQueries({ queryKey: ["inbox"] })
        void queryClient.invalidateQueries({ queryKey: ["inbox-unread"] })
      } catch {
        // http 已提示
      }
    }
    const target = resolveNotificationTarget(item)
    navigate(target ?? "/notifications")
  }

  const unreadCount = unreadQuery.data?.count ?? 0

  const tenantsQuery = useQuery({
    queryKey: ["my-tenants"],
    queryFn: myTenants,
    staleTime: 60_000,
  })

  const switchMutation = useMutation({
    mutationFn: switchTenant,
    onSuccess: (current) => {
      if (current) {
        toast.success(`已切换到「${current.tenantName ?? "空间"}」`)
        navigate("/overview")
      }
    },
  })

  const handleLogout = async () => {
    await logout()
    navigate("/login", { replace: true })
  }

  return (
    <header className="sticky top-0 z-30 flex h-14 items-center gap-3 border-b border-border bg-background/85 px-4 backdrop-blur-md lg:px-7">
      <Sheet open={mobileNavOpen} onOpenChange={setMobileNavOpen}>
        <SheetTrigger asChild>
          <Button variant="ghost" size="icon-sm" className="lg:hidden" aria-label="打开菜单">
            <Menu />
          </Button>
        </SheetTrigger>
        <SheetContent side="left" className="w-[270px] p-0">
          <SidebarContent onNavigate={() => setMobileNavOpen(false)} />
        </SheetContent>
      </Sheet>

      <Breadcrumb className="hidden min-w-0 sm:block">
        <BreadcrumbList>
          {fromRoute && fromRoute.to !== location.pathname && (
            <>
              <BreadcrumbItem>
                <BreadcrumbLink asChild>
                  <Link to={fromRoute.to}>{fromRoute.label}</Link>
                </BreadcrumbLink>
              </BreadcrumbItem>
              <BreadcrumbSeparator />
            </>
          )}
          <BreadcrumbItem className="truncate">{route.group}</BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage className="truncate">{route.item}</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <div className="ml-auto flex items-center gap-1 sm:gap-1.5">
        <Button
          variant="outline"
          size="sm"
          className="h-8 gap-2 px-2.5 text-[12px] font-normal text-muted-foreground"
          onClick={() => setCommandOpen(true)}
        >
          <Search className="size-3.5" />
          <span className="hidden md:inline">搜索或跳转…</span>
          <kbd className="hidden rounded border border-border bg-muted px-1.5 py-0.5 text-[10px] font-medium text-muted-foreground md:inline-block">
            ⌘K
          </kbd>
        </Button>

        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="刷新数据"
          title="刷新当前页面数据"
          disabled={isFetching > 0}
          onClick={() => void queryClient.invalidateQueries()}
        >
          <RefreshCw className={cn("size-4", isFetching > 0 && "animate-spin")} />
        </Button>

        {canInbox && (
          <DropdownMenu open={inboxMenuOpen} onOpenChange={setInboxMenuOpen}>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" size="icon-sm" className="relative" aria-label="站内通知">
                <Bell className="size-4" />
                {unreadCount > 0 && (
                  <span className="absolute -top-0.5 -right-0.5 flex h-4 min-w-4 items-center justify-center rounded-full bg-destructive px-1 text-[10px] font-semibold leading-none text-destructive-foreground">
                    {unreadCount > 99 ? "99+" : unreadCount}
                  </span>
                )}
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-[320px]">
              <DropdownMenuLabel className="flex items-center justify-between">
                <span>通知中心</span>
                {unreadCount > 0 && (
                  <span className="text-[11px] font-normal text-muted-foreground">
                    未读 {unreadCount} 条
                  </span>
                )}
              </DropdownMenuLabel>
              <DropdownMenuSeparator />
              {recentInboxQuery.isLoading ? (
                <div className="px-3 py-4 text-center text-[12px] text-muted-foreground">加载中…</div>
              ) : (recentInboxQuery.data?.records.length ?? 0) === 0 ? (
                <div className="px-3 py-4 text-center text-[12px] text-muted-foreground">暂无通知</div>
              ) : (
                recentInboxQuery.data?.records.map((item) => (
                  <DropdownMenuItem
                    key={item.id}
                    className="flex cursor-pointer flex-col items-start gap-1 py-2"
                    onSelect={() => void handleSelectInbox(item)}
                  >
                    <div className="flex w-full items-center gap-2">
                      <span
                        className={cn(
                          "size-1.5 shrink-0 rounded-full",
                          item.read ? "bg-transparent" : "bg-primary",
                        )}
                      />
                      <span
                        className={cn(
                          "min-w-0 flex-1 truncate text-[12px]",
                          item.read ? "font-normal text-muted-foreground" : "font-medium text-foreground",
                        )}
                      >
                        {item.title}
                      </span>
                    </div>
                    <span className="pl-3.5 text-[10px] text-muted-foreground">
                      {formatDateTime(item.createTime)}
                    </span>
                  </DropdownMenuItem>
                ))
              )}
              <DropdownMenuSeparator />
              <DropdownMenuItem
                className="justify-center text-[12px] font-medium text-primary"
                onSelect={() => navigate("/notifications")}
              >
                查看全部通知
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        )}

        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="icon-sm" aria-label="切换主题">
              {resolvedTheme === "dark" ? <Moon className="size-4" /> : <Sun className="size-4" />}
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="w-[150px]">
            <DropdownMenuLabel>外观主题</DropdownMenuLabel>
            <DropdownMenuItem onSelect={() => setTheme("light")}>
              <Sun />
              <span className="flex-1">浅色</span>
              {theme === "light" && <Check className="size-3.5 text-primary" />}
            </DropdownMenuItem>
            <DropdownMenuItem onSelect={() => setTheme("dark")}>
              <Moon />
              <span className="flex-1">深色</span>
              {theme === "dark" && <Check className="size-3.5 text-primary" />}
            </DropdownMenuItem>
            <DropdownMenuItem onSelect={() => setTheme("system")}>
              <Monitor />
              <span className="flex-1">跟随系统</span>
              {theme === "system" && <Check className="size-3.5 text-primary" />}
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button
              variant="outline"
              size="sm"
              className="h-8 gap-1.5 px-2 font-normal sm:gap-2 sm:px-2.5"
              aria-label={`切换空间：${user?.tenantName ?? "选择空间"}`}
              title={user?.tenantName ?? "切换空间"}
            >
              <Building2 className="size-3.5 text-muted-foreground" />
              <span className="hidden max-w-[160px] truncate text-[12px] sm:inline">
                {user?.tenantName ?? "选择空间"}
              </span>
              <ChevronDown className="size-3.5 text-muted-foreground" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="w-[240px]">
            <DropdownMenuLabel>切换空间</DropdownMenuLabel>
            {(tenantsQuery.data ?? []).map((tenant) => (
              <DropdownMenuItem
                key={tenant.tenantId}
                onSelect={() => {
                  if (tenant.tenantId === user?.tenantId || switchMutation.isPending) return
                  switchMutation.mutate(tenant.tenantId)
                }}
                className="gap-2"
              >
                <Building2 className="text-muted-foreground" />
                <div className="min-w-0 flex-1">
                  <div className="truncate text-[13px]">{tenant.tenantName}</div>
                  <div className="truncate text-[10px] text-muted-foreground">
                    {tenant.roles.join(" · ") || "无角色"}
                  </div>
                </div>
                {tenant.tenantId === user?.tenantId && <Check className="size-3.5 text-primary" />}
              </DropdownMenuItem>
            ))}
            <DropdownMenuSeparator />
            <DropdownMenuItem
              onSelect={() => navigate("/settings")}
              disabled={!hasPermission("system:member:query")}
            >
              <Settings />
              空间与成员设置
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>

        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="icon-sm" className="ml-0.5 rounded-full" aria-label="账号菜单">
              <span className="flex size-8 items-center justify-center rounded-full bg-primary/10 text-[12px] font-semibold text-primary">
                {initialsOf(user?.nickname || user?.username)}
              </span>
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="w-[220px]">
            <DropdownMenuLabel className="font-normal">
              <div className="flex items-center gap-2.5 py-1">
                <span className="flex size-8 items-center justify-center rounded-full bg-primary/10 text-[12px] font-semibold text-primary">
                  {initialsOf(user?.nickname || user?.username)}
                </span>
                <div className="min-w-0">
                  <div className="truncate text-[13px] font-medium text-foreground">{user?.nickname}</div>
                  <div className="truncate text-[11px] text-muted-foreground">@{user?.username}</div>
                </div>
              </div>
            </DropdownMenuLabel>
            <DropdownMenuSeparator />
            <DropdownMenuItem onSelect={() => navigate("/settings")}>
              <UserRound />
              账号与设置
            </DropdownMenuItem>
            <DropdownMenuItem onSelect={() => navigate("/select-tenant")}>
              <Building2 />
              切换空间
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem variant="destructive" onSelect={() => void handleLogout()}>
              <LogOut />
              退出登录
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
      <CommandPalette open={commandOpen} onOpenChange={setCommandOpen} />
    </header>
  )
}
