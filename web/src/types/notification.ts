export interface NotificationRuleVO {
  eventType: string
  label: string
  description: string
  emailEnabled: boolean
  gotifyEnabled: boolean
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
  rules: Array<{
    eventType: string
    emailEnabled: boolean
    gotifyEnabled: boolean
  }>
}
