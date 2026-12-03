import axios, { type AxiosRequestConfig } from "axios"
import { toast } from "sonner"

import type { ApiResult } from "@/types/api"

export const TOKEN_KEY = "fms.token"

export class ApiError extends Error {
  code: number
  traceId?: string

  constructor(message: string, code: number, traceId?: string) {
    super(message)
    this.name = "ApiError"
    this.code = code
    this.traceId = traceId
  }
}

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function setToken(token: string) {
  localStorage.setItem(TOKEN_KEY, token)
}

export function clearToken() {
  localStorage.removeItem(TOKEN_KEY)
}

function unauthorized() {
  clearToken()
  window.dispatchEvent(new CustomEvent("fms:unauthorized"))
}

function traceSuffix(traceId?: string) {
  return traceId ? `（trace ${traceId.slice(0, 8)}）` : ""
}

const instance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE ?? "/api/v1",
  timeout: 15000,
})

instance.interceptors.request.use((config) => {
  const token = getToken()
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

instance.interceptors.response.use(
  (response) => {
    const body = response.data as ApiResult<unknown>
    if (body && typeof body.code === "number") {
      if (body.code === 0) return body.data as never
      if (body.code === 1001) {
        unauthorized()
        throw new ApiError(body.message, body.code, body.traceId)
      }
      toast.error(`${body.message}${traceSuffix(body.traceId)}`)
      throw new ApiError(body.message, body.code, body.traceId)
    }
    return response.data
  },
  (error) => {
    const status: number | undefined = error.response?.status
    const body = error.response?.data as ApiResult<unknown> | undefined
    if (status === 401) {
      unauthorized()
      toast.warning("登录已过期，请重新登录")
    } else if (status === 403) {
      toast.error(body?.message ?? "没有操作权限")
    } else if (!error.response) {
      toast.error("连不上服务，请检查网络或稍后重试")
    } else if (body?.message) {
      toast.error(body.message)
    } else {
      toast.error("网络异常，请稍后再试")
    }
    return Promise.reject(error)
  },
)

export const api = {
  get: <T>(url: string, config?: AxiosRequestConfig) => instance.get<unknown, T>(url, config),
  post: <T>(url: string, data?: unknown, config?: AxiosRequestConfig) =>
    instance.post<unknown, T>(url, data, config),
  put: <T>(url: string, data?: unknown, config?: AxiosRequestConfig) =>
    instance.put<unknown, T>(url, data, config),
  patch: <T>(url: string, data?: unknown, config?: AxiosRequestConfig) =>
    instance.patch<unknown, T>(url, data, config),
  delete: <T>(url: string, config?: AxiosRequestConfig) => instance.delete<unknown, T>(url, config),
}
