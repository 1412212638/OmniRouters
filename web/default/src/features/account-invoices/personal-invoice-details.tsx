import { useQuery } from '@tanstack/react-query'
import { isAxiosError } from 'axios'
import { Download } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Skeleton } from '@/components/ui/skeleton'
import { formatTimestampToDate } from '@/lib/format'

import { formatInvoiceAmount } from './amount'
import { accountInvoiceQueryKey, downloadInvoice } from './api'
import { InvoiceIdentifier } from './invoice-identifier'
import { InvoiceProfileFields } from './invoice-profile-fields'
import { InvoiceFact, InvoiceQueryError } from './invoice-record-fields'
import { getPersonalInvoiceDetail } from './invoice-records-api'
import { InvoiceStatusBadge } from './invoice-status'
import type { InvoiceEmailDelivery } from './types'

const activityLabels: Record<string, string> = {
  create: 'Application submitted',
  apply: 'Application submitted',
  start_processing: 'Started processing',
  request_info: 'Returned for more information',
  reject: 'Application rejected',
  issue: 'Invoice recorded',
  cancel: 'Application canceled',
  resubmit: 'Application resubmitted',
  register_historical: 'Offline invoice registered',
  red_letter: 'Credit note recorded',
}
const actorLabels: Record<string, string> = {
  self: 'You',
  admin: 'Finance team',
  delegated: 'Administrator acting on your behalf',
  account: 'Account session',
  unknown: 'Operator unavailable',
  system: 'System',
}
const mailLabels: Record<InvoiceEmailDelivery['status'], string> = {
  pending: 'Email queued',
  sending: 'Sending email',
  sent: 'Accepted by email provider',
  failed: 'Email failed to send',
  uncertain: 'Email outcome unknown',
}

export function PersonalInvoiceDetails({
  userId,
  invoiceId,
  onClose,
  onOpenFunding,
}: {
  userId: number
  invoiceId: number
  onClose: () => void
  onOpenFunding: (id: number) => void
}) {
  const { t, i18n } = useTranslation()
  const [downloading, setDownloading] = useState(false)
  const detail = useQuery({
    queryKey: [...accountInvoiceQueryKey, 'self', userId, 'detail', invoiceId],
    queryFn: () => getPersonalInvoiceDetail(invoiceId),
    retry: false,
  })
  const record = detail.data
  const money = (amount: number) =>
    formatInvoiceAmount(amount, i18n.resolvedLanguage || i18n.language)
  const released =
    record?.status === 'canceled' || record?.status === 'rejected'
  const unavailable =
    isAxiosError(detail.error) &&
    [403, 404].includes(detail.error.response?.status ?? 0)
  const download = async () => {
    setDownloading(true)
    try {
      await downloadInvoice(invoiceId)
    } catch {
      toast.error(t('Could not download the invoice.'))
    } finally {
      setDownloading(false)
    }
  }
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
    >
      <DialogContent className='min-h-0 grid-rows-[auto_minmax(0,1fr)] overflow-hidden sm:max-w-2xl'>
        <DialogHeader className='pr-8'>
          <DialogTitle>{t('Invoice application details')}</DialogTitle>
          <DialogDescription
            render={<div />}
            className='flex items-center gap-1.5'
          >
            {t('Application ID')}{' '}
            <InvoiceIdentifier
              label={t('Application ID')}
              value={String(invoiceId)}
            />
          </DialogDescription>
        </DialogHeader>
        <div className='min-h-0 min-w-0 overflow-y-auto px-0.5 pb-1'>
          {detail.isPending && <Skeleton className='h-28 w-full' />}
          {detail.isError &&
            (unavailable ? (
              <p role='alert' className='py-3'>
                {t('This invoice is unavailable for this account.')}
              </p>
            ) : (
              <InvoiceQueryError
                message={t('Could not load the invoice details.')}
                onRetry={() => void detail.refetch()}
              />
            ))}
          {record && (
            <div className='flex min-w-0 flex-col gap-5'>
              <section className='bg-muted/25 rounded-lg border p-3 sm:p-4'>
                <div className='mb-4 flex flex-wrap items-center justify-between gap-2'>
                  <InvoiceStatusBadge status={record.status} />
                  {record.has_document && (
                    <Button
                      type='button'
                      size='sm'
                      variant='outline'
                      disabled={downloading}
                      onClick={() => void download()}
                    >
                      <Download aria-hidden='true' />
                      {t('Download PDF')}
                    </Button>
                  )}
                </div>
                <dl className='grid grid-cols-2 gap-x-3 gap-y-3 sm:grid-cols-3'>
                  <InvoiceFact
                    label={
                      record.status === 'issued'
                        ? t('Original invoice amount')
                        : t('Application amount')
                    }
                  >
                    {money(record.amount_fen)}
                  </InvoiceFact>
                  {record.status === 'issued' && (
                    <>
                      <InvoiceFact label={t('Credit note amount')}>
                        {money(record.red_lettered_fen)}
                      </InvoiceFact>
                      <InvoiceFact label={t('Net amount invoiced')}>
                        {money(record.amount_fen - record.red_lettered_fen)}
                      </InvoiceFact>
                    </>
                  )}
                  {released && (
                    <InvoiceFact label={t('Released amount')}>
                      {money(record.amount_fen)}
                    </InvoiceFact>
                  )}
                  <InvoiceFact label={t('Created At')}>
                    {formatTimestampToDate(record.created_at)}
                  </InvoiceFact>
                  {!!record.issued_at && (
                    <InvoiceFact label={t('Issued at')}>
                      {formatTimestampToDate(record.issued_at)}
                    </InvoiceFact>
                  )}
                  {record.invoice_number && (
                    <InvoiceFact label={t('Invoice number')}>
                      <InvoiceIdentifier
                        value={record.invoice_number}
                        label={t('Invoice number')}
                      />
                    </InvoiceFact>
                  )}
                  {record.email_delivery && (
                    <InvoiceFact label={t('Invoice email notification')}>
                      {t(mailLabels[record.email_delivery.status])}
                      {record.email_delivery.status === 'sent' &&
                        !!record.email_delivery.sent_at && (
                          <time
                            className='text-muted-foreground mt-0.5 block text-xs'
                            dateTime={new Date(
                              record.email_delivery.sent_at * 1000
                            ).toISOString()}
                          >
                            {formatTimestampToDate(
                              record.email_delivery.sent_at
                            )}
                          </time>
                        )}
                    </InvoiceFact>
                  )}
                </dl>
              </section>
              {record.profile && (
                <section className='space-y-2'>
                  <h3 className='font-semibold'>
                    {t('Verified invoice details')}
                  </h3>
                  <InvoiceProfileFields profile={record.profile} />
                </section>
              )}
              <section className='space-y-2'>
                <h3 className='font-semibold'>{t('Allocated payments')}</h3>
                {record.allocations?.length ? (
                  <ul className='divide-y rounded-lg border'>
                    {record.allocations.map((row) => (
                      <li
                        key={row.topup_id}
                        className='flex flex-wrap items-start justify-between gap-2 p-3'
                      >
                        <div className='min-w-0'>
                          <div className='text-muted-foreground text-xs'>
                            {t('Order number')}
                          </div>
                          {row.trade_no ? (
                            <InvoiceIdentifier
                              value={row.trade_no}
                              label={t('Order number')}
                            />
                          ) : (
                            '—'
                          )}
                          <div className='text-muted-foreground text-xs tabular-nums'>
                            {formatTimestampToDate(row.paid_at)}
                          </div>
                          <Button
                            type='button'
                            size='sm'
                            variant='link'
                            className='h-auto px-0'
                            onClick={() => onOpenFunding(row.topup_id)}
                          >
                            {t('View recharge details')}
                          </Button>
                        </div>
                        <div className='text-end'>
                          <div className='text-muted-foreground text-xs'>
                            {released
                              ? t('Released amount')
                              : t('Allocated amount')}
                          </div>
                          <span className='font-medium tabular-nums'>
                            {money(row.amount_fen)}
                          </span>
                          {row.red_lettered_fen > 0 && (
                            <p className='text-muted-foreground text-xs'>
                              {t('Credit note amount')}{' '}
                              {money(row.red_lettered_fen)}
                            </p>
                          )}
                        </div>
                      </li>
                    ))}
                  </ul>
                ) : (
                  <p className='text-muted-foreground'>
                    {t('No payment allocations to display.')}
                  </p>
                )}
              </section>
              <section className='space-y-2'>
                <h3 className='font-semibold'>{t('Application progress')}</h3>
                {record.actions?.length ? (
                  <ol className='ms-1 space-y-3 border-s ps-4'>
                    {record.actions.map((event) => (
                      <li key={event.id} className='relative min-w-0'>
                        <span
                          aria-hidden='true'
                          className='bg-primary absolute -start-[1.22rem] top-1.5 size-1.5 rounded-full'
                        />
                        <div className='flex flex-wrap items-baseline justify-between gap-x-2'>
                          <span className='font-medium'>
                            {t(
                              activityLabels[event.action] ?? 'Invoice updated'
                            )}
                          </span>
                          <time className='text-muted-foreground text-xs tabular-nums'>
                            {formatTimestampToDate(event.created_at)}
                          </time>
                        </div>
                        <p className='text-muted-foreground text-xs'>
                          {t(
                            actorLabels[event.actor_kind] ??
                              'Operator unavailable'
                          )}
                        </p>
                        {event.action === 'red_letter' &&
                          event.amount_fen !== undefined && (
                            <p className='text-xs'>
                              {t('Credit note amount')}{' '}
                              {money(event.amount_fen)}
                            </p>
                          )}
                        {event.note && (
                          <p className='bg-muted/45 mt-1.5 rounded-md px-2.5 py-1.5 break-words whitespace-pre-wrap'>
                            {event.note}
                          </p>
                        )}
                      </li>
                    ))}
                  </ol>
                ) : (
                  <p className='text-muted-foreground'>
                    {t('No activity has been recorded yet.')}
                  </p>
                )}
              </section>
            </div>
          )}
        </div>
      </DialogContent>
    </Dialog>
  )
}
