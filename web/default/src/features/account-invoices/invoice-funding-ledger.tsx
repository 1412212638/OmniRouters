import { skipToken, useMutation, useQuery } from '@tanstack/react-query'
import { isAxiosError } from 'axios'
import { Download, Search } from 'lucide-react'
import { useId, useRef, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { formatTimestampToDate } from '@/lib/format'

import { AdminInvoiceActivity } from './admin-invoice-activity'
import { formatInvoiceAmount } from './amount'
import { accountInvoiceQueryKey } from './api'
import { invoiceDateRange } from './invoice-date-range'
import { InvoiceIdentifier } from './invoice-identifier'
import { InvoicePagination, invoicePageSize } from './invoice-pagination'
import { InvoiceFact, InvoiceQueryError } from './invoice-record-fields'
import {
  exportInvoiceFunding,
  getInvoiceFundingDetail,
  listInvoiceFunding,
} from './invoice-records-api'
import type {
  InvoiceFundingFilter,
  InvoiceFundingRow,
} from './invoice-records-types'
import { InvoiceStatusBadge } from './invoice-status'

type InvoiceFundingProps = {
  userId: number
  admin?: boolean
  selectedTopUpId: number | null
  onSelectTopUp: (id: number | null) => void
  onOpenInvoice: (id: number) => void
  onReconcile?: (operation: 'verify' | 'refund', row: InvoiceFundingRow) => void
}

export function InvoiceFundingLedger({
  userId,
  admin = false,
  selectedTopUpId: selected,
  onSelectTopUp: setSelected,
  onOpenInvoice,
  onReconcile,
}: InvoiceFundingProps) {
  const { t, i18n } = useTranslation()
  const id = useId()
  const filterForm = useRef<HTMLFormElement>(null)
  const [page, setPage] = useState(1)
  const [from, setFrom] = useState('')
  const [through, setThrough] = useState('')
  const [order, setOrder] = useState('')
  const [verification, setVerification] = useState<
    'all' | 'pending' | 'verified'
  >('all')
  const [filter, setFilter] = useState<InvoiceFundingFilter>({})
  const [error, setError] = useState('')
  const queryKey = [
    ...accountInvoiceQueryKey,
    admin ? 'admin' : 'self',
    userId,
    'funding',
  ]
  const records = useQuery({
    queryKey: [...queryKey, 'list', filter, page],
    queryFn: () => listInvoiceFunding(admin, filter, page, invoicePageSize),
  })
  const detail = useQuery({
    queryKey: [...queryKey, 'detail', selected],
    queryFn:
      selected === null
        ? skipToken
        : () => getInvoiceFundingDetail(admin, selected),
  })
  const csv = useMutation({
    mutationFn: (selection: InvoiceFundingFilter) =>
      exportInvoiceFunding(admin, selection),
    onError: (error) => {
      if (isAxiosError(error) && error.response?.status === 422) {
        setError(
          t('The export exceeds 10,000 rows. Choose a shorter date range.')
        )
      } else {
        toast.error(t('Could not export the invoice funding ledger.'))
      }
    },
  })
  const money = (fen: number) =>
    formatInvoiceAmount(fen, i18n.resolvedLanguage || i18n.language)
  const verificationOptions = [
    { value: 'all' as const, label: t('All statuses') },
    { value: 'pending' as const, label: t('Pending payment verification') },
    { value: 'verified' as const, label: t('Verified payment') },
  ]
  function readFilter(): InvoiceFundingFilter | undefined {
    if (from && through && from > through) {
      setError(t('The end date must be on or after the start date.'))
      return
    }
    if (!filterForm.current?.reportValidity()) return
    const range = invoiceDateRange(from, through)
    if (
      Object.values(range).some(
        (time) => !Number.isSafeInteger(time) || time <= 0
      )
    ) {
      setError(t('Enter a valid date range.'))
      return
    }
    setError('')
    return {
      ...range,
      trade_no: order.trim() || undefined,
      status: verification === 'all' ? undefined : verification,
    }
  }
  function submit(event: FormEvent) {
    event.preventDefault()
    const selection = readFilter()
    if (!selection) return
    setPage(1)
    setFilter(selection)
  }
  function exportCurrentSelection() {
    const selection = readFilter()
    if (!selection) return
    if (!selection.start_time || !selection.end_time) {
      setError(t('Select a start date and an end date to export the ledger.'))
      return
    }
    csv.mutate(selection)
  }
  function reset() {
    setError('')
    setFrom('')
    setThrough('')
    setOrder('')
    setVerification('all')
    setPage(1)
    setFilter({})
  }
  function paymentStatus(row: InvoiceFundingRow) {
    return row.paid_fen == null
      ? t('Pending payment verification')
      : t('Verified payment')
  }
  function amountFacts(row: InvoiceFundingRow) {
    const amounts = [
      [t('Paid amount'), row.paid_fen],
      [t('Refunded amount'), row.refunded_fen],
      [t('Amount in progress'), row.reserved_fen],
      [t('Net amount invoiced'), row.issued_fen],
      [t('Available to invoice'), row.available_fen],
    ] as const
    return amounts.map(([label, amount]) => (
      <InvoiceFact key={label} label={label}>
        {amount == null ? '—' : money(amount)}
      </InvoiceFact>
    ))
  }
  function reconciliation(row: InvoiceFundingRow) {
    if (!admin || !onReconcile) return null
    if (row.paid_fen != null && row.paid_fen <= row.refunded_fen) return null
    const operation = row.paid_fen == null ? 'verify' : 'refund'
    return (
      <Button
        type='button'
        size='sm'
        variant='outline'
        onClick={() => {
          setSelected(null)
          onReconcile(operation, row)
        }}
      >
        {operation === 'verify' ? t('Verify a payment') : t('Record a refund')}
      </Button>
    )
  }
  const payment = detail.data
  const paymentAction = payment && reconciliation(payment)
  return (
    <>
      <Card data-card-hover='false' className='min-w-0 gap-0 rounded-lg py-0'>
        <div className='flex flex-wrap items-center justify-between gap-2 border-b px-4 py-3.5 sm:px-5'>
          <div className='min-w-0'>
            <h3 className='text-base font-semibold'>
              {t('Invoice funding ledger')}
            </h3>
            <p className='text-muted-foreground mt-1 text-xs'>
              {t(
                'View amounts paid and available to invoice for personal wallet top-ups in CNY.'
              )}
            </p>
          </div>
          <Button
            type='button'
            size='sm'
            variant='outline'
            disabled={csv.isPending}
            onClick={exportCurrentSelection}
          >
            <Download aria-hidden='true' />
            {t('Export CSV')}
          </Button>
        </div>
        <form ref={filterForm} className='p-4 sm:px-5' onSubmit={submit}>
          <FieldGroup className='grid min-w-0 grid-cols-2 items-end gap-3 lg:grid-cols-[minmax(9rem,1.2fr)_minmax(0,1fr)_minmax(0,1fr)_minmax(0,1fr)_auto]'>
            <Field className='min-w-0'>
              <FieldLabel htmlFor={`${id}-order`}>
                {t('Order number')}
              </FieldLabel>
              <Input
                id={`${id}-order`}
                value={order}
                maxLength={255}
                className='min-w-0'
                onChange={(event) => setOrder(event.target.value)}
              />
            </Field>
            <Field className='min-w-0'>
              <FieldLabel htmlFor={`${id}-verification`}>
                {t('Payment verification')}
              </FieldLabel>
              <Select
                items={verificationOptions}
                value={verification}
                onValueChange={(value) => {
                  if (value) setVerification(value)
                }}
              >
                <SelectTrigger
                  id={`${id}-verification`}
                  className='w-full min-w-0'
                >
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    {verificationOptions.map((option) => (
                      <SelectItem key={option.value} value={option.value}>
                        {option.label}
                      </SelectItem>
                    ))}
                  </SelectGroup>
                </SelectContent>
              </Select>
            </Field>
            <Field className='min-w-0'>
              <FieldLabel htmlFor={`${id}-from`}>{t('Start date')}</FieldLabel>
              <Input
                type='date'
                id={`${id}-from`}
                className='max-w-full min-w-0'
                value={from}
                max={through || undefined}
                onChange={(event) => setFrom(event.target.value)}
              />
            </Field>
            <Field className='min-w-0'>
              <FieldLabel htmlFor={`${id}-to`}>{t('End date')}</FieldLabel>
              <Input
                type='date'
                id={`${id}-to`}
                className='max-w-full min-w-0'
                value={through}
                min={from || undefined}
                onChange={(event) => setThrough(event.target.value)}
              />
            </Field>
            <div className='col-span-2 flex flex-wrap gap-2 lg:col-span-1'>
              <Button type='submit' variant='outline'>
                <Search aria-hidden='true' />
                {t('Search')}
              </Button>
              <Button type='button' variant='ghost' onClick={reset}>
                {t('Clear')}
              </Button>
            </div>
          </FieldGroup>
          {error && <FieldError>{error}</FieldError>}
        </form>
        <div aria-busy={records.isPending} className='border-t'>
          {records.isPending && <Skeleton className='m-4 h-16' />}
          {records.isError && (
            <InvoiceQueryError
              message={t('Could not load the invoice funding ledger.')}
              onRetry={() => void records.refetch()}
            />
          )}
          {records.data &&
            (records.data.items.length ? (
              <ul className='divide-y'>
                {records.data.items.map((row) => (
                  <li key={row.topup_id} className='px-4 py-3.5 sm:px-5'>
                    <div className='flex flex-wrap items-start justify-between gap-2'>
                      <div className='min-w-0'>
                        <div className='flex flex-wrap items-center gap-x-2'>
                          {row.trade_no ? (
                            <InvoiceIdentifier
                              label={t('Order number')}
                              value={row.trade_no}
                            />
                          ) : (
                            <span>
                              {t('Recharge record ID')} #{row.topup_id}
                            </span>
                          )}
                          <span className='text-muted-foreground text-xs'>
                            {paymentStatus(row)}
                          </span>
                        </div>
                        <p className='text-muted-foreground text-xs tabular-nums'>
                          {formatTimestampToDate(row.paid_at)}
                          {admin && (
                            <>
                              {' '}
                              · {t('User ID')} {row.user_id}
                            </>
                          )}
                        </p>
                      </div>
                      <div className='flex flex-wrap gap-2'>
                        <Button
                          type='button'
                          size='sm'
                          variant='outline'
                          onClick={() => setSelected(row.topup_id)}
                        >
                          {t('View details')}
                        </Button>
                        {reconciliation(row)}
                      </div>
                    </div>
                    <dl className='mt-3 grid grid-cols-2 gap-x-3 gap-y-2 text-sm sm:grid-cols-5'>
                      {amountFacts(row)}
                    </dl>
                  </li>
                ))}
              </ul>
            ) : (
              <p className='text-muted-foreground p-5 text-center text-sm'>
                {t('No recharge records match these filters.')}
              </p>
            ))}
        </div>
        {records.data && (
          <InvoicePagination
            page={page}
            total={records.data.total}
            onPageChange={setPage}
          />
        )}
      </Card>
      {selected !== null && (
        <Dialog
          open
          onOpenChange={(open) => {
            if (!open) setSelected(null)
          }}
        >
          <DialogContent className='min-h-0 grid-rows-[auto_minmax(0,1fr)] overflow-hidden sm:max-w-2xl'>
            <DialogHeader className='pr-8'>
              <DialogTitle>{t('Recharge and invoice details')}</DialogTitle>
              <DialogDescription>
                {t('Recharge record ID')} #{selected}
              </DialogDescription>
            </DialogHeader>
            <div className='min-h-0 min-w-0 overflow-y-auto px-0.5'>
              {detail.isPending && <Skeleton className='h-24' />}
              {detail.isError && (
                <InvoiceQueryError
                  message={t('Could not load the recharge details.')}
                  onRetry={() => void detail.refetch()}
                />
              )}
              {payment && (
                <div className='flex flex-col gap-4'>
                  <dl className='bg-muted/25 grid grid-cols-2 gap-x-3 gap-y-3 rounded-lg border p-3'>
                    {payment.trade_no && (
                      <InvoiceFact label={t('Order number')}>
                        <InvoiceIdentifier
                          label={t('Order number')}
                          value={payment.trade_no}
                        />
                      </InvoiceFact>
                    )}
                    <InvoiceFact label={t('Payment verification')}>
                      {paymentStatus(payment)}
                    </InvoiceFact>
                    <InvoiceFact label={t('Paid at')}>
                      {formatTimestampToDate(payment.paid_at)}
                    </InvoiceFact>
                    {payment.checkout_fen !== undefined && (
                      <InvoiceFact label={t('Original checkout amount')}>
                        {money(payment.checkout_fen)}
                      </InvoiceFact>
                    )}
                    {amountFacts(payment)}
                  </dl>
                  {payment.paid_fen == null && (
                    <p className='text-muted-foreground text-sm'>
                      {t(
                        'This payment will count towards your invoice balance after verification.'
                      )}
                    </p>
                  )}
                  {paymentAction && <div>{paymentAction}</div>}
                  <section className='space-y-2'>
                    <h3 className='font-semibold'>
                      {t('Related invoice applications')}
                    </h3>
                    {payment.allocations?.length ? (
                      <ul className='divide-y rounded-lg border'>
                        {payment.allocations.map((item) => (
                          <li
                            key={item.invoice_id}
                            className='flex flex-wrap items-center justify-between gap-2 px-3 py-2'
                          >
                            <div className='flex min-w-0 flex-col gap-1'>
                              <div className='flex flex-wrap items-center gap-2'>
                                <Button
                                  size='sm'
                                  variant='link'
                                  className='h-auto px-0'
                                  onClick={() => {
                                    setSelected(null)
                                    onOpenInvoice(item.invoice_id)
                                  }}
                                >
                                  {t('Application ID')} #{item.invoice_id}
                                </Button>
                                <InvoiceStatusBadge status={item.status} />
                              </div>
                              {item.invoice_number && (
                                <InvoiceIdentifier
                                  value={item.invoice_number}
                                  label={t('Invoice number')}
                                />
                              )}
                            </div>
                            <div className='text-end'>
                              <div className='text-muted-foreground text-xs'>
                                {item.status === 'canceled' ||
                                item.status === 'rejected'
                                  ? t('Released amount')
                                  : t('Allocated amount')}
                              </div>
                              <div className='font-medium tabular-nums'>
                                {money(item.amount_fen)}
                              </div>
                              {item.red_lettered_fen > 0 && (
                                <div className='text-muted-foreground text-xs'>
                                  {t('Credit note amount')}{' '}
                                  {money(item.red_lettered_fen)}
                                </div>
                              )}
                            </div>
                          </li>
                        ))}
                      </ul>
                    ) : (
                      <p className='text-muted-foreground text-sm'>
                        {t('No invoice applications have used this recharge.')}
                      </p>
                    )}
                  </section>
                  {admin && <AdminInvoiceActivity actions={payment.actions} />}
                </div>
              )}
            </div>
          </DialogContent>
        </Dialog>
      )}
    </>
  )
}
