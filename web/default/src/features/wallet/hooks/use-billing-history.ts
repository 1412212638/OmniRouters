import { useQuery } from '@tanstack/react-query'
import { isAxiosError } from 'axios'
import i18next from 'i18next'
import { useState, useCallback } from 'react'
import { toast } from 'sonner'

import { useActiveOrganizationId } from '@/features/organizations/workspace-store'
import { useIsAdmin } from '@/hooks/use-admin'
import { useDebounce } from '@/hooks/use-debounce'
import { useAuthStore } from '@/stores/auth-store'

import {
  getUserBillingHistory,
  getAllBillingHistory,
  getTopUpInvoice,
  completeOrder,
  isApiSuccess,
} from '../api'
import type { ApiResponse, BillingHistorySearchField } from '../types'

// ============================================================================
// Billing History Hook
// ============================================================================

interface UseBillingHistoryOptions {
  /** Initial page number */
  initialPage?: number
  /** Initial page size */
  initialPageSize?: number
  personalOnly?: boolean
  revision?: number
}

export function useBillingHistory(options: UseBillingHistoryOptions = {}) {
  const {
    initialPage = 1,
    initialPageSize = 10,
    personalOnly = false,
    revision = 0,
  } = options
  const viewerId = useAuthStore((state) => state.auth.user?.id)
  const organizationId = useActiveOrganizationId()
  const isAdmin = useIsAdmin() && !personalOnly && organizationId === null

  const [page, setPage] = useState(initialPage)
  const [pageSize, setPageSize] = useState(initialPageSize)
  const [searchField, setSearchField] =
    useState<BillingHistorySearchField>('keyword')
  const [keyword, setKeyword] = useState('')
  const [completing, setCompleting] = useState(false)
  const field = isAdmin ? searchField : 'keyword'
  const term = keyword.trim()
  const invalidUserId =
    field === 'user_id' &&
    term !== '' &&
    (!/^\d+$/.test(term) ||
      !Number.isSafeInteger(Number(term)) ||
      Number(term) <= 0)
  const debouncedTerm = useDebounce(term, 250)
  const waitingForInput = debouncedTerm !== term
  const ready = !invalidUserId && !waitingForInput && viewerId != null

  const history = useQuery({
    queryKey: [
      'topup',
      'history',
      viewerId,
      organizationId,
      isAdmin,
      page,
      pageSize,
      field,
      debouncedTerm,
      revision,
    ],
    enabled: ready,
    networkMode: 'always',
    staleTime: 0,
    retry: false,
    queryFn: async () => {
      try {
        const response = isAdmin
          ? await getAllBillingHistory(page, pageSize, debouncedTerm, field)
          : await getUserBillingHistory(page, pageSize, debouncedTerm)
        if (!isApiSuccess(response) || !response.data) {
          throw new Error(response.message)
        }
        return response.data
      } catch (error) {
        if (
          isAxiosError<ApiResponse>(error) &&
          error.response?.status !== 401
        ) {
          // Keep lookup failures within the list and allow the user to retry.
          throw new Error(error.response?.data?.message, { cause: error })
        }
        throw error
      }
    },
  })
  const { refetch } = history
  const data = ready && !history.isError ? history.data : undefined

  /**
   * Complete a pending order (admin only)
   */
  const handleCompleteOrder = useCallback(
    async (tradeNo: string) => {
      if (!isAdmin) {
        toast.error(i18next.t('Admin access required'))
        return false
      }

      setCompleting(true)
      try {
        const response = await completeOrder({ trade_no: tradeNo })
        if (isApiSuccess(response)) {
          toast.success(i18next.t('Order completed successfully'))
          // Refresh the list
          await refetch()
          return true
        } else {
          toast.error(response.message || i18next.t('Failed to complete order'))
          return false
        }
      } catch (error) {
        // eslint-disable-next-line no-console
        console.error('Failed to complete order:', error)
        toast.error(i18next.t('Failed to complete order'))
        return false
      } finally {
        setCompleting(false)
      }
    },
    [isAdmin, refetch]
  )

  const handleOpenInvoice = useCallback(async (topUpId: number) => {
    const invoiceWindow = window.open('about:blank', '_blank')
    if (invoiceWindow) {
      invoiceWindow.opener = null
    }

    try {
      const response = await getTopUpInvoice(topUpId)
      if (!isApiSuccess(response) || !response.data?.url) {
        invoiceWindow?.close()
        toast.error(response.message || i18next.t('Invoice is not available'))
        return false
      }
      if (invoiceWindow) {
        invoiceWindow.location.replace(response.data.url)
      } else {
        window.location.assign(response.data.url)
      }
      return true
    } catch (error) {
      invoiceWindow?.close()
      // eslint-disable-next-line no-console
      console.error('Failed to open invoice:', error)
      toast.error(i18next.t('Invoice is not available'))
      return false
    }
  }, [])

  /**
   * Change page
   */
  const handlePageChange = useCallback((newPage: number) => {
    setPage(newPage)
  }, [])

  /**
   * Change page size
   */
  const handlePageSizeChange = useCallback((newPageSize: number) => {
    setPageSize(newPageSize)
    setPage(1) // Reset to first page when changing page size
  }, [])

  /**
   * Search by keyword
   */
  const handleSearch = useCallback((newKeyword: string) => {
    setKeyword(newKeyword)
    setPage(1) // Reset to first page when searching
  }, [])

  function handleSearchFieldChange(newField: BillingHistorySearchField) {
    setSearchField(newField)
    handleSearch('')
  }

  return {
    records: data?.items ?? [],
    total: data?.total ?? 0,
    page,
    pageSize,
    keyword,
    searchField: field,
    invalidUserId,
    error: ready ? history.error : null,
    loading: !invalidUserId && (waitingForInput || history.isFetching),
    completing,
    isAdmin,
    handlePageChange,
    handlePageSizeChange,
    handleSearch,
    handleSearchFieldChange,
    handleCompleteOrder,
    handleOpenInvoice,
    refresh: refetch,
  }
}
