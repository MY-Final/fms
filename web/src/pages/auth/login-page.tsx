import { useState } from "react"
import { Eye, EyeOff, LogIn } from "lucide-react"
import { Link, useNavigate, useSearchParams } from "react-router-dom"

import { AuthLayout } from "@/components/layout/auth-layout"
import { Button } from "@/components/ui/button"
import { Field } from "@/components/shared/form"
import { Input } from "@/components/ui/input"
import { useAuth } from "@/lib/auth"
import { ResetPasswordDialog } from "@/pages/auth/reset-password-dialog"

export function LoginPage() {
  const { login } = useAuth()
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const [username, setUsername] = useState("")
  const [password, setPassword] = useState("")
  const [showPassword, setShowPassword] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [resetOpen, setResetOpen] = useState(false)

  const handleSubmit = async (event: React.FormEvent) => {
    event.preventDefault()
    if (!username.trim() || !password) return
    setSubmitting(true)
    try {
      const current = await login(username.trim(), password)
      if (!current) return
      if (!current.tenantId) {
        navigate("/select-tenant", { replace: true })
        return
      }
      const redirect = params.get("redirect")
      navigate(redirect && redirect.startsWith("/") ? redirect : "/overview", { replace: true })
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <AuthLayout
      title="登录到你的空间"
      description="使用账号或已验证邮箱登录，继续管理你的资产与订阅。"
      footer={
        <>
          还没有账号？{" "}
          <Link to="/register" className="font-medium text-primary hover:underline">
            创建一个空间
          </Link>
        </>
      }
    >
      <form className="grid gap-4" onSubmit={(event) => void handleSubmit(event)}>
        <Field label="账号" required>
          <Input
            autoFocus
            autoComplete="username"
            value={username}
            onChange={(event) => setUsername(event.target.value)}
            placeholder="用户名或邮箱"
          />
        </Field>
        <Field label="密码" required>
          <div className="relative">
            <Input
              type={showPassword ? "text" : "password"}
              autoComplete="current-password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              placeholder="请输入密码"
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

        <div className="flex items-center justify-between text-[12px]">
          <span className="text-muted-foreground">登录失败 5 次将锁定 15 分钟</span>
          <button
            type="button"
            className="font-medium text-primary hover:underline"
            onClick={() => setResetOpen(true)}
          >
            忘记密码？
          </button>
        </div>

        <Button type="submit" className="mt-1 h-10 w-full" disabled={submitting}>
          <LogIn />
          {submitting ? "登录中…" : "登录"}
        </Button>

        {import.meta.env.DEV && (
          <div className="rounded-lg border border-dashed border-border bg-muted/35 px-3 py-2 text-[11px] leading-relaxed text-muted-foreground">
            开发环境默认账号：<span className="font-medium text-foreground">admin</span> /{" "}
            <span className="font-medium text-foreground">Admin@123</span>
          </div>
        )}
      </form>

      <ResetPasswordDialog open={resetOpen} onOpenChange={setResetOpen} />
    </AuthLayout>
  )
}
