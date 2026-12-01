import { ChevronLeft, ChevronRight } from 'lucide-react'
import { useEffect } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'

export const invoicePageSize = 20

export function InvoicePagination({
  page,
  total,
  onPageChange,
}: {
  page: number
  total: number
  onPageChange: (page: number) => void
}) {
  const { t } = useTranslation()
  const pages = Math.max(1, Math.ceil(total / invoicePageSize))
  useEffect(() => {
    if (page > pages) onPageChange(pages)
  }, [page, pages, onPageChange])

  if (pages === 1 || page > pages) return null

  return (
    <nav
      aria-label={t('Pagination')}
      className='flex items-center justify-end gap-2 border-t px-3 py-2'
    >
      <Button
        type='button'
        size='icon-sm'
        variant='outline'
        aria-label={t('Previous page')}
        disabled={page <= 1}
        onClick={() => onPageChange(page - 1)}
      >
        <ChevronLeft />
      </Button>
      <span className='text-muted-foreground text-xs tabular-nums'>
        {page} / {pages}
      </span>
      <Button
        type='button'
        size='icon-sm'
        variant='outline'
        aria-label={t('Next page')}
        disabled={page >= pages}
        onClick={() => onPageChange(page + 1)}
      >
        <ChevronRight />
      </Button>
    </nav>
  )
}
