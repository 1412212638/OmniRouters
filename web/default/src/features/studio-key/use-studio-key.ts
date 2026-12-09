import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'

import { getApiKeys } from '@/features/keys/api'
import type { ApiKey } from '@/features/keys/types'
import { useActiveOrganizationId } from '@/features/organizations/workspace-store'
import { useAuthStore } from '@/stores/auth-store'

const STORAGE_KEY = 'studio_api_key_selection'
const PAGE_SIZE = 100

function readSelections(): Record<string, number> {
  try {
    const stored: unknown = JSON.parse(
      window.localStorage.getItem(STORAGE_KEY) || '{}'
    )
    if (!stored || typeof stored !== 'object' || Array.isArray(stored)) {
      return {}
    }
    return Object.fromEntries(
      Object.entries(stored).filter(
        ([, id]) => Number.isSafeInteger(id) && Number(id) > 0
      )
    )
  } catch {
    return {}
  }
}

async function getAllApiKeys(): Promise<ApiKey[]> {
  const firstPage = await getApiKeys({ p: 1, size: PAGE_SIZE })
  const items = firstPage.data?.items ?? []
  const total = firstPage.data?.total ?? items.length
  const pageCount = Math.ceil(total / PAGE_SIZE)

  for (let page = 2; page <= pageCount; page += 1) {
    const response = await getApiKeys({ p: page, size: PAGE_SIZE })
    items.push(...(response.data?.items ?? []))
  }
  return items
}

function isSelectable(key: ApiKey): boolean {
  const now = Math.floor(Date.now() / 1000)
  return (
    key.status === 1 &&
    (!key.expired_time || key.expired_time === -1 || key.expired_time > now) &&
    (key.unlimited_quota || key.remain_quota > 0) &&
    key.effective_status !== 'subscription_unavailable' &&
    key.effective_status !== 'subscription_expired' &&
    key.effective_status !== 'subscription_cancelled'
  )
}

export function useStudioKey() {
  const userId = useAuthStore((state) => state.auth.user?.id)
  const organizationId = useActiveOrganizationId()
  const scope = userId
    ? `${userId}:${organizationId ?? 'personal'}`
    : 'anonymous'
  const [selections, setSelections] = useState(readSelections)
  const query = useQuery({
    queryKey: ['studio-api-keys', userId, organizationId],
    queryFn: getAllApiKeys,
    enabled: Boolean(userId),
  })
  const keys = (query.data ?? []).filter(isSelectable)
  const storedKeyId = selections[scope] ?? null
  const selectedKey = keys.find((key) => key.id === storedKeyId) ?? null
  const selectedKeyId = selectedKey?.id ?? null

  const selectKey = (id: number | null) => {
    setSelections((current) => {
      const next = { ...current }
      if (id === null) delete next[scope]
      else next[scope] = id
      try {
        window.localStorage.setItem(STORAGE_KEY, JSON.stringify(next))
      } catch {
        // Keep selection available in this view when browser storage is blocked.
      }
      return next
    })
  }

  return { keys, selectedKey, selectedKeyId, selectKey, ...query }
}
