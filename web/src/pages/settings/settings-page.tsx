import { useEffect, useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  BellRing,
  Building2,
  Database,
  KeyRound,
  Link2,
  LogOut,
  Mail,
  MonitorSmartphone,
  RefreshCw,
  Save,
  Send,
  ServerCog,
  ShieldCheck,
  UserRound,
} from "lucide-react"
import { useNavigate } from "react-router-dom"
import { toast } from "sonner"

import { changePassword, fetchSessions, logoutOtherSessions, updateProfile } from "@/api/auth"
import { fetchMailConfig, sendTestMail, updateMailConfig } from "@/api/mail"
import { fetchSyncConfig, testSyncConfig, updateSyncConfig } from "@/api/relay"
import { leaveTenant, renameTenant } from "@/api/system"
import { NotificationSettings } from "@/pages/settings/notification-settings"
import { DataManagementCard } from "@/pages/settings/data-management-card"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Field, FormGrid, FormSection } from "@/components/shared/form"
import { useConfirm } from "@/components/shared/confirm-dialog"
import { InfoRow } from "@/components/shared/info"
import { PageHeader } from "@/components/shared/page-header"
import { QueryErrorState } from "@/components/shared/query-error-state"
import { useAuth } from "@/lib/auth"
import { permissionCodes } from "@/lib/constants"
import { formatDateTime } from "@/lib/format"
import type { MailConfigPayload, MailConfigVO } from "@/types/mail"

export function SettingsPage() {
  const { user, hasPermission, clearSession, refresh } = useAuth()
  const navigate = useNavigate()
  const canMail = hasPermission(permissionCodes.mailConfig)
  const canNotify = hasPermission(permissionCodes.notifyConfig)
  const canSync = hasPermission(permissionCodes.syncConfig)
  const canRenameTenant = hasPermission("system:tenant:edit")

  const [nickname, setNickname] = useState("")
  const [tenantName, setTenantName] = useState("")
  const [savingNickname, setSavingNickname] = useState(false)
  const [savingTenant, setSavingTenant] = useState(false)

  useEffect(() => {
    setNickname(user?.nickname ?? "")
  }, [user?.nickname])

  useEffect(() => {
    setTenantName(user?.tenantName ?? "")
  }, [user?.tenantName])

  const saveNickname = async () => {
    const value = nickname.trim()
    if (!value) {
      toast.error("昵称不能为空")
      return
    }
    setSavingNickname(true)
    try {
      await updateProfile({ nickname: value })
      await refresh()
      void queryClient.invalidateQueries({ queryKey: ["members"] })
      toast.success("昵称已更新")
    } finally {
      setSavingNickname(false)
    }
  }

  const saveTenantName = async () => {
    const value = tenantName.trim()
    if (!value) {
      toast.error("空间名称不能为空")
      return
    }
    setSavingTenant(true)
    try {
      await renameTenant(value)
      await refresh()
      void queryClient.invalidateQueries({ queryKey: ["my-tenants"] })
      toast.success("空间名称已更新")
    } finally {
      setSavingTenant(false)
    }
  }

  const nicknameChanged = nickname.trim() !== (user?.nickname ?? "")
  const tenantChanged = tenantName.trim() !== (user?.tenantName ?? "")

  const queryClient = useQueryClient()
  const confirm = useConfirm()
  const isCurrentOwner = user?.roles.includes("OWNER") ?? false
  const leaveMutation = useMutation({
    mutationFn: leaveTenant,
    onSuccess: () => {
      toast.success("已退出当前空间")
      clearSession()
      navigate("/login", { replace: true })
    },
  })
  const handleLeave = async () => {
    const ok = await confirm({
      title: "退出当前空间？",
      description: "退出后本机登录状态会被清除，需要重新登录并选择空间。",
      confirmText: "退出空间",
    })
    if (ok) leaveMutation.mutate()
  }
  const sessionsQuery = useQuery({ queryKey: ["auth", "sessions"], queryFn: fetchSessions })
  const sessions = sessionsQuery.data ?? []
  const otherSessions = sessions.filter((session) => !session.current)
  const logoutOthersMutation = useMutation({
    mutationFn: logoutOtherSessions,
    onSuccess: (count) => {
      toast.success(`已退出 ${count} 台设备`)
      void queryClient.invalidateQueries({ queryKey: ["auth", "sessions"] })
    },
  })

  const handleLogoutOthers = async () => {
    const ok = await confirm({
      title: "退出其他设备？",
      description: `将踢掉当前账号除本机外的 ${otherSessions.length} 台登录设备，本机保持登录。`,
      confirmText: "退出其他设备",
    })
    if (ok) logoutOthersMutation.mutate()
  }

  const defaultTab = "account"

  return (
    <div className="grid gap-5">
      <PageHeader
        title="系统设置"
      />

      <Tabs defaultValue={defaultTab}>
        <TabsList>
          <TabsTrigger value="account">
            <UserRound className="size-3.5" /> 账号与空间
          </TabsTrigger>
          {canMail && (
            <TabsTrigger value="mail">
              <Mail className="size-3.5" /> 邮件服务
            </TabsTrigger>
          )}
          {canNotify && (
            <TabsTrigger value="notify">
              <BellRing className="size-3.5" /> 通知提醒
            </TabsTrigger>
          )}
          {canSync && (
            <TabsTrigger value="sync">
              <RefreshCw className="size-3.5" /> 数据同步
            </TabsTrigger>
          )}
          <TabsTrigger value="data">
            <Database className="size-3.5" /> 数据管理
          </TabsTrigger>
        </TabsList>

        <TabsContent value="account">
          <div className="grid gap-4 lg:grid-cols-2">
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <UserRound className="size-4 text-primary" /> 当前账号
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="flex items-center gap-3 border-b border-border pb-4">
                  <span className="flex size-12 items-center justify-center rounded-xl bg-primary/10 text-lg font-semibold text-primary">
                    {(user?.nickname || user?.username || "?").slice(0, 1).toUpperCase()}
                  </span>
                  <div>
                    <div className="text-[15px] font-semibold">{user?.nickname}</div>
                    <div className="text-[12px] text-muted-foreground">@{user?.username}</div>
                  </div>
                </div>
                <div className="mt-2">
                  <InfoRow label="用户 ID">{user?.userId}</InfoRow>
                  <InfoRow label="当前空间">{user?.tenantName ?? "未选择"}</InfoRow>
                  <InfoRow label="空间 ID">{user?.tenantId ?? "—"}</InfoRow>
                  <InfoRow label="平台超管">{user?.platformAdmin ? "是" : "否"}</InfoRow>
                  <InfoRow label="角色">
                    <span className="flex flex-wrap justify-end gap-1">
                      {user?.roles.length ? user.roles.map((role) => <Badge key={role}>{role}</Badge>) : "—"}
                    </span>
                  </InfoRow>
                </div>
                <div className="mt-4 flex items-end gap-2 border-t border-border pt-4">
                  <Field label="昵称" className="flex-1" hint="最多 32 个字符">
                    <Input
                      value={nickname}
                      maxLength={32}
                      placeholder="显示名称"
                      onChange={(event) => setNickname(event.target.value)}
                    />
                  </Field>
                  <Button
                    size="sm"
                    disabled={savingNickname || !nicknameChanged}
                    onClick={() => void saveNickname()}
                  >
                    <Save />
                    {savingNickname ? "保存中…" : "保存"}
                  </Button>
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <KeyRound className="size-4 text-primary" /> 修改密码
                </CardTitle>
              </CardHeader>
              <CardContent>
                <PasswordForm
                  onChanged={() => {
                    clearSession()
                    toast.success("密码已修改，请重新登录")
                    navigate("/login", { replace: true })
                  }}
                />
              </CardContent>
            </Card>

            <Card className="lg:col-span-2">
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <MonitorSmartphone className="size-4 text-primary" /> 登录设备
                </CardTitle>
              </CardHeader>
              <CardContent className="grid gap-3">
                {sessionsQuery.isLoading ? (
                  <div className="text-[12px] text-muted-foreground">加载中…</div>
                ) : sessionsQuery.isError ? (
                  <QueryErrorState
                    compact
                    title="登录设备加载失败"
                    onRetry={() => void sessionsQuery.refetch()}
                  />
                ) : sessions.length === 0 ? (
                  <div className="text-[12px] text-muted-foreground">暂无活跃会话</div>
                ) : (
                  <div className="grid min-w-0 gap-2">
                    {sessions.slice(0, 8).map((session) => (
                      <div
                        key={session.key}
                        className="flex min-w-0 items-center justify-between gap-3 rounded-lg border border-border px-3.5 py-2.5"
                      >
                        <div className="min-w-0">
                          <div className="flex items-center gap-2 text-[12px] font-medium">
                            {session.ip || "未知 IP"}
                            {session.current && <Badge variant="success">当前设备</Badge>}
                          </div>
                          <div
                            className="mt-0.5 truncate text-[10px] text-muted-foreground"
                            title={session.userAgent}
                          >
                            {session.userAgent || "未记录客户端"}
                            {session.createdAt
                              ? ` · ${formatDateTime(session.createdAt)} 登录`
                              : " · 旧版会话"}
                          </div>
                        </div>
                      </div>
                    ))}
                    {sessions.length > 8 && (
                      <div className="text-[11px] text-muted-foreground">
                        其余 {sessions.length - 8} 台设备已折叠显示
                      </div>
                    )}
                  </div>
                )}
                <div>
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={otherSessions.length === 0 || logoutOthersMutation.isPending}
                    onClick={() => void handleLogoutOthers()}
                  >
                    <MonitorSmartphone />
                    {logoutOthersMutation.isPending
                      ? "处理中…"
                      : `退出其他设备${otherSessions.length > 0 ? `（${otherSessions.length}）` : ""}`}
                  </Button>
                </div>
              </CardContent>
            </Card>

            <Card className="lg:col-span-2">
              <CardHeader>
                <CardTitle className="flex items-center gap-2">
                  <Building2 className="size-4 text-primary" /> 空间信息
                </CardTitle>
              </CardHeader>
              <CardContent className="grid gap-4 sm:grid-cols-2">
                {canRenameTenant && (
                  <div className="flex items-end gap-2 border-b border-border pb-4 sm:col-span-2">
                    <Field label="空间名称" className="flex-1" hint="最多 64 个字符">
                      <Input
                        value={tenantName}
                        maxLength={64}
                        placeholder="例如 我的家"
                        onChange={(event) => setTenantName(event.target.value)}
                      />
                    </Field>
                    <Button
                      size="sm"
                      disabled={savingTenant || !tenantChanged}
                      onClick={() => void saveTenantName()}
                    >
                      <Save />
                      {savingTenant ? "保存中…" : "保存"}
                    </Button>
                  </div>
                )}
                <div className="rounded-xl border border-border bg-muted/20 p-4">
                  <div className="flex items-center gap-2 text-[12px] font-medium">
                    <Building2 className="size-4 text-muted-foreground" />
                    {user?.tenantName ?? "未选择空间"}
                  </div>
                  <div className="mt-2 text-[11px] leading-relaxed text-muted-foreground">
                    当前 token 只绑定一个空间；切换空间会注销旧 token 并重新签发，保证多端互不覆盖。
                  </div>
                  <Button
                    variant="outline"
                    size="sm"
                    className="mt-3"
                    onClick={() => navigate("/select-tenant")}
                  >
                    切换空间
                  </Button>
                </div>
                <div className="rounded-xl border border-border bg-muted/20 p-4">
                  <div className="flex items-center gap-2 text-[12px] font-medium">
                    <ShieldCheck className="size-4 text-muted-foreground" />
                    权限与会话
                  </div>
                  <div className="mt-2 text-[11px] leading-relaxed text-muted-foreground">
                    当前共 {user?.permissions.length ?? 0} 个权限点。权限变更会实时生效，无需重新登录；修改密码会踢掉全部设备。
                  </div>
                  <Button
                    variant="outline"
                    size="sm"
                    className="mt-3"
                    onClick={() => {
                      navigate("/select-tenant")
                    }}
                  >
                    查看我的空间
                  </Button>
                </div>

                <div className="rounded-xl border border-destructive/30 bg-destructive/5 p-4 sm:col-span-2">
                  <div className="flex items-center gap-2 text-[12px] font-medium">
                    <LogOut className="size-4 text-destructive" />
                    退出当前空间
                  </div>
                  <div className="mt-2 text-[11px] leading-relaxed text-muted-foreground">
                    {isCurrentOwner
                      ? "你是当前空间的所有者，需要先在「成员与角色」里转让所有权，才能退出。"
                      : "退出后会立即下线并回到空间选择页，之后可凭邀请重新加入。"}
                  </div>
                  <Button
                    variant="outline"
                    size="sm"
                    className="mt-3 text-destructive hover:text-destructive"
                    disabled={isCurrentOwner || leaveMutation.isPending}
                    onClick={() => void handleLeave()}
                  >
                    <LogOut />
                    {leaveMutation.isPending ? "退出中…" : "退出当前空间"}
                  </Button>
                </div>
              </CardContent>
            </Card>
          </div>
        </TabsContent>

        {canMail && (
          <TabsContent value="mail">
            <MailSettings />
          </TabsContent>
        )}
        {canNotify && (
          <TabsContent value="notify">
            <NotificationSettings />
          </TabsContent>
        )}
        {canSync && (
          <TabsContent value="sync">
            <SyncConfigCard />
          </TabsContent>
        )}

        <TabsContent value="data">
          <DataManagementCard />
        </TabsContent>
      </Tabs>
    </div>
  )
}

function PasswordForm({ onChanged }: { onChanged: () => void }) {
  const [oldPassword, setOldPassword] = useState("")
  const [newPassword, setNewPassword] = useState("")
  const [confirm, setConfirm] = useState("")
  const [submitting, setSubmitting] = useState(false)

  const handleSubmit = async () => {
    if (!oldPassword || !newPassword) {
      toast.error("请填写当前密码和新密码")
      return
    }
    if (newPassword !== confirm) {
      toast.error("两次输入的新密码不一致")
      return
    }
    setSubmitting(true)
    try {
      await changePassword({ oldPassword, newPassword })
      onChanged()
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="grid gap-4">
      <Field label="当前密码" required>
        <Input type="password" value={oldPassword} onChange={(event) => setOldPassword(event.target.value)} />
      </Field>
      <Field label="新密码" required hint="8-64 位；修改后全部设备下线">
        <Input type="password" value={newPassword} onChange={(event) => setNewPassword(event.target.value)} />
      </Field>
      <Field label="确认新密码" required>
        <Input type="password" value={confirm} onChange={(event) => setConfirm(event.target.value)} />
      </Field>
      <Button onClick={() => void handleSubmit()} disabled={submitting}>
        <KeyRound />
        {submitting ? "提交中…" : "修改密码"}
      </Button>
    </div>
  )
}

function MailSettings() {
  const queryClient = useQueryClient()
  const [form, setForm] = useState<MailConfigVO | null>(null)
  const [apiKey, setApiKey] = useState("")
  const [clearApiKey, setClearApiKey] = useState(false)
  const [testEmail, setTestEmail] = useState("")
  const [saving, setSaving] = useState(false)
  const [testing, setTesting] = useState(false)

  const mailQuery = useQuery({ queryKey: ["mail-config"], queryFn: fetchMailConfig })

  useEffect(() => {
    if (mailQuery.data) setForm(mailQuery.data)
  }, [mailQuery.data])

  const payload = useMemo<MailConfigPayload | null>(() => {
    if (!form) return null
    return {
      enabled: form.enabled,
      fromAddress: form.fromAddress,
      replyTo: form.replyTo ?? undefined,
      apiKey: apiKey || undefined,
      clearApiKey,
      baseUrl: form.baseUrl,
      dailyLimit: form.dailyLimit,
      perEmailDailyLimit: form.perEmailDailyLimit,
      perIpDailyLimit: form.perIpDailyLimit,
      cooldownSeconds: form.cooldownSeconds,
      codeTtlSeconds: form.codeTtlSeconds,
      maxAttempts: form.maxAttempts,
    }
  }, [form, apiKey, clearApiKey])

  const save = async () => {
    if (!payload) return
    setSaving(true)
    try {
      await updateMailConfig(payload)
      toast.success("邮件配置已保存，立即生效")
      setApiKey("")
      setClearApiKey(false)
      void queryClient.invalidateQueries({ queryKey: ["mail-config"] })
      void queryClient.invalidateQueries({ queryKey: ["notification-config"] })
    } finally {
      setSaving(false)
    }
  }

  const handleTest = async () => {
    if (!testEmail.trim()) {
      toast.error("请输入测试邮箱")
      return
    }
    setTesting(true)
    try {
      await sendTestMail(testEmail.trim())
      toast.success("测试邮件已发送")
    } finally {
      setTesting(false)
    }
  }

  if (mailQuery.isError) {
    return (
      <Card>
        <CardContent>
          <QueryErrorState
            title="邮件配置加载失败"
            description="暂时无法读取邮件服务配置，请稍后重试。"
            onRetry={() => void mailQuery.refetch()}
          />
        </CardContent>
      </Card>
    )
  }

  if (!form) return <Card><CardContent className="py-8 text-center text-[12px] text-muted-foreground">加载中…</CardContent></Card>

  return (
    <div className="grid gap-4 xl:grid-cols-[1fr_360px]">
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Mail className="size-4 text-primary" /> Resend 邮件服务
            <Badge variant={form.enabled ? "success" : "muted"}>{form.enabled ? "已启用" : "未启用"}</Badge>
          </CardTitle>
        </CardHeader>
        <CardContent className="grid gap-5">
          <FormSection title="基础配置">
            <FormGrid>
              <Field label="启用邮件">
                <div className="flex h-9 items-center gap-2 rounded-md border border-input bg-card px-3">
                  <Switch
                    checked={form.enabled}
                    onCheckedChange={(checked) => setForm((current) => (current ? { ...current, enabled: checked } : current))}
                  />
                  <span className="text-[12px] text-muted-foreground">{form.enabled ? "启用" : "关闭"}</span>
                </div>
              </Field>
              <Field label="API 地址" required>
                <Input
                  value={form.baseUrl}
                  onChange={(event) => setForm((current) => (current ? { ...current, baseUrl: event.target.value } : current))}
                />
              </Field>
              <Field label="发件人" required hint="例如 FMS <no-reply@example.com>">
                <Input
                  value={form.fromAddress}
                  onChange={(event) => setForm((current) => (current ? { ...current, fromAddress: event.target.value } : current))}
                />
              </Field>
              <Field label="回复地址">
                <Input
                  value={form.replyTo ?? ""}
                  onChange={(event) => setForm((current) => (current ? { ...current, replyTo: event.target.value } : current))}
                  placeholder="选填"
                />
              </Field>
              <Field label="API Key" hint={form.apiKeyConfigured ? `已配置：${form.apiKeyMasked}；留空保持不变` : "未配置"}>
                <Input
                  type="password"
                  value={apiKey}
                  onChange={(event) => setApiKey(event.target.value)}
                  placeholder="re_..."
                  disabled={clearApiKey}
                />
              </Field>
              <Field label="清除 API Key">
                <div className="flex h-9 items-center gap-2 rounded-md border border-input bg-card px-3">
                  <Switch checked={clearApiKey} onCheckedChange={setClearApiKey} />
                  <span className="text-[12px] text-muted-foreground">{clearApiKey ? "将清空" : "保留"}</span>
                </div>
              </Field>
            </FormGrid>
          </FormSection>

          <FormSection title="发送限额">
            <FormGrid cols={3}>
              {[
                ["dailyLimit", "每日全局"],
                ["perEmailDailyLimit", "单邮箱每日"],
                ["perIpDailyLimit", "单 IP 每日"],
                ["cooldownSeconds", "同邮箱冷却（秒）"],
                ["codeTtlSeconds", "验证码有效期（秒）"],
                ["maxAttempts", "验证码最大尝试"],
              ].map(([key, label]) => (
                <Field key={key} label={label}>
                  <Input
                    type="number"
                    value={String((form as unknown as Record<string, number>)[key] ?? 0)}
                    onChange={(event) =>
                      setForm((current) =>
                        current ? { ...current, [key]: Number(event.target.value) } : current,
                      )
                    }
                  />
                </Field>
              ))}
            </FormGrid>
          </FormSection>

          <div className="flex items-center justify-between gap-3 border-t border-border pt-4">
            <div className="text-[11px] text-muted-foreground">
              {form.updateTime ? `最后更新 ${formatDateTime(form.updateTime)}` : "尚未保存过配置"}
            </div>
            <Button onClick={() => void save()} disabled={saving}>
              <Save /> {saving ? "保存中…" : "保存配置"}
            </Button>
          </div>
        </CardContent>
      </Card>

      <Card className="h-fit">
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Send className="size-4 text-primary" /> 发送测试邮件
          </CardTitle>
        </CardHeader>
        <CardContent className="grid gap-3">
          <Field label="接收邮箱">
            <Input value={testEmail} onChange={(event) => setTestEmail(event.target.value)} placeholder="you@example.com" />
          </Field>
          <Button variant="outline" onClick={() => void handleTest()} disabled={testing}>
            <Send /> {testing ? "发送中…" : "发送测试"}
          </Button>
          <div className="rounded-lg bg-muted/30 p-3 text-[10px] leading-relaxed text-muted-foreground">
            邮件关闭时，注册/找回密码验证码只写服务端日志，开发流程仍可继续；通知邮件会跳过发送。
          </div>
        </CardContent>
      </Card>
    </div>
  )
}

function SyncConfigCard() {
  const queryClient = useQueryClient()
  const { data: config, isLoading, isError, refetch } = useQuery({
    queryKey: ["system-sync-config"],
    queryFn: fetchSyncConfig,
  })

  const [siteName, setSiteName] = useState("kunrouter")
  const [baseUrl, setBaseUrl] = useState("")
  const [accessToken, setAccessToken] = useState("")
  const [apiUserId, setApiUserId] = useState("1")
  const [excludedUsers, setExcludedUsers] = useState("final,final_test,bot")
  const [autoSyncEnabled, setAutoSyncEnabled] = useState(true)
  const [clearToken, setClearToken] = useState(false)

  useEffect(() => {
    if (!config) return
    setSiteName(config.siteName || "kunrouter")
    setBaseUrl(config.baseUrl || "")
    setApiUserId(config.apiUserId || "1")
    setExcludedUsers(config.excludedUsers ?? "final,final_test,bot")
    setAutoSyncEnabled(config.autoSyncEnabled ?? true)
    setAccessToken("")
    setClearToken(false)
  }, [config])

  const saveMutation = useMutation({
    mutationFn: updateSyncConfig,
    onSuccess: () => {
      toast.success("数据同步配置已加密保存")
      setAccessToken("")
      setClearToken(false)
      queryClient.invalidateQueries({ queryKey: ["system-sync-config"] })
    },
  })

  const testMutation = useMutation({
    mutationFn: testSyncConfig,
    onSuccess: (res) => {
      toast.success(res.message || "站点连接成功")
    },
  })

  if (isError) {
    return (
      <Card>
        <CardContent>
          <QueryErrorState
            title="数据同步配置加载失败"
            description="暂时无法读取站点连接配置，请稍后重试。"
            onRetry={() => void refetch()}
          />
        </CardContent>
      </Card>
    )
  }

  if (isLoading || !config) {
    return (
      <Card>
        <CardContent className="py-10 text-center text-[12px] text-muted-foreground">
          加载数据同步配置…
        </CardContent>
      </Card>
    )
  }

  return (
    <Card>
      <CardHeader>
        <div className="flex flex-wrap items-center justify-between gap-2">
          <CardTitle className="flex items-center gap-2">
            <Link2 className="size-4 text-primary" /> 站点数据源配置（NewAPI / kunrouter）
          </CardTitle>
          <div className="flex items-center gap-2">
            <Badge variant={config.tokenConfigured ? "secondary" : "outline"}>
              <ShieldCheck className="mr-1 size-3" />
              {config.tokenConfigured ? "Token 已加密存储 (AES-256-GCM)" : "未配置 Token"}
            </Badge>
          </div>
        </div>
      </CardHeader>
      <CardContent className="grid gap-5">
        <FormSection
          title="连接凭证"
          description="Token 在写入数据库前使用 AES-256-GCM 二次加密存储，界面仅回显脱敏掩码。"
        >
          <FormGrid>
            <Field label="站点 BaseURL" hint="例如 https://wcnmb.fun（不含末尾斜杠）">
              <Input
                value={baseUrl}
                onChange={(e) => setBaseUrl(e.target.value)}
                placeholder="https://wcnmb.fun"
              />
            </Field>
            <Field label="站点名称标识" hint="用于归属收入与签到记录，默认 kunrouter">
              <Input
                value={siteName}
                onChange={(e) => setSiteName(e.target.value)}
                placeholder="kunrouter"
              />
            </Field>
          </FormGrid>

          <FormGrid>
            <Field
              label="Access Token"
              hint={
                config.tokenConfigured && !clearToken
                  ? `当前已配置：${config.tokenMasked}（留空则保持不变）`
                  : "填写 NewAPI 管理员 Access Token"
              }
            >
              <div className="flex gap-2">
                <Input
                  type="password"
                  value={accessToken}
                  onChange={(e) => {
                    setAccessToken(e.target.value)
                    if (e.target.value) setClearToken(false)
                  }}
                  placeholder={config.tokenConfigured ? "输入新 Token 以覆盖" : "输入 Access Token"}
                />
                {config.tokenConfigured && (
                  <Button
                    type="button"
                    variant={clearToken ? "destructive" : "outline"}
                    size="sm"
                    onClick={() => {
                      setClearToken(!clearToken)
                      setAccessToken("")
                    }}
                  >
                    {clearToken ? "撤销清空" : "清空"}
                  </Button>
                )}
              </div>
            </Field>
            <Field label="New-Api-User" hint="NewAPI 管理接口请求头用户 ID，默认 1">
              <Input
                value={apiUserId}
                onChange={(e) => setApiUserId(e.target.value)}
                placeholder="1"
              />
            </Field>
          </FormGrid>

          <Field
            label="排除内部测试账号"
            hint="逗号分隔用户名（不区分大小写），站点收入同步时将自动跳过这些账号的记录"
          >
            <Input
              value={excludedUsers}
              onChange={(e) => setExcludedUsers(e.target.value)}
              placeholder="final,final_test,bot"
            />
          </Field>

          <div className="flex items-center justify-between gap-4 rounded-lg border border-border px-3.5 py-2.5">
            <div>
              <div className="text-[12px] font-medium">定时自动同步</div>
              <div className="text-[11px] text-muted-foreground">
                开启后每天 02:00 / 08:00 / 14:00 / 20:00 自动拉取站点收入与签到奖励
              </div>
            </div>
            <Switch checked={autoSyncEnabled} onCheckedChange={setAutoSyncEnabled} />
          </div>
        </FormSection>

        {config.lastSyncMessage && (
          <div className="rounded-lg border border-border bg-muted/30 px-3.5 py-2.5 text-[12px]">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="font-medium">
                最近同步状态：{config.lastSyncStatus === "SUCCESS" ? "成功" : "失败"}
              </span>
              {config.lastSyncAt && (
                <span className="text-[11px] text-muted-foreground">
                  {formatDateTime(config.lastSyncAt)}
                </span>
              )}
            </div>
            <div className="mt-1 text-muted-foreground">{config.lastSyncMessage}</div>
          </div>
        )}

        <div className="flex flex-wrap items-center justify-between gap-3 border-t border-border pt-4">
          <Button
            type="button"
            variant="outline"
            disabled={testMutation.isPending}
            onClick={() =>
              testMutation.mutate({
                baseUrl: baseUrl.trim(),
                accessToken: accessToken.trim() || undefined,
                apiUserId: apiUserId.trim() || "1",
              })
            }
          >
            <ServerCog /> {testMutation.isPending ? "测试中…" : "测试连接"}
          </Button>
          <div className="flex items-center gap-3">
            <span className="text-[11px] text-muted-foreground">
              {config.updateTime ? `最后更新 ${formatDateTime(config.updateTime)}` : ""}
            </span>
            <Button
              type="button"
              disabled={saveMutation.isPending}
              onClick={() =>
                saveMutation.mutate({
                  siteName: siteName.trim() || "kunrouter",
                  baseUrl: baseUrl.trim(),
                  accessToken: accessToken.trim() || undefined,
                  clearToken,
                  apiUserId: apiUserId.trim() || "1",
                  excludedUsers: excludedUsers.trim(),
                  autoSyncEnabled,
                })
              }
            >
              <Save /> {saveMutation.isPending ? "保存中…" : "保存配置"}
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>
  )
}
