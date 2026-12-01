import { isAxiosError } from 'axios'

import { searchUsers } from '@/features/users/api'
import type { User } from '@/features/users/types'
import { api } from '@/lib/api'

import type {
  BillingExport,
  BillingExportFilters,
  BillingExportLevel,
  BillingPage,
  BillingResponse,
  BillingScope,
  BillingOverview,
  BillingDetailTab,
  BillingPeriod,
  BillingSnapshot,
} from './types'

const billingExportRequestConfig = {
  skipBusinessError: true,
  skipErrorHandler: true,
}

function scopeParams(scope: BillingScope) {
  return scope.organizationId !== undefined
    ? { organization_id: scope.organizationId }
    : { user_id: scope.userId }
}

function billingData<T>(body: BillingResponse<T>): T {
  if (!body.success) throw new Error(body.message || 'Request failed')
  return body.data
}

export function billingExportErrorKey(error: unknown, fallback: string) {
  const message: unknown = isAxiosError(error)
    ? error.response?.data?.message
    : ((error as Error | null)?.message ?? error)
  switch (message) {
    case 'already_queued':
      return 'Wait for your current billing export to finish.'
    case 'admin_required':
    case 'invalid_user':
      return 'This billing account is unavailable.'
    case 'invalid_scope':
      return 'Select a billing account.'
    case 'manager_required':
      return 'Only organization owners and managers can export this bill.'
    case 'invalid_snapshot':
      return 'Refresh the statement and try again.'
    case 'invalid_period':
      return 'Select a billing period of up to 12 months.'
    case 'invalid_language':
      return 'Select Simplified Chinese or English.'
    case 'limit_exceeded':
      return 'This export is too large. Select a shorter billing period.'
    default:
      return fallback
  }
}

export async function listBillingExports(
  scope: BillingScope,
  page: number,
  pageSize: number
) {
  const response = await api.get<BillingResponse<BillingPage<BillingExport>>>(
    '/api/billing-exports/',
    {
      ...billingExportRequestConfig,
      params: { ...scopeParams(scope), p: page, page_size: pageSize },
    }
  )
  return billingData(response.data)
}

export async function createBillingExport(filters: BillingExportFilters) {
  const response = await api.post<BillingResponse<null>>(
    '/api/billing-exports/',
    {
      ...scopeParams(filters.scope),
      start_month: filters.startMonth,
      end_month: filters.endMonth,
      language: filters.language,
      as_of: filters.as_of,
      snapshot: filters.snapshot,
    },
    billingExportRequestConfig
  )
  billingData(response.data)
}

export async function regenerateBillingExport(
  taskId: string,
  scope: BillingScope
) {
  const response = await api.post<BillingResponse<null>>(
    `/api/billing-exports/${encodeURIComponent(taskId)}/regenerate`,
    undefined,
    { ...billingExportRequestConfig, params: scopeParams(scope) }
  )
  billingData(response.data)
}

export async function downloadBillingExport(
  taskId: string,
  level: BillingExportLevel,
  scope: BillingScope
) {
  const response = await api.get<Blob>(
    `/api/billing-exports/${encodeURIComponent(taskId)}/${level}`,
    {
      ...billingExportRequestConfig,
      responseType: 'blob',
      params: scopeParams(scope),
    }
  )
  return response.data
}

export type BillingUser = Pick<
  User,
  'id' | 'username' | 'email' | 'display_name'
>

export async function findBillingUsers(
  keyword: string
): Promise<BillingUser[]> {
  const numericId = /^\d+$/.test(keyword) ? Number(keyword) : 0
  const result = await searchUsers({
    keyword,
    p: 1,
    page_size: 10,
    ...(numericId > 0 ? ({ sort_by: 'id', sort_order: 'asc' } as const) : {}),
  })
  if (!result.success) throw new Error(result.message || 'Request failed')
  const matches = (result.data?.items ?? []).filter((row) => !row.DeletedAt)
  if (!Number.isSafeInteger(numericId) || numericId <= 0) return matches
  let exact = matches.find((user) => user.id === numericId)
  if (!exact) {
    const response = await api.get<BillingResponse<User>>(
      `/api/user/${numericId}`,
      billingExportRequestConfig
    )
    if (response.data.success && response.data.data?.id === numericId) {
      exact = response.data.data
    }
  }
  return exact
    ? [exact, ...matches.filter((user) => user.id !== numericId)]
    : matches
}

export const statementPageSize = 10

const sectionPageParameter: Record<BillingDetailTab, string> = {
  orders: 'order_page',
  models: 'model_page',
  days: 'day_page',
}

export async function getBillingOverview(
  scope: BillingScope,
  period: BillingPeriod,
  detail?: { tab: BillingDetailTab; page: number; cutoff: BillingSnapshot },
  signal?: AbortSignal
) {
  const response = await api.get<BillingResponse<BillingOverview>>(
    '/api/billing-exports/overview',
    {
      ...billingExportRequestConfig,
      // The query consuming this response owns its abort signal.
      disableDuplicate: true,
      signal,
      params: {
        ...scopeParams(scope),
        start_month: period.startMonth,
        end_month: period.endMonth,
        page_size: statementPageSize,
        ...(detail
          ? {
              as_of: detail.cutoff.as_of,
              snapshot: detail.cutoff.snapshot,
              [sectionPageParameter[detail.tab]]: detail.page,
            }
          : {}),
      },
    }
  )
  return billingData(response.data)
}
