import { useId, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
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

import { parsePositiveId } from './amount'
import { invoiceDateRange } from './invoice-date-range'
import {
  invoiceStatuses,
  invoiceStatusLabelKeys,
  type InvoiceSearch,
  type InvoiceStatus,
} from './types'

type SearchField = 'invoice_id' | 'invoice_number' | 'trade_no'

export function AdminInvoiceFilters({
  onSearch,
}: {
  onSearch: (query: InvoiceSearch) => void
}) {
  const { t } = useTranslation()
  const id = useId()
  const [field, setField] = useState<SearchField>('invoice_id')
  const [identifier, setIdentifier] = useState('')
  const [user, setUser] = useState('')
  const [status, setStatus] = useState<InvoiceStatus | 'all'>('all')
  const [from, setFrom] = useState('')
  const [through, setThrough] = useState('')
  const [error, setError] = useState('')
  const searchFields = [
    { value: 'invoice_id' as const, label: t('Application ID') },
    { value: 'invoice_number' as const, label: t('Invoice number') },
    { value: 'trade_no' as const, label: t('Order number') },
  ]
  const statuses = [
    { value: 'all' as const, label: t('All statuses') },
    ...invoiceStatuses.map((value) => ({
      value,
      label: t(invoiceStatusLabelKeys[value]),
    })),
  ]

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const search: InvoiceSearch = {}
    if (user.trim()) {
      search.user_id = parsePositiveId(user)
      if (!search.user_id) return setError(t('Enter a valid user ID.'))
    }
    const value = identifier.trim()
    if (value && field === 'invoice_id') {
      search.invoice_id = parsePositiveId(value.replace(/^#/, ''))
      if (!search.invoice_id) {
        return setError(t('Enter a valid application ID.'))
      }
    } else if (value && field !== 'invoice_id') {
      search[field] = value
    }
    if (from && through && from > through) {
      return setError(t('The end date must be on or after the start date.'))
    }
    if (status !== 'all') search.status = status
    setError('')
    onSearch({ ...search, ...invoiceDateRange(from, through) })
  }

  function clear() {
    setUser('')
    setIdentifier('')
    setFrom('')
    setThrough('')
    setStatus('all')
    setError('')
    onSearch({})
  }

  return (
    <form className='flex flex-col gap-2' onSubmit={submit}>
      <FieldGroup className='grid grid-cols-2 items-end gap-3 lg:grid-cols-[minmax(16rem,2fr)_minmax(5rem,0.7fr)_repeat(3,minmax(7rem,1fr))_auto]'>
        <Field className='col-span-2 min-w-0 lg:col-span-1'>
          <FieldLabel htmlFor={`${id}-value`}>
            {t('Find an application')}
          </FieldLabel>
          <div className='flex min-w-0 gap-1.5'>
            <Select
              items={searchFields}
              value={field}
              onValueChange={(v) => {
                if (v) setField(v)
              }}
            >
              <SelectTrigger className='shrink-0' aria-label={t('Search by')}>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  {searchFields.map((item) => (
                    <SelectItem key={item.value} value={item.value}>
                      {item.label}
                    </SelectItem>
                  ))}
                </SelectGroup>
              </SelectContent>
            </Select>
            <Input
              id={`${id}-value`}
              className='min-w-0'
              value={identifier}
              maxLength={255}
              onChange={(e) => setIdentifier(e.target.value)}
            />
          </div>
        </Field>
        <Field className='min-w-0'>
          <FieldLabel htmlFor={`${id}-user`}>{t('User ID')}</FieldLabel>
          <Input
            id={`${id}-user`}
            value={user}
            inputMode='numeric'
            onChange={(e) => setUser(e.target.value)}
          />
        </Field>
        <Field className='min-w-0'>
          <FieldLabel htmlFor={`${id}-status`}>{t('Status')}</FieldLabel>
          <Select
            items={statuses}
            value={status}
            onValueChange={(v) => {
              if (v) setStatus(v)
            }}
          >
            <SelectTrigger id={`${id}-status`} className='w-full'>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectGroup>
                {statuses.map((item) => (
                  <SelectItem value={item.value} key={item.value}>
                    {item.label}
                  </SelectItem>
                ))}
              </SelectGroup>
            </SelectContent>
          </Select>
        </Field>
        <Field className='min-w-0'>
          <FieldLabel htmlFor={`${id}-from`}>{t('Start date')}</FieldLabel>
          <Input
            className='min-w-0'
            id={`${id}-from`}
            type='date'
            value={from}
            max={through || undefined}
            onChange={(e) => setFrom(e.target.value)}
          />
        </Field>
        <Field className='min-w-0'>
          <FieldLabel htmlFor={`${id}-through`}>{t('End date')}</FieldLabel>
          <Input
            className='min-w-0'
            id={`${id}-through`}
            type='date'
            value={through}
            min={from || undefined}
            onChange={(e) => setThrough(e.target.value)}
          />
        </Field>
        <div className='flex items-center gap-1'>
          <Button variant='outline' type='submit'>
            {t('Search')}
          </Button>
          <Button variant='ghost' type='button' onClick={clear}>
            {t('Clear')}
          </Button>
        </div>
      </FieldGroup>
      {error && <FieldError>{error}</FieldError>}
    </form>
  )
}
