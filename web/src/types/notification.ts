export type NotificationChannelCode =
  | "EMAIL"
  | "GOTIFY"
  | "WECOM"
  | "TELEGRAM"
  | "BARK"
  | "NTFY"
  | "WEBHOOK"

export interface NotificationRuleVO {
  eventType: string
  label: string
  description: string
  emailEnabled: boolean
  gotifyEnabled: boolean
  channels: Record<string, boolean>
}

export interface NotificationConfigVO {
  emailEnabled: boolean
  notifyEmail: string | null
  reminderDays: number
  gotifyEnabled: boolean
  gotifyUrl: string | null
  gotifyTokenMasked: string
  gotifyTokenConfigured: boolean
  gotifyPriority: number
  wecomEnabled: boolean
  wecomWebhookMasked: string
  wecomWebhookConfigured: boolean
  telegramEnabled: boolean
  telegramBotTokenMasked: string
  telegramBotTokenConfigured: boolean
  telegramChatId: string | null
  barkEnabled: boolean
  barkUrl: string | null
  barkDeviceKeyMasked: string
  barkDeviceKeyConfigured: boolean
  ntfyEnabled: boolean
  ntfyServer: string | null
  ntfyTopic: string | null
  ntfyTokenMasked: string
  ntfyTokenConfigured: boolean
  webhookEnabled: boolean
  webhookUrlMasked: string
  webhookUrlConfigured: boolean
  webhookSecretMasked: string
  webhookSecretConfigured: boolean
  mailReady: boolean
  rules: NotificationRuleVO[]
  updateTime: string | null
}

export interface NotificationConfigPayload {
  emailEnabled: boolean
  notifyEmail?: string
  reminderDays: number
  gotifyEnabled: boolean
  gotifyUrl?: string
  gotifyToken?: string
  clearGotifyToken: boolean
  gotifyPriority: number
  wecomEnabled: boolean
  wecomWebhook?: string
  clearWecomWebhook: boolean
  telegramEnabled: boolean
  telegramBotToken?: string
  clearTelegramBotToken: boolean
  telegramChatId?: string
  barkEnabled: boolean
  barkUrl?: string
  barkDeviceKey?: string
  clearBarkDeviceKey: boolean
  ntfyEnabled: boolean
  ntfyServer?: string
  ntfyTopic?: string
  ntfyToken?: string
  clearNtfyToken: boolean
  webhookEnabled: boolean
  webhookUrl?: string
  clearWebhookUrl: boolean
  webhookSecret?: string
  clearWebhookSecret: boolean
  rules: Array<{
    eventType: string
    emailEnabled?: boolean
    gotifyEnabled?: boolean
    channels: Record<string, boolean>
  }>
}

export interface InboxItemVO {
  id: string
  eventType: string
  eventLabel: string
  title: string
  content: string
  bizType: string | null
  bizId: string | null
  read: boolean
  readAt: string | null
  createTime: string
}

export type ReminderRepeatType = "NONE" | "DAILY" | "WEEKLY" | "MONTHLY" | "YEARLY"
export type ReminderNotifyScope = "SELF" | "TENANT"

export interface ReminderVO {
  id: string
  creatorUserId: string
  title: string
  content: string
  nextFireAt: string
  repeatType: ReminderRepeatType
  repeatUntil: string | null
  notifyScope: ReminderNotifyScope
  enabled: boolean
  lastFiredAt: string | null
  createTime: string
  updateTime: string
}

export interface ReminderPayload {
  title: string
  content: string
  nextFireAt: string
  repeatType: ReminderRepeatType
  repeatUntil?: string
  notifyScope: ReminderNotifyScope
  enabled?: boolean
}
