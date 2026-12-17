import { useQuery } from '@tanstack/react-query'
import { ChevronDown, ChevronLeft, ChevronRight } from 'lucide-react'
import { Fragment, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { toIntlLocale } from '@/i18n/languages'
import { formatQuotaWithCurrency, getCurrencyLabel } from '@/lib/currency'

import { getChannelMonthlyUsage, type ChannelUsageTotals } from '../../api'
import type { Channel } from '../../types'
import { ChannelFinance } from './channel-finance'

function shiftMonth(month: string, offset: number) {
  const date = new Date(`${month}-01T00:00:00Z`)
  date.setUTCMonth(date.getUTCMonth() + offset)
  return date.toISOString().slice(0, 7)
}

function UsageCells({
  row,
  numbers,
}: {
  row: ChannelUsageTotals
  numbers: Intl.NumberFormat
}) {
  const values = {
    amount: row.charge_events
      ? formatQuotaWithCurrency(row.net_quota, {
          digitsSmall: 4,
          digitsLarge: 2,
          abbreviate: false,
        })
      : '—',
    input: row.token_events ? numbers.format(row.input_tokens) : '—',
    output: row.token_events ? numbers.format(row.output_tokens) : '—',
    cacheRead:
      row.read_events || row.cache_only_hours
        ? numbers.format(row.cache_read)
        : '—',
    cacheWrite:
      row.write_events || row.cache_only_hours
        ? numbers.format(row.cache_write)
        : '—',
  }
  return Object.entries(values).map(([key, value]) => (
    <td
      key={key}
      className='px-3 py-2.5 text-right whitespace-nowrap tabular-nums'
    >
      {value}
    </td>
  ))
}

export function ChannelMonthlyUsageDialog({
  channel,
  onOpenChange,
}: {
  channel?: Channel
  onOpenChange: (open: boolean) => void
}) {
  const { t, i18n } = useTranslation()
  const locale = toIntlLocale(i18n.resolvedLanguage || i18n.language)
  const currentMonth = new Date(Date.now() + 8 * 3600_000)
    .toISOString()
    .slice(0, 7)
  const [end, setEnd] = useState(currentMonth)
  const [tab, setTab] = useState(channel ? 'usage' : 'finance')
  const [expanded, setExpanded] = useState<string[]>([])
  const start = shiftMonth(end, -5)
  const query = useQuery({
    queryKey: ['channel-monthly-usage', channel?.id, end],
    queryFn: () => getChannelMonthlyUsage(channel?.id ?? 0, end),
    enabled: !!channel && tab === 'usage',
    refetchInterval: 60_000,
  })
  const numbers = new Intl.NumberFormat(locale)
  const monthFormat = new Intl.DateTimeFormat(locale, {
    year: 'numeric',
    month: 'short',
    timeZone: 'UTC',
  })
  const label = (month: string) =>
    monthFormat.format(new Date(`${month}-01T00:00:00Z`))
  const report = query.data
  const headers = [
    t('Month'),
    `${t('Net usage')} (${getCurrencyLabel()})`,
    t('Input Tokens'),
    t('Output Tokens'),
    t('Cache Read'),
    t('Cache Write'),
  ]
  return (
    <Dialog open onOpenChange={onOpenChange}>
      <DialogContent className='flex max-h-[90dvh] min-w-0 flex-col gap-3 sm:max-w-5xl sm:p-6'>
        <DialogHeader className='pr-8'>
          <DialogTitle>
            {channel ? t('Monthly channel usage') : t('All channel profits')}
          </DialogTitle>
          <DialogDescription className='break-words'>
            {channel && `${channel.name} · #${channel.id} · `}UTC+8
          </DialogDescription>
        </DialogHeader>
        {channel && (
          <Tabs value={tab} onValueChange={(v) => setTab(String(v))}>
            <TabsList>
              <TabsTrigger value='usage'>{t('Usage details')}</TabsTrigger>
              <TabsTrigger value='finance'>
                {t('Profit and reconciliation')}
              </TabsTrigger>
            </TabsList>
          </Tabs>
        )}
        {tab === 'finance' ? (
          <ChannelFinance id={channel?.id ?? 0} />
        ) : (
          <>
            <div className='flex items-center justify-between border-t pt-3'>
              <span className='font-medium'>
                {label(start)} – {label(end)}
              </span>
              <div className='flex gap-1'>
                <Button
                  size='icon-sm'
                  variant='outline'
                  aria-label={t('Previous')}
                  disabled={shiftMonth(end, -6) < '2000-01'}
                  onClick={() => setEnd(shiftMonth(end, -6))}
                >
                  <ChevronLeft />
                </Button>
                <Button
                  size='icon-sm'
                  variant='outline'
                  aria-label={t('Next')}
                  disabled={end >= currentMonth}
                  onClick={() => setEnd(shiftMonth(end, 6))}
                >
                  <ChevronRight />
                </Button>
              </div>
            </div>
            {query.isError && (
              <div
                role='alert'
                className='flex items-center justify-between rounded-md border p-3'
              >
                {t('Failed to fetch usage')}{' '}
                <Button
                  size='sm'
                  variant='outline'
                  onClick={() => void query.refetch()}
                >
                  {t('Retry')}
                </Button>
              </div>
            )}
            {query.isPending && (
              <p
                role='status'
                className='text-muted-foreground py-8 text-center'
              >
                {t('Loading...')}
              </p>
            )}
            {report && (
              <>
                <div className='min-h-0 overflow-auto rounded-md border'>
                  <table className='w-full text-sm'>
                    <thead className='bg-muted text-muted-foreground sticky top-0 z-10'>
                      <tr>
                        {headers.map((h, i) => (
                          <th
                            key={h}
                            scope='col'
                            className={`px-3 py-2.5 font-medium whitespace-nowrap ${i ? 'text-right' : 'text-left'}`}
                          >
                            {h}
                          </th>
                        ))}
                      </tr>
                    </thead>
                    <tbody>
                      {report.months.map((month) => {
                        const open = expanded.includes(month.month)
                        const title = label(month.month)
                        return (
                          <Fragment key={month.month}>
                            <tr className='border-t'>
                              <th
                                scope='row'
                                className='px-3 py-2 text-left font-medium whitespace-nowrap'
                              >
                                {month.models.length ? (
                                  <button
                                    type='button'
                                    aria-expanded={open}
                                    className='flex cursor-pointer items-center gap-1.5 hover:underline'
                                    onClick={() =>
                                      setExpanded(
                                        open
                                          ? expanded.filter(
                                              (m) => m !== month.month
                                            )
                                          : [...expanded, month.month]
                                      )
                                    }
                                  >
                                    {open ? (
                                      <ChevronDown size={14} />
                                    ) : (
                                      <ChevronRight size={14} />
                                    )}{' '}
                                    {title}
                                  </button>
                                ) : (
                                  <span className='pl-5'>{title}</span>
                                )}
                                {month.month === currentMonth && (
                                  <span className='text-muted-foreground block pl-5 text-xs font-normal'>
                                    {t('Through today')}
                                  </span>
                                )}
                              </th>
                              <UsageCells row={month} numbers={numbers} />
                            </tr>
                            {open &&
                              month.models.map((model) => (
                                <tr
                                  key={model.model_name}
                                  className='bg-muted/30 border-t'
                                >
                                  <th
                                    scope='row'
                                    className='max-w-56 py-2 pr-2 pl-8 text-left font-normal break-words'
                                  >
                                    {model.model_name || t('Unknown model')}
                                  </th>
                                  <UsageCells row={model} numbers={numbers} />
                                </tr>
                              ))}
                          </Fragment>
                        )
                      })}
                    </tbody>
                  </table>
                </div>
                <div className='text-muted-foreground space-y-1 text-xs'>
                  {report.through * 1000 <
                    Math.min(
                      Date.now(),
                      new Date(
                        `${shiftMonth(end, 1)}-01T00:00:00+08:00`
                      ).getTime()
                    ) -
                      5 * 60_000 && (
                    <p role='status' className='text-foreground'>
                      {t(
                        'Historical usage is still being processed. Totals may change.'
                      )}
                    </p>
                  )}
                  <p>
                    {t(
                      'Net usage includes refunds. Input tokens include cache reads and writes.'
                    )}
                  </p>
                  {new Date(`${start}-01T00:00:00+08:00`).getTime() <
                    report.tracking_since * 1000 && (
                    <p>
                      {t(
                        'Historical totals use retained records. A dash means no detail is available.'
                      )}
                    </p>
                  )}
                  {report.months.some(
                    (month) => month.cache_only_hours > 0
                  ) && (
                    <p>
                      {t(
                        'Some hours have cache totals only. Amounts and token breakdowns cover the remaining records.'
                      )}
                    </p>
                  )}
                  <p>
                    {t('Usage processed through {{time}}', {
                      time: new Intl.DateTimeFormat(locale, {
                        dateStyle: 'medium',
                        timeStyle: 'short',
                        timeZone: 'Asia/Shanghai',
                      }).format(new Date(report.through * 1000)),
                    })}
                  </p>
                </div>
              </>
            )}
          </>
        )}
      </DialogContent>
    </Dialog>
  )
}
