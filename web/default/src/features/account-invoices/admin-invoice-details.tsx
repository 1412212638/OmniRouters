import { useTranslation } from 'react-i18next'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatTimestampToDate } from '@/lib/format'

import { AdminInvoiceActivity } from './admin-invoice-activity'
import { formatInvoiceAmount } from './amount'
import { InvoiceIdentifier } from './invoice-identifier'
import { InvoiceProfileFields } from './invoice-profile-fields'
import { InvoiceStatusBadge } from './invoice-status'
import {
  deliveryErrorKeys,
  type InvoiceDetail,
  type InvoiceEmailDelivery,
} from './types'

const deliveryStatusKeys: Record<InvoiceEmailDelivery['status'], string> = {
  pending: 'Email queued',
  sending: 'Sending email',
  sent: 'Accepted by email provider',
  failed: 'Email failed to send',
  uncertain: 'Email outcome unknown',
}

export function AdminInvoiceDetails({
  invoice,
  onOpenPayment,
  retryingEmail,
  onRetryEmail,
}: {
  invoice: InvoiceDetail
  onOpenPayment: (topUpId: number) => void
  retryingEmail: boolean
  onRetryEmail?: (attempts: number) => void
}) {
  const { t, i18n } = useTranslation()
  const delivery = invoice.email_delivery
  const released =
    invoice.status === 'canceled' || invoice.status === 'rejected'
  const deliveryErrorKey = delivery?.error_code
    ? deliveryErrorKeys[delivery.error_code]
    : undefined
  const money = (value: number) =>
    formatInvoiceAmount(value, i18n.resolvedLanguage || i18n.language)

  return (
    <div className='flex flex-col gap-4 pb-1'>
      <dl className='bg-muted/35 grid grid-cols-2 gap-3 rounded-lg border p-3 sm:grid-cols-4'>
        <div>
          <dt className='text-muted-foreground'>{t('User ID')}</dt>
          <dd className='mt-0.5 font-medium tabular-nums'>{invoice.user_id}</dd>
        </div>
        <div>
          <dt className='text-muted-foreground'>
            {invoice.status === 'issued'
              ? t('Original invoice amount')
              : t('Invoice amount')}
          </dt>
          <dd className='mt-0.5 font-semibold tabular-nums'>
            {money(invoice.amount_fen)}
          </dd>
        </div>
        <div>
          <dt className='text-muted-foreground'>{t('Status')}</dt>
          <dd className='mt-0.5'>
            <InvoiceStatusBadge status={invoice.status} />
          </dd>
        </div>
        <div>
          <dt className='text-muted-foreground'>{t('Created At')}</dt>
          <dd className='mt-0.5 tabular-nums'>
            {formatTimestampToDate(invoice.created_at)}
          </dd>
        </div>
        {invoice.invoice_number && (
          <div>
            <dt className='text-muted-foreground'>{t('Invoice number')}</dt>
            <dd className='mt-0.5 font-medium break-all'>
              {invoice.invoice_number}
            </dd>
          </div>
        )}
        {!!invoice.issued_at && (
          <div>
            <dt className='text-muted-foreground'>{t('Issued at')}</dt>
            <dd className='mt-0.5 tabular-nums'>
              {formatTimestampToDate(invoice.issued_at)}
            </dd>
          </div>
        )}
        {invoice.historical && (
          <div>
            <dt className='text-muted-foreground'>{t('Source')}</dt>
            <dd className='mt-0.5'>{t('Offline invoice')}</dd>
          </div>
        )}
        {invoice.status === 'issued' && (
          <div>
            <dt className='text-muted-foreground'>
              {t('Net amount invoiced')}
            </dt>
            <dd className='mt-0.5 font-semibold tabular-nums'>
              {money(invoice.amount_fen - invoice.red_lettered_fen)}
            </dd>
          </div>
        )}
        {invoice.red_lettered_fen > 0 && (
          <div>
            <dt className='text-muted-foreground'>{t('Credit note amount')}</dt>
            <dd className='mt-0.5 tabular-nums'>
              {money(invoice.red_lettered_fen)}
            </dd>
          </div>
        )}
      </dl>
      {invoice.profile && (
        <section className='space-y-2'>
          <h3 className='text-sm font-semibold'>
            {t('Verified invoice details')}
          </h3>
          <InvoiceProfileFields profile={invoice.profile} />
        </section>
      )}
      {invoice.customer_note && (
        <section className='space-y-2'>
          <h3 className='text-sm font-semibold'>
            {t('Reason for the customer')}
          </h3>
          <p className='bg-muted/45 rounded-md px-2.5 py-1.5 break-words whitespace-pre-wrap'>
            {invoice.customer_note}
          </p>
        </section>
      )}
      {delivery && (
        <section
          className='space-y-2'
          aria-label={t('Invoice email notification')}
        >
          <h3 className='text-sm font-semibold'>
            {t('Invoice email notification')}
          </h3>
          <div className='flex flex-wrap items-center justify-between gap-3 rounded-lg border px-3 py-2'>
            <div className='min-w-0 space-y-1.5' role='status'>
              <div className='flex flex-wrap items-center gap-2'>
                <Badge
                  variant={
                    delivery.status === 'failed' ? 'destructive' : 'outline'
                  }
                >
                  {t(deliveryStatusKeys[delivery.status])}
                </Badge>
                <span className='text-muted-foreground text-xs tabular-nums'>
                  {t('Send attempts: {{count}}', { count: delivery.attempts })}
                </span>
              </div>
              {!!delivery.sent_at && (
                <p className='text-muted-foreground text-xs tabular-nums'>
                  {t('Email accepted at {{time}}', {
                    time: formatTimestampToDate(delivery.sent_at),
                  })}
                </p>
              )}
              {deliveryErrorKey && (
                <p className='text-muted-foreground text-xs'>
                  {t(deliveryErrorKey)}
                </p>
              )}
            </div>
            {delivery.status === 'failed' && onRetryEmail && (
              <Button
                variant='outline'
                size='sm'
                disabled={retryingEmail}
                onClick={() => onRetryEmail(delivery.attempts)}
              >
                {t('Retry email notification')}
              </Button>
            )}
          </div>
        </section>
      )}
      <section className='space-y-2'>
        <h3 className='text-sm font-semibold'>{t('Allocated payments')}</h3>
        {invoice.allocations?.length ? (
          <div className='overflow-hidden rounded-lg border'>
            <Table aria-label={t('Allocated payments')}>
              <TableHeader className='bg-muted/45'>
                <TableRow>
                  <TableHead>{t('Recharge record ID')}</TableHead>
                  <TableHead>{t('Order number')}</TableHead>
                  <TableHead>{t('Paid amount')}</TableHead>
                  <TableHead>
                    {released ? t('Released amount') : t('Allocated amount')}
                  </TableHead>
                  <TableHead>{t('Refunded amount')}</TableHead>
                  <TableHead>{t('Credit note amount')}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {invoice.allocations.map((row) => (
                  <TableRow key={row.funding_id}>
                    <TableCell className='tabular-nums'>
                      <Button
                        variant='link'
                        size='sm'
                        className='h-auto px-0'
                        aria-label={`${t('Recharge and invoice details')} #${row.topup_id}`}
                        onClick={() => onOpenPayment(row.topup_id)}
                      >
                        #{row.topup_id}
                      </Button>
                    </TableCell>
                    <TableCell className='text-muted-foreground'>
                      {row.trade_no ? (
                        <InvoiceIdentifier
                          value={row.trade_no}
                          label={t('Order number')}
                        />
                      ) : (
                        '—'
                      )}
                    </TableCell>
                    <TableCell className='tabular-nums'>
                      {money(row.paid_fen)}
                    </TableCell>
                    <TableCell className='font-medium tabular-nums'>
                      {money(row.amount_fen)}
                    </TableCell>
                    <TableCell className='tabular-nums'>
                      {money(row.refunded_fen)}
                    </TableCell>
                    <TableCell className='tabular-nums'>
                      {money(row.red_lettered_fen)}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        ) : (
          <p className='text-muted-foreground text-sm'>
            {t('No payment allocations to display.')}
          </p>
        )}
      </section>
      <AdminInvoiceActivity actions={invoice.actions} />
    </div>
  )
}
