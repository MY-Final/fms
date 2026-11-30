import { api } from './http'
import type {
  CurrentUserVO,
  InvitePreviewVO,
  LoginPayload,
  LoginVO,
  RegisterPayload,
  SessionInfoVO,
  TenantVO,
} from '@/types/api'

export const login = (payload: LoginPayload) => api.post<LoginVO>('/auth/login', payload)

export const register = (payload: RegisterPayload) => api.post<LoginVO>('/auth/register', payload)

export const sendRegisterCode = (email: string) =>
  api.post<void>('/auth/register/code', { email })

export const sendResetCode = (email: string) => api.post<void>('/auth/password/code', { email })

export const me = () => api.get<CurrentUserVO>('/auth/me')

export const updateProfile = (payload: { nickname: string }) =>
  api.put<void>('/auth/profile', payload)

export const fetchSessions = () => api.get<SessionInfoVO[]>('/auth/sessions')

export const logoutOtherSessions = () => api.post<number>('/auth/sessions/logout-others')

export const myTenants = () => api.get<TenantVO[]>('/auth/tenants')

export const switchTenant = (tenantId: string) =>
  api.post<LoginVO>('/auth/tenant/switch', { tenantId })

export const logout = () => api.post<void>('/auth/logout')

export const changePassword = (payload: { oldPassword: string; newPassword: string }) =>
  api.post<void>('/auth/password/change', payload)

export const previewInvite = (code: string) =>
  api.get<InvitePreviewVO>(`/auth/invites/${encodeURIComponent(code)}`)

export const acceptInvite = (code: string) =>
  api.post<void>(`/auth/invites/${encodeURIComponent(code)}/accept`)

export const resetPassword = (payload: { email: string; code: string; newPassword: string }) =>
  api.post<void>("/auth/password/reset", payload)
