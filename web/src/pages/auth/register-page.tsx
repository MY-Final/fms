import { useMemo, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { BadgeCheck, Eye, EyeOff, Link2, UserPlus } from "lucide-react"
import { Link, useNavigate, useSearchParams } from "react-router-dom"
import { toast } from "sonner"

import { previewInvite, register, sendRegisterCode } from "@/api/auth"
import { AuthLayout } from "@/components/layout/auth-layout"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Field } from "@/components/shared/form"
import { Input } from "@/components/ui/input"
import { useAuth } from "@/lib/auth"
import { formatDateTime } from "@/lib/format"
import { useCountdown } from "@/lib/use-countdown"

export function RegisterPage() {
  const { adoptSession } = useAuth()
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const inviteCode = useMemo(() => params.get("invite") ?? params.get("code") ?? "", [params])
  const [email, setEmail] = useState("")
  const [code, setCode] = useState("")
  const [username, setUsername] = useState("")
  const [password, setPassword] = useState("")
  const [confirmPassword, setConfirmPassword] = useState("")
  const [nickname, setNickname] = useState("")
  const [showPassword, setShowPassword] = useState(false)
  const [sending, setSending] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const countdown = useCountdown()

  const previewQuery = useQuery({
    queryKey: ["invite-preview", inviteCode],
    queryFn: () => previewInvite(inviteCode),
    enabled: Boolean(inviteCode),
    retry: false,
  })

  const handleSendCode = async () => {
    if (!email.trim()) {
      toast.error("请先输入邮箱")
      return
    }
    setSending(true)
    try {
      await sendRegisterCode(email.trim())
      toast.success("验证码已发送，请查收邮箱")
      countdown.start(60)
    } finally {
      setSending(false)
    }
  }

  const handleSubmit = async (event: React.FormEvent) => {
    event.preventDefault()
    if (!email.trim() || !code.trim() || !username.trim() || !password) {
      toast.error("请完整填写注册信息")
      return
    }
    if (password !== confirmPassword) {
      toast.error("两次输入的密码不一致")
      return
    }
    setSubmitting(true)
    try {
      const result = await register({
        email: email.trim(),
        code: code.trim(),
        username: username.trim(),
        password,
        nickname: nickname.trim() || undefined,
        inviteCode: inviteCode || undefined,
      })
      const current = await adoptSession(result.token)
      toast.success("注册成功，已为你登录")
      if (current?.tenantId) {
        navigate("/overview", { replace: true })
      } else {
        navigate("/select-tenant", { replace: true })
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <AuthLayout
      title={inviteCode ? "加入一个空间" : "创建你的空间"}
      description={
        inviteCode
          ? "验证邮箱并设置账号，接受邀请后即可加入对方的空间。"
          : "注册后会为你创建一个独立空间，并自动成为空间所有者。"
      }
      footer={
        <>
          已有账号？{" "}
          <Link to="/login" className="font-medium text-primary hover:underline">
            直接登录
          </Link>
        </>
      }
    >
      <div className="grid gap-5">
        {inviteCode && (
          <div className="rounded-xl border border-primary/15 bg-primary/[0.04] p-4">
            {previewQuery.isLoading ? (
              <div className="text-[12px] text-muted-foreground">正在读取邀请信息…</div>
            ) : previewQuery.isError ? (
              <div className="text-[12px] text-destructive">邀请不存在或已失效，请向邀请人重新获取。</div>
            ) : (
              <div className="flex items-start gap-3">
                <span className="mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
                  <Link2 className="size-4" />
                </span>
                <div className="min-w-0">
                  <div className="text-[13px] font-medium text-foreground">
                    邀请加入「{previewQuery.data?.tenantName ?? "空间"}」
                  </div>
                  <div className="mt-1 flex flex-wrap items-center gap-2 text-[11px] text-muted-foreground">
                    <Badge variant="secondary">角色 {previewQuery.data?.roleName ?? "成员"}</Badge>
                    <span>有效期至 {formatDateTime(previewQuery.data?.expireTime)}</span>
                  </div>
                </div>
              </div>
            )}
          </div>
        )}

        <form className="grid gap-4" onSubmit={(event) => void handleSubmit(event)}>
          <Field label="邮箱" required>
            <div className="flex gap-2">
              <Input
                type="email"
                autoComplete="email"
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                placeholder="you@example.com"
              />
              <Button
                type="button"
                variant="outline"
                className="shrink-0"
                disabled={countdown.active || sending}
                onClick={() => void handleSendCode()}
              >
                {countdown.active ? `${countdown.seconds}s` : "发送验证码"}
              </Button>
            </div>
          </Field>

          <Field label="验证码" required>
            <Input
              value={code}
              onChange={(event) => setCode(event.target.value)}
              placeholder="6 位数字"
              inputMode="numeric"
              maxLength={6}
            />
          </Field>

          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="用户名" required hint="3-32 位，字母开头">
              <Input
                autoComplete="username"
                value={username}
                onChange={(event) => setUsername(event.target.value)}
                placeholder="例如 final"
              />
            </Field>
            <Field label="昵称" hint="默认与用户名一致">
              <Input
                value={nickname}
                onChange={(event) => setNickname(event.target.value)}
                placeholder="展示名称"
              />
            </Field>
          </div>

          <Field label="密码" required hint="8-32 位，至少包含字母和数字">
            <div className="relative">
              <Input
                type={showPassword ? "text" : "password"}
                autoComplete="new-password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                placeholder="设置登录密码"
                className="pr-10"
              />
              <button
                type="button"
                className="absolute top-1/2 right-2 -translate-y-1/2 rounded-sm p-1 text-muted-foreground transition hover:text-foreground"
                onClick={() => setShowPassword((value) => !value)}
                aria-label={showPassword ? "隐藏密码" : "显示密码"}
              >
                {showPassword ? <EyeOff className="size-4" /> : <Eye className="size-4" />}
              </button>
            </div>
          </Field>

          <Field label="确认密码" required>
            <Input
              type={showPassword ? "text" : "password"}
              autoComplete="new-password"
              value={confirmPassword}
              onChange={(event) => setConfirmPassword(event.target.value)}
              placeholder="再次输入密码"
            />
          </Field>

          {inviteCode ? (
            <div className="flex items-center gap-2 text-[11px] text-muted-foreground">
              <BadgeCheck className="size-3.5 text-emerald-600" />
              邀请码：<span className="font-mono text-foreground">{inviteCode}</span>
            </div>
          ) : (
            <Field label="邀请码" hint="有邀请码时加入对方空间，否则创建自己的空间">
              <Input value={inviteCode} disabled placeholder="暂无邀请码" />
            </Field>
          )}

          <Button type="submit" className="mt-1 h-10 w-full" disabled={submitting}>
            <UserPlus />
            {submitting ? "创建中…" : inviteCode ? "接受邀请并注册" : "注册并创建空间"}
          </Button>
        </form>
      </div>
    </AuthLayout>
  )
}
