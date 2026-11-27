import { api } from './http'
import type { MailConfigPayload, MailConfigVO } from '@/types/mail'

export const fetchMailConfig = () => api.get<MailConfigVO>('/system/mail')

export const updateMailConfig = (payload: MailConfigPayload) =>
  api.put<void>('/system/mail', payload)

export const sendTestMail = (email: string) =>
  api.post<void>('/system/mail/test', { email })
