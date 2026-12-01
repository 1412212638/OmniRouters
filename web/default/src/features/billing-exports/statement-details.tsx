import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import type { TFunction } from 'i18next'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Empty, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { toIntlLocale } from '@/i18n/languages'

import {
  billingExportErrorKey,
  getBillingOverview,
  statementPageSize,
} from './api'
import {
  billingLogSearch,
  billingTime,
  periodBounds,
  sourceLabel,
  unitLabel,
} from './format'
import { BillingPagination } from './pagination'
import type {
  BillingDetailTab,
  BillingOverview,
  BillingPeriod,
  BillingScope,
  StatementAmount,
  StatementOrder,
  StatementUsage,
} from './types'

const sections = [
  { value: 'days', title: 'Usage by day' },
  { value: 'models', title: 'Usage by model' },
  { value: 'orders', title: 'Orders and funding' },
] as const

const ledgerFields = [
  ['paid', 'Paid amount'],
  ['payment_refund', 'Payment refunds'],
  ['funding', 'Wallet credits'],
  ['adjustment', 'Balance adjustment'],
  ['wallet_purchase', 'Purchases from wallet'],
] as const

function ledgerAmount(entry: StatementAmount, symbol: string, t: TFunction) {
  if (entry.amount === null) return t('Amount unverified')
  return `${entry.amount} ${unitLabel(entry.unit, symbol, t)}`
}

function OrderDetails({
  order,
  symbol,
  showMember,
  onClose,
}: {
  order: StatementOrder | null
  symbol: string
  showMember: boolean
  onClose: () => void
}) {
  const { t, i18n } = useTranslation()
  const language = i18n.resolvedLanguage || i18n.language
  return (
    <Dialog
      open={order !== null}
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
    >
      {order && (
        <DialogContent className='max-h-[85dvh] overflow-y-auto sm:max-w-lg'>
          <DialogHeader>
            <DialogTitle>{t('Transaction details')}</DialogTitle>
            <DialogDescription className='break-all'>
              {order.reference || sourceLabel(order.source, t)}
            </DialogDescription>
          </DialogHeader>
          <dl className='grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-2 text-sm'>
            <dt className='text-muted-foreground'>{t('Source')}</dt>
            <dd>{sourceLabel(order.source, t)}</dd>
            {showMember && (
              <>
                <dt className='text-muted-foreground'>{t('User ID')}</dt>
                <dd>#{order.user_id}</dd>
              </>
            )}
          </dl>
          <ul className='divide-y rounded-lg border px-4'>
            {ledgerFields.map(([key, label]) => {
              const entry = order[key]
              if (!entry) return null
              return (
                <li
                  key={key}
                  className='flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1 py-3'
                >
                  <div>
                    <p className='text-sm font-medium'>{t(label)}</p>
                    <time
                      dateTime={new Date(entry.posted_at * 1000).toISOString()}
                      className='text-muted-foreground text-xs tabular-nums'
                    >
                      {billingTime(entry.posted_at, language)} (UTC+8)
                    </time>
                  </div>
                  <span className='font-semibold tabular-nums'>
                    {ledgerAmount(entry, symbol, t)}
                  </span>
                </li>
              )
            })}
          </ul>
        </DialogContent>
      )}
    </Dialog>
  )
}

function LedgerAmounts({
  entries,
  symbol,
}: {
  entries: ReadonlyArray<readonly [StatementAmount | undefined, string]>
  symbol: string
}) {
  const { t } = useTranslation()
  if (!entries.some(([entry]) => entry)) {
    return <span className='text-muted-foreground'>—</span>
  }
  return (
    <div className='flex flex-col gap-1'>
      {entries.map(
        ([entry, label]) =>
          entry && (
            <div key={label} className='flex flex-col'>
              <span className='font-medium'>
                {ledgerAmount(entry, symbol, t)}
              </span>
              <span className='text-muted-foreground'>{t(label)}</span>
            </div>
          )
      )}
    </div>
  )
}

function OrderRows({
  rows,
  symbol,
  showMember,
}: {
  rows: StatementOrder[]
  symbol: string
  showMember: boolean
}) {
  const { t, i18n } = useTranslation()
  const [selected, setSelected] = useState<StatementOrder | null>(null)
  // Historical entries may have no reference, including identical postings in one second.
  const occurrences = new Map<string, number>()
  const keyedRows = rows.map((row) => {
    const identity = JSON.stringify(row)
    const occurrence = (occurrences.get(identity) ?? 0) + 1
    occurrences.set(identity, occurrence)
    return { row, key: `${identity}#${occurrence}` }
  })
  const language = i18n.resolvedLanguage || i18n.language
  return (
    <>
      <Table aria-label={t('Orders and funding')}>
        <TableHeader>
          <TableRow>
            <TableHead>{t('Order number')}</TableHead>
            <TableHead>{t('Source')}</TableHead>
            <TableHead>{t('Posted at')} (UTC+8)</TableHead>
            <TableHead className='text-right'>{t('Payments')}</TableHead>
            <TableHead className='text-right'>{t('Wallet activity')}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {keyedRows.map(({ row, key }) => (
            <TableRow key={key}>
              <TableCell>
                <Button
                  variant='link'
                  className='h-auto max-w-64 justify-start p-0 text-left'
                  onClick={() => setSelected(row)}
                >
                  <span className='truncate' title={row.reference || undefined}>
                    {row.reference || t('View record')}
                  </span>
                </Button>
              </TableCell>
              <TableCell>{sourceLabel(row.source, t)}</TableCell>
              <TableCell>{billingTime(row.posted_at, language)}</TableCell>
              <TableCell className='text-right'>
                <LedgerAmounts
                  symbol={symbol}
                  entries={[
                    [row.paid, 'Paid amount'],
                    [row.payment_refund, 'Payment refunds'],
                  ]}
                />
              </TableCell>
              <TableCell className='text-right'>
                <LedgerAmounts
                  symbol={symbol}
                  entries={[
                    [row.funding, 'Wallet credits'],
                    [row.adjustment, 'Balance adjustment'],
                    [row.wallet_purchase, 'Purchases from wallet'],
                  ]}
                />
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
      <OrderDetails
        order={selected}
        symbol={symbol}
        showMember={showMember}
        onClose={() => setSelected(null)}
      />
    </>
  )
}

function UsageRows({
  rows,
  tab,
  scope,
  overview,
}: {
  rows: StatementUsage[]
  tab: 'days' | 'models'
  scope: BillingScope
  overview: BillingOverview
}) {
  const { t, i18n } = useTranslation()
  const bounds = periodBounds(
    overview.start_month,
    overview.end_month,
    overview.as_of
  )
  const showUnconfirmed = rows.some((row) => row.unconfirmed_usage > 0)
  const locale = toIntlLocale(i18n.resolvedLanguage || i18n.language)
  return (
    <Table
      aria-label={tab === 'days' ? t('Usage by day') : t('Usage by model')}
    >
      <TableHeader>
        <TableRow>
          <TableHead>{tab === 'days' ? t('Date') : t('Model')}</TableHead>
          <TableHead>{t('Billing unit')}</TableHead>
          <TableHead className='text-right'>{t('Requests')}</TableHead>
          <TableHead className='text-right'>{t('Usage charges')}</TableHead>
          <TableHead className='text-right'>{t('Usage refunds')}</TableHead>
          <TableHead className='text-right'>{t('Net usage')}</TableHead>
          {showUnconfirmed && (
            <TableHead className='text-right'>
              {t('Unconfirmed usage records')}
            </TableHead>
          )}
        </TableRow>
      </TableHeader>
      <TableBody>
        {rows.map((row) => {
          const daily = tab === 'days'
          const dayStart = daily
            ? Date.parse(`${row.day}T00:00:00+08:00`) / 1000
            : bounds.start
          const start = Math.max(bounds.start, dayStart)
          const end = daily
            ? Math.min(bounds.end, dayStart + 86400)
            : bounds.end
          const label = daily ? row.day : row.model || t('Unspecified model')
          return (
            <TableRow key={`${row.day}:${row.model}:${row.unit}`}>
              <TableCell>
                {start < end ? (
                  <Link
                    className='text-primary underline-offset-4 hover:underline'
                    title={t('View usage logs')}
                    to='/usage-logs/$section'
                    params={{ section: 'common' }}
                    search={billingLogSearch(
                      scope,
                      start,
                      end,
                      daily ? undefined : row.model
                    )}
                  >
                    {label}
                    <span className='sr-only'> · {t('View usage logs')}</span>
                  </Link>
                ) : (
                  label
                )}
              </TableCell>
              <TableCell>
                {unitLabel(row.unit, overview.currency_symbol, t)}
              </TableCell>
              <TableCell className='text-right'>
                {row.requests.toLocaleString(locale)}
              </TableCell>
              <TableCell className='text-right'>{row.charges}</TableCell>
              <TableCell className='text-right'>{row.refunds}</TableCell>
              <TableCell className='text-right font-semibold'>
                {row.net_usage}
              </TableCell>
              {showUnconfirmed && (
                <TableCell className='text-right'>
                  {row.unconfirmed_usage.toLocaleString(locale)}
                </TableCell>
              )}
            </TableRow>
          )
        })}
      </TableBody>
    </Table>
  )
}

export function StatementDetails({
  viewerId,
  scope,
  period,
  overview,
  tab,
  page,
  onChange,
}: {
  viewerId: number
  scope: BillingScope
  period: BillingPeriod
  overview: BillingOverview
  tab: BillingDetailTab
  page: number
  onChange: (tab: BillingDetailTab, page: number) => void
}) {
  const { t } = useTranslation()
  const detail = useQuery({
    queryKey: [
      'billing-overview',
      viewerId,
      scope,
      period,
      'page',
      overview.snapshot,
      tab,
      page,
    ],
    queryFn: ({ signal }) =>
      getBillingOverview(
        scope,
        period,
        { tab, page, cutoff: overview },
        signal
      ),
    enabled: page > 1,
    staleTime: Infinity,
    retry: false,
  })
  const data = page === 1 ? overview : detail.data
  const totalKey = {
    days: 'day_total',
    models: 'model_total',
    orders: 'order_total',
  } as const
  let content
  if (page > 1 && detail.isError) {
    content = (
      <Alert variant='destructive'>
        <AlertDescription>
          {t(
            billingExportErrorKey(detail.error, 'Could not load the statement.')
          )}
          <Button
            variant='outline'
            size='sm'
            onClick={() => void detail.refetch()}
          >
            {t('Retry')}
          </Button>
        </AlertDescription>
      </Alert>
    )
  } else if (!data) {
    content = (
      <div role='status' aria-label={t('Loading...')}>
        <Skeleton className='h-20' />
      </div>
    )
  } else if (!data[tab].length) {
    content = (
      <Empty>
        <EmptyHeader>
          <EmptyTitle>{t('No records')}</EmptyTitle>
        </EmptyHeader>
      </Empty>
    )
  } else if (tab === 'orders') {
    content = (
      <OrderRows
        key={page}
        rows={data.orders}
        symbol={data.currency_symbol}
        showMember={scope.organizationId !== undefined}
      />
    )
  } else {
    content = (
      <UsageRows rows={data[tab]} tab={tab} scope={scope} overview={overview} />
    )
  }
  return (
    <Card className='min-w-0 gap-0 py-0'>
      <CardContent className='min-w-0 px-0'>
        <Tabs
          value={tab}
          onValueChange={(value) => {
            if (value === 'days' || value === 'models' || value === 'orders') {
              onChange(value, 1)
            }
          }}
        >
          <div className='overflow-x-auto border-b px-3 pt-3 sm:px-5'>
            <TabsList variant='line' aria-label={t('Statement details')}>
              {sections.map((section) => (
                <TabsTrigger
                  key={section.value}
                  value={section.value}
                  data-billing-tab={section.value}
                >
                  {t(section.title)}
                </TabsTrigger>
              ))}
            </TabsList>
          </div>
          <TabsContent
            key={tab}
            value={tab}
            className='min-w-0 px-3 pb-3 sm:px-5'
          >
            {content}
          </TabsContent>
        </Tabs>
        <BillingPagination
          page={page}
          pageSize={statementPageSize}
          total={overview[totalKey[tab]]}
          onPageChange={(next) => onChange(tab, next)}
        />
      </CardContent>
    </Card>
  )
}
