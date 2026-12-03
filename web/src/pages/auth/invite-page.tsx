import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { ArrowRight, LogIn, ShieldCheck, UserPlus } from "lucide-react"
import { Link, useNavigate, useParams } from "react-router-dom"
import { toast } from "sonner"

import { acceptInvite, previewInvite } from "@/api/auth"
import { AuthLayout } from "@/components/layout/auth-layout"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import { useAuth } from "@/lib/auth"
import { formatDateTime } from "@/lib/format"

export function InvitePage() {
  const { code = "" } = useParams()
  const { user, token, refresh } = useAuth()
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const previewQuery = useQuery({
    queryKey: ["invite-preview", code],
    queryFn: () => previewInvite(code),
    enabled: Boolean(code),
    retry: false,
  })

  const acceptMutation = useMutation({
    mutationFn: () => acceptInvite(code),
    onSuccess: async () => {
      await refresh()
      void queryClient.invalidateQueries({ queryKey: ["my-tenants"] })
      void queryClient.invalidateQueries({ queryKey: ["invite-preview", code] })
      toast.success("已接受邀请")
      navigate("/select-tenant", { replace: true })
    },
  })

  const preview = previewQuery.data
  const invalid = previewQuery.isError

  return (
    <AuthLayout
      title="空间邀请"
      description="接受邀请后，你会加入对方的家庭空间，并使用指定角色协作。"
      footer={
        <Link to="/login" className="font-medium text-primary hover:underline">
          返回登录
        </Link>
      }
    >
      {previewQuery.isLoading ? (
        <div className="rounded-xl border border-border bg-card p-5">
          <Skeleton className="h-5 w-32" />
          <Skeleton className="mt-3 h-3 w-48" />
          <Skeleton className="mt-6 h-9 w-full" />
        </div>
      ) : invalid ? (
        <div className="rounded-xl border border-destructive/20 bg-destructive/[0.04] p-5 text-[13px] text-destructive">
          邀请不存在、已过期或已被用完，请联系空间管理员重新生成。
        </div>
      ) : (
        <div className="grid gap-5">
          <div className="rounded-xl border border-primary/15 bg-primary/[0.04] p-5">
            <div className="flex items-center gap-2 text-[11px] font-semibold tracking-[0.08em] text-primary uppercase">
              <ShieldCheck className="size-3.5" />
              Invitation
            </div>
            <div className="mt-3 text-lg font-semibold tracking-tight text-foreground">
              {preview?.tenantName ?? "家庭空间"}
            </div>
            <div className="mt-2 flex flex-wrap items-center gap-2 text-[12px] text-muted-foreground">
              <Badge variant="secondary">角色 {preview?.roleName ?? "成员"}</Badge>
              <span>有效期至 {formatDateTime(preview?.expireTime)}</span>
            </div>
          </div>

          {token && user ? (
            <div className="grid gap-3">
              <div className="text-[12px] text-muted-foreground">
                你当前登录为 <span className="font-medium text-foreground">@{user.username}</span>
              </div>
              <Button
                className="h-10 w-full"
                disabled={acceptMutation.isPending}
                onClick={() => acceptMutation.mutate()}
              >
                <ArrowRight />
                {acceptMutation.isPending ? "正在加入…" : "接受邀请并加入"}
              </Button>
              <Button variant="outline" className="w-full" asChild>
                <Link to={user.tenantId ? "/overview" : "/select-tenant"}>暂不加入，返回工作台</Link>
              </Button>
            </div>
          ) : (
            <div className="grid gap-2.5">
              <Button className="h-10 w-full" asChild>
                <Link to={`/register?invite=${encodeURIComponent(code)}`}>
                  <UserPlus />
                  注册并加入空间
                </Link>
              </Button>
              <Button variant="outline" className="h-10 w-full" asChild>
                <Link to={`/login?redirect=${encodeURIComponent(`/invite/${code}`)}`}>
                  <LogIn />
                  已有账号，登录后接受
                </Link>
              </Button>
            </div>
          )}
        </div>
      )}
    </AuthLayout>
  )
}
