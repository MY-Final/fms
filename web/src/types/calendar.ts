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

/** 日程联动的业务模块 */
export type TimelineModule = 'MEDICAL' | 'SUBSCRIPTION' | 'BILL' | 'RELAY' | 'SITE' | 'ASSET' | 'SHOPPING'

/** 事件类型：用于区分「已发生」与「待办」 */
export type TimelineKind =
  | 'MEDICAL_VISIT'
  | 'MEDICAL_FOLLOW_UP'
  | 'MEDICAL_BODY'
  | 'MEDICAL_BODY_GOAL'
  | 'MEDICAL_BIRTHDAY'
  | 'SUBSCRIPTION_EXPIRE'
  | 'SUBSCRIPTION_PAYMENT'
  | 'BILL_DUE'
  | 'BILL_PAYMENT'
  | 'RELAY_RECHARGE'
  | 'RELAY_SETTLE'
  | 'SITE_REVENUE'
  | 'SITE_CHECKIN'
  | 'SITE_COST_PAYMENT'
  | 'SITE_COST_EXPIRE'
  | 'ASSET_PURCHASE'
  | 'ASSET_WARRANTY'
  | 'ASSET_EXPIRE'
  | 'SHOPPING_PURCHASED'
  | 'SHOPPING_STOCKED'

export interface TimelineEvent {
  date: string
  time: string | null
  module: TimelineModule
  kind: TimelineKind
  title: string
  subtitle: string | null
  amount: number | null
  currency: string | null
  sourceId: string
  linkPath: string
  past: boolean
}

export interface TimelineModuleCount {
  module: TimelineModule
  label: string
  count: number
}

export interface TimelineResult {
  startDate: string
  endDate: string
  items: TimelineEvent[]
  modules: TimelineModuleCount[]
}

export interface TimelineQuery {
  startDate?: string
  endDate?: string
}
