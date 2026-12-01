import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { Download, Mail, ReceiptText, ShieldCheck } from 'lucide-react'
import { useId, useRef, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { SectionPageLayout } from '@/components/layout'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import { formatTimestampToDate } from '@/lib/format'
import { useAuthStore } from '@/stores/auth-store'

import {
  formatInvoiceAmount,
  invoiceAmountInput,
  parseInvoiceAmount,
} from './amount'
import {
  accountInvoiceQueryKey,
  applyForInvoice,
  downloadInvoice,
  getInvoiceSummary,
  invoiceErrorKey,
  listInvoices,
  updatePersonalInvoice,
} from './api'
import { InvoiceFundingLedger } from './invoice-funding-ledger'
import { InvoiceIdentifier } from './invoice-identifier'
import { InvoicePagination, invoicePageSize } from './invoice-pagination'
import { InvoiceProfileFields } from './invoice-profile-fields'
import { InvoiceStatusBadge } from './invoice-status'
import { PersonalInvoiceDetails } from './personal-invoice-details'
import {
  invoiceStatusLabelKeys,
  invoiceStatuses,
  type InvoiceRecord,
  type InvoiceStatus,
} from './types'

type RecordAction = { type: 'cancel' | 'resubmit'; record: InvoiceRecord }
type InvoiceChange = { amountFen: number } | (RecordAction & { note?: string })

export function InvoiceIssuance({
  invoiceId,
  onOpenInvoice,
  onCloseInvoice,
}: {
  invoiceId?: number
  onOpenInvoice: (id: number) => void
  onCloseInvoice: () => void
}) {
  const { t, i18n } = useTranslation()
  const userId = useAuthStore((state) => state.auth.user?.id)
  const queryClient = useQueryClient()
  const [recordAction, setRecordAction] = useState<RecordAction | null>(null)
  const [page, setPage] = useState(1)
  const [tab, setTab] = useState<'applications' | 'funding'>('applications')
  const [selectedTopUpId, setSelectedTopUpId] = useState<number | null>(null)
  const [status, setStatus] = useState<InvoiceStatus | 'all'>('all')
  const [amount, setAmount] = useState('')
  const [validation, setValidation] = useState('')
  const [downloading, setDownloading] = useState<number | null>(null)
  const attempt = useRef<{ amountFen: number; requestKey: string }>(null)
  const fieldId = useId()
  const queryKey = [...accountInvoiceQueryKey, 'self', userId] as const
  const language = i18n.resolvedLanguage || i18n.language
  const summary = useQuery({
    queryKey: [...queryKey, 'summary'],
    queryFn: getInvoiceSummary,
    enabled: Boolean(userId),
    staleTime: 0,
  })
  const records = useQuery({
    queryKey: [...queryKey, 'records', page, status],
    queryFn: () =>
      listInvoices({
        page,
        pageSize: invoicePageSize,
        status: status === 'all' ? undefined : status,
      }),
    enabled: Boolean(userId),
    staleTime: 0,
  })
  const balance = summary.data?.balance
  const profile = summary.data?.profile
  const hasBoundEmail = summary.data?.has_bound_email === true
  const available = balance?.available_fen ?? 0
  const refundAdjustment = balance?.adjustment_fen ?? 0
  const canApply =
    !summary.isError &&
    Boolean(summary.data?.can_apply && profile && hasBoundEmail)
  const money = (value: number) => formatInvoiceAmount(value, language)
  const filters = [
    { value: 'all' as const, label: t('All statuses') },
    ...invoiceStatuses.map((value) => ({
      value,
      label: t(invoiceStatusLabelKeys[value]),
    })),
  ]
  const totals = [
    { label: t('Available to invoice'), amount: balance?.available_fen },
    { label: t('Amount in progress'), amount: balance?.reserved_fen },
    { label: t('Amount invoiced'), amount: balance?.issued_fen },
  ]

  const change = useMutation({
    mutationFn: async (request: InvoiceChange) => {
      if ('amountFen' in request) {
        if (attempt.current?.amountFen !== request.amountFen) {
          attempt.current = {
            amountFen: request.amountFen,
            requestKey: crypto.randomUUID(),
          }
        }
        await applyForInvoice(request.amountFen, attempt.current.requestKey)
        return
      }
      const { id, status, version } = request.record
      const expected = { expected_status: status, expected_version: version }
      await updatePersonalInvoice(
        id,
        request.type === 'resubmit'
          ? {
              ...expected,
              action: 'resubmit',
              request_key: `resubmit:${id}:${version}`,
              note: request.note,
            }
          : { ...expected, action: 'cancel' }
      )
    },
    onSuccess: async (_, request) => {
      if ('amountFen' in request) {
        attempt.current = null
        setAmount('')
        toast.success(t('Invoice application submitted'))
      } else if (request.type === 'cancel') {
        toast.success(t('Invoice application canceled'))
      } else {
        toast.success(t('Invoice application resubmitted'))
      }
      setPage(1)
      setStatus('all')
      setTab('applications')
      setRecordAction(null)
      await queryClient.invalidateQueries({ queryKey })
    },
    onError: () => {
      void queryClient.invalidateQueries({ queryKey })
    },
  })

  function editAmount(next: string) {
    setAmount(next)
    setValidation('')
    change.reset()
  }

  function openRecordAction(next: RecordAction | null) {
    if (change.isPending) return
    change.reset()
    setRecordAction(next)
  }

  function submitApplication(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (change.isPending || !canApply || available <= 0) return
    setValidation('')
    const amountFen = parseInvoiceAmount(amount)
    if (amountFen === undefined || amountFen > available) {
      setValidation(
        t('Enter an amount from {{minimum}} to {{maximum}}.', {
          minimum: money(1),
          maximum: money(available),
        })
      )
      return
    }
    change.mutate({ amountFen })
  }

  async function saveDocument(record: InvoiceRecord) {
    setDownloading(record.id)
    try {
      await downloadInvoice(record.id)
    } catch {
      toast.error(t('Could not download the invoice.'))
    } finally {
      setDownloading(null)
    }
  }

  const verifyIdentityLink = (
    <Button
      type='button'
      variant='outline'
      size='sm'
      render={<Link to='/profile' search={{ tab: 'identity' }} />}
      nativeButton={false}
    >
      {t('Verify identity')}
    </Button>
  )
  const bindEmailLink = (
    <Button
      type='button'
      variant='outline'
      size='sm'
      render={<Link to='/profile' search={{ tab: 'bindings' }} />}
      nativeButton={false}
    >
      {t('Bind Email')}
    </Button>
  )
  const changeError = change.isError
    ? t(
        invoiceErrorKey(
          change.error,
          'Could not update the invoice application.'
        )
      )
    : null
  const isCancel = recordAction?.type === 'cancel'

  return (
    <>
      <SectionPageLayout>
        <SectionPageLayout.Title>
          {t('Invoice issuance')}
        </SectionPageLayout.Title>
        <SectionPageLayout.Description>
          {t(
            'Apply for an invoice using the verified amount paid across your recharges.'
          )}
        </SectionPageLayout.Description>
        <SectionPageLayout.Content>
          <div className='mx-auto flex w-full max-w-7xl flex-col gap-4 sm:gap-5'>
            {summary.isError ? (
              <div
                role='alert'
                className='flex flex-wrap items-center justify-between gap-3 rounded-lg border p-4 text-sm'
              >
                <span>{t('Could not load your invoice balance.')}</span>
                <Button
                  type='button'
                  variant='outline'
                  size='sm'
                  onClick={() => void summary.refetch()}
                >
                  {t('Retry')}
                </Button>
              </div>
            ) : (
              <dl
                aria-busy={summary.isPending}
                className='grid gap-2 sm:grid-cols-3 sm:gap-3'
              >
                {totals.map((total, index) => (
                  <div
                    key={total.label}
                    className='bg-card first:border-primary/25 first:bg-primary/5 flex items-center justify-between gap-2 rounded-lg border px-4 py-3 sm:block sm:p-4'
                  >
                    <dt className='text-muted-foreground text-xs font-medium sm:text-sm'>
                      {total.label}
                    </dt>
                    <dd className='text-lg font-semibold tabular-nums sm:mt-1.5 sm:text-2xl'>
                      {total.amount === undefined ? (
                        <Skeleton className='h-6 w-24' />
                      ) : (
                        <span
                          className={index === 0 ? 'text-primary' : undefined}
                        >
                          {money(total.amount)}
                        </span>
                      )}
                    </dd>
                  </div>
                ))}
              </dl>
            )}

            {!summary.isError && refundAdjustment > 0 && (
              <p className='text-muted-foreground text-sm'>
                {t(
                  'Refunds on other recharges reduce your available invoice balance by {{amount}}.',
                  {
                    amount: money(refundAdjustment),
                  }
                )}
              </p>
            )}

            <section aria-labelledby={`${fieldId}-apply`}>
              <Card data-card-hover='false' className='gap-0 rounded-lg py-0'>
                <div className='flex items-center gap-2.5 border-b px-4 py-3.5 sm:px-5'>
                  <ReceiptText
                    className='text-muted-foreground size-4 shrink-0'
                    aria-hidden='true'
                  />
                  <h3
                    id={`${fieldId}-apply`}
                    className='text-base font-semibold'
                  >
                    {t('Apply for an invoice')}
                  </h3>
                </div>
                <div className='grid divide-y md:grid-cols-[minmax(0,1fr)_minmax(0,1fr)] md:divide-x md:divide-y-0'>
                  <form
                    onSubmit={submitApplication}
                    className='flex min-w-0 flex-col gap-4 p-4 sm:p-5'
                  >
                    <Field data-invalid={Boolean(validation)}>
                      <FieldLabel htmlFor={fieldId}>
                        {t('Invoice amount (CNY)')}
                      </FieldLabel>
                      <div className='flex min-w-0 gap-2'>
                        <Input
                          id={fieldId}
                          inputMode='decimal'
                          value={amount}
                          placeholder='0.00'
                          autoComplete='off'
                          className='min-w-0 tabular-nums'
                          aria-invalid={Boolean(validation)}
                          aria-describedby={`${fieldId}-hint`}
                          disabled={
                            !canApply || available <= 0 || change.isPending
                          }
                          onChange={(event) => editAmount(event.target.value)}
                        />
                        <Button
                          type='button'
                          variant='outline'
                          disabled={
                            !canApply || available <= 0 || change.isPending
                          }
                          onClick={() =>
                            editAmount(invoiceAmountInput(available))
                          }
                        >
                          {t('Use full amount')}
                        </Button>
                      </div>
                      <FieldDescription id={`${fieldId}-hint`}>
                        {balance &&
                          (available > 0
                            ? `${t('Available to invoice')} ${money(available)}`
                            : t(
                                'There is no eligible recharge balance to invoice yet.'
                              ))}
                      </FieldDescription>
                      {validation && <FieldError>{validation}</FieldError>}
                    </Field>
                    {!recordAction && changeError && (
                      <FieldError role='alert'>{changeError}</FieldError>
                    )}
                    <Button
                      type='submit'
                      className='self-start'
                      disabled={!canApply || available <= 0 || change.isPending}
                    >
                      {t('Submit application')}
                    </Button>
                  </form>
                  <div
                    className='bg-muted/25 flex min-w-0 flex-col gap-4 p-4 sm:p-5'
                    aria-busy={summary.isPending}
                  >
                    <div className='flex min-w-0 gap-2.5'>
                      <ShieldCheck
                        className='text-muted-foreground mt-0.5 size-4 shrink-0'
                        aria-hidden='true'
                      />
                      <div className='min-w-0 flex-1 space-y-2'>
                        <h4 className='font-semibold'>
                          {t('Verified invoice details')}
                        </h4>
                        {summary.isPending && (
                          <Skeleton className='h-8 w-full max-w-56' />
                        )}
                        {profile && <InvoiceProfileFields profile={profile} />}
                        {summary.data && !profile && (
                          <div className='flex flex-wrap items-center gap-2'>
                            <p className='text-muted-foreground'>
                              {t(
                                'Complete identity verification before applying for an invoice.'
                              )}
                            </p>
                            {verifyIdentityLink}
                          </div>
                        )}
                      </div>
                    </div>
                    <div className='flex min-w-0 gap-2.5 border-t pt-4'>
                      <Mail
                        className='text-muted-foreground mt-0.5 size-4 shrink-0'
                        aria-hidden='true'
                      />
                      <div className='min-w-0 flex-1 space-y-1.5'>
                        <h4 className='font-semibold'>
                          {t('Invoice delivery')}
                        </h4>
                        {summary.isPending && (
                          <Skeleton className='h-4 w-full max-w-44' />
                        )}
                        {hasBoundEmail && (
                          <>
                            <p className='break-all'>
                              {summary.data?.delivery_email}
                            </p>
                            <p className='text-muted-foreground text-xs leading-relaxed'>
                              {t(
                                'We will send the invoice notice to the email address bound to your account when the invoice is issued.'
                              )}
                            </p>
                          </>
                        )}
                        {summary.data && !hasBoundEmail && (
                          <div className='flex flex-wrap items-center gap-2'>
                            <p className='text-muted-foreground'>
                              {t(
                                'Bind an email address before applying for an invoice.'
                              )}
                            </p>
                            {bindEmailLink}
                          </div>
                        )}
                      </div>
                    </div>
                  </div>
                </div>
              </Card>
            </section>

            <Tabs
              value={tab}
              onValueChange={(value) => {
                if (value === 'applications' || value === 'funding') {
                  setTab(value)
                }
              }}
              className='min-w-0 gap-3'
            >
              <TabsList aria-label={t('Invoicing records')}>
                <TabsTrigger value='applications'>
                  {t('Invoice applications')}
                </TabsTrigger>
                <TabsTrigger value='funding'>
                  {t('Invoice funding ledger')}
                </TabsTrigger>
              </TabsList>
              <TabsContent value='applications' className='min-w-0'>
                <Card data-card-hover='false' className='gap-0 rounded-lg py-0'>
                  <div className='flex flex-wrap items-center justify-between gap-2 border-b px-4 py-3.5 sm:px-5'>
                    <h3
                      id={`${fieldId}-records`}
                      className='text-base font-semibold'
                    >
                      {t('Invoice records')}
                    </h3>
                    <Select
                      items={filters}
                      value={status}
                      onValueChange={(value) => {
                        if (!value) return
                        setStatus(value)
                        setPage(1)
                      }}
                    >
                      <SelectTrigger
                        aria-label={t('Status')}
                        className='max-w-full min-w-36'
                      >
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {filters.map((filter) => (
                          <SelectItem key={filter.value} value={filter.value}>
                            {filter.label}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>
                  <div aria-busy={records.isPending}>
                    {records.isPending && (
                      <Skeleton className='m-4 h-12 sm:mx-5' />
                    )}
                    {records.isError && (
                      <div
                        role='alert'
                        className='flex flex-wrap items-center justify-between gap-2 p-4 sm:px-5'
                      >
                        <span>{t('Could not load invoice records.')}</span>
                        <Button
                          type='button'
                          variant='outline'
                          size='sm'
                          onClick={() => void records.refetch()}
                        >
                          {t('Retry')}
                        </Button>
                      </div>
                    )}
                    {records.data?.items.length === 0 && (
                      <p className='text-muted-foreground px-4 py-7 text-center sm:px-5'>
                        {status === 'all'
                          ? t('You have no invoice records yet.')
                          : t('No invoices match this filter.')}
                      </p>
                    )}
                    {Boolean(records.data?.items.length) && (
                      <ul className='divide-y'>
                        {records.data?.items.map((record) => (
                          <li
                            key={record.id}
                            className='flex flex-col gap-2.5 px-4 py-3.5 sm:px-5'
                          >
                            <div className='flex flex-wrap items-center justify-between gap-2.5'>
                              <div className='flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1.5'>
                                <span className='text-muted-foreground inline-flex items-center gap-1 text-xs'>
                                  {t('Application ID')}
                                  <InvoiceIdentifier
                                    value={String(record.id)}
                                    label={t('Application ID')}
                                  />
                                </span>
                                <span className='font-semibold tabular-nums'>
                                  {money(record.amount_fen)}
                                </span>
                                <InvoiceStatusBadge status={record.status} />
                                {record.historical && (
                                  <span className='text-muted-foreground text-xs'>
                                    {t('Historical invoice')}
                                  </span>
                                )}
                                <time
                                  className='text-muted-foreground text-xs tabular-nums'
                                  dateTime={new Date(
                                    record.created_at * 1000
                                  ).toISOString()}
                                >
                                  {formatTimestampToDate(record.created_at)}
                                </time>
                              </div>
                              <div className='flex flex-wrap items-center gap-2 empty:hidden'>
                                <Button
                                  type='button'
                                  size='sm'
                                  variant='outline'
                                  onClick={() => onOpenInvoice(record.id)}
                                >
                                  {t('View details')}
                                </Button>
                                {record.has_document && (
                                  <Button
                                    type='button'
                                    size='sm'
                                    variant='outline'
                                    disabled={downloading !== null}
                                    onClick={() => void saveDocument(record)}
                                  >
                                    <Download aria-hidden='true' />
                                    {t('Download PDF')}
                                  </Button>
                                )}
                                {record.status === 'needs_info' && (
                                  <Button
                                    type='button'
                                    size='sm'
                                    variant='outline'
                                    disabled={change.isPending}
                                    onClick={() =>
                                      openRecordAction({
                                        type: 'resubmit',
                                        record,
                                      })
                                    }
                                  >
                                    {t('Resubmit')}
                                  </Button>
                                )}
                                {(record.status === 'pending' ||
                                  record.status === 'needs_info') && (
                                  <Button
                                    type='button'
                                    size='sm'
                                    variant='ghost'
                                    disabled={change.isPending}
                                    onClick={() =>
                                      openRecordAction({
                                        type: 'cancel',
                                        record,
                                      })
                                    }
                                  >
                                    {t('Cancel application')}
                                  </Button>
                                )}
                              </div>
                            </div>
                            {(record.invoice_number ||
                              record.red_lettered_fen > 0) && (
                              <div className='text-muted-foreground flex flex-wrap gap-x-5 gap-y-1 text-xs'>
                                {record.invoice_number && (
                                  <span className='break-all'>
                                    {t('Invoice number')}{' '}
                                    <InvoiceIdentifier
                                      value={record.invoice_number}
                                      label={t('Invoice number')}
                                    />
                                  </span>
                                )}
                                {record.red_lettered_fen > 0 && (
                                  <span>
                                    {t('Credit note amount')}{' '}
                                    {money(record.red_lettered_fen)} ·{' '}
                                    {t('Net amount invoiced')}{' '}
                                    {money(
                                      record.amount_fen -
                                        record.red_lettered_fen
                                    )}
                                  </span>
                                )}
                              </div>
                            )}
                            {record.customer_note && (
                              <p className='bg-muted/45 rounded-md px-2.5 py-1.5 break-words whitespace-pre-wrap'>
                                {record.customer_note}
                              </p>
                            )}
                          </li>
                        ))}
                      </ul>
                    )}
                    {records.data && (
                      <InvoicePagination
                        page={page}
                        total={records.data.total}
                        onPageChange={setPage}
                      />
                    )}
                  </div>
                </Card>
              </TabsContent>
              <TabsContent value='funding' className='min-w-0'>
                {userId && (
                  <InvoiceFundingLedger
                    userId={userId}
                    selectedTopUpId={invoiceId ? null : selectedTopUpId}
                    onSelectTopUp={setSelectedTopUpId}
                    onOpenInvoice={onOpenInvoice}
                  />
                )}
              </TabsContent>
            </Tabs>
          </div>
        </SectionPageLayout.Content>
      </SectionPageLayout>
      {!!invoiceId && !!userId && (
        <PersonalInvoiceDetails
          key={invoiceId}
          userId={userId}
          invoiceId={invoiceId}
          onClose={onCloseInvoice}
          onOpenFunding={(id) => {
            setSelectedTopUpId(id)
            setTab('funding')
            onCloseInvoice()
          }}
        />
      )}

      <Dialog
        open={recordAction !== null}
        onOpenChange={(open) => {
          if (!open) openRecordAction(null)
        }}
      >
        {recordAction && (
          <DialogContent className='overflow-auto sm:max-w-lg'>
            <DialogHeader className='pr-7'>
              <DialogTitle>
                {isCancel
                  ? t('Cancel application')
                  : t('Resubmit invoice application')}
              </DialogTitle>
              <DialogDescription>
                {isCancel
                  ? t(
                      'Canceling this application will release {{amount}} back to your invoiceable balance.',
                      { amount: money(recordAction.record.amount_fen) }
                    )
                  : t(
                      'Your verified identity details will be used on the invoice.'
                    )}
              </DialogDescription>
            </DialogHeader>
            <form
              className='flex flex-col gap-3'
              onSubmit={(event) => {
                event.preventDefault()
                if (change.isPending || (!isCancel && !canApply)) return
                const note = isCancel
                  ? undefined
                  : String(
                      new FormData(event.currentTarget).get('note') ?? ''
                    ).trim()
                change.mutate({ ...recordAction, note })
              }}
            >
              {!isCancel && profile && (
                <div className='bg-muted/35 rounded-lg border p-3'>
                  <InvoiceProfileFields profile={profile} />
                </div>
              )}
              {!isCancel && recordAction.record.customer_note && (
                <p className='bg-muted/45 rounded-md p-2.5 break-words whitespace-pre-wrap'>
                  {recordAction.record.customer_note}
                </p>
              )}
              {!isCancel && (
                <FieldGroup>
                  <Field>
                    <FieldLabel htmlFor={`${fieldId}-resubmit-note`}>
                      {t('Extra Notes (Optional)')}
                    </FieldLabel>
                    <Textarea
                      id={`${fieldId}-resubmit-note`}
                      name='note'
                      maxLength={1000}
                      disabled={change.isPending}
                    />
                  </Field>
                </FieldGroup>
              )}
              {!isCancel && summary.data && (!profile || !hasBoundEmail) && (
                <div className='flex flex-wrap gap-2'>
                  {!profile && verifyIdentityLink}
                  {!hasBoundEmail && bindEmailLink}
                </div>
              )}
              {changeError && (
                <FieldError role='alert'>{changeError}</FieldError>
              )}
              <DialogFooter>
                <Button
                  type='button'
                  variant='outline'
                  disabled={change.isPending}
                  onClick={() => openRecordAction(null)}
                >
                  {t('Back')}
                </Button>
                <Button
                  type='submit'
                  variant={isCancel ? 'destructive' : 'default'}
                  disabled={change.isPending || (!isCancel && !canApply)}
                >
                  {isCancel ? t('Cancel application') : t('Resubmit')}
                </Button>
              </DialogFooter>
            </form>
          </DialogContent>
        )}
      </Dialog>
    </>
  )
}
