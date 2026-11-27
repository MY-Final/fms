import { api } from './http'
import type { NotificationConfigPayload, NotificationConfigVO } from '@/types/notification'

export const fetchNotificationConfig = () => api.get<NotificationConfigVO>('/system/notifications')

export const updateNotificationConfig = (payload: NotificationConfigPayload) =>
  api.put<void>('/system/notifications', payload)

export const remindNow = () => api.post<void>('/system/notifications/remind')

export const testGotify = () => api.post<void>('/system/notifications/test/gotify')
