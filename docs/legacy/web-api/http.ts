import axios, { type AxiosRequestConfig } from 'axios'
import { ElMessage } from 'element-plus'
import type { ApiResult } from '@/types/api'

export const TOKEN_KEY = 'fms.token'

export class ApiError extends Error {
  code: number
  traceId?: string

  constructor(message: string, code: number, traceId?: string) {
    super(message)
    this.code = code
    this.traceId = traceId
  }
}

export function clearStoredToken() {
  localStorage.removeItem(TOKEN_KEY)
}

function redirectToLogin() {
  clearStoredToken()
  if (window.location.pathname === '/login') return
  const redirect = encodeURIComponent(window.location.pathname + window.location.search)
  window.location.assign(`/login?redirect=${redirect}`)
}

const instance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE ?? '/api/v1',
  timeout: 15000,
})

instance.interceptors.request.use((config) => {
  const token = localStorage.getItem(TOKEN_KEY)
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

instance.interceptors.response.use(
  (response) => {
    const body = response.data as ApiResult<unknown>
    if (body && typeof body.code === 'number') {
      if (body.code === 0) return body.data as never
      if (body.code === 1001) redirectToLogin()
      const suffix = body.traceId ? `（trace ${body.traceId.slice(0, 8)}）` : ''
      ElMessage.error(`${body.message}${suffix}`)
      return Promise.reject(new ApiError(body.message, body.code, body.traceId))
    }
    return response.data
  },
  (error) => {
    const status: number | undefined = error.response?.status
    const body = error.response?.data as ApiResult<unknown> | undefined
    if (status === 401) {
      redirectToLogin()
      ElMessage.warning('登录已过期，请重新登录')
    } else if (status === 403) {
      ElMessage.error(body?.message ?? '没有操作权限')
    } else if (!error.response) {
      ElMessage.error(
        import.meta.env.DEV
          ? '连不上后端服务，请确认 8080 端口已启动'
          : '网络异常，请稍后再试',
      )
    } else if (body?.message) {
      ElMessage.error(body.message)
    } else {
      ElMessage.error('网络异常，请稍后再试')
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
  delete: <T>(url: string, config?: AxiosRequestConfig) => instance.delete<unknown, T>(url, config),
}
