import { useState } from "react"
import { MailCheck } from "lucide-react"
import { toast } from "sonner"

import { resetPassword, sendResetCode } from "@/api/auth"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Field } from "@/components/shared/form"
import { Input } from "@/components/ui/input"
import { useCountdown } from "@/lib/use-countdown"

export function ResetPasswordDialog({
  open,
  onOpenChange,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const [email, setEmail] = useState("")
  const [code, setCode] = useState("")
  const [newPassword, setNewPassword] = useState("")
  const [sending, setSending] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const countdown = useCountdown()

  const handleSendCode = async () => {
    if (!email.trim()) {
      toast.error("请输入邮箱")
      return
    }
    setSending(true)
    try {
      await sendResetCode(email.trim())
      toast.success("验证码已发送，请查收邮箱")
      countdown.start(60)
    } finally {
      setSending(false)
    }
  }

  const handleSubmit = async () => {
    if (!email.trim() || !code.trim() || !newPassword) {
      toast.error("请填写邮箱、验证码和新密码")
      return
    }
    setSubmitting(true)
    try {
      await resetPassword({ email: email.trim(), code: code.trim(), newPassword })
      toast.success("密码已重置，请使用新密码登录")
      setEmail("")
      setCode("")
      setNewPassword("")
      onOpenChange(false)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <MailCheck className="size-4 text-primary" />
            找回密码
          </DialogTitle>
          <DialogDescription>
            通过已验证邮箱重置密码。邮箱不存在时不会提示，避免账号被枚举。
          </DialogDescription>
        </DialogHeader>

        <div className="grid gap-4">
          <Field label="邮箱" required>
            <div className="flex gap-2">
              <Input
                type="email"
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
          <Field label="新密码" required hint="8-32 位，至少包含字母和数字">
            <Input
              type="password"
              value={newPassword}
              onChange={(event) => setNewPassword(event.target.value)}
              placeholder="请输入新密码"
            />
          </Field>
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting}>
            {submitting ? "提交中…" : "重置密码"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
