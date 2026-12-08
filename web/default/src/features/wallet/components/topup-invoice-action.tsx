import { Download, ExternalLink } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'

import type { TopupRecord } from '../types'

export function TopUpInvoiceAction({
  record,
  onOpen,
}: {
  record: TopupRecord
  onOpen: (id: number) => void
}) {
  const { t } = useTranslation()
  if (!record.invoice_available || record.status !== 'success') {
    return <span className='text-muted-foreground'>—</span>
  }

  const isStripe =
    (record.payment_provider || record.payment_method) === 'stripe'
  const Icon = isStripe ? Download : ExternalLink
  return (
    <Button
      type='button'
      variant='link'
      size='sm'
      className='px-0'
      onClick={() => onOpen(record.id)}
    >
      <Icon data-icon='inline-start' />
      {isStripe ? t('Download PDF') : t('View invoice')}
    </Button>
  )
}
