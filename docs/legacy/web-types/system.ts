export interface RoleBriefVO {
  roleId: string
  roleCode: string
  roleName: string
}

export interface MemberVO {
  userId: string
  username: string
  nickname: string
  nicknameInTenant: string | null
  avatar: string | null
  status: number
  joinTime: string | null
  roles: RoleBriefVO[]
}

export interface RoleVO {
  id: string
  roleCode: string
  roleName: string
  dataScope: string
  system: boolean
  status: number
  memberCount: number
  permissionIds: string[]
  permissionCodes: string[]
}

export interface PermissionVO {
  id: string
  permCode: string
  permName: string
  module: string
  permType: string
}

export interface InviteVO {
  id: string
  inviteCode: string
  roleId: string
  roleName: string | null
  maxUses: number
  usedCount: number
  expireTime: string
  status: number
}

export interface MemberAddPayload {
  username: string
  nicknameInTenant?: string
  roleIds: string[]
}

export interface RolePayload {
  roleCode?: string
  roleName: string
  dataScope: string
  permissionIds: string[]
}

export interface InvitePayload {
  roleId: string
  expireDays: number
  maxUses: number
}
