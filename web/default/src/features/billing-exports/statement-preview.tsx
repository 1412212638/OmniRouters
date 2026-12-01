import { FileAddIcon, RefreshIcon } from '@hugeicons/core-free-icons'
import { HugeiconsIcon } from '@hugeicons/react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { Empty, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'

import {
  billingExportErrorKey,
  createBillingExport,
  getBillingOverview,
} from './api'
import { billingTime, unitLabel } from './format'
import { StatementDetails } from './statement-details'
import type {
  BillingDetailTab,
  BillingExportLanguage,
  BillingOverview,
  BillingPeriod,
  BillingScope,
  StatementTotal,
} from './types'

const cashAndWalletFields = [
  ['payments', 'Cash paid'],
  ['payment_refunds', 'Payment refunds'],
  ['funding', 'Wallet credits'],
  ['adjustments', 'Balance adjustment'],
  ['wallet_purchases', 'Purchases from wallet'],
] as const

function UsageTotals({
  rows,
  symbol,
}: {
  rows: StatementTotal[]
  symbol: string
}) {
  const { t } = useTranslation()
  const usage = rows.filter(
    (row) =>
      row.requests > 0 ||
      row.unconfirmed_usage > 0 ||
      row.charges !== '0' ||
      row.refunds !== '0'
  )
  if (!usage.length) {
    return (
      <p className='text-muted-foreground py-3 text-sm'>
        {t('No usage in this period.')}
      </p>
    )
  }
  return (
    <Table aria-label={t('Usage and refunds')}>
      <TableHeader>
        <TableRow>
          <TableHead>{t('Billing unit')}</TableHead>
          <TableHead className='text-right'>{t('Usage charges')}</TableHead>
          <TableHead className='text-right'>{t('Usage refunds')}</TableHead>
          <TableHead className='text-right'>{t('Net usage')}</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {usage.map((row) => (
          <TableRow key={row.unit}>
            <TableCell>{unitLabel(row.unit, symbol, t)}</TableCell>
            <TableCell className='text-right'>{row.charges}</TableCell>
            <TableCell className='text-right'>{row.refunds}</TableCell>
            <TableCell className='text-right font-semibold'>
              {row.net_usage}
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}

function FundingTotals({
  rows,
  symbol,
  onOpenOrders,
}: {
  rows: StatementTotal[]
  symbol: string
  onOpenOrders?: () => void
}) {
  const { t } = useTranslation()
  const entries = rows.flatMap((row) =>
    cashAndWalletFields
      .filter(([key]) => row[key] !== '0')
      .map(([key, label]) => ({ unit: row.unit, key, label, value: row[key] }))
  )
  if (!entries.length) {
    return (
      <p className='text-muted-foreground py-3 text-sm'>
        {t('No verified payment or wallet amounts in this period.')}
      </p>
    )
  }
  return (
    <Table aria-label={t('Payments and wallet activity')}>
      <TableHeader>
        <TableRow>
          <TableHead>{t('Transaction type')}</TableHead>
          <TableHead>{t('Billing unit')}</TableHead>
          <TableHead className='text-right'>{t('Amount')}</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {entries.map((entry) => (
          <TableRow key={`${entry.key}-${entry.unit}`}>
            <TableCell>{t(entry.label)}</TableCell>
            <TableCell>{unitLabel(entry.unit, symbol, t)}</TableCell>
            <TableCell className='text-right font-medium'>
              {onOpenOrders && entry.key === 'payments' ? (
                <Button
                  type='button'
                  variant='link'
                  className='h-auto px-0 tabular-nums'
                  title={t('Orders and funding')}
                  aria-label={`${t(entry.label)} ${entry.value} ${unitLabel(entry.unit, symbol, t)} · ${t('Orders and funding')}`}
                  onClick={onOpenOrders}
                >
                  {entry.value}
                </Button>
              ) : (
                entry.value
              )}
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}

function Summary({
  data,
  onOpenOrders,
}: {
  data: BillingOverview
  onOpenOrders: () => void
}) {
  const { t } = useTranslation()
  if (!data.totals.length) {
    return (
      <Empty>
        <EmptyHeader>
          <EmptyTitle>{t('No billing activity in this period.')}</EmptyTitle>
        </EmptyHeader>
      </Empty>
    )
  }
  const unknownPayments = data.totals.reduce(
    (sum, row) => sum + row.unverified_payments,
    0
  )
  const unknownPurchases = data.totals.reduce(
    (sum, row) => sum + row.unverified_purchases,
    0
  )
  const unsettled = data.totals.reduce(
    (sum, row) => sum + row.unconfirmed_usage,
    0
  )
  return (
    <div className='flex flex-col gap-4'>
      <div className='grid min-w-0 items-start gap-5 xl:grid-cols-2'>
        <section className='min-w-0'>
          <h4 className='mb-1.5 text-sm font-semibold'>
            {t('Usage and refunds')}
          </h4>
          <UsageTotals rows={data.totals} symbol={data.currency_symbol} />
        </section>
        <section className='min-w-0'>
          <h4 className='mb-1.5 text-sm font-semibold'>
            {t('Payments and wallet activity')}
          </h4>
          <FundingTotals
            rows={data.totals}
            symbol={data.currency_symbol}
            onOpenOrders={data.order_total > 0 ? onOpenOrders : undefined}
          />
        </section>
      </div>
      {(unknownPayments > 0 || unknownPurchases > 0 || unsettled > 0) && (
        <Alert>
          <AlertDescription>
            {unknownPayments > 0 && (
              <span>
                {t('Payments with unverified amounts')} · {unknownPayments}
              </span>
            )}
            {unknownPurchases > 0 && (
              <span>
                {t('Wallet purchases with unverified amounts')} ·{' '}
                {unknownPurchases}
              </span>
            )}
            {unsettled > 0 && (
              <span>
                {t('Unconfirmed usage records')} · {unsettled}
              </span>
            )}
          </AlertDescription>
        </Alert>
      )}
    </div>
  )
}

export function StatementPreview({
  viewerId,
  scope,
  period,
  onQueued,
}: {
  viewerId: number
  scope: BillingScope
  period: BillingPeriod
  onQueued: () => void
}) {
  const { t, i18n } = useTranslation()
  const [language, setLanguage] = useState<BillingExportLanguage>(() =>
    i18n.resolvedLanguage?.startsWith('zh') ? 'zh' : 'en'
  )
  const detailRef = useRef<HTMLDivElement>(null)
  const [selection, setSelection] = useState<{
    snapshot: string
    tab: BillingDetailTab
    page: number
  } | null>(null)
  const overview = useQuery({
    queryKey: ['billing-overview', viewerId, scope, period],
    queryFn: ({ signal }) =>
      getBillingOverview(scope, period, undefined, signal),
    staleTime: 60_000,
    refetchOnWindowFocus: false,
    retry: false,
  })
  const create = useMutation({
    mutationFn: createBillingExport,
    onSuccess: onQueued,
    onError: (error) =>
      toast.error(
        t(billingExportErrorKey(error, 'Could not generate the bill.'))
      ),
  })
  const data = overview.isError ? undefined : overview.data
  const current =
    data && selection?.snapshot === data.snapshot ? selection : undefined
  function selectDetails(tab: BillingDetailTab, page: number) {
    if (data) setSelection({ snapshot: data.snapshot, tab, page })
  }
  function openOrders() {
    selectDetails('orders', 1)
    detailRef.current?.scrollIntoView({ block: 'nearest' })
    detailRef.current
      ?.querySelector<HTMLButtonElement>('[data-billing-tab="orders"]')
      ?.focus({ preventScroll: true })
  }
  const languageTag = i18n.resolvedLanguage || i18n.language
  return (
    <>
      <Card className='min-w-0 gap-4'>
        <CardHeader className='px-5'>
          <CardTitle>
            <h3>{t('Statement overview')}</h3>
          </CardTitle>
          {data && (
            <CardDescription className='flex flex-wrap gap-x-3 gap-y-1'>
              <span>
                {t('Data as of {{time}} (UTC+8)', {
                  time: billingTime(data.as_of, languageTag),
                })}
              </span>
              {data.exchange_rate &&
                ['CNY', 'Custom currency'].includes(data.display_unit) && (
                  <span className='tabular-nums'>
                    1 USD = {data.exchange_rate}{' '}
                    {unitLabel(data.display_unit, data.currency_symbol, t)}
                  </span>
                )}
            </CardDescription>
          )}
          <CardAction>
            <Button
              variant='outline'
              size='sm'
              disabled={overview.isFetching}
              onClick={() => void overview.refetch()}
            >
              <HugeiconsIcon icon={RefreshIcon} data-icon='inline-start' />
              {t('Refresh')}
            </Button>
          </CardAction>
        </CardHeader>
        <CardContent className='flex min-w-0 flex-col gap-4 px-5'>
          {overview.isPending && (
            <div
              role='status'
              aria-label={t('Loading...')}
              className='grid gap-3 sm:grid-cols-2'
            >
              <Skeleton className='h-20' />
              <Skeleton className='h-20' />
            </div>
          )}
          {overview.isError && (
            <Alert variant='destructive'>
              <AlertDescription>
                {t(
                  billingExportErrorKey(
                    overview.error,
                    'Could not load the statement.'
                  )
                )}
              </AlertDescription>
            </Alert>
          )}
          {data && (
            <>
              <Summary data={data} onOpenOrders={openOrders} />
              <div className='flex flex-wrap items-center gap-3 border-t pt-4'>
                <span
                  id='statement-export-language'
                  className='text-muted-foreground text-sm'
                >
                  {t('Export language')}
                </span>
                <ToggleGroup
                  variant='outline'
                  size='sm'
                  aria-labelledby='statement-export-language'
                  value={[language]}
                  onValueChange={(value) => {
                    if (value[0] === 'zh' || value[0] === 'en') {
                      setLanguage(value[0])
                    }
                  }}
                >
                  <ToggleGroupItem type='button' value='zh' lang='zh-CN'>
                    简体中文
                  </ToggleGroupItem>
                  <ToggleGroupItem type='button' value='en' lang='en'>
                    English
                  </ToggleGroupItem>
                </ToggleGroup>
                <Button
                  disabled={
                    create.isPending || overview.isFetching || overview.isError
                  }
                  onClick={() =>
                    create.mutate({
                      scope,
                      ...period,
                      as_of: data.as_of,
                      snapshot: data.snapshot,
                      language,
                    })
                  }
                >
                  {create.isPending ? (
                    <Spinner data-icon='inline-start' />
                  ) : (
                    <HugeiconsIcon
                      icon={FileAddIcon}
                      data-icon='inline-start'
                    />
                  )}
                  {t('Generate billing')}
                </Button>
              </div>
            </>
          )}
        </CardContent>
      </Card>
      {data && (
        <div ref={detailRef} className='min-w-0'>
          <StatementDetails
            key={data.snapshot}
            viewerId={viewerId}
            scope={scope}
            period={period}
            overview={data}
            tab={
              current?.tab ??
              (data.day_total === 0 && data.order_total > 0 ? 'orders' : 'days')
            }
            page={current?.page ?? 1}
            onChange={selectDetails}
          />
        </div>
      )}
    </>
  )
}
