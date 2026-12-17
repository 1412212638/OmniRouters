import { useQuery } from '@tanstack/react-query'
import { Download, RefreshCw } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { cn } from '@/lib/utils'

import {
  exportReport,
  financeReport,
  type Summary,
} from '../../lib/channel-finance'
import { ChannelFinanceIssues } from './channel-finance-issues'
import { StatementEditor } from './channel-statement'

function valueText(value: string | null, unit: string) {
  if (value === null) return '—'
  const text = Number(value).toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: Math.abs(Number(value)) < 1 ? 8 : 2,
  })
  return unit === '%' ? `${text}%` : `${unit}${text}`
}

export function ChannelFinance(props: { id: number }) {
  const { t } = useTranslation()
  const currentMonth = new Date(Date.now() + 8 * 3600000)
    .toISOString()
    .slice(0, 7)
  const [month, setMonth] = useState(currentMonth)
  const [dimension, setDimension] = useState(props.id ? 'model' : 'channel')
  const [limit, setLimit] = useState(50)
  const [issues, setIssues] = useState<{
    month: string
    label?: string
  } | null>(null)
  const query = useQuery({
    queryKey: ['channel-finance', props.id, month, dimension],
    queryFn: () => financeReport(props.id, month, dimension),
    refetchOnWindowFocus: false,
    retry: false,
  })
  const data = query.data
  const total = data?.total
  const unit = data?.currency ?? ''
  const dimensions: Record<string, string> = {
    model: t('Model'),
    customer: t('Customer'),
    group: t('Group'),
    day: t('Day'),
    month: t('Monthly comparison'),
  }
  if (!props.id) dimensions.channel = t('Channel')
  const status = {
    pending: t('Pending reconciliation'),
    matched: t('Reconciled'),
    difference: t('Discrepancy'),
  }
  const headers = [
    t('Customer spend'),
    t('Estimated purchase cost'),
    t('Gross profit'),
    t('Gross margin'),
  ]
  const actualHeaders = [
    t('Net supplier bill'),
    t('Difference'),
    t('Difference rate'),
    t('Actual gross profit'),
    t('Actual margin'),
  ]
  const estimates = (row: Summary) => [
    row.sales,
    row.cost,
    row.profit,
    row.margin,
  ]
  const actual = (row: Summary) => [
    row.actual,
    row.difference,
    row.difference_rate,
    row.actual_profit,
    row.actual_margin,
  ]
  function download() {
    if (!data) return
    const rows = dimension === 'month' ? data.rows : [data.total, ...data.rows]
    exportReport(`channels-${props.id}-${month}-${dimension}.csv`, [
      [
        t('Month'),
        t('Currency'),
        dimensions[dimension],
        ...headers,
        t('Sales included in profit'),
        t('Partial estimate'),
        t('Missing costs'),
        t('Pending tasks'),
        t('Historical estimates'),
        ...actualHeaders,
        t('Supplier bill before refunds'),
        t('Supplier refunds'),
        t('Reconciliation'),
        t('Notes'),
      ],
      ...rows.map((row) => [
        dimension === 'month' ? row.label : month,
        unit,
        row.label,
        ...estimates(row),
        row.covered_sales,
        row.partial ? t('Yes') : t('No'),
        row.missing,
        row.pending,
        row.historical,
        ...actual(row),
        row.statement?.amount,
        row.statement?.refund,
        row.statement ? status[row.statement.status] : '',
        row.statement?.note,
      ]),
    ])
  }
  const money = (value: string | null, percent = false) => (
    <span
      className={cn('tabular-nums', Number(value) < 0 && 'text-destructive')}
    >
      {valueText(value, percent ? '%' : unit)}
    </span>
  )
  function issueButton(row: Summary, isTotal = false) {
    if (!row.missing && !row.pending) return null
    return (
      <button
        type='button'
        className='cursor-pointer text-left text-xs font-medium text-amber-800 underline underline-offset-2 dark:text-amber-300'
        onClick={() =>
          setIssues({
            month: dimension === 'month' ? row.label : month,
            label: isTotal || dimension === 'month' ? undefined : row.label,
          })
        }
      >
        {[
          row.missing > 0 && `${t('Missing costs')} ${row.missing}`,
          row.pending > 0 && `${t('Pending tasks')} ${row.pending}`,
        ]
          .filter(Boolean)
          .join(' · ')}
      </button>
    )
  }
  return (
    <div className='flex min-h-0 flex-col gap-4 overflow-y-auto'>
      <div className='flex flex-wrap items-center gap-2'>
        <Input
          type='month'
          className='w-auto'
          min='2000-01'
          max={currentMonth}
          aria-label={t('Month')}
          value={month}
          onChange={(e) => {
            const v = e.target.value
            if (v >= '2000-01' && v <= currentMonth) setMonth(v)
          }}
        />
        <NativeSelect
          aria-label={t('Group by')}
          value={dimension}
          onChange={(e) => {
            setLimit(50)
            setDimension(e.target.value)
          }}
        >
          {Object.entries(dimensions).map(([key, label]) => (
            <NativeSelectOption key={key} value={key}>
              {label}
            </NativeSelectOption>
          ))}
        </NativeSelect>
        <Button
          variant='ghost'
          size='icon-sm'
          aria-label={t('Refresh report')}
          disabled={query.isFetching}
          onClick={() => void query.refetch()}
        >
          <RefreshCw />
        </Button>
        <Button
          variant='outline'
          size='sm'
          className='ml-auto'
          disabled={!data}
          onClick={download}
        >
          <Download data-icon='inline-start' />
          {t('Export CSV')}
        </Button>
      </div>
      {query.isPending && <Skeleton className='h-24 w-full' />}
      {query.isError && (
        <div role='alert'>
          {t('Failed to fetch usage')}{' '}
          <Button variant='outline' onClick={() => void query.refetch()}>
            {t('Retry')}
          </Button>
        </div>
      )}
      {data && total && (
        <>
          <dl className='bg-muted/50 grid grid-cols-2 gap-3 rounded-xl border p-4 sm:grid-cols-4'>
            {estimates(total).map((value, i) => (
              <div key={headers[i]}>
                <dt className='text-muted-foreground text-xs'>{headers[i]}</dt>
                <dd className='mt-1 text-lg font-semibold'>
                  {money(value, i === 3)}
                </dd>
              </div>
            ))}
          </dl>
          {(total.missing > 0 ||
            total.pending !== 0 ||
            total.historical > 0) && (
            <div
              role='status'
              className='text-muted-foreground flex flex-wrap items-center gap-x-3 gap-y-1 text-xs'
            >
              {total.partial && (
                <strong className='text-foreground'>
                  {total.cost === null
                    ? t('Unpriced costs')
                    : t('Partial estimate')}
                </strong>
              )}
              {issueButton(total, true)}
              {total.partial && (
                <span>
                  {t('Sales included in profit')} {money(total.covered_sales)}
                </span>
              )}
              {total.historical > 0 && (
                <span>
                  {t('Historical estimates')} {total.historical}
                </span>
              )}
              {total.partial && (
                <p className='w-full'>
                  {t(
                    'Profit and margin use only sales with matched purchase costs.'
                  )}
                </p>
              )}
              {total.historical > 0 && (
                <p>
                  {t(
                    'Estimates use retained usage and the purchase price in effect at submission.'
                  )}
                </p>
              )}
            </div>
          )}
          <div className='rounded-lg border'>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{dimensions[dimension]}</TableHead>
                  {headers.map((label) => (
                    <TableHead key={label} className='text-right'>
                      {label}
                    </TableHead>
                  ))}
                  {(dimension === 'channel' || dimension === 'month') && (
                    <>
                      <TableHead>{t('Reconciliation')}</TableHead>
                      <TableHead className='text-right'>
                        {t('Net supplier bill')}
                      </TableHead>
                      <TableHead className='text-right'>
                        {t('Actual gross profit')}
                      </TableHead>
                    </>
                  )}
                </TableRow>
              </TableHeader>
              <TableBody>
                {data.rows.slice(0, limit).map((row) => (
                  <TableRow key={row.label}>
                    <TableCell className='max-w-64 break-words whitespace-normal'>
                      {dimension === 'month' ? (
                        <Button
                          variant='link'
                          size='sm'
                          onClick={() => {
                            setMonth(row.label)
                            setDimension('model')
                          }}
                        >
                          {row.label}
                        </Button>
                      ) : (
                        row.label || t('Unknown')
                      )}
                      {row.historical > 0 && (
                        <span className='text-muted-foreground block text-xs'>
                          {t('Historical estimates')}
                        </span>
                      )}
                      {row.partial && (
                        <div className='mt-1 flex flex-wrap items-center gap-x-2 text-xs'>
                          <span>
                            {row.cost === null
                              ? t('Unpriced costs')
                              : t('Partial estimate')}
                          </span>
                          {issueButton(row)}
                        </div>
                      )}
                    </TableCell>
                    {estimates(row).map((value, i) => (
                      <TableCell className='text-right' key={headers[i]}>
                        {money(value, i === 3)}
                        {row.partial && i === 0 && (
                          <div className='text-muted-foreground text-xs'>
                            {t('Sales included in profit')}{' '}
                            {money(row.covered_sales)}
                          </div>
                        )}
                      </TableCell>
                    ))}
                    {(dimension === 'channel' || dimension === 'month') && (
                      <>
                        <TableCell>
                          {status[row.statement?.status ?? 'pending']}
                        </TableCell>
                        <TableCell className='text-right'>
                          {money(row.actual)}
                        </TableCell>
                        <TableCell className='text-right'>
                          {money(row.actual_profit)}
                        </TableCell>
                      </>
                    )}
                  </TableRow>
                ))}
                {!data.rows.length && (
                  <TableRow>
                    <TableCell
                      colSpan={8}
                      className='text-muted-foreground text-center'
                    >
                      {t('No data')}
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
            {data.rows.length > limit && (
              <Button variant='ghost' onClick={() => setLimit(limit + 50)}>
                {t('Load more')}
              </Button>
            )}
          </div>
          {issues && (
            <ChannelFinanceIssues
              id={props.id}
              dimension={dimension}
              {...issues}
              close={() => setIssues(null)}
            />
          )}
          {props.id > 0 && (
            <StatementEditor
              key={`${props.id}-${month}-${total.statement?.revision}`}
              id={props.id}
              month={month}
              bill={total.statement}
              currency={unit}
            />
          )}
          {total.actual !== null && (
            <dl className='grid grid-cols-2 gap-3 sm:grid-cols-5'>
              {actual(total).map((value, i) => (
                <div key={actualHeaders[i]}>
                  <dt className='text-muted-foreground text-xs'>
                    {actualHeaders[i]}
                  </dt>
                  <dd className='font-medium'>
                    {money(value, i === 2 || i === 4)}
                  </dd>
                </div>
              ))}
            </dl>
          )}
          <p className='text-muted-foreground text-xs'>
            {t('Usage processed through {{time}}', {
              time: new Date(data.through * 1000).toLocaleString(undefined, {
                timeZone: 'Asia/Shanghai',
              }),
            })}{' '}
            · UTC+8
          </p>
        </>
      )}
    </div>
  )
}
