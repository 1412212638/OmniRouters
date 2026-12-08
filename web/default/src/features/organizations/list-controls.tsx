import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { Field, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { formatQuota } from '@/lib/format'

import type { OrganizationFilters } from './api'
import type { OrganizationActivity } from './types'

export function QueryState({
  query,
  empty,
}: {
  query: { isError: boolean; isPending: boolean; refetch: () => unknown }
  empty?: boolean
}) {
  const { t } = useTranslation()
  if (query.isError) {
    return (
      <div role='alert' className='flex items-center gap-2 text-sm'>
        {t('Failed to load data')}
        <Button
          size='sm'
          variant='outline'
          onClick={() => void query.refetch()}
        >
          {t('Retry')}
        </Button>
      </div>
    )
  }
  if (query.isPending) return <p role='status'>{t('Loading...')}</p>
  return empty ? (
    <p className='text-muted-foreground text-sm'>{t('No records found')}</p>
  ) : null
}
export function Pager({
  page,
  total,
  change,
}: {
  page: number
  total: number
  change: (p: number) => void
}) {
  const { t } = useTranslation()
  if (total <= 20 && page === 1) return null
  return (
    <div className='flex items-center justify-end gap-2'>
      <Button
        size='sm'
        variant='outline'
        disabled={page <= 1}
        onClick={() => change(page - 1)}
      >
        {t('Previous')}
      </Button>
      <span>
        {page} / {Math.max(page, Math.ceil(total / 20))}
      </span>
      <Button
        size='sm'
        variant='outline'
        disabled={page * 20 >= total}
        onClick={() => change(page + 1)}
      >
        {t('Next')}
      </Button>
    </div>
  )
}

export function ListFilters({
  section,
  manager,
  initial,
  apply,
}: {
  section: 'wallet' | 'keys' | 'logs'
  manager: boolean
  initial: OrganizationFilters
  apply: (f: OrganizationFilters) => void
}) {
  const { t } = useTranslation()
  const [draft, setDraft] = useState(initial)
  function input(key: string, label: string, type = 'text') {
    return (
      <Field key={key}>
        <FieldLabel>
          {label}
          <Input
            type={type}
            min={type === 'number' ? 1 : undefined}
            value={draft[key] || ''}
            onChange={(e) => setDraft({ ...draft, [key]: e.target.value })}
          />
        </FieldLabel>
      </Field>
    )
  }
  const dates = section !== 'keys'
  const selectKey = section === 'wallet' ? 'type' : 'status'
  return (
    <form
      className='flex flex-wrap items-end gap-2 [&_[data-slot=field]]:w-auto [&_label]:flex [&_label]:flex-col [&_label]:items-start [&_label]:gap-1'
      onSubmit={(event) => {
        event.preventDefault()
        apply(draft)
      }}
    >
      {manager &&
        section !== 'wallet' &&
        input('user_id', t('User ID'), 'number')}
      {section === 'logs' && (
        <>
          {input('model_name', t('Model'))}
          {input('token_id', t('Key ID'), 'number')}
        </>
      )}
      {section === 'wallet' &&
        draft.transaction_id &&
        input('transaction_id', t('Transaction ID'), 'number')}
      {dates && (
        <>
          {input('from', t('Start date'), 'date')}
          {input('until', t('End date'), 'date')}
        </>
      )}
      {section !== 'logs' && (
        <NativeSelect
          aria-label={t(section === 'wallet' ? 'Type' : 'Status')}
          value={draft[selectKey] || ''}
          onChange={(e) => setDraft({ ...draft, [selectKey]: e.target.value })}
        >
          <NativeSelectOption value=''>{t('All')}</NativeSelectOption>
          {section === 'wallet' ? (
            <>
              <NativeSelectOption value='transfer_in'>
                {t('Transfer in')}
              </NativeSelectOption>
              <NativeSelectOption value='topup'>
                {t('Add funds')}
              </NativeSelectOption>
            </>
          ) : (
            <>
              <NativeSelectOption value='1'>{t('Enabled')}</NativeSelectOption>
              <NativeSelectOption value='2'>{t('Disabled')}</NativeSelectOption>
            </>
          )}
        </NativeSelect>
      )}
      <Button
        type='submit'
        variant='outline'
        disabled={!!draft.from && !!draft.until && draft.from > draft.until}
      >
        {t('Filter')}
      </Button>
      <Button
        type='button'
        variant='ghost'
        onClick={() => {
          setDraft({})
          apply({})
        }}
      >
        {t('Reset')}
      </Button>
    </form>
  )
}
export function ActivityRow({
  row,
  openTransfer,
}: {
  row: OrganizationActivity
  openTransfer?: () => void
}) {
  const { t } = useTranslation()
  const names: Record<string, string> = {
    organization_suspended: t('Suspend organization'),
    organization_restored: t('Restore organization'),
    wallet_transfer: t('Transfer to organization'),
    member_updated: t('Member updated'),
    member_left: t('Organization left'),
    member_removed: t('Member removed'),
    ownership_transferred: t('Ownership transferred'),
    invitation_sent: t('Invitation sent'),
    invitation_accepted: t('Invitation accepted'),
    invitation_revoked: t('Invitation revoked'),
    key_created: t('Organization key created'),
    key_updated: t('Key updated'),
    key_deleted: t('Key deleted'),
  }
  const detail = JSON.parse(row.changes || 'null') as {
    reason?: string
    amount?: number
    old_role?: string
    role?: string
    old_limit?: number
    limit?: number
    email?: string
    old_name?: string
    name?: string
    old_status?: number
    status?: number
  } | null
  const limit = (value: number) => (value ? formatQuota(value) : t('Unlimited'))
  const status = (value: number) => (value === 1 ? t('Enabled') : t('Disabled'))
  return (
    <div className='flex flex-wrap items-center justify-between gap-2 border-b py-2 text-sm'>
      <div>
        <strong>{names[row.action] ?? row.action}</strong>
        <div>
          {row.actor_name || `#${row.actor_id}`} →{' '}
          {row.target_name ||
            detail?.email ||
            detail?.name ||
            `#${row.target_id}`}
        </div>
        {detail?.reason && <div>{detail.reason}</div>}
        {detail?.old_role && detail.role && detail.old_role !== detail.role && (
          <div>
            {t('Role')} · {t(detail.old_role)} → {t(detail.role)}
          </div>
        )}
        {detail?.role && !detail.old_role && (
          <div>
            {t('Role')} · {t(detail.role)}
          </div>
        )}
        {detail?.old_limit !== undefined &&
          detail.limit !== undefined &&
          detail.old_limit !== detail.limit && (
            <div>
              {t('Monthly limit')} · {limit(detail.old_limit)} →{' '}
              {limit(detail.limit)}
            </div>
          )}
        {detail?.old_name && detail.old_name !== detail.name && (
          <div>
            {detail.old_name} → {detail.name}
          </div>
        )}
        {detail?.old_status !== undefined &&
          detail.status !== undefined &&
          detail.old_status !== detail.status && (
            <div>
              {status(detail.old_status)} → {status(detail.status)}
            </div>
          )}
        {detail?.amount !== undefined && (
          <div>{formatQuota(detail.amount)}</div>
        )}
      </div>
      <span>{new Date(row.created_at * 1000).toLocaleString()}</span>
      {openTransfer && row.action === 'wallet_transfer' && (
        <Button size='sm' variant='outline' onClick={openTransfer}>
          {t('View transaction')}
        </Button>
      )}
    </div>
  )
}
