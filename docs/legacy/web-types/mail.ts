export interface MailConfigVO {
  enabled: boolean
  provider: string
  fromAddress: string
  replyTo: string | null
  apiKeyMasked: string
  apiKeyConfigured: boolean
  baseUrl: string
  dailyLimit: number
  perEmailDailyLimit: number
  perIpDailyLimit: number
  cooldownSeconds: number
  codeTtlSeconds: number
  maxAttempts: number
  updateTime: string | null
}

export interface MailConfigPayload {
  enabled: boolean
  fromAddress: string
  replyTo?: string
  apiKey?: string
  clearApiKey: boolean
  baseUrl: string
  dailyLimit: number
  perEmailDailyLimit: number
  perIpDailyLimit: number
  cooldownSeconds: number
  codeTtlSeconds: number
  maxAttempts: number
}
