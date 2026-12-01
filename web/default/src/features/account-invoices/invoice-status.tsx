import { useTranslation } from 'react-i18next'

import { StatusBadge, type StatusVariant } from '@/components/status-badge'

import { invoiceStatusLabelKeys, type InvoiceStatus } from './types'

const colors: Record<InvoiceStatus, StatusVariant> = {
  pending: 'warning',
  needs_info: 'warning',
  processing: 'info',
  issued: 'success',
  rejected: 'danger',
  canceled: 'neutral',
}

export function InvoiceStatusBadge({ status }: { status: InvoiceStatus }) {
  const { t } = useTranslation()
  return (
    <StatusBadge
      variant={colors[status]}
      label={t(invoiceStatusLabelKeys[status])}
    />
  )
}
