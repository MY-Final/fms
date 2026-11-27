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
