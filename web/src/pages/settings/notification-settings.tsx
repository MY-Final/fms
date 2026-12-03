import { useEffect, useState } from "react"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import { BellRing, Save, Send } from "lucide-react"
import { toast } from "sonner"

import {
  fetchNotificationConfig,
  remindNow,
  testNotificationChannel,
  updateNotificationConfig,
} from "@/api/notification"
import { Field } from "@/components/shared/form"
import { QueryErrorState } from "@/components/shared/query-error-state"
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
import { Skeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { formatDateTime } from "@/lib/format"
import type {
  NotificationChannelCode,
  NotificationConfigPayload,
  NotificationConfigVO,
} from "@/types/notification"

const channelColumns: Array<{ key: NotificationChannelCode; label: string }> = [
  { key: "EMAIL", label: "邮件" },
  { key: "GOTIFY", label: "Gotify" },
  { key: "WECOM", label: "企微" },
  { key: "TELEGRAM", label: "Telegram" },
  { key: "BARK", label: "Bark" },
  { key: "NTFY", label: "ntfy" },
  { key: "WEBHOOK", label: "Webhook" },
]

interface SecretDraft {
  gotifyToken: string
  clearGotifyToken: boolean
  wecomWebhook: string
  clearWecomWebhook: boolean
  telegramBotToken: string
  clearTelegramBotToken: boolean
  barkDeviceKey: string
  clearBarkDeviceKey: boolean
  ntfyToken: string
  clearNtfyToken: boolean
  webhookUrl: string
  clearWebhookUrl: boolean
  webhookSecret: string
  clearWebhookSecret: boolean
}

const emptySecrets: SecretDraft = {
  gotifyToken: "",
  clearGotifyToken: false,
  wecomWebhook: "",
  clearWecomWebhook: false,
  telegramBotToken: "",
  clearTelegramBotToken: false,
  barkDeviceKey: "",
  clearBarkDeviceKey: false,
  ntfyToken: "",
  clearNtfyToken: false,
  webhookUrl: "",
  clearWebhookUrl: false,
  webhookSecret: "",
  clearWebhookSecret: false,
}

function SecretField({
  label,
  configured,
  masked,
  value,
  clear,
  placeholder = "留空保持不变",
  onChangeValue,
  onChangeClear,
}: {
  label: string
  configured: boolean
  masked: string
  value: string
  clear: boolean
  placeholder?: string
  onChangeValue: (v: string) => void
  onChangeClear: (c: boolean) => void
}) {
  return (
    <Field label={label} hint={configured ? `已配置：${masked}` : "未配置"}>
      <div className="flex items-center gap-2">
        <Input
          type="password"
          value={value}
          onChange={(e) => onChangeValue(e.target.value)}
          placeholder={placeholder}
          disabled={clear}
          className="flex-1"
        />
        {configured && (
          <Button
            type="button"
            variant={clear ? "destructive" : "outline"}
            size="sm"
            onClick={() => onChangeClear(!clear)}
          >
            {clear ? "取消清除" : "清除"}
          </Button>
        )}
      </div>
    </Field>
  )
}

export function NotificationSettings() {
  const queryClient = useQueryClient()
  const [config, setConfig] = useState<NotificationConfigVO | null>(null)
  const [secrets, setSecrets] = useState<SecretDraft>(emptySecrets)
  const [rules, setRules] = useState<Record<string, Record<string, boolean>>>({})
  const [saving, setSaving] = useState(false)
  const [testingChannel, setTestingChannel] = useState<string | null>(null)

  const query = useQuery({
    queryKey: ["notification-config"],
    queryFn: fetchNotificationConfig,
  })

  useEffect(() => {
    if (!query.data) return
    setConfig(query.data)
    setRules(
      Object.fromEntries(
        query.data.rules.map((rule) => [
          rule.eventType,
          {
            EMAIL: rule.channels?.EMAIL ?? rule.emailEnabled,
            GOTIFY: rule.channels?.GOTIFY ?? rule.gotifyEnabled,
            WECOM: rule.channels?.WECOM ?? false,
            TELEGRAM: rule.channels?.TELEGRAM ?? false,
            BARK: rule.channels?.BARK ?? false,
            NTFY: rule.channels?.NTFY ?? false,
            WEBHOOK: rule.channels?.WEBHOOK ?? false,
          },
        ]),
      ),
    )
  }, [query.data])

  const buildPayload = (
    cfg: NotificationConfigVO,
    sec: SecretDraft,
    ruleMap: Record<string, Record<string, boolean>>,
  ): NotificationConfigPayload => ({
    emailEnabled: cfg.emailEnabled,
    notifyEmail: cfg.notifyEmail ?? undefined,
    reminderDays: cfg.reminderDays,
    gotifyEnabled: cfg.gotifyEnabled,
    gotifyUrl: cfg.gotifyUrl ?? undefined,
    gotifyToken: sec.gotifyToken || undefined,
    clearGotifyToken: sec.clearGotifyToken,
    gotifyPriority: cfg.gotifyPriority,
    wecomEnabled: cfg.wecomEnabled,
    wecomWebhook: sec.wecomWebhook || undefined,
    clearWecomWebhook: sec.clearWecomWebhook,
    telegramEnabled: cfg.telegramEnabled,
    telegramBotToken: sec.telegramBotToken || undefined,
    clearTelegramBotToken: sec.clearTelegramBotToken,
    telegramChatId: cfg.telegramChatId ?? undefined,
    barkEnabled: cfg.barkEnabled,
    barkUrl: cfg.barkUrl ?? undefined,
    barkDeviceKey: sec.barkDeviceKey || undefined,
    clearBarkDeviceKey: sec.clearBarkDeviceKey,
    ntfyEnabled: cfg.ntfyEnabled,
    ntfyServer: cfg.ntfyServer ?? undefined,
    ntfyTopic: cfg.ntfyTopic ?? undefined,
    ntfyToken: sec.ntfyToken || undefined,
    clearNtfyToken: sec.clearNtfyToken,
    webhookEnabled: cfg.webhookEnabled,
    webhookUrl: sec.webhookUrl || undefined,
    clearWebhookUrl: sec.clearWebhookUrl,
    webhookSecret: sec.webhookSecret || undefined,
    clearWebhookSecret: sec.clearWebhookSecret,
    rules: Object.entries(ruleMap).map(([eventType, channels]) => ({
      eventType,
      emailEnabled: Boolean(channels.EMAIL),
      gotifyEnabled: Boolean(channels.GOTIFY),
      channels,
    })),
  })

  const save = async () => {
    if (!config) return
    setSaving(true)
    try {
      await updateNotificationConfig(buildPayload(config, secrets, rules))
      toast.success("通知配置已保存")
      setSecrets(emptySecrets)
      void queryClient.invalidateQueries({ queryKey: ["notification-config"] })
    } catch {
      // http 已提示
    } finally {
      setSaving(false)
    }
  }

  const handleToggleRule = (eventType: string, channel: string, checked: boolean) => {
    setRules((prev) => ({
      ...prev,
      [eventType]: {
        ...(prev[eventType] ?? {}),
        [channel]: checked,
      },
    }))
  }

  const handleTestChannel = async (channel: NotificationChannelCode, label: string) => {
    setTestingChannel(channel)
    try {
      await testNotificationChannel(channel)
      toast.success(`${label} 测试消息已发送`)
    } catch {
      // http 已提示
    } finally {
      setTestingChannel(null)
    }
  }

  const handleRemind = async () => {
    try {
      await remindNow()
      toast.success("已触发一次到期检查，站内通知将按今日去重生成")
      void queryClient.invalidateQueries({ queryKey: ["inbox"] })
      void queryClient.invalidateQueries({ queryKey: ["inbox-unread"] })
    } catch {
      // http 已提示
    }
  }

  if (query.isLoading) {
    return (
      <div className="grid gap-4" aria-label="通知配置加载中">
        <div className="grid gap-4 md:grid-cols-2">
          {Array.from({ length: 4 }).map((_, index) => (
            <Card key={index}>
              <CardHeader>
                <Skeleton className="h-5 w-32" />
              </CardHeader>
              <CardContent className="grid gap-3">
                <Skeleton className="h-9 w-full" />
                <Skeleton className="h-9 w-full" />
              </CardContent>
            </Card>
          ))}
        </div>
        <Card>
          <CardHeader>
            <Skeleton className="h-5 w-40" />
          </CardHeader>
          <CardContent>
            <Skeleton className="h-64 w-full" />
          </CardContent>
        </Card>
      </div>
    )
  }

  if (query.isError) {
    return <QueryErrorState onRetry={() => void query.refetch()} />
  }

  if (!config) return null

  return (
    <div className="grid gap-4">
      <div className="grid gap-4 md:grid-cols-2">
        {/* 1. 邮件 */}
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-3">
            <CardTitle className="flex items-center gap-2 text-sm">
              邮件通知
              <Badge variant={config.mailReady ? "success" : "muted"}>
                {config.mailReady ? "邮件服务就绪" : "未就绪"}
              </Badge>
            </CardTitle>
            <Switch
              checked={config.emailEnabled}
              onCheckedChange={(checked) =>
                setConfig((c) => (c ? { ...c, emailEnabled: checked } : c))
              }
            />
          </CardHeader>
          <CardContent className="grid gap-3">
            <Field label="通知邮箱">
              <Input
                value={config.notifyEmail ?? ""}
                onChange={(e) =>
                  setConfig((c) => (c ? { ...c, notifyEmail: e.target.value } : c))
                }
                placeholder="owner@example.com"
              />
            </Field>
            <Field label="全局提前提醒天数（1-30 天）">
              <Input
                type="number"
                min={1}
                max={30}
                value={config.reminderDays}
                onChange={(e) =>
                  setConfig((c) => (c ? { ...c, reminderDays: Number(e.target.value) } : c))
                }
              />
            </Field>
          </CardContent>
        </Card>

        {/* 2. Gotify */}
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-3">
            <CardTitle className="text-sm">Gotify</CardTitle>
            <div className="flex items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={testingChannel === "GOTIFY"}
                onClick={() => void handleTestChannel("GOTIFY", "Gotify")}
              >
                <Send className="size-3.5" /> 测试
              </Button>
              <Switch
                checked={config.gotifyEnabled}
                onCheckedChange={(checked) =>
                  setConfig((c) => (c ? { ...c, gotifyEnabled: checked } : c))
                }
              />
            </div>
          </CardHeader>
          <CardContent className="grid gap-3">
            <Field label="Gotify 地址">
              <Input
                value={config.gotifyUrl ?? ""}
                onChange={(e) =>
                  setConfig((c) => (c ? { ...c, gotifyUrl: e.target.value } : c))
                }
                placeholder="https://gotify.example.com"
              />
            </Field>
            <SecretField
              label="Gotify Token"
              configured={config.gotifyTokenConfigured}
              masked={config.gotifyTokenMasked}
              value={secrets.gotifyToken}
              clear={secrets.clearGotifyToken}
              onChangeValue={(v) => setSecrets((s) => ({ ...s, gotifyToken: v }))}
              onChangeClear={(c) => setSecrets((s) => ({ ...s, clearGotifyToken: c }))}
            />
            <Field label="优先级">
              <Select
                value={String(config.gotifyPriority)}
                onValueChange={(value) =>
                  setConfig((c) => (c ? { ...c, gotifyPriority: Number(value) } : c))
                }
              >
                <SelectTrigger className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {Array.from({ length: 11 }).map((_, idx) => (
                    <SelectItem key={idx} value={String(idx)}>
                      {idx}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
          </CardContent>
        </Card>

        {/* 3. 企业微信 */}
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-3">
            <CardTitle className="text-sm">企业微信机器人</CardTitle>
            <div className="flex items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={testingChannel === "WECOM"}
                onClick={() => void handleTestChannel("WECOM", "企业微信")}
              >
                <Send className="size-3.5" /> 测试
              </Button>
              <Switch
                checked={config.wecomEnabled}
                onCheckedChange={(checked) =>
                  setConfig((c) => (c ? { ...c, wecomEnabled: checked } : c))
                }
              />
            </div>
          </CardHeader>
          <CardContent className="grid gap-3">
            <SecretField
              label="Webhook 地址"
              configured={config.wecomWebhookConfigured}
              masked={config.wecomWebhookMasked}
              value={secrets.wecomWebhook}
              clear={secrets.clearWecomWebhook}
              placeholder="https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=..."
              onChangeValue={(v) => setSecrets((s) => ({ ...s, wecomWebhook: v }))}
              onChangeClear={(c) => setSecrets((s) => ({ ...s, clearWecomWebhook: c }))}
            />
          </CardContent>
        </Card>

        {/* 4. Telegram */}
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-3">
            <CardTitle className="text-sm">Telegram Bot</CardTitle>
            <div className="flex items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={testingChannel === "TELEGRAM"}
                onClick={() => void handleTestChannel("TELEGRAM", "Telegram")}
              >
                <Send className="size-3.5" /> 测试
              </Button>
              <Switch
                checked={config.telegramEnabled}
                onCheckedChange={(checked) =>
                  setConfig((c) => (c ? { ...c, telegramEnabled: checked } : c))
                }
              />
            </div>
          </CardHeader>
          <CardContent className="grid gap-3">
            <SecretField
              label="Bot Token"
              configured={config.telegramBotTokenConfigured}
              masked={config.telegramBotTokenMasked}
              value={secrets.telegramBotToken}
              clear={secrets.clearTelegramBotToken}
              onChangeValue={(v) => setSecrets((s) => ({ ...s, telegramBotToken: v }))}
              onChangeClear={(c) => setSecrets((s) => ({ ...s, clearTelegramBotToken: c }))}
            />
            <Field label="Chat ID">
              <Input
                value={config.telegramChatId ?? ""}
                onChange={(e) =>
                  setConfig((c) => (c ? { ...c, telegramChatId: e.target.value } : c))
                }
                placeholder="-1001234567890"
              />
            </Field>
          </CardContent>
        </Card>

        {/* 5. Bark */}
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-3">
            <CardTitle className="text-sm">Bark</CardTitle>
            <div className="flex items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={testingChannel === "BARK"}
                onClick={() => void handleTestChannel("BARK", "Bark")}
              >
                <Send className="size-3.5" /> 测试
              </Button>
              <Switch
                checked={config.barkEnabled}
                onCheckedChange={(checked) =>
                  setConfig((c) => (c ? { ...c, barkEnabled: checked } : c))
                }
              />
            </div>
          </CardHeader>
          <CardContent className="grid gap-3">
            <Field label="Bark 服务地址">
              <Input
                value={config.barkUrl ?? ""}
                onChange={(e) =>
                  setConfig((c) => (c ? { ...c, barkUrl: e.target.value } : c))
                }
                placeholder="https://api.day.app"
              />
            </Field>
            <SecretField
              label="Device Key"
              configured={config.barkDeviceKeyConfigured}
              masked={config.barkDeviceKeyMasked}
              value={secrets.barkDeviceKey}
              clear={secrets.clearBarkDeviceKey}
              onChangeValue={(v) => setSecrets((s) => ({ ...s, barkDeviceKey: v }))}
              onChangeClear={(c) => setSecrets((s) => ({ ...s, clearBarkDeviceKey: c }))}
            />
          </CardContent>
        </Card>

        {/* 6. ntfy */}
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-3">
            <CardTitle className="text-sm">ntfy</CardTitle>
            <div className="flex items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={testingChannel === "NTFY"}
                onClick={() => void handleTestChannel("NTFY", "ntfy")}
              >
                <Send className="size-3.5" /> 测试
              </Button>
              <Switch
                checked={config.ntfyEnabled}
                onCheckedChange={(checked) =>
                  setConfig((c) => (c ? { ...c, ntfyEnabled: checked } : c))
                }
              />
            </div>
          </CardHeader>
          <CardContent className="grid gap-3">
            <Field label="ntfy 服务地址">
              <Input
                value={config.ntfyServer ?? ""}
                onChange={(e) =>
                  setConfig((c) => (c ? { ...c, ntfyServer: e.target.value } : c))
                }
                placeholder="https://ntfy.sh"
              />
            </Field>
            <Field label="Topic">
              <Input
                value={config.ntfyTopic ?? ""}
                onChange={(e) =>
                  setConfig((c) => (c ? { ...c, ntfyTopic: e.target.value } : c))
                }
                placeholder="fms-alerts"
              />
            </Field>
            <SecretField
              label="Access Token（可选）"
              configured={config.ntfyTokenConfigured}
              masked={config.ntfyTokenMasked}
              value={secrets.ntfyToken}
              clear={secrets.clearNtfyToken}
              onChangeValue={(v) => setSecrets((s) => ({ ...s, ntfyToken: v }))}
              onChangeClear={(c) => setSecrets((s) => ({ ...s, clearNtfyToken: c }))}
            />
          </CardContent>
        </Card>

        {/* 7. 通用 Webhook */}
        <Card className="md:col-span-2">
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-3">
            <CardTitle className="text-sm">通用 Webhook</CardTitle>
            <div className="flex items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={testingChannel === "WEBHOOK"}
                onClick={() => void handleTestChannel("WEBHOOK", "Webhook")}
              >
                <Send className="size-3.5" /> 测试
              </Button>
              <Switch
                checked={config.webhookEnabled}
                onCheckedChange={(checked) =>
                  setConfig((c) => (c ? { ...c, webhookEnabled: checked } : c))
                }
              />
            </div>
          </CardHeader>
          <CardContent className="grid gap-3 md:grid-cols-2">
            <SecretField
              label="Webhook URL"
              configured={config.webhookUrlConfigured}
              masked={config.webhookUrlMasked}
              value={secrets.webhookUrl}
              clear={secrets.clearWebhookUrl}
              placeholder="https://example.com/webhook"
              onChangeValue={(v) => setSecrets((s) => ({ ...s, webhookUrl: v }))}
              onChangeClear={(c) => setSecrets((s) => ({ ...s, clearWebhookUrl: c }))}
            />
            <SecretField
              label="签名密钥 Secret（可选，用于 X-FMS-Signature）"
              configured={config.webhookSecretConfigured}
              masked={config.webhookSecretMasked}
              value={secrets.webhookSecret}
              clear={secrets.clearWebhookSecret}
              onChangeValue={(v) => setSecrets((s) => ({ ...s, webhookSecret: v }))}
              onChangeClear={(c) => setSecrets((s) => ({ ...s, clearWebhookSecret: c }))}
            />
          </CardContent>
        </Card>
      </div>

      {/* 事件规则矩阵 */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2 text-sm">
            <BellRing className="size-4 text-primary" /> 事件规则矩阵
          </CardTitle>
        </CardHeader>
        <CardContent className="grid gap-4">
          <p className="text-[12px] text-muted-foreground">规则变更需点击“保存配置”后生效。</p>
          <div className="overflow-x-auto rounded-lg border border-border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="min-w-[180px]">事件</TableHead>
                  {channelColumns.map((col) => (
                    <TableHead key={col.key} className="text-center">
                      {col.label}
                    </TableHead>
                  ))}
                </TableRow>
              </TableHeader>
              <TableBody>
                {config.rules.map((rule) => (
                  <TableRow key={rule.eventType}>
                    <TableCell>
                      <div className="text-[12px] font-medium">{rule.label}</div>
                      <div className="text-[10px] text-muted-foreground">{rule.description}</div>
                    </TableCell>
                    {channelColumns.map((col) => (
                      <TableCell key={col.key} className="text-center">
                        <div className="flex justify-center">
                          <Switch
                            checked={rules[rule.eventType]?.[col.key] ?? false}
                            disabled={saving}
                            onCheckedChange={(checked) =>
                              handleToggleRule(rule.eventType, col.key, checked)
                            }
                          />
                        </div>
                      </TableCell>
                    ))}
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>

          <div className="flex flex-wrap items-center justify-between gap-3 border-t border-border pt-4">
            <Button type="button" variant="outline" onClick={() => void handleRemind()}>
              <BellRing className="size-3.5" /> 立即检查每日提醒
            </Button>
            <div className="flex items-center gap-3">
              <span className="text-[11px] text-muted-foreground">
                {config.updateTime ? `最后更新 ${formatDateTime(config.updateTime)}` : "尚未保存"}
              </span>
              <Button type="button" onClick={() => void save()} disabled={saving}>
                <Save className="size-3.5" /> {saving ? "保存中…" : "保存配置"}
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
