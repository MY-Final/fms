import { api } from "./http"
import type { PageResult } from "@/types/api"
import type {
  InboxItemVO,
  NotificationConfigPayload,
  NotificationConfigVO,
  ReminderPayload,
  ReminderVO,
} from "@/types/notification"

export const fetchNotificationConfig = () => api.get<NotificationConfigVO>("/system/notifications")

export const updateNotificationConfig = (payload: NotificationConfigPayload) =>
  api.put<void>("/system/notifications", payload)

export const remindNow = () => api.post<void>("/system/notifications/remind")

export const testGotify = () => api.post<void>("/system/notifications/test/gotify")

export const testNotificationChannel = (channel: string) =>
  api.post<void>(`/system/notifications/test/${channel.toLowerCase()}`)

export const fetchInbox = (params?: {
  current?: number
  size?: number
  status?: "all" | "unread"
  keyword?: string
  eventType?: string
  fromDate?: string
  toDate?: string
}) => api.get<PageResult<InboxItemVO>>("/system/inbox", { params })

export const fetchInboxUnreadCount = () =>
  api.get<{ count: number }>("/system/inbox/unread-count")

export const markInboxRead = (id: string) => api.put<void>(`/system/inbox/${id}/read`)

export const markAllInboxRead = () => api.put<void>("/system/inbox/read-all")

export const deleteInboxItem = (id: string) => api.delete<void>(`/system/inbox/${id}`)

export const fetchReminders = (params?: {
  current?: number
  size?: number
  keyword?: string
}) => api.get<PageResult<ReminderVO>>("/system/reminders", { params })

export const createReminder = (payload: ReminderPayload) =>
  api.post<string>("/system/reminders", payload)

export const updateReminder = (id: string, payload: ReminderPayload) =>
  api.put<void>(`/system/reminders/${id}`, payload)

export const toggleReminder = (id: string, enabled: boolean) =>
  api.put<void>(`/system/reminders/${id}/toggle`, { enabled })

export const deleteReminder = (id: string) => api.delete<void>(`/system/reminders/${id}`)
