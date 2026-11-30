import { api } from './http'
import type {
  InvitePayload,
  InviteVO,
  MemberAddPayload,
  MemberVO,
  PermissionVO,
  RolePayload,
  RoleVO,
} from '@/types/system'

export const fetchMembers = () => api.get<MemberVO[]>('/tenant/members')

export const renameTenant = (tenantName: string) =>
  api.put<void>('/tenant/info', { tenantName })

export const transferOwner = (userId: string) =>
  api.put<void>('/tenant/owner', { userId })

export const leaveTenant = () => api.delete<void>('/tenant/members/me')

export const addMember = (payload: MemberAddPayload) =>
  api.post<void>('/tenant/members', payload)

export const updateMemberRoles = (userId: string, roleIds: string[]) =>
  api.put<void>(`/tenant/members/${userId}/roles`, { roleIds })

export const removeMember = (userId: string) => api.delete<void>(`/tenant/members/${userId}`)

export const fetchRoles = () => api.get<RoleVO[]>('/tenant/roles')

export const fetchPermissions = () => api.get<PermissionVO[]>('/tenant/permissions')

export const createRole = (payload: RolePayload) => api.post<string>('/tenant/roles', payload)

export const updateRole = (roleId: string, payload: RolePayload) =>
  api.put<void>(`/tenant/roles/${roleId}`, payload)

export const deleteRole = (roleId: string) => api.delete<void>(`/tenant/roles/${roleId}`)

export const fetchInvites = () => api.get<InviteVO[]>('/tenant/invites')

export const createInvite = (payload: InvitePayload) =>
  api.post<string>('/tenant/invites', payload)

export const revokeInvite = (inviteId: string) => api.delete<void>(`/tenant/invites/${inviteId}`)
