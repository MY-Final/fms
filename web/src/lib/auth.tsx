import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react"
import { useNavigate } from "react-router-dom"
import { useQueryClient } from "@tanstack/react-query"

import { login as loginApi, logout as logoutApi, me, switchTenant as switchTenantApi } from "@/api/auth"
import { clearToken, getToken, setToken } from "@/api/http"
import type { CurrentUserVO } from "@/types/api"

type AuthContextValue = {
  user: CurrentUserVO | null
  token: string | null
  loading: boolean
  login: (username: string, password: string) => Promise<CurrentUserVO | null>
  adoptSession: (token: string) => Promise<CurrentUserVO | null>
  switchTenant: (tenantId: string) => Promise<CurrentUserVO | null>
  logout: () => Promise<void>
  refresh: () => Promise<CurrentUserVO | null>
  hasPermission: (permission?: string | string[]) => boolean
  clearSession: () => void
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<CurrentUserVO | null>(null)
  const [token, setTokenState] = useState<string | null>(() => getToken())
  const [loading, setLoading] = useState(true)
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const clearSession = useCallback(() => {
    clearToken()
    setTokenState(null)
    setUser(null)
    queryClient.clear()
  }, [queryClient])

  const refresh = useCallback(async () => {
    if (!getToken()) {
      setUser(null)
      return null
    }
    try {
      const current = await me()
      setUser(current)
      setTokenState(getToken())
      return current
    } catch {
      clearSession()
      return null
    }
  }, [clearSession])

  useEffect(() => {
    let cancelled = false
    const boot = async () => {
      if (!getToken()) {
        setLoading(false)
        return
      }
      try {
        const current = await me()
        if (!cancelled) setUser(current)
      } catch {
        if (!cancelled) clearSession()
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    void boot()
    return () => {
      cancelled = true
    }
  }, [clearSession])

  useEffect(() => {
    const handler = () => {
      clearSession()
      const redirect = encodeURIComponent(window.location.pathname + window.location.search)
      navigate(`/login?redirect=${redirect}`, { replace: true })
    }
    window.addEventListener("fms:unauthorized", handler)
    return () => window.removeEventListener("fms:unauthorized", handler)
  }, [clearSession, navigate, queryClient])

  const login = useCallback(
    async (username: string, password: string) => {
      const result = await loginApi({ username, password })
      queryClient.clear()
      setToken(result.token)
      setTokenState(result.token)
      const current = await refresh()
      return current
    },
    [queryClient, refresh],
  )

  const adoptSession = useCallback(
    async (nextToken: string) => {
      queryClient.clear()
      setToken(nextToken)
      setTokenState(nextToken)
      return refresh()
    },
    [queryClient, refresh],
  )

  const switchTenant = useCallback(
    async (tenantId: string) => {
      const result = await switchTenantApi(tenantId)
      setToken(result.token)
      setTokenState(result.token)
      const current = await refresh()
      queryClient.clear()
      return current
    },
    [queryClient, refresh],
  )

  const logout = useCallback(async () => {
    try {
      await logoutApi()
    } catch {
      // 当前 token 已经失效时也要继续清理本地会话
    }
    clearSession()
  }, [clearSession])

  const hasPermission = useCallback(
    (permission?: string | string[]) => {
      if (!permission) return true
      if (!user) return false
      const required = Array.isArray(permission) ? permission : [permission]
      return required.every((code) => user.permissions.includes(code))
    },
    [user],
  )

  const value = useMemo<AuthContextValue>(
    () => ({
      user,
      token,
      loading,
      login,
      adoptSession,
      switchTenant,
      logout,
      refresh,
      hasPermission,
      clearSession,
    }),
    [user, token, loading, login, adoptSession, switchTenant, logout, refresh, hasPermission, clearSession],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const context = useContext(AuthContext)
  if (!context) throw new Error("useAuth must be used inside AuthProvider")
  return context
}

export function usePermission(permission?: string | string[]) {
  return useAuth().hasPermission(permission)
}
