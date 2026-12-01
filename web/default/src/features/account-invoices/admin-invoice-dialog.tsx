import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Download } from 'lucide-react'
import { useId, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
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
  FieldLabel,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'

import { AdminInvoiceDetails } from './admin-invoice-details'
import {
  formatInvoiceAmount,
  invoiceAmountInput,
  parseInvoiceAmount,
} from './amount'
import {
  accountInvoiceQueryKey,
  downloadInvoice,
  getAdminInvoice,
  invoiceErrorKey,
  recordInvoiceRedLetter,
  retryInvoiceEmail,
  updateAdminInvoice,
} from './api'
import type { InvoiceAction, InvoiceDetail } from './types'

type ReviewAction =
  | Extract<
      InvoiceAction,
      'start_processing' | 'request_info' | 'reject' | 'issue'
    >
  | 'red_letter'

const maxInvoicePDFBytes = 4 * 1024 * 1024

const allowedActions: Record<InvoiceDetail['status'], ReviewAction[]> = {
  pending: ['start_processing', 'request_info', 'reject'],
  needs_info: ['reject'],
  processing: ['issue', 'request_info', 'reject'],
  issued: ['red_letter'],
  rejected: [],
  canceled: [],
}

const reviewActionLabels: Record<ReviewAction, string> = {
  start_processing: 'Start processing',
  request_info: 'Return for more information',
  reject: 'Reject application',
  issue: 'Record issued invoice',
  red_letter: 'Record a credit note',
}

export function AdminInvoiceDialog({
  administratorId,
  invoiceId,
  invoicingEnabled,
  onOpenPayment,
  onClose,
}: {
  administratorId?: number
  invoiceId: number
  invoicingEnabled: boolean
  onOpenPayment: (topUpId: number) => void
  onClose: () => void
}) {
  const { t, i18n } = useTranslation()
  const queryClient = useQueryClient()
  const fieldId = useId()
  const [action, setAction] = useState<ReviewAction | null>(null)
  const [note, setNote] = useState('')
  const [reference, setReference] = useState('')
  const [amount, setAmount] = useState('')
  const [pdf, setPDF] = useState<File | null>(null)
  const [validation, setValidation] = useState('')
  const [downloading, setDownloading] = useState(false)
  const key = [
    ...accountInvoiceQueryKey,
    'admin',
    administratorId,
    'detail',
    invoiceId,
  ] as const
  const details = useQuery({
    queryKey: key,
    queryFn: () => getAdminInvoice(invoiceId),
    staleTime: 0,
    refetchInterval: (query) => {
      const status = query.state.data?.email_delivery?.status
      return status === 'pending' || status === 'sending' ? 2000 : false
    },
  })
  const invoice = details.data
  const availableActions = invoice
    ? allowedActions[invoice.status].filter(
        (next) => invoicingEnabled || next !== 'issue'
      )
    : []
  const remaining = invoice ? invoice.amount_fen - invoice.red_lettered_fen : 0
  const money = (value: number) =>
    formatInvoiceAmount(value, i18n.resolvedLanguage || i18n.language)

  const update = useMutation({
    mutationFn: async (command: {
      action: ReviewAction
      record: InvoiceDetail
      amountFen?: number
    }) => {
      if (command.action === 'red_letter') {
        if (command.amountFen === undefined) return
        await recordInvoiceRedLetter(invoiceId, {
          amount_fen: command.amountFen,
          evidence_reference: reference.trim(),
          note: note.trim(),
        })
        return
      }
      await updateAdminInvoice(
        invoiceId,
        {
          action: command.action,
          expected_status: command.record.status,
          expected_version: command.record.version,
          note: note.trim() || undefined,
          invoice_number:
            command.action === 'issue' ? reference.trim() : undefined,
        },
        command.action === 'issue' ? (pdf ?? undefined) : undefined
      )
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: accountInvoiceQueryKey })
      setAction(null)
      toast.success(t('Invoice record updated'))
    },
    onError: () => {
      void queryClient.invalidateQueries({ queryKey: accountInvoiceQueryKey })
    },
  })

  const retryEmail = useMutation({
    mutationFn: (attempts: number) => retryInvoiceEmail(invoiceId, attempts),
    onSuccess: () => toast.success(t('Email notification queued')),
    onError: (error) =>
      toast.error(
        t(invoiceErrorKey(error, 'Could not queue the email notification.'))
      ),
    onSettled: () => queryClient.invalidateQueries({ queryKey: key }),
  })

  function startAction(next: ReviewAction | null) {
    if (update.isPending) return
    update.reset()
    setNote('')
    setReference('')
    setPDF(null)
    setAmount(next === 'red_letter' ? invoiceAmountInput(remaining) : '')
    setValidation('')
    setAction(next)
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (
      update.isPending ||
      !action ||
      !invoice ||
      !availableActions.includes(action)
    ) {
      return
    }
    update.reset()
    setValidation('')
    const amountFen =
      action === 'red_letter' ? parseInvoiceAmount(amount) : undefined
    if (action === 'red_letter' && (!amountFen || amountFen > remaining)) {
      setValidation(
        t('Enter an amount from {{minimum}} to {{maximum}}.', {
          minimum: money(1),
          maximum: money(remaining),
        })
      )
      return
    }
    if (
      action === 'issue' &&
      (!pdf ||
        (!pdf.name.toLowerCase().endsWith('.pdf') &&
          pdf.type !== 'application/pdf'))
    ) {
      setValidation(t('Select a PDF invoice.'))
      return
    }
    if (action === 'issue' && pdf && pdf.size > maxInvoicePDFBytes) {
      setValidation(t('The invoice PDF must be 4 MiB or smaller.'))
      return
    }
    if ((action === 'request_info' || action === 'reject') && !note.trim()) {
      setValidation(t('Enter a reason for the customer.'))
      return
    }
    if ((action === 'issue' || action === 'red_letter') && !reference.trim()) {
      setValidation(t('Enter a reference.'))
      return
    }
    update.mutate({ action, record: invoice, amountFen })
  }

  async function saveDocument() {
    setDownloading(true)
    try {
      await downloadInvoice(invoiceId, true)
    } catch {
      toast.error(t('Could not download the invoice.'))
    } finally {
      setDownloading(false)
    }
  }

  const showReason = action === 'request_info' || action === 'reject'
  const showReference = action === 'issue' || action === 'red_letter'
  const activeActionAllowed = !action || availableActions.includes(action)

  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open && !update.isPending) onClose()
      }}
    >
      <DialogContent
        className='min-h-0 grid-rows-[auto_minmax(0,1fr)_auto] overflow-hidden sm:max-w-3xl'
        showCloseButton={!update.isPending}
      >
        <DialogHeader className='pr-7'>
          <DialogTitle>
            {action
              ? t(reviewActionLabels[action])
              : t('Invoice application #{{id}}', { id: invoiceId })}
          </DialogTitle>
          <DialogDescription>
            {action === 'issue' &&
              t(
                'Enter the invoice number and upload its official PDF. The system will email the customer a download link.'
              )}
            {action === 'red_letter' &&
              t('Record a credit note already issued outside OmniRouters.')}
            {action === 'start_processing' &&
              t('Move this application to issuing.')}
            {showReason &&
              t('The customer will see this reason in their invoice records.')}
            {!action &&
              t('Review the invoicing details and allocated payments.')}
          </DialogDescription>
        </DialogHeader>
        <div className='min-h-0 overflow-y-auto px-1'>
          {!action && details.isPending && <Skeleton className='h-28 w-full' />}
          {!action && details.isError && (
            <div role='alert' className='flex flex-wrap items-center gap-2 p-2'>
              {t('Could not load the invoice application.')}
              <Button
                variant='outline'
                size='sm'
                onClick={() => void details.refetch()}
              >
                {t('Retry')}
              </Button>
            </div>
          )}
          {!action && invoice && (
            <AdminInvoiceDetails
              invoice={invoice}
              onOpenPayment={onOpenPayment}
              retryingEmail={retryEmail.isPending}
              onRetryEmail={invoicingEnabled ? retryEmail.mutate : undefined}
            />
          )}
          {action && invoice && (
            <form
              id={`${fieldId}-form`}
              onSubmit={submit}
              className='flex flex-col gap-4 pb-1'
            >
              <div className='bg-muted/35 flex flex-wrap items-center justify-between gap-2 rounded-lg border px-3 py-2'>
                <span>
                  {t('Invoice application #{{id}}', { id: invoice.id })}
                </span>
                <span className='font-semibold tabular-nums'>
                  {money(invoice.amount_fen)}
                </span>
              </div>
              {action === 'red_letter' && (
                <Field>
                  <FieldLabel htmlFor={`${fieldId}-amount`}>
                    {t('Credit note amount (CNY)')}
                  </FieldLabel>
                  <Input
                    id={`${fieldId}-amount`}
                    value={amount}
                    onChange={(event) => setAmount(event.target.value)}
                    inputMode='decimal'
                    required
                    disabled={update.isPending}
                  />
                  <FieldDescription>
                    {t('Remaining amount: {{amount}}', {
                      amount: money(remaining),
                    })}
                  </FieldDescription>
                </Field>
              )}
              {showReference && (
                <Field>
                  <FieldLabel htmlFor={`${fieldId}-reference`}>
                    {action === 'issue'
                      ? t('Invoice number')
                      : t('Credit note reference')}
                  </FieldLabel>
                  <Input
                    id={`${fieldId}-reference`}
                    value={reference}
                    onChange={(event) => setReference(event.target.value)}
                    maxLength={action === 'issue' ? 128 : 255}
                    required
                    disabled={update.isPending}
                  />
                </Field>
              )}
              {action === 'issue' && (
                <Field>
                  <FieldLabel htmlFor={`${fieldId}-pdf`}>
                    {t('Invoice PDF')}
                  </FieldLabel>
                  <Input
                    id={`${fieldId}-pdf`}
                    type='file'
                    accept='.pdf,application/pdf'
                    onChange={(event) =>
                      setPDF(event.target.files?.[0] ?? null)
                    }
                    required
                    disabled={update.isPending}
                  />
                </Field>
              )}
              {(showReason || action === 'red_letter') && (
                <Field>
                  <FieldLabel htmlFor={`${fieldId}-note`}>
                    {showReason ? t('Reason for the customer') : t('Note')}
                  </FieldLabel>
                  <Textarea
                    id={`${fieldId}-note`}
                    value={note}
                    onChange={(event) => setNote(event.target.value)}
                    required={showReason}
                    maxLength={1000}
                    disabled={update.isPending}
                  />
                </Field>
              )}
              {validation && <FieldError>{validation}</FieldError>}
              {update.isError && (
                <FieldError>
                  {t(
                    invoiceErrorKey(
                      update.error,
                      'Could not update the invoice application.'
                    )
                  )}
                </FieldError>
              )}
              {!activeActionAllowed && !update.isError && (
                <FieldError>
                  {t('This application has changed. Refresh and try again.')}
                </FieldError>
              )}
            </form>
          )}
        </div>
        <DialogFooter>
          {action ? (
            <>
              <Button
                variant='outline'
                disabled={update.isPending}
                onClick={() => startAction(null)}
              >
                {t('Back')}
              </Button>
              <Button
                form={`${fieldId}-form`}
                type='submit'
                variant={action === 'reject' ? 'destructive' : 'default'}
                disabled={update.isPending || !activeActionAllowed}
              >
                {t(reviewActionLabels[action])}
              </Button>
            </>
          ) : (
            <>
              <Button variant='ghost' onClick={onClose}>
                {t('Close')}
              </Button>
              {invoice?.has_document && (
                <Button
                  variant='outline'
                  disabled={downloading}
                  onClick={() => void saveDocument()}
                >
                  <Download aria-hidden='true' />
                  {t('Download PDF')}
                </Button>
              )}
              {availableActions.map((next) => (
                <Button
                  key={next}
                  variant={
                    next === 'issue' || next === 'start_processing'
                      ? 'default'
                      : 'outline'
                  }
                  disabled={next === 'red_letter' && remaining <= 0}
                  onClick={() => startAction(next)}
                >
                  {t(reviewActionLabels[next])}
                </Button>
              ))}
            </>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
