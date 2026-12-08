import { useQuery } from '@tanstack/react-query'

import { api } from '@/lib/api'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

import type {
  Organization,
  OrganizationPage,
  OrganizationApiResponse,
} from './types'

export type PlatformOrganization = Organization & {
  owner_name: string
  member_role?: string
}
export type PlatformKey = {
  group: string
  id: number
  name: string
  status: number
  user_id: number
  creator_name: string
  organization_id: number
  organization_name: string
  suspended: boolean
  accessed_time: number
}
export function useRootAccess() {
  return useAuthStore((s) => (s.auth.user?.role ?? 0) >= ROLE.SUPER_ADMIN)
}
export function usePlatformData<T>(path: string, enabled = true) {
  const user = useAuthStore((s) => s.auth.user)
  return useQuery({
    queryKey: ['platform-organizations', user?.id, path],
    enabled: enabled && (user?.role ?? 0) >= ROLE.SUPER_ADMIN,
    queryFn: async () => {
      const { data } = await api.get<OrganizationApiResponse<T>>(
        `/api/admin/organizations${path}`
      )
      if (!data.success || data.data === undefined) {
        throw new Error(data.message || 'Failed to load data')
      }
      return data.data
    },
  })
}
export function usePlatformPage<T>(path: string, page: number, enabled = true) {
  return usePlatformData<OrganizationPage<T>>(
    `${path + (path.includes('?') ? '&' : '?')}p=${page}&page_size=20`,
    enabled
  )
}
export async function setPlatformStatus(
  id: number,
  suspended: boolean,
  reason: string
) {
  const { data } = await api.patch<OrganizationApiResponse>(
    `/api/admin/organizations/${id}/status`,
    { suspended, reason }
  )
  if (!data.success) throw new Error(data.message || 'Request failed')
}
