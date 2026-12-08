import {
  Building2,
  History,
  Inbox,
  KeyRound,
  Layers3,
  Mail,
  Users,
  Wallet,
} from 'lucide-react'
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
  if (query.isPending) {
    return (
      <p className='text-muted-foreground py-4 text-sm' role='status'>
        {t('Loading...')}
      </p>
    )
  }
  return empty ? (
    <p className='text-muted-foreground flex items-center justify-center gap-2 rounded-lg border border-dashed px-4 py-7 text-sm'>
      <Inbox aria-hidden className='size-4' />
      {t('No records found')}
    </p>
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
      className='org-filter mb-2 flex flex-wrap items-end gap-2 [&_[data-slot=field]]:w-auto [&_label]:flex [&_label]:flex-col [&_label]:items-start [&_label]:gap-1'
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
function object(value: unknown): Record<string, unknown> {
  return value !== null && typeof value === 'object' && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : {}
}

function activityDetails(raw: string) {
  try {
    return object(JSON.parse(raw || 'null'))
  } catch {
    return {}
  }
}

function changedRates(oldValue: unknown, newValue: unknown) {
  const oldGroups = object(oldValue)
  const newGroups = object(newValue)
  const changes: { label: string; before?: string; after?: string }[] = []
  for (const group of new Set([
    ...Object.keys(oldGroups),
    ...Object.keys(newGroups),
  ])) {
    const before = object(oldGroups[group])
    const after = object(newGroups[group])
    for (const model of new Set([
      ...Object.keys(before),
      ...Object.keys(after),
    ])) {
      const previous = before[model]
      const next = after[model]
      if (
        previous !== next &&
        (typeof previous === 'number' || typeof next === 'number')
      ) {
        changes.push({
          label: `${group} / ${model}`,
          before: typeof previous === 'number' ? `×${previous}` : undefined,
          after: typeof next === 'number' ? `×${next}` : undefined,
        })
      }
    }
  }
  return changes
}

export function ActivityRow({
  row,
  organizationName,
  openTransfer,
}: {
  row: OrganizationActivity
  organizationName?: string
  openTransfer?: () => void
}) {
  const { t } = useTranslation()
  const names: Record<string, string> = {
    organization_routing_updated: t('Groups and pricing'),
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
  const detail = activityDetails(row.changes)
  const read = (k: string) =>
    typeof detail[k] === 'string' ? detail[k] : undefined
  const num = (k: string) =>
    typeof detail[k] === 'number' ? detail[k] : undefined
  const groups = (value: unknown) =>
    Array.isArray(value)
      ? value.filter((v) => typeof v === 'string').join(', ') || '—'
      : undefined
  const limit = (n: number) => (n ? formatQuota(n) : t('Unlimited'))
  const status = (n: number) => (n === 1 ? t('Enabled') : t('Disabled'))
  const numeric = (k: string, format: (n: number) => string) => {
    const n = num(k)
    return n === undefined ? undefined : format(n)
  }
  const category = row.action.split('_')[0]
  const Icon =
    row.action === 'organization_routing_updated'
      ? Layers3
      : ({
          organization: Building2,
          member: Users,
          ownership: Users,
          key: KeyRound,
          wallet: Wallet,
          invitation: Mail,
        }[category] ?? History)
  const entity =
    {
      organization: t('Organization'),
      member: t('Member'),
      ownership: t('Member'),
      key: t('API Key'),
      wallet: t('Transaction ID'),
      invitation: t('Invites'),
    }[category] ?? t('Target')
  const target =
    (category === 'organization' ? organizationName : undefined) ||
    row.target_name ||
    read('email') ||
    read('name')
  const oldRole = read('old_role')
  const role = read('role')
  const changes = [
    { label: t('Group'), before: read('old_group'), after: read('group') },
    {
      label: t('Extra usable groups'),
      before: groups(detail.old_extra_groups),
      after: groups(detail.extra_groups),
    },
    {
      label: t('Role'),
      before: oldRole && t(oldRole),
      after: role && t(role),
    },
    {
      label: t('Monthly limit'),
      before: numeric('old_limit', limit),
      after: numeric('limit', limit),
    },
    {
      label: t('Key name'),
      before: read('old_name'),
      after: read('old_name') ? read('name') : undefined,
    },
    {
      label: t('Status'),
      before: numeric('old_status', status),
      after: numeric('status', status),
    },
    { label: t('Reason'), after: read('reason') },
    { label: t('Amount'), after: numeric('amount', formatQuota) },
  ].filter((c) => c.after !== undefined && c.before !== c.after)
  const rates = changedRates(detail.old_model_ratios, detail.model_ratios)
  const renderChange = (c: {
    label: string
    before?: string
    after?: string
  }) => (
    <div
      key={c.label}
      className='grid gap-x-4 gap-y-0.5 py-1 sm:grid-cols-[minmax(8rem,1fr)_2fr]'
    >
      <dt className='text-muted-foreground wrap-anywhere'>{c.label}</dt>
      <dd className='font-medium wrap-anywhere tabular-nums'>
        {c.before !== undefined && (
          <>
            <span className='text-muted-foreground font-normal'>
              {c.before}
            </span>{' '}
            →{' '}
          </>
        )}
        {c.after ?? '—'}
      </dd>
    </div>
  )
  const date = new Date(row.created_at * 1000)
  return (
    <article className='grid grid-cols-[2rem_minmax(0,1fr)] gap-3 border-b py-4 first:pt-1 last:border-0'>
      <span className='mt-0.5 grid size-8 place-items-center rounded-lg bg-teal-500/10 text-teal-700 dark:text-teal-300'>
        <Icon className='size-4' aria-hidden />
      </span>
      <div className='min-w-0 space-y-2'>
        <header className='flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1'>
          <h3 className='text-sm font-semibold wrap-anywhere'>
            {names[row.action] ?? row.action}
          </h3>
          <time
            dateTime={date.toISOString()}
            className='text-muted-foreground text-xs tabular-nums'
          >
            {date.toLocaleString()}
          </time>
        </header>
        <div className='flex flex-wrap gap-x-5 gap-y-1 text-xs wrap-anywhere'>
          <span>
            <span className='text-muted-foreground'>
              {t('Performed by')} ·{' '}
            </span>
            {row.actor_name || `#${row.actor_id}`}
          </span>
          <span>
            <span className='text-muted-foreground'>{entity} · </span>
            {target ? `${target} ` : ''}#{row.target_id}
          </span>
        </div>
        {changes.length > 0 && (
          <dl className='bg-muted/60 rounded-lg px-3 py-1 text-xs'>
            {changes.map(renderChange)}
          </dl>
        )}
        {rates.length > 0 && (
          <details
            open={rates.length <= 3}
            className='bg-muted/60 rounded-lg px-3 py-2 text-xs'
          >
            <summary className='cursor-pointer font-medium'>
              {t('Organization model rates')} · {rates.length}
            </summary>
            <dl className='mt-1'>{rates.map(renderChange)}</dl>
          </details>
        )}
        {openTransfer && row.action === 'wallet_transfer' && (
          <Button size='sm' variant='outline' onClick={openTransfer}>
            {t('View transaction')}
          </Button>
        )}
      </div>
    </article>
  )
}
