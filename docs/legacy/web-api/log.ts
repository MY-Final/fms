import { api } from './http'
import type { PageResult } from '@/types/api'
import type {
  LoginLogQuery,
  LoginLogVO,
  OperationLogQuery,
  OperationLogVO,
} from '@/types/log'

export const fetchOperationLogs = (query: OperationLogQuery) =>
  api.get<PageResult<OperationLogVO>>('/system/logs/operations', { params: query })

export const fetchLoginLogs = (query: LoginLogQuery) =>
  api.get<PageResult<LoginLogVO>>('/system/logs/logins', { params: query })
