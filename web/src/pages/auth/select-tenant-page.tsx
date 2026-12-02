import { useMutation, useQuery } from "@tanstack/react-query"
import { ArrowRight, Building2, Check, LogOut } from "lucide-react"
import { useNavigate } from "react-router-dom"
import { toast } from "sonner"

import { myTenants } from "@/api/auth"
import { BrandMark } from "@/components/layout/brand-mark"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { useAuth } from "@/lib/auth"
import { initialsOf } from "@/lib/format"

export function SelectTenantPage() {
  const { user, switchTenant, logout } = useAuth()
  const navigate = useNavigate()

  const tenantsQuery = useQuery({
    queryKey: ["my-tenants"],
    queryFn: myTenants,
  })

  const switchMutation = useMutation({
    mutationFn: switchTenant,
    onSuccess: (current) => {
      if (current?.tenantId) {
        toast.success(`已进入「${current.tenantName ?? "空间"}」`)
        navigate("/overview", { replace: true })
      }
    },
  })

  const handleLogout = async () => {
    await logout()
    navigate("/login", { replace: true })
  }

  return (
    <div className="relative min-h-dvh overflow-hidden bg-background">
      <div
        className="pointer-events-none absolute inset-x-0 top-0 h-[320px] opacity-70"
        style={{
          background:
            "radial-gradient(60% 100% at 50% 0%, rgba(37,99,235,.12), transparent 70%), linear-gradient(to bottom, rgba(241,245,249,.7), transparent)",
        }}
      />
      <div className="relative mx-auto flex min-h-dvh w-full max-w-4xl flex-col px-5 py-8">
        <div className="flex items-center justify-between">
          <BrandMark />
          <div className="flex items-center gap-2 text-[12px] text-muted-foreground">
            <span className="hidden sm:inline">@{user?.username}</span>
            <Button variant="ghost" size="sm" onClick={() => void handleLogout()}>
              <LogOut />
              退出
            </Button>
          </div>
        </div>

        <div className="mt-16">
          <div className="text-[11px] font-semibold tracking-[0.12em] text-primary uppercase">
            Choose your space
          </div>
          <h1 className="mt-3 text-2xl font-semibold tracking-tight text-foreground">选择一个空间</h1>
          <p className="mt-2 max-w-xl text-[13px] leading-relaxed text-muted-foreground">
            每个空间都有独立的资产、订阅、账单和成员权限。你可以随时从顶部空间切换器切换到其他空间。
          </p>
        </div>

        <div className="mt-8 grid gap-3 sm:grid-cols-2">
          {tenantsQuery.isError ? (
            <div className="sm:col-span-2">
              <QueryErrorState
                title="空间列表加载失败"
                description="无法获取你加入的空间，请检查网络后重试。"
                onRetry={() => void tenantsQuery.refetch()}
              />
            </div>
          ) : (
            <>
          {tenantsQuery.isLoading &&
            Array.from({ length: 2 }).map((_, index) => (
              <div key={index} className="rounded-xl border border-border bg-card p-5">
                <Skeleton className="h-4 w-28" />
                <Skeleton className="mt-3 h-3 w-40" />
                <Skeleton className="mt-6 h-8 w-24" />
              </div>
            ))}
          {(tenantsQuery.data ?? []).map((tenant) => {
            const current = tenant.tenantId === user?.tenantId
            return (
              <button
                key={tenant.tenantId}
                type="button"
                disabled={switchMutation.isPending}
                onClick={() => {
                  if (current) {
                    navigate("/overview")
                    return
                  }
                  switchMutation.mutate(tenant.tenantId)
                }}
                className={[
                  "group relative flex flex-col rounded-xl border bg-card p-5 text-left transition-[border-color,box-shadow,transform] duration-200 hover:-translate-y-0.5",
                  "hover:border-primary/30 hover:shadow-[0_8px_30px_rgba(15,23,42,0.06)]",
                  current ? "border-primary/35 ring-1 ring-primary/15" : "border-border",
                ].join(" ")}
              >
                <div className="flex items-start justify-between gap-3">
                  <div className="flex items-center gap-3">
                    <span className="flex size-10 items-center justify-center rounded-xl bg-primary/[0.08] text-primary">
                      <Building2 className="size-5" />
                    </span>
                    <div className="min-w-0">
                      <div className="truncate text-[14px] font-semibold text-foreground">
                        {tenant.tenantName}
                      </div>
                      <div className="mt-0.5 font-mono text-[10px] text-muted-foreground">
                        {tenant.tenantCode}
                      </div>
                    </div>
                  </div>
                  {current ? (
                    <Badge variant="default">
                      <Check className="size-3" /> 当前
                    </Badge>
                  ) : (
                    <ArrowRight className="size-4 text-muted-foreground/40 transition group-hover:translate-x-0.5 group-hover:text-primary" />
                  )}
                </div>
                <div className="mt-4 flex flex-wrap gap-1.5">
                  {tenant.roles.length > 0 ? (
                    tenant.roles.map((role) => (
                      <Badge key={role} variant="secondary">
                        {role}
                      </Badge>
                    ))
                  ) : (
                    <span className="text-[11px] text-muted-foreground">暂无角色</span>
                  )}
                </div>
                <div className="mt-5 flex items-center gap-2 text-[11px] text-muted-foreground">
                  <span className="flex size-5 items-center justify-center rounded-full bg-muted text-[9px] font-semibold text-muted-foreground">
                    {initialsOf(user?.nickname)}
                  </span>
                  {user?.nickname} · {current ? "已在当前空间" : "点击进入"}
                </div>
              </button>
            )
          })}
            </>
          )}
        </div>

        {!tenantsQuery.isError && !tenantsQuery.isLoading && (tenantsQuery.data ?? []).length === 0 && (
          <div className="mt-8 rounded-xl border border-dashed border-border bg-card p-8 text-center">
            <div className="text-sm font-medium text-foreground">还没有加入任何空间</div>
            <p className="mt-1 text-[12px] text-muted-foreground">
              请让空间所有者邀请你，或退出后注册一个新的空间。
            </p>
          </div>
        )}

        <div className="mt-auto flex items-center justify-between border-t border-border pt-4 text-[11px] text-muted-foreground">
          <span>FMS v0.1.0 · 多空间隔离</span>
          <button
            type="button"
            className="font-medium text-primary transition hover:underline"
            onClick={() => void handleLogout()}
          >
            使用其他账号登录
          </button>
        </div>
      </div>
    </div>
  )
}
