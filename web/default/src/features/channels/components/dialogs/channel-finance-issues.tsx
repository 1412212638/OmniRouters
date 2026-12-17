import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Skeleton } from '@/components/ui/skeleton'

import { financeIssues } from '../../lib/channel-finance'

export function ChannelFinanceIssues({
  id,
  month,
  dimension,
  label,
  close,
}: {
  id: number
  month: string
  dimension: string
  label?: string
  close: () => void
}) {
  const { t } = useTranslation()
  const [offset, setOffset] = useState(0)
  const query = useQuery({
    queryKey: [
      'channel-finance',
      id,
      month,
      dimension,
      'issues',
      label,
      offset,
    ],
    queryFn: () => financeIssues(id, month, dimension, label, offset),
    retry: false,
  })
  const reasons: Record<string, string> = {
    missing_ratio: t('Missing or invalid base cost or sales multiplier'),
    missing_tokens: t('Missing or invalid token usage or prices'),
    missing_credits: t('Missing or unconfirmed credits'),
    missing_second: t('Missing or invalid billable duration'),
    missing_request: t('Invalid per-request purchase price'),
    unpriced: t('No purchase price for this period'),
    task_unavailable: t('No matching task settlement'),
    sales_basis: t('Customer charge cannot be converted to currency'),
    archive_gap: t('Monthly usage has no matching archived detail'),
    pending: t('Waiting for task settlement'),
    invalid_cost: t('Purchase amount exceeds the calculation limit'),
    unverified_usage: t('Insufficient data to confirm the purchase amount'),
  }
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) close()
      }}
    >
      <DialogContent className='flex max-h-[80dvh] flex-col sm:max-w-2xl'>
        <DialogHeader>
          <DialogTitle>{t('Reconciliation details')}</DialogTitle>
          <DialogDescription>
            {[month, label, 'UTC+8'].filter(Boolean).join(' · ')}
          </DialogDescription>
        </DialogHeader>
        {query.isPending && <Skeleton className='h-24' />}
        {query.isError && (
          <div role='alert'>
            {t('Failed to fetch usage')}{' '}
            <Button variant='outline' onClick={() => void query.refetch()}>
              {t('Retry')}
            </Button>
          </div>
        )}
        {query.data && (
          <>
            <p className='text-muted-foreground text-xs'>
              {t(
                'Archived entries with the same date, customer, group and reason may be grouped.'
              )}
            </p>
            <ul className='min-h-0 divide-y overflow-y-auto text-sm'>
              {query.data.rows.map((item) => (
                <li key={item.id} className='space-y-1 py-3 break-words'>
                  <div className='flex justify-between gap-2 font-medium'>
                    <span>
                      #{item.channel_id} · {item.model || t('Unknown')}
                    </span>
                    <span className='shrink-0 tabular-nums'>
                      {t('Count')} {item.count}
                    </span>
                  </div>
                  <p>{reasons[item.reason] ?? reasons.unverified_usage}</p>
                  <p className='text-muted-foreground text-xs'>
                    {item.day || month} · {t('Customer')} {item.customer || '—'}{' '}
                    · {t('Group')} {item.group || '—'}
                  </p>
                  {item.task_id && (
                    <p className='font-mono text-xs break-all select-text'>
                      {t('Task ID')} {item.task_id}
                    </p>
                  )}
                  {item.request_id && (
                    <p className='font-mono text-xs break-all select-text'>
                      {t('Request ID')} {item.request_id}
                    </p>
                  )}
                </li>
              ))}
            </ul>
            {!query.data.rows.length && <p>{t('No data')}</p>}
            {(offset > 0 || query.data.more) && (
              <div className='flex justify-end gap-2'>
                <Button
                  variant='outline'
                  size='sm'
                  disabled={!offset}
                  onClick={() => setOffset(offset - 50)}
                >
                  {t('Previous')}
                </Button>
                <Button
                  variant='outline'
                  size='sm'
                  disabled={!query.data.more}
                  onClick={() => setOffset(offset + 50)}
                >
                  {t('Next')}
                </Button>
              </div>
            )}
          </>
        )}
      </DialogContent>
    </Dialog>
  )
}
