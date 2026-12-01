import { skipToken, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { SectionPageLayout } from '@/components/layout'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import {
  Field,
  FieldDescription,
  FieldError,
  FieldLabel,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { getOrganization } from '@/features/organizations/api'
import { useActiveOrganizationId } from '@/features/organizations/workspace-store'
import { useIsAdmin } from '@/hooks/use-admin'
import { useDebounce } from '@/hooks/use-debounce'
import { useAuthStore } from '@/stores/auth-store'

import { findBillingUsers, type BillingUser } from './api'
import { ExportHistory } from './export-history'
import { StatementPreview } from './statement-preview'
import type { BillingPeriod, BillingScope } from './types'

function billingMonth(offset: number) {
  const now = new Date(Date.now() + 8 * 60 * 60 * 1000)
  return new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth() + offset, 1))
    .toISOString()
    .slice(0, 7)
}

function monthNumber(value: string) {
  const [year, month] = value.split('-')
  return Number(year) * 12 + Number(month) - 1
}

function BillingUserPicker({
  viewerId,
  selectedUser,
  onSelect,
}: {
  viewerId: number
  selectedUser: BillingUser | null
  onSelect: (user: BillingUser | null) => void
}) {
  const { t } = useTranslation()
  const [search, setSearch] = useState('')
  const input = search.trim()
  const keyword = useDebounce(input, 250)
  const canSearch = /^\d+$/.test(input) || input.length >= 2
  const matches = useQuery({
    queryKey: ['billing-export-users', viewerId, keyword],
    queryFn: () => findBillingUsers(keyword),
    enabled: !selectedUser && canSearch && keyword === input,
    retry: false,
  })
  let results
  if (keyword !== input || matches.isPending) {
    results = (
      <p className='text-muted-foreground px-3 py-2 text-sm'>
        {t('Searching...')}
      </p>
    )
  } else if (matches.isError) {
    results = (
      <p className='text-destructive px-3 py-2 text-sm'>
        {t('Could not search users.')}
      </p>
    )
  } else if (!matches.data.length) {
    results = (
      <p className='text-muted-foreground px-3 py-2 text-sm'>
        {t('No users found')}
      </p>
    )
  } else {
    results = (
      <ul>
        {matches.data.map((user) => (
          <li key={user.id}>
            <Button
              type='button'
              variant='ghost'
              className='h-auto w-full justify-between rounded-none px-3 py-2 text-left'
              onClick={() => {
                onSelect(user)
                setSearch('')
              }}
            >
              <span className='min-w-0 truncate'>
                {user.username}
                {user.email && (
                  <span className='text-muted-foreground ml-2 font-normal'>
                    {user.email}
                  </span>
                )}
              </span>
              <span className='text-muted-foreground shrink-0 tabular-nums'>
                #{user.id}
              </span>
            </Button>
          </li>
        ))}
      </ul>
    )
  }
  return (
    <Field className='max-w-md'>
      <FieldLabel htmlFor='billing-export-user'>
        {t('Billing account')}
      </FieldLabel>
      <Input
        id='billing-export-user'
        value={selectedUser?.username ?? search}
        autoComplete='off'
        placeholder={t('Search by username, email, or user ID')}
        onChange={(e) => {
          onSelect(null)
          setSearch(e.target.value)
        }}
      />
      {selectedUser && (
        <FieldDescription>
          #{selectedUser.id} ·{' '}
          {selectedUser.display_name || selectedUser.username}
        </FieldDescription>
      )}
      {!selectedUser && canSearch && (
        <div
          aria-live='polite'
          className='max-h-52 overflow-y-auto rounded-md border'
        >
          {results}
        </div>
      )}
    </Field>
  )
}

function PeriodSelector({
  period,
  onChange,
  invalid,
}: {
  period: BillingPeriod
  onChange: (period: BillingPeriod) => void
  invalid: boolean
}) {
  const { t } = useTranslation()
  const max = billingMonth(0)
  return (
    <Card className='min-w-0 gap-0 py-4'>
      <CardContent className='flex flex-wrap items-end gap-x-4 gap-y-3 px-5'>
        <Field className='min-w-32 flex-1 sm:max-w-48'>
          <FieldLabel htmlFor='billing-start-month'>
            {t('Start month')}
          </FieldLabel>
          <Input
            id='billing-start-month'
            type='month'
            min='2000-01'
            max={max}
            value={period.startMonth}
            aria-invalid={invalid}
            aria-describedby='billing-period-help'
            onChange={(e) =>
              onChange({ ...period, startMonth: e.target.value })
            }
          />
        </Field>
        <Field className='min-w-32 flex-1 sm:max-w-48'>
          <FieldLabel htmlFor='billing-end-month'>{t('End month')}</FieldLabel>
          <Input
            id='billing-end-month'
            type='month'
            min='2000-01'
            max={max}
            value={period.endMonth}
            aria-invalid={invalid}
            aria-describedby='billing-period-help'
            onChange={(e) => onChange({ ...period, endMonth: e.target.value })}
          />
        </Field>
        <div className='flex flex-wrap gap-1.5'>
          <Button
            type='button'
            variant='outline'
            size='sm'
            onClick={() => onChange({ startMonth: max, endMonth: max })}
          >
            {t('Current billing month')}
          </Button>
          <Button
            type='button'
            variant='outline'
            size='sm'
            onClick={() =>
              onChange({
                startMonth: billingMonth(-1),
                endMonth: billingMonth(-1),
              })
            }
          >
            {t('Last month')}
          </Button>
        </div>
        <div id='billing-period-help' className='basis-full'>
          {invalid ? (
            <FieldError>
              {t('Select a billing period of up to 12 months.')}
            </FieldError>
          ) : (
            <FieldDescription>
              {t('Up to 12 months per export. Billing periods use UTC+08:00.')}
            </FieldDescription>
          )}
        </div>
      </CardContent>
    </Card>
  )
}

function ScopedStatements({
  viewerId,
  scope,
}: {
  viewerId: number
  scope: BillingScope
}) {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const lastMonth = billingMonth(-1)
  const [period, setPeriod] = useState<BillingPeriod>({
    startMonth: lastMonth,
    endMonth: lastMonth,
  })
  const { startMonth, endMonth } = period
  const complete = Boolean(startMonth && endMonth)
  const invalid =
    complete &&
    (startMonth < '2000-01' ||
      endMonth > billingMonth(0) ||
      startMonth > endMonth ||
      monthNumber(endMonth) - monthNumber(startMonth) >= 12)
  function queued() {
    setPage(1)
    toast.success(t('Billing export queued'))
    void queryClient.invalidateQueries({
      queryKey: ['billing-exports', viewerId, scope],
    })
  }
  return (
    <>
      <PeriodSelector period={period} onChange={setPeriod} invalid={invalid} />
      {complete && !invalid && (
        <StatementPreview
          key={`${startMonth}:${endMonth}`}
          viewerId={viewerId}
          scope={scope}
          period={period}
          onQueued={queued}
        />
      )}
      <ExportHistory
        viewerId={viewerId}
        scope={scope}
        page={page}
        onPageChange={setPage}
        onQueued={queued}
      />
    </>
  )
}

function AccountStatements({
  viewerId,
  username,
  organizationId,
  isAdmin,
}: {
  viewerId: number
  username: string
  organizationId: number | null
  isAdmin: boolean
}) {
  const { t } = useTranslation()
  const [customer, setCustomer] = useState(false)
  const [selectedUser, setSelectedUser] = useState<BillingUser | null>(null)
  const organization = useQuery({
    queryKey: ['organization', viewerId, organizationId],
    queryFn:
      organizationId === null
        ? skipToken
        : () => getOrganization(organizationId),
  })
  const membership = organization.data?.membership
  const canManage =
    membership?.status === 'active' &&
    (membership.role === 'owner' || membership.role === 'admin')
  let scope: BillingScope | undefined
  let scopeLabel = `${username} · #${viewerId}`
  if (organizationId !== null) {
    scopeLabel = `${organization.data?.organization.name || t('Organization')} · #${organizationId}`
    if (organization.isSuccess && canManage) scope = { organizationId }
  } else if (isAdmin && customer) {
    scopeLabel = selectedUser
      ? `${selectedUser.username} · #${selectedUser.id}`
      : t('Select a billing account')
    if (selectedUser) scope = { userId: selectedUser.id }
  } else {
    scope = { userId: viewerId }
  }
  return (
    <>
      <div className='flex flex-col items-start gap-3'>
        <div className='flex w-full flex-wrap items-center gap-3'>
          {isAdmin && organizationId === null && (
            <ToggleGroup
              variant='outline'
              aria-label={t('Billing account')}
              value={[customer ? 'user' : 'self']}
              onValueChange={(value) => {
                if (value[0] === 'self' || value[0] === 'user') {
                  setCustomer(value[0] === 'user')
                }
              }}
            >
              <ToggleGroupItem type='button' value='self'>
                {t('My statements')}
              </ToggleGroupItem>
              <ToggleGroupItem type='button' value='user'>
                {t('Look up a user')}
              </ToggleGroupItem>
            </ToggleGroup>
          )}
          {scope && <Badge variant='outline'>{scopeLabel}</Badge>}
        </div>
        {isAdmin && customer && organizationId === null && (
          <BillingUserPicker
            viewerId={viewerId}
            selectedUser={selectedUser}
            onSelect={setSelectedUser}
          />
        )}
      </div>
      {organizationId !== null && organization.isPending && (
        <Skeleton aria-label={t('Loading...')} className='h-20' />
      )}
      {organizationId !== null && organization.isError && (
        <Alert>
          <AlertTitle>{t('Could not load the organization.')}</AlertTitle>
          <AlertDescription>
            <Button
              variant='outline'
              size='sm'
              onClick={() => void organization.refetch()}
            >
              {t('Retry')}
            </Button>
          </AlertDescription>
        </Alert>
      )}
      {organizationId !== null && organization.isSuccess && !canManage && (
        <Alert>
          <AlertTitle>{scopeLabel}</AlertTitle>
          <AlertDescription>
            {t(
              'Only organization owners and managers can view these statements.'
            )}
          </AlertDescription>
        </Alert>
      )}
      {scope && (
        <ScopedStatements
          key={
            scope.organizationId
              ? `org-${scope.organizationId}`
              : `user-${scope.userId}`
          }
          viewerId={viewerId}
          scope={scope}
        />
      )}
    </>
  )
}

export function BillingExports() {
  const { t } = useTranslation()
  const user = useAuthStore((state) => state.auth.user)
  const isAdmin = useIsAdmin()
  const organizationId = useActiveOrganizationId()
  return (
    <SectionPageLayout>
      <SectionPageLayout.Title>
        {t('Reconciliation Center')}
      </SectionPageLayout.Title>
      <SectionPageLayout.Description>
        {t('Review charges, usage, and refunds for a selected billing period.')}
      </SectionPageLayout.Description>
      <SectionPageLayout.Content>
        <div className='mx-auto flex max-w-[90rem] flex-col gap-4 px-px pb-1 sm:gap-5'>
          {user && (
            <AccountStatements
              key={`${user.id}:${organizationId}:${isAdmin}`}
              viewerId={user.id}
              username={user.username}
              organizationId={organizationId}
              isAdmin={isAdmin}
            />
          )}
        </div>
      </SectionPageLayout.Content>
    </SectionPageLayout>
  )
}
