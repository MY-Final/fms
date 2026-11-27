export type CalendarItemType = 'EVENT' | 'TASK'
export type CalendarStatus = 'OPEN' | 'DONE' | 'CANCELLED'
export type CalendarPriority = 'LOW' | 'NORMAL' | 'HIGH'

export interface CalendarItemVO {
  id: string
  itemType: CalendarItemType
  title: string
  description: string | null
  startTime: string
  endTime: string | null
  allDay: boolean
  status: CalendarStatus
  priority: CalendarPriority
  color: string | null
  createTime: string | null
  updateTime: string | null
}

export interface CalendarItemPayload {
  itemType: CalendarItemType
  title: string
  description?: string
  startTime: string
  endTime?: string | null
  allDay: boolean
  status: CalendarStatus
  priority: CalendarPriority
  color?: string | null
}

export interface CalendarItemQuery {
  startDate?: string
  endDate?: string
  itemType?: CalendarItemType
  status?: CalendarStatus
  keyword?: string
}
