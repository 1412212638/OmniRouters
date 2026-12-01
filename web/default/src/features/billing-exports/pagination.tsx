import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'

export function BillingPagination({
  page,
  pageSize,
  total,
  onPageChange,
}: {
  page: number
  pageSize: number
  total: number
  onPageChange: (page: number) => void
}) {
  const { t } = useTranslation()
  const pages = Math.max(1, Math.ceil(total / pageSize))
  if (pages <= 1 && page === 1) return null
  return (
    <nav
      aria-label={t('Pagination')}
      className='flex flex-wrap items-center justify-end gap-3 border-t px-4 py-3'
    >
      <Button
        type='button'
        variant='outline'
        size='sm'
        disabled={page <= 1}
        onClick={() => onPageChange(page - 1)}
      >
        {t('Previous page')}
      </Button>
      <span className='text-muted-foreground text-xs tabular-nums'>
        {page} / {pages}
      </span>
      <Button
        type='button'
        variant='outline'
        size='sm'
        disabled={page >= pages}
        onClick={() => onPageChange(page + 1)}
      >
        {t('Next page')}
      </Button>
    </nav>
  )
}
