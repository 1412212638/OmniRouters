import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useId, useRef, useState, type FormEvent } from 'react'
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
import { Textarea } from '@/components/ui/textarea'
import { formatTimestampForInput, parseTimestampFromInput } from '@/lib/format'

import {
  formatInvoiceAmount,
  invoiceAmountInput,
  parseInvoiceAmount,
  parsePositiveId,
} from './amount'
import {
  accountInvoiceQueryKey,
  invoiceErrorKey,
  recordInvoiceRefund,
  registerHistoricalInvoice,
  verifyHistoricalInvoicePayment,
} from './api'
import type { InvoiceFundingRow } from './invoice-records-types'
import type {
  HistoricalInvoice,
  HistoricalPayment,
  InvoiceRefund,
} from './types'

export type LedgerOperation = 'verify' | 'historical' | 'refund'

type LedgerCommand =
  | { operation: 'verify'; input: HistoricalPayment }
  | { operation: 'historical'; input: HistoricalInvoice }
  | { operation: 'refund'; input: InvoiceRefund }

const ledgerCopy = {
  verify: {
    title: 'Verify a payment',
    amount: 'Paid amount (CNY)',
    reference: 'Payment reference',
    description:
      'Use the actual CNY amount from the payment provider to add an eligible historical recharge.',
    success: 'Payment verified',
  },
  historical: {
    title: 'Register an offline invoice',
    amount: 'Invoice amount (CNY)',
    reference: 'Invoice number',
    description:
      'Record an invoice already issued outside OmniRouters to prevent duplicate invoicing.',
    success: 'Offline invoice registered',
  },
  refund: {
    title: 'Record a refund',
    amount: 'Refund amount (CNY)',
    reference: 'Refund reference',
    description:
      'Record a completed refund to adjust the invoiceable amount for the original recharge.',
    success: 'Refund recorded',
  },
} as const

export function InvoiceLedgerDialog({
  operation,
  initialUserId,
  payment,
  onClose,
}: {
  operation: LedgerOperation
  initialUserId?: number
  payment?: InvoiceFundingRow
  onClose: () => void
}) {
  const { t, i18n } = useTranslation()
  const queryClient = useQueryClient()
  const fieldId = useId()
  const attempt = useRef<{ payload: string; requestKey: string }>(null)
  const [userId, setUserId] = useState(
    String(payment?.user_id ?? initialUserId ?? '')
  )
  const [topUpId, setTopUpId] = useState(String(payment?.topup_id ?? ''))
  const [amount, setAmount] = useState(
    operation === 'verify' && payment?.checkout_fen
      ? invoiceAmountInput(payment.checkout_fen)
      : ''
  )
  const [date, setDate] = useState(
    operation === 'verify' && payment?.paid_at
      ? formatTimestampForInput(payment.paid_at)
      : ''
  )
  const [reference, setReference] = useState('')
  const [note, setNote] = useState('')
  const [validation, setValidation] = useState('')
  const copy = ledgerCopy[operation]
  const isOffline = operation === 'historical'
  const isRefund = operation === 'refund'
  const money = (fen: number) =>
    formatInvoiceAmount(fen, i18n.resolvedLanguage || i18n.language)

  const save = useMutation({
    mutationFn: async ({
      user,
      command,
    }: {
      user: number
      command: LedgerCommand
    }) => {
      switch (command.operation) {
        case 'verify':
          await verifyHistoricalInvoicePayment(user, command.input)
          break
        case 'historical':
          await registerHistoricalInvoice(user, command.input)
          break
        case 'refund':
          await recordInvoiceRefund(user, command.input)
          break
      }
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: accountInvoiceQueryKey })
      toast.success(t(copy.success))
      onClose()
    },
  })

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (save.isPending) return
    setValidation('')
    save.reset()
    const parsedUserId = parsePositiveId(userId)
    const parsedTopUpId = parsePositiveId(topUpId)
    const amountFen = parseInvoiceAmount(amount)
    const recordedAt = parseTimestampFromInput(date)
    const evidence = reference.trim()
    const reason = note.trim()
    if (!parsedUserId || (!isOffline && !parsedTopUpId)) {
      setValidation(t('Enter valid account and recharge identifiers.'))
      return
    }
    if (!amountFen) {
      setValidation(t('Enter a positive amount with up to two decimal places.'))
      return
    }
    if (
      !isRefund &&
      (!Number.isSafeInteger(recordedAt) ||
        recordedAt <= 0 ||
        recordedAt > Date.now() / 1000)
    ) {
      setValidation(t('Enter a valid date and time in the past.'))
      return
    }
    if (
      payment &&
      isRefund &&
      amountFen > (payment.paid_fen ?? 0) - payment.refunded_fen
    ) {
      setValidation(t('The refund exceeds the remaining paid amount.'))
      return
    }
    if (!reason) {
      setValidation(t('Enter a note for this ledger entry.'))
      return
    }
    if (!evidence) {
      setValidation(t('Enter a reference.'))
      return
    }

    if (isOffline) {
      const payload = {
        amount_fen: amountFen,
        issued_at: recordedAt,
        invoice_number: evidence,
        note: reason,
      }
      const attemptPayload = JSON.stringify({ user: parsedUserId, ...payload })
      if (attempt.current?.payload !== attemptPayload) {
        attempt.current = {
          payload: attemptPayload,
          requestKey: crypto.randomUUID(),
        }
      }
      save.mutate({
        user: parsedUserId,
        command: {
          operation,
          input: { ...payload, request_key: attempt.current.requestKey },
        },
      })
      return
    }
    if (!parsedTopUpId) return
    if (isRefund) {
      save.mutate({
        user: parsedUserId,
        command: {
          operation,
          input: {
            topup_id: parsedTopUpId,
            amount_fen: amountFen,
            evidence_reference: evidence,
            note: reason,
          },
        },
      })
      return
    }
    save.mutate({
      user: parsedUserId,
      command: {
        operation,
        input: {
          topup_id: parsedTopUpId,
          paid_fen: amountFen,
          paid_at: recordedAt,
          evidence_reference: evidence,
          note: reason,
        },
      },
    })
  }

  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open && !save.isPending) onClose()
      }}
    >
      <DialogContent
        className='overflow-auto sm:max-w-lg'
        showCloseButton={!save.isPending}
      >
        <DialogHeader className='pr-7'>
          <DialogTitle>{t(copy.title)}</DialogTitle>
          <DialogDescription>{t(copy.description)}</DialogDescription>
        </DialogHeader>
        <form className='flex flex-col gap-4' onSubmit={submit}>
          {payment && (
            <dl className='bg-muted/35 flex flex-wrap gap-x-6 gap-y-2 rounded-lg border p-3 text-sm'>
              <div>
                <dt className='text-muted-foreground'>{t('Order number')}</dt>
                <dd className='font-medium break-all'>{payment.trade_no}</dd>
              </div>
              {isRefund && (
                <>
                  <div>
                    <dt className='text-muted-foreground'>
                      {t('Paid amount')}
                    </dt>
                    <dd className='tabular-nums'>
                      {money(payment.paid_fen ?? 0)}
                    </dd>
                  </div>
                  <div>
                    <dt className='text-muted-foreground'>
                      {t('Refunded amount')}
                    </dt>
                    <dd className='tabular-nums'>
                      {money(payment.refunded_fen)}
                    </dd>
                  </div>
                </>
              )}
            </dl>
          )}
          <div className='grid grid-cols-1 gap-3 sm:grid-cols-2'>
            <Field>
              <FieldLabel htmlFor={`${fieldId}-user`}>
                {t('User ID')}
              </FieldLabel>
              <Input
                id={`${fieldId}-user`}
                value={userId}
                readOnly={Boolean(payment)}
                onChange={(event) => setUserId(event.target.value)}
                inputMode='numeric'
                required
                disabled={save.isPending}
              />
            </Field>
            {!isOffline && (
              <Field>
                <FieldLabel htmlFor={`${fieldId}-recharge`}>
                  {t('Recharge record ID')}
                </FieldLabel>
                <Input
                  id={`${fieldId}-recharge`}
                  value={topUpId}
                  readOnly={Boolean(payment)}
                  onChange={(event) => setTopUpId(event.target.value)}
                  inputMode='numeric'
                  required
                  disabled={save.isPending}
                />
              </Field>
            )}
            <Field>
              <FieldLabel htmlFor={`${fieldId}-amount`}>
                {t(copy.amount)}
              </FieldLabel>
              <Input
                id={`${fieldId}-amount`}
                value={amount}
                onChange={(event) => setAmount(event.target.value)}
                inputMode='decimal'
                required
                disabled={save.isPending}
              />
            </Field>
            {!isRefund && (
              <Field className='sm:col-span-2'>
                <FieldLabel htmlFor={`${fieldId}-date`}>
                  {isOffline ? t('Issued at') : t('Paid at')}
                </FieldLabel>
                <Input
                  id={`${fieldId}-date`}
                  type='datetime-local'
                  value={date}
                  onChange={(event) => setDate(event.target.value)}
                  required
                  disabled={save.isPending}
                />
              </Field>
            )}
          </div>
          <Field>
            <FieldLabel htmlFor={`${fieldId}-reference`}>
              {t(copy.reference)}
            </FieldLabel>
            <Input
              id={`${fieldId}-reference`}
              value={reference}
              onChange={(event) => setReference(event.target.value)}
              maxLength={isOffline ? 128 : 255}
              required
              disabled={save.isPending}
            />
            {!isOffline && (
              <FieldDescription>
                {t('Use the reference from the payment provider.')}
              </FieldDescription>
            )}
          </Field>
          <Field>
            <FieldLabel htmlFor={`${fieldId}-note`}>{t('Note')}</FieldLabel>
            <Textarea
              id={`${fieldId}-note`}
              value={note}
              required
              onChange={(event) => setNote(event.target.value)}
              maxLength={1000}
              disabled={save.isPending}
            />
          </Field>
          {validation && <FieldError>{validation}</FieldError>}
          {save.isError && (
            <FieldError>
              {t(
                invoiceErrorKey(
                  save.error,
                  'Could not save the invoice ledger entry.'
                )
              )}
            </FieldError>
          )}
          <DialogFooter>
            <Button
              type='button'
              variant='outline'
              onClick={onClose}
              disabled={save.isPending}
            >
              {t('Cancel')}
            </Button>
            <Button type='submit' disabled={save.isPending}>
              {t('Save')}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
