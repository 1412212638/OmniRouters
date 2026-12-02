import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { Field, FieldLabel } from '@/components/ui/field'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Textarea } from '@/components/ui/textarea'
import {
  emptySeedAudioPrices,
  readSeedAudioPrices,
  writeSeedAudioPrices,
} from '@/features/pricing/lib/seed-audio-pricing'
import type { BillingUsageSchema } from '@/features/pricing/types'

import { DraftNumberInput } from './pricing-number-input'

export function SeedAudioPricingEditor({
  schema,
  expression,
  inheritedExpression,
  onExpressionChange,
}: {
  schema: BillingUsageSchema
  inheritedExpression?: string
  expression: string
  onExpressionChange: (expression: string) => void
}) {
  const { t } = useTranslation()
  const visibleExpression = expression.trim()
    ? expression
    : (inheritedExpression ?? '')
  const rows = useMemo(
    () => readSeedAudioPrices(visibleExpression, schema),
    [visibleExpression, schema]
  )
  const columns = [
    ['constant', t('Fixed price')],
    ['rate', t('Price per minute')],
  ] as const
  return (
    <Field className='min-w-0 rounded-lg border p-4'>
      <FieldLabel>{t('Task pricing')}</FieldLabel>
      {rows ? (
        <div className='overflow-hidden rounded-md border'>
          <Table>
            <TableHeader className='bg-muted/40'>
              <TableRow>
                <TableHead>{t('Task type')}</TableHead>
                {columns.map(([field, title]) => (
                  <TableHead key={field} className='text-right'>
                    {title}
                  </TableHead>
                ))}
              </TableRow>
            </TableHeader>
            <TableBody>
              {rows.map((row, index) => (
                <TableRow key={row.label}>
                  <TableCell className='whitespace-normal font-medium'>
                    {t(row.label)}
                  </TableCell>
                  {columns.map(([field, title]) => (
                    <TableCell key={field}>
                      <DraftNumberInput
                        type='text'
                        inputMode='decimal'
                        className='ml-auto h-8 min-w-16 max-w-40 text-right font-mono'
                        aria-label={`${t(row.label)} · ${title}`}
                        value={row[field]}
                        onValueChange={(amount) => {
                          const next = Math.max(0, amount)
                          if (row[field] === next) return
                          onExpressionChange(
                            writeSeedAudioPrices(
                              rows.map((item, i) =>
                                i === index ? { ...item, [field]: next } : item
                              )
                            )
                          )
                        }}
                      />
                    </TableCell>
                  ))}
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      ) : (
        <Textarea
          aria-label={t('Billing expression')}
          value={visibleExpression}
          className='min-h-24 font-mono text-xs'
          onChange={(e) => onExpressionChange(e.target.value)}
        />
      )}
      {rows && (
        <div className='flex min-w-0 items-center justify-between gap-3'>
          <code
            title={visibleExpression}
            className='text-muted-foreground min-w-0 flex-1 truncate text-xs'
          >
            {visibleExpression ||
              t('Expression will be generated after entering prices')}
          </code>
          <Button
            type='button'
            size='sm'
            variant='ghost'
            onClick={() =>
              onExpressionChange(writeSeedAudioPrices(emptySeedAudioPrices()))
            }
          >
            {t('Reset')}
          </Button>
        </div>
      )}
    </Field>
  )
}
