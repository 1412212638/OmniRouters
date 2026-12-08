import type { StatusBadgeProps } from '@/components/status-badge'
import { formatTimestampToDate } from '@/lib/format'

import type { TopupStatus } from '../types'

// ============================================================================
// Billing Utility Functions
// ============================================================================

export function getFundingWalletLabel(
  record: { organization_id?: number; organization_name?: string },
  t: (key: string) => string
) {
  if (!record.organization_id) return t('Personal wallet')
  const name = record.organization_name || `#${record.organization_id}`
  return `${t('Organization wallet')} · ${name}`
}

interface StatusConfig {
  variant: StatusBadgeProps['variant']
  label: string
}

/**
 * Status badge configuration
 */
export const STATUS_CONFIG: Record<TopupStatus, StatusConfig> = {
  success: {
    variant: 'success',
    label: 'Success',
  },
  pending: {
    variant: 'warning',
    label: 'Awaiting payment confirmation',
  },
  failed: {
    variant: 'danger',
    label: 'Failed',
  },
  expired: {
    variant: 'danger',
    label: 'Expired',
  },
}

/**
 * Get status badge configuration
 */
export function getStatusConfig(
  status: TopupStatus,
  underReview = false
): StatusConfig {
  if (status === 'pending' && underReview) {
    return { variant: 'warning', label: 'Payment under verification' }
  }
  return Object.hasOwn(STATUS_CONFIG, status)
    ? STATUS_CONFIG[status]
    : { variant: 'neutral', label: 'Unknown' }
}

/**
 * Payment method display names
 */
export const PAYMENT_METHOD_NAMES: Record<string, string> = {
  stripe: 'Stripe',
  alipay: 'Alipay',
  wxpay: 'WeChat Pay',
  waffo: 'Waffo',
}

/**
 * Get payment method display name
 */
export function getPaymentMethodName(
  method: string,
  t?: (key: string) => string
): string {
  const name = PAYMENT_METHOD_NAMES[method] || method
  return t ? t(name) : name
}

/**
 * Format timestamp to readable date string
 */
export function formatTimestamp(timestamp: number): string {
  return formatTimestampToDate(timestamp)
}
