import {
  AlertCircleIcon,
  ArchiveArrowDownIcon,
  Clock01Icon,
  FileScriptIcon,
  FileSpreadsheetIcon,
  HistoryIcon,
  Invoice01Icon,
  RefreshIcon,
  Table02Icon,
} from '@hugeicons/core-free-icons'
import { HugeiconsIcon } from '@hugeicons/react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { StatusBadge, type StatusVariant } from '@/components/status-badge'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import { cn } from '@/lib/utils'

import {
  billingExportErrorKey,
  downloadBillingExport,
  listBillingExports,
  regenerateBillingExport,
} from './api'
import { billingTime } from './format'
import { BillingPagination } from './pagination'
import type {
  BillingExport,
  BillingExportLanguage,
  BillingExportLevel,
  BillingExportStatus,
  BillingScope,
} from './types'

const EXPORT_FORMATS = [
  {
    level: 'l0',
    title: 'Statement overview',
    description:
      'Billing period, account information and totals for reconciliation.',
    type: 'PDF',
    name: 'L0-statement.pdf',
    icon: Invoice01Icon,
  },
  {
    level: 'l1',
    title: 'Billing summary',
    description:
      'Totals by model and day, with a member breakdown for organizations.',
    type: 'XLSX',
    name: 'L1-summary.xlsx',
    icon: FileSpreadsheetIcon,
  },
  {
    level: 'l2',
    title: 'Resource breakdown',
    description: 'Compare usage and charges by model and API key.',
    type: 'CSV',
    name: 'L2-resources.csv',
    icon: Table02Icon,
  },
  {
    level: 'l3',
    title: 'Model billing details',
    description:
      'Usage, charges and refunds by model and billing unit for the selected period.',
    type: 'CSV',
    name: 'L3-details.csv',
    icon: FileScriptIcon,
  },
] as const

const EXPORT_LANGUAGES: Record<BillingExportLanguage, string> = {
  zh: '简体中文',
  en: 'English',
}

const STATUS: Record<
  BillingExportStatus,
  { label: string; variant: StatusVariant }
> = {
  pending: { label: 'Queued', variant: 'warning' },
  running: { label: 'Generating', variant: 'info' },
  succeeded: { label: 'Ready', variant: 'success' },
  failed: { label: 'Failed', variant: 'danger' },
}

const HISTORY_GRID =
  'grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-4 gap-y-2 px-4 sm:px-5 @3xl/history:grid-cols-[minmax(8.5rem,1fr)_5rem_minmax(5.5rem,0.65fr)_minmax(9rem,1fr)_minmax(13rem,1fr)]'

function ExportDownloads({
  task,
  scope,
}: {
  task: BillingExport
  scope: BillingScope
}) {
  const { t } = useTranslation()
  const download = useMutation({
    mutationFn: async (level: BillingExportLevel) => {
      const blob = await downloadBillingExport(task.task_id, level, scope)
      const name =
        EXPORT_FORMATS.find((format) => format.level === level)?.name ??
        'billing-statements.zip'
      const objectUrl = URL.createObjectURL(blob)
      const anchor = document.createElement('a')
      anchor.href = objectUrl
      const account = scope.organizationId
        ? `org-${scope.organizationId}`
        : `user-${scope.userId}`
      anchor.download = `OmniRouters-${account}-${task.start_month}-${task.end_month}-${task.language ?? 'en'}-${name}`
      document.body.append(anchor)
      anchor.click()
      anchor.remove()
      window.setTimeout(() => URL.revokeObjectURL(objectUrl), 10_000)
    },
    onError: (error) => {
      toast.error(
        t(billingExportErrorKey(error, 'Could not download the bill.'))
      )
    },
  })
  return (
    <div className='flex flex-wrap items-center gap-1.5 @3xl/history:justify-end'>
      <Button
        size='sm'
        aria-label={t('Download ZIP')}
        disabled={download.isPending}
        onClick={() => download.mutate('zip')}
      >
        {download.isPending && download.variables === 'zip' ? (
          <Spinner data-icon='inline-start' />
        ) : (
          <HugeiconsIcon icon={ArchiveArrowDownIcon} data-icon='inline-start' />
        )}
        ZIP
      </Button>
      {EXPORT_FORMATS.map(({ level, title }) => (
        <Button
          key={level}
          size='sm'
          variant='outline'
          aria-label={`${t('Download')} ${level.toUpperCase()} ${t(title)}`}
          title={t(title)}
          disabled={download.isPending}
          onClick={() => download.mutate(level)}
        >
          {level.toUpperCase()}
        </Button>
      ))}
    </div>
  )
}

function ExportRows({
  items,
  scope,
  regenerating,
  onRegenerate,
}: {
  items: BillingExport[]
  scope: BillingScope
  regenerating: boolean
  onRegenerate: (taskId: string) => void
}) {
  const { t, i18n } = useTranslation()
  const displayLanguage = i18n.resolvedLanguage || i18n.language
  return (
    <div className='@container/history'>
      <div
        className={cn(
          HISTORY_GRID,
          'bg-muted/50 text-muted-foreground hidden border-y py-2 text-xs font-medium @3xl/history:grid'
        )}
      >
        <span>{t('Billing period')}</span>
        <span>{t('Export language')}</span>
        <span>{t('Status')}</span>
        <span>{t('Created')}</span>
        <span className='text-right'>{t('Downloads')}</span>
      </div>
      <ul className='divide-y border-t @3xl/history:border-t-0'>
        {items.map((item) => {
          const expired =
            item.expired &&
            (item.status === 'succeeded' || item.status === 'failed')
          const status = expired
            ? { label: 'Expired', variant: 'neutral' as const }
            : STATUS[item.status]
          const language = item.language === 'zh' ? 'zh' : 'en'
          return (
            <li key={item.task_id} className={cn(HISTORY_GRID, 'py-3.5')}>
              <div className='font-medium whitespace-nowrap tabular-nums'>
                <time dateTime={item.start_month}>{item.start_month}</time>
                {item.start_month !== item.end_month && (
                  <>
                    {' – '}
                    <time dateTime={item.end_month}>{item.end_month}</time>
                  </>
                )}
              </div>
              <div className='text-muted-foreground col-start-1 row-start-2 text-xs @3xl/history:col-start-auto @3xl/history:row-start-auto @3xl/history:text-sm'>
                <span lang={language === 'zh' ? 'zh-CN' : 'en'}>
                  {EXPORT_LANGUAGES[language]}
                </span>
              </div>
              <div className='col-start-2 row-start-1 flex flex-wrap items-center justify-end gap-1 @3xl/history:col-start-auto @3xl/history:row-start-auto @3xl/history:justify-start'>
                <StatusBadge
                  type='text'
                  variant={status.variant}
                  showDot
                  copyable={false}
                  label={t(status.label)}
                />
              </div>
              <div className='text-muted-foreground col-span-2 flex flex-col gap-0.5 text-xs tabular-nums @3xl/history:col-span-1'>
                <span>
                  <span className='@3xl/history:sr-only'>
                    {t('Created')} ·{' '}
                  </span>
                  <time
                    dateTime={new Date(item.created_at * 1000).toISOString()}
                  >
                    {billingTime(item.created_at, displayLanguage)} (UTC+8)
                  </time>
                </span>
                {item.status === 'succeeded' &&
                  !expired &&
                  item.expires_at > 0 && (
                    <span>
                      {t('Available until {{date}}', {
                        date: `${billingTime(item.expires_at, displayLanguage)} (UTC+8)`,
                      })}
                    </span>
                  )}
              </div>
              {item.status === 'succeeded' && !expired && (
                <div className='col-span-2 @3xl/history:col-span-1'>
                  <ExportDownloads task={item} scope={scope} />
                </div>
              )}
              {expired && (
                <div className='col-span-2 @3xl/history:col-span-1 @3xl/history:text-right'>
                  <Button
                    type='button'
                    size='sm'
                    variant='outline'
                    disabled={regenerating}
                    onClick={() => onRegenerate(item.task_id)}
                  >
                    {t('Regenerate')}
                  </Button>
                </div>
              )}
              {item.status === 'failed' && !expired && (
                <p className='text-destructive col-span-2 text-xs @3xl/history:col-span-1 @3xl/history:text-right'>
                  {t(
                    billingExportErrorKey(
                      item.error,
                      'Could not generate the bill.'
                    )
                  )}
                </p>
              )}
            </li>
          )
        })}
      </ul>
    </div>
  )
}

const pageSize = 10

export function ExportHistory({
  viewerId,
  scope,
  page,
  onPageChange,
  onQueued,
}: {
  viewerId: number
  scope: BillingScope
  page: number
  onPageChange: (page: number) => void
  onQueued: () => void
}) {
  const { t } = useTranslation()
  const history = useQuery({
    queryKey: ['billing-exports', viewerId, scope, page],
    queryFn: () => listBillingExports(scope, page, pageSize),
    refetchInterval: (query) => {
      const items = query.state.data?.items ?? []
      if (
        items.some(
          (item) => item.status === 'pending' || item.status === 'running'
        )
      ) {
        return 5000
      }
      const deadlines = items
        .filter((item) => !item.expired && item.expires_at > 0)
        .map((item) => item.expires_at * 1000)
      return deadlines.length > 0
        ? Math.max(1000, Math.min(...deadlines) - Date.now() + 1000)
        : false
    },
  })
  const regenerate = useMutation({
    mutationFn: (taskId: string) => regenerateBillingExport(taskId, scope),
    onSuccess: onQueued,
    onError: (error) =>
      toast.error(
        t(billingExportErrorKey(error, 'Could not generate the bill.'))
      ),
  })
  const items = history.data?.items ?? []
  let content
  if (history.isPending) {
    content = (
      <div
        role='status'
        aria-label={t('Loading...')}
        className='grid gap-3 border-t p-5'
      >
        <Skeleton className='h-9' />
        <Skeleton className='h-9' />
      </div>
    )
  } else if (history.isError || items.length === 0) {
    content = (
      <Empty className='border-t border-solid'>
        <EmptyHeader>
          <EmptyMedia variant='icon'>
            <HugeiconsIcon
              icon={history.isError ? AlertCircleIcon : HistoryIcon}
            />
          </EmptyMedia>
          <EmptyTitle>
            {history.isError
              ? t('Failed to load billing exports')
              : t('No billing exports yet')}
          </EmptyTitle>
          {history.isError && (
            <EmptyDescription>
              {t(
                billingExportErrorKey(history.error, 'Please try again later.')
              )}
            </EmptyDescription>
          )}
        </EmptyHeader>
      </Empty>
    )
  } else {
    content = (
      <ExportRows
        items={items}
        scope={scope}
        regenerating={regenerate.isPending}
        onRegenerate={(id) => regenerate.mutate(id)}
      />
    )
  }
  return (
    <Card className='min-w-0 gap-3.5 pb-0'>
      <CardHeader className='px-5'>
        <CardTitle>
          <h3>{t('Export history')}</h3>
        </CardTitle>
        <CardDescription className='flex items-center gap-1.5'>
          <HugeiconsIcon
            icon={Clock01Icon}
            className='size-4'
            aria-hidden='true'
          />
          {t(
            'Files expire after 7 days. You can regenerate them from this history.'
          )}
        </CardDescription>
        <CardAction>
          <Button
            variant='outline'
            size='sm'
            disabled={history.isFetching}
            onClick={() => void history.refetch()}
          >
            <HugeiconsIcon
              icon={RefreshIcon}
              data-icon='inline-start'
              className={cn(history.isFetching && 'animate-spin')}
            />
            {t('Refresh')}
          </Button>
        </CardAction>
      </CardHeader>
      {content}
      {history.data && (
        <BillingPagination
          page={page}
          pageSize={pageSize}
          total={history.data.total}
          onPageChange={onPageChange}
        />
      )}
      <CardContent className='border-t px-5 py-3'>
        <details>
          <summary className='text-muted-foreground hover:text-foreground w-fit cursor-pointer text-sm font-medium'>
            {t('Export files')}
          </summary>
          <ul className='mt-3 grid gap-3 sm:grid-cols-2'>
            {EXPORT_FORMATS.map((format) => (
              <li key={format.level} className='flex items-start gap-2.5'>
                <HugeiconsIcon
                  icon={format.icon}
                  aria-hidden='true'
                  className='text-muted-foreground mt-0.5 size-4 shrink-0'
                />
                <div>
                  <div className='text-sm font-medium'>
                    {format.level.toUpperCase()} · {t(format.title)} (
                    {format.type})
                  </div>
                  <p className='text-muted-foreground text-xs/relaxed'>
                    {t(format.description)}
                  </p>
                </div>
              </li>
            ))}
          </ul>
        </details>
      </CardContent>
    </Card>
  )
}
