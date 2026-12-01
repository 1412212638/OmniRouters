import { useQuery } from '@tanstack/react-query'
import { FileInput, ReceiptText } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { SectionPageLayout } from '@/components/layout'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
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
import { useStatus } from '@/hooks/use-status'
import { formatTimestampToDate } from '@/lib/format'
import { useAuthStore } from '@/stores/auth-store'

import { AdminInvoiceDialog } from './admin-invoice-dialog'
import { AdminInvoiceFilters } from './admin-invoice-filters'
import { formatInvoiceAmount } from './amount'
import { accountInvoiceQueryKey, listInvoices } from './api'
import { InvoiceFundingLedger } from './invoice-funding-ledger'
import { InvoiceIdentifier } from './invoice-identifier'
import {
  InvoiceLedgerDialog,
  type LedgerOperation,
} from './invoice-ledger-dialog'
import { InvoicePagination, invoicePageSize } from './invoice-pagination'
import type { InvoiceFundingRow } from './invoice-records-types'
import { InvoiceStatusBadge } from './invoice-status'
import type { InvoiceSearch } from './types'

export function InvoiceManagement() {
  const { t, i18n } = useTranslation()
  const { status: systemStatus } = useStatus()
  const administratorId = useAuthStore((state) => state.auth.user?.id)
  const language = i18n.resolvedLanguage || i18n.language
  const [tab, setTab] = useState('applications')
  const [search, setSearch] = useState<InvoiceSearch>({})
  const [page, setPage] = useState(1)
  const [selectedTopUpId, setSelectedTopUpId] = useState<number | null>(null)
  const [selection, setSelection] = useState<number | null>(null)
  const [ledger, setLedger] = useState<{
    operation: LedgerOperation
    row?: InvoiceFundingRow
  } | null>(null)
  const list = useQuery({
    queryKey: [
      ...accountInvoiceQueryKey,
      'admin',
      administratorId,
      'records',
      page,
      search,
    ],
    queryFn: () =>
      listInvoices({
        admin: true,
        page,
        pageSize: invoicePageSize,
        filters: search,
      }),
    enabled: Boolean(administratorId) && tab === 'applications',
    staleTime: 0,
  })

  return (
    <SectionPageLayout>
      <SectionPageLayout.Title>
        {t('Invoice management')}
      </SectionPageLayout.Title>
      <SectionPageLayout.Description>
        {t(
          'Review invoice requests and reconcile the payments used to issue them.'
        )}
      </SectionPageLayout.Description>
      <SectionPageLayout.Actions>
        <Button
          variant='outline'
          size='sm'
          onClick={() => setLedger({ operation: 'historical' })}
        >
          <FileInput data-icon='inline-start' />
          {t('Register an offline invoice')}
        </Button>
      </SectionPageLayout.Actions>
      <SectionPageLayout.Content>
        <Tabs value={tab} onValueChange={(value) => setTab(String(value))}>
          <TabsList aria-label={t('Invoice management')}>
            <TabsTrigger value='applications'>
              {t('Invoice applications')}
            </TabsTrigger>
            <TabsTrigger value='payments'>
              {t('Invoice funding ledger')}
            </TabsTrigger>
          </TabsList>
          <TabsContent
            value='applications'
            keepMounted
            hidden={tab !== 'applications'}
            className='min-w-0'
          >
            <div className='flex min-w-0 flex-col gap-3'>
              <AdminInvoiceFilters
                onSearch={(filters) => {
                  setSearch(filters)
                  setPage(1)
                }}
              />
              <Card data-card-hover='false' className='gap-0 rounded-lg py-0'>
                <Table
                  aria-label={t('Invoice applications')}
                  aria-busy={list.isPending}
                >
                  <TableHeader className='bg-muted/45'>
                    <TableRow>
                      <TableHead className='pl-4'>
                        {t('Application ID')}
                      </TableHead>
                      <TableHead>{t('User ID')}</TableHead>
                      <TableHead>{t('Invoice amount')}</TableHead>
                      <TableHead>{t('Status')}</TableHead>
                      <TableHead>{t('Invoice number')}</TableHead>
                      <TableHead>{t('Created At')}</TableHead>
                      <TableHead className='pr-4 text-right'>
                        {t('Actions')}
                      </TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {list.isPending && (
                      <TableRow>
                        <TableCell colSpan={7} className='h-16 px-4'>
                          <Skeleton className='h-5 w-full' />
                        </TableCell>
                      </TableRow>
                    )}
                    {list.isError && (
                      <TableRow>
                        <TableCell colSpan={7}>
                          <div
                            role='alert'
                            className='flex flex-wrap items-center gap-2 p-2'
                          >
                            {t('Could not load invoice applications.')}
                            <Button
                              size='sm'
                              variant='outline'
                              onClick={() => void list.refetch()}
                            >
                              {t('Retry')}
                            </Button>
                          </div>
                        </TableCell>
                      </TableRow>
                    )}
                    {list.data?.items.length === 0 && (
                      <TableRow>
                        <TableCell colSpan={7} className='h-28 text-center'>
                          <div className='text-muted-foreground flex flex-col items-center gap-2'>
                            <ReceiptText
                              className='size-5'
                              aria-hidden='true'
                            />
                            {t('No invoice applications match these filters.')}
                          </div>
                        </TableCell>
                      </TableRow>
                    )}
                    {list.data?.items.map((item) => (
                      <TableRow key={item.id}>
                        <TableCell className='pl-4 font-medium tabular-nums'>
                          <InvoiceIdentifier
                            value={String(item.id)}
                            label={t('Application ID')}
                          />
                        </TableCell>
                        <TableCell className='tabular-nums'>
                          {item.user_id}
                        </TableCell>
                        <TableCell className='font-medium tabular-nums'>
                          {formatInvoiceAmount(item.amount_fen, language)}
                        </TableCell>
                        <TableCell>
                          <InvoiceStatusBadge status={item.status} />
                        </TableCell>
                        <TableCell>{item.invoice_number || '—'}</TableCell>
                        <TableCell className='text-muted-foreground tabular-nums'>
                          {formatTimestampToDate(item.created_at)}
                        </TableCell>
                        <TableCell className='pr-4 text-right'>
                          <Button
                            size='sm'
                            variant='outline'
                            onClick={() => setSelection(item.id)}
                          >
                            {t('View details')}
                          </Button>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
                {list.data && (
                  <InvoicePagination
                    page={page}
                    total={list.data.total}
                    onPageChange={setPage}
                  />
                )}
              </Card>
            </div>
          </TabsContent>
          <TabsContent value='payments' className='min-w-0'>
            {administratorId && (
              <InvoiceFundingLedger
                userId={administratorId}
                admin
                selectedTopUpId={selectedTopUpId}
                onSelectTopUp={setSelectedTopUpId}
                onOpenInvoice={setSelection}
                onReconcile={(operation, row) => setLedger({ operation, row })}
              />
            )}
          </TabsContent>
        </Tabs>
        {selection !== null && (
          <AdminInvoiceDialog
            key={selection}
            invoiceId={selection}
            administratorId={administratorId}
            invoicingEnabled={systemStatus?.account_invoicing_enabled === true}
            onOpenPayment={(id) => {
              setSelection(null)
              setTab('payments')
              setSelectedTopUpId(id)
            }}
            onClose={() => setSelection(null)}
          />
        )}
        {ledger && (
          <InvoiceLedgerDialog
            key={`${ledger.operation}-${ledger.row?.topup_id ?? ''}`}
            operation={ledger.operation}
            initialUserId={search.user_id}
            payment={ledger.row}
            onClose={() => setLedger(null)}
          />
        )}
      </SectionPageLayout.Content>
    </SectionPageLayout>
  )
}
