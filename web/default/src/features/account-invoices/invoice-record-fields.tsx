import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'

export function InvoiceFact({
  label,
  children,
}: {
  label: string
  children: ReactNode
}) {
  return (
    <div className='min-w-0'>
      <dt className='text-muted-foreground text-xs'>{label}</dt>
      <dd className='mt-1 font-medium break-words tabular-nums'>{children}</dd>
    </div>
  )
}

export function InvoiceQueryError({
  message,
  onRetry,
}: {
  message: string
  onRetry: () => void
}) {
  const { t } = useTranslation()
  return (
    <div
      role='alert'
      className='flex flex-wrap items-center justify-between gap-2 p-3 text-sm'
    >
      <span>{message}</span>
      <Button type='button' variant='outline' size='sm' onClick={onRetry}>
        {t('Retry')}
      </Button>
    </div>
  )
}
