export interface ApiResult<T> {
  code: number
  message: string
  data: T
  traceId?: string
  timestamp: number
}

export interface PageResult<T> {
  records: T[]
  total: number
  current: number
  size: number
  pages: number
}

export interface TenantVO {
  tenantId: string
  tenantCode: string
  tenantName: string
  roles: string[]
}

export interface LoginVO {
  token: string
  userId: string
  nickname: string
  tenantId: string | null
  tenantName: string | null
  roles: string[]
  permissions: string[]
  needSelectTenant: boolean
  tenants: TenantVO[]
}

export interface CurrentUserVO {
  userId: string
  username: string
  nickname: string
  platformAdmin: boolean
  tenantId: string | null
  tenantName: string | null
  roles: string[]
  permissions: string[]
}

/** 登录设备摘要，key 是 token 指纹，不是 token 本身 */
export interface SessionInfoVO {
  key: string
  ip: string
  userAgent: string
  /** 旧版本签发的会话没有元信息，此时为 null */
  createdAt: string | null
  current: boolean
}

export interface LoginPayload {
  username: string
  password: string
}

export interface RegisterPayload {
  email: string
  code: string
  username: string
  password: string
  nickname?: string
  inviteCode?: string
}

export interface InvitePreviewVO {
  tenantName: string
  roleName: string
  expireTime: string
}
