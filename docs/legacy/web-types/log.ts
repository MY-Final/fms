export interface OperationLogVO {
  id: string
  userId: string | null
  username: string | null
  module: string
  action: string
  method: string
  path: string
  ip: string | null
  userAgent: string | null
  requestSummary: string | null
  success: number
  errorMessage: string | null
  durationMs: number
  operTime: string
}

export interface LoginLogVO {
  id: string
  userId: string | null
  username: string
  loginType: string
  success: number
  message: string | null
  ip: string | null
  ipLocation: string | null
  userAgent: string | null
  loginTime: string
}

export interface OperationLogQuery {
  current: number
  size: number
  keyword?: string
  module?: string
  success?: number
  fromDate?: string
  toDate?: string
}

export interface LoginLogQuery {
  current: number
  size: number
  keyword?: string
  success?: number
  fromDate?: string
  toDate?: string
}
