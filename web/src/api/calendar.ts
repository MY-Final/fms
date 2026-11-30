import { api } from './http'
import type {
  CalendarItemPayload,
  CalendarItemQuery,
  CalendarItemVO,
  CalendarStatus,
  TimelineQuery,
  TimelineResult,
} from '@/types/calendar'

export const fetchCalendarItems = (query: CalendarItemQuery) =>
  api.get<CalendarItemVO[]>('/calendar/items', { params: query })

/** 聚合各模块业务事件（资产到期、账单应还、就诊、充值、收入等） */
export const fetchTimeline = (query: TimelineQuery) =>
  api.get<TimelineResult>('/calendar/timeline', { params: query })

export const createCalendarItem = (payload: CalendarItemPayload) =>
  api.post<string>('/calendar/items', payload)

export const updateCalendarItem = (id: string, payload: CalendarItemPayload) =>
  api.put<void>(`/calendar/items/${id}`, payload)

export const updateCalendarStatus = (id: string, status: CalendarStatus) =>
  api.put<void>(`/calendar/items/${id}/status`, { status })

export const deleteCalendarItem = (id: string) => api.delete<void>(`/calendar/items/${id}`)
