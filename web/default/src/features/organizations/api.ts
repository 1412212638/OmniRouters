import { api } from '@/lib/api'

import type {
  OrganizationApiResponse,
  OrganizationInvitation,
  OrganizationMember,
  OrganizationRole,
  OrganizationToken,
  OrganizationUsage,
  OrganizationWalletTransaction,
  OrganizationWorkspace,
  OrganizationLogPage,
  OrganizationActivity,
  OrganizationPage,
} from './types'

async function getData<T>(url: string): Promise<T> {
  const response = await api.get<OrganizationApiResponse<T>>(url)
  if (!response.data.success || response.data.data === undefined) {
    throw new Error(response.data.message || 'Request failed')
  }
  return response.data.data
}

async function mutate<T>(
  method: 'post' | 'patch' | 'delete',
  url: string,
  data?: unknown
): Promise<T | undefined> {
  const response = await api.request<OrganizationApiResponse<T>>({
    method,
    url,
    data,
  })
  if (!response.data.success) {
    throw new Error(response.data.message || 'Request failed')
  }
  return response.data.data
}

export const getOrganizations = () =>
  getData<OrganizationWorkspace[]>('/api/organizations')
export const createOrganization = (name: string) =>
  mutate<OrganizationWorkspace>('post', '/api/organizations', { name })
export const getOrganization = (id: number) =>
  getData<OrganizationWorkspace>(`/api/organizations/${id}`)
export const updateOrganization = (id: number, name: string) =>
  mutate('patch', `/api/organizations/${id}`, { name })
export const getOrganizationMembers = (id: number) =>
  getData<OrganizationMember[]>(`/api/organizations/${id}/members`)
export const updateOrganizationMember = (
  id: number,
  userId: number,
  data: { role?: OrganizationRole; monthly_quota_limit?: number }
) => mutate('patch', `/api/organizations/${id}/members/${userId}`, data)
export const removeOrganizationMember = (id: number, userId: number) =>
  mutate('delete', `/api/organizations/${id}/members/${userId}`)
export const leaveOrganization = (id: number) =>
  mutate('post', `/api/organizations/${id}/leave`)
export const transferOrganizationOwnership = (id: number, userId: number) =>
  mutate('post', `/api/organizations/${id}/owner`, { user_id: userId })
export const getMyOrganizationInvitations = () =>
  getData<OrganizationInvitation[]>('/api/organizations/invitations')
export const acceptOrganizationInvitation = (id: number) =>
  mutate<OrganizationWorkspace>(
    'post',
    `/api/organizations/invitations/${id}/accept`
  )
export const getOrganizationInvitations = (id: number) =>
  getData<OrganizationInvitation[]>(`/api/organizations/${id}/invitations`)
export const inviteOrganizationMember = (
  id: number,
  email: string,
  role: 'admin' | 'member'
) => mutate('post', `/api/organizations/${id}/invitations`, { email, role })
export const revokeOrganizationInvitation = (
  id: number,
  invitationId: number
) => mutate('delete', `/api/organizations/${id}/invitations/${invitationId}`)
export type OrganizationFilters = Record<string, string>
function pageUrl(
  id: number,
  section: string,
  page: number,
  filters: OrganizationFilters = {}
) {
  const params = new URLSearchParams({ p: String(page), page_size: '20' })
  for (const [key, value] of Object.entries(filters)) {
    if (value) params.set(key, value)
  }
  return `/api/organizations/${id}/${section}?${params}`
}
export const getOrganizationTokens = (
  id: number,
  page: number,
  filters: OrganizationFilters
) =>
  getData<OrganizationPage<OrganizationToken>>(
    pageUrl(id, 'tokens', page, filters)
  )
export const createOrganizationToken = (
  id: number,
  name: string,
  group?: string
) =>
  mutate<OrganizationToken>('post', `/api/organizations/${id}/tokens`, {
    name,
    group,
  })
export const updateOrganizationToken = (
  id: number,
  tokenId: number,
  data: { status?: number; name?: string; group?: string }
) => mutate('patch', `/api/organizations/${id}/tokens/${tokenId}`, data)
export const deleteOrganizationToken = (id: number, tokenId: number) =>
  mutate('delete', `/api/organizations/${id}/tokens/${tokenId}`)
export const revealOrganizationToken = (id: number, tokenId: number) =>
  mutate<{ key: string }>(
    'post',
    `/api/organizations/${id}/tokens/${tokenId}/key`
  )
export const transferToOrganization = (
  id: number,
  quota: number,
  requestId: string
) =>
  mutate('post', `/api/organizations/${id}/wallet/transfer`, {
    quota,
    request_id: requestId,
  })
export const getOrganizationWalletTransactions = (
  id: number,
  page: number,
  filters: OrganizationFilters
) =>
  getData<OrganizationPage<OrganizationWalletTransaction>>(
    pageUrl(id, 'wallet/transactions', page, filters)
  )
export const getOrganizationActivity = (id: number, page: number) =>
  getData<OrganizationPage<OrganizationActivity>>(pageUrl(id, 'activity', page))
export const getOrganizationUsage = (id: number) =>
  getData<OrganizationUsage>(`/api/organizations/${id}/usage`)
export const getOrganizationLogs = (
  id: number,
  page: number,
  filters: OrganizationFilters
) => getData<OrganizationLogPage>(pageUrl(id, 'logs', page, filters))

export type OrganizationGroupPrice = {
  name: string
  ratio: number
  models: { name: string; factor: number; exclusive: boolean }[]
}
export const getOrganizationPricing = (id: number) =>
  getData<OrganizationGroupPrice[]>(`/api/organizations/${id}/pricing`)

export function apiFilters({ from, until, ...filters }: OrganizationFilters) {
  if (from) {
    filters.start_timestamp = String(
      new Date(`${from}T00:00:00`).getTime() / 1000
    )
  }
  if (until) {
    filters.end_timestamp = String(
      new Date(`${until}T23:59:59`).getTime() / 1000
    )
  }
  return filters
}
