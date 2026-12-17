import { Fragment, useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Field, FieldDescription, FieldLabel } from '@/components/ui/field'
import { Textarea } from '@/components/ui/textarea'
import { Input } from '@/components/ui/input'
import { getCurrencyDisplay } from '@/lib/currency'
import {
  isTaskCharacterField,
  taskCharacterPriceScale,
  TASK_CHARACTER_PRICE_UNIT,
} from '@/features/pricing/lib/task-character-pricing'
import {
  createDefaultTaskMatrixConfig,
  generateTaskExprFromConfig,
  getTaskConditionFields,
  getTaskNumberFields,
  taskMatrixRowLabel,
  taskMatrixToTiers,
  tryParseTaskMatrixConfig,
  type TaskMatrixConfig,
} from '@/features/pricing/lib/task-expr'
import {
  taskEnumLabel,
  taskPriceLabel,
  taskUsageUnitLabel,
} from '@/features/pricing/lib/task-price-display'
import type { BillingUsageSchema } from '@/features/pricing/types'

import { isSeedAudioPricingSchema } from '@/features/pricing/lib/seed-audio-pricing'
import {
  combineBillingExpr,
  parseTaskTiersFromExpr,
  splitBillingExprAndRequestRules,
} from '@/features/pricing/lib/billing-expr'
import { SeedAudioPricingEditor } from './seed-audio-pricing-editor'
import { DraftNumberInput } from './pricing-number-input'

type TaskUsagePricingEditorProps = {
  schema?: BillingUsageSchema
  inheritedExpression?: string
  expression: string
  onExpressionChange: (expression: string) => void
}

export function TaskUsagePricingEditor(props: TaskUsagePricingEditorProps) {
  if (props.schema?.credits?.pricingDisplay === 'per_video_second') {
    return <CreditPriceEditor {...props} schema={props.schema} />
  }
  if (isSeedAudioPricingSchema(props.schema)) {
    return <SeedAudioPricingEditor {...props} schema={props.schema} />
  }
  return <TaskMatrixPricingEditor {...props} />
}

function CreditPriceEditor({
  expression, inheritedExpression, schema, onExpressionChange,
}: TaskUsagePricingEditorProps) {
  const { t } = useTranslation()
  const { billingExpr, requestRuleExpr } = splitBillingExprAndRequestRules(expression.trim() || inheritedExpression || '')
  const [tier, ...otherTiers] = parseTaskTiersFromExpr(billingExpr, schema, true)
  const isCreditPrice = tier && !otherTiers.length && !tier.conditions.length &&
    !tier.conditionText && tier.constant === 0 && Object.keys(tier.unitPrices).length === 1 &&
    Object.hasOwn(tier.unitPrices, 'credits')
  const updatePrice = (value: number) =>
    onExpressionChange(combineBillingExpr(`tier("usage", u("credits") * ${Math.max(0, value)})`, requestRuleExpr))
  return (
    <Field>
      <FieldLabel>{t('Price per credit')}</FieldLabel>
      <FieldDescription>{t('Set the price for each billable usage credit. The model catalog displays estimated video prices per second.')}</FieldDescription>
      {billingExpr && !isCreditPrice ? (
        <Button type='button' variant='outline' onClick={() => updatePrice(0.05)}>
          {t('Switch to credit pricing')}
        </Button>
      ) : (
        <DraftNumberInput type='text' inputMode='decimal' aria-label='credits base'
          value={isCreditPrice ? tier.unitPrices.credits : ''} onValueChange={updatePrice} />
      )}
      {inheritedExpression !== undefined && expression && (
        <Button type='button' variant='ghost' size='sm' onClick={() => onExpressionChange('')}>{t('Reset')}</Button>
      )}
    </Field>
  )
}

function TaskMatrixPricingEditor({
  schema,
  expression,
  inheritedExpression,
  onExpressionChange,
}: TaskUsagePricingEditorProps) {
  const { t, i18n } = useTranslation()
  const effectiveExpression = expression.trim() || inheritedExpression || ''
  const numberFields = useMemo(() => getTaskNumberFields(schema), [schema])
  const enumFields = useMemo(() => getTaskConditionFields(schema), [schema])

  const empty = useMemo(
    () => schema && createDefaultTaskMatrixConfig(schema),
    [schema]
  )
  const config = useMemo(
    () =>
      schema && effectiveExpression
        ? tryParseTaskMatrixConfig(effectiveExpression, schema)
        : empty,
    [effectiveExpression, empty, schema]
  )

  if (!schema || numberFields.length === 0 || !empty) return null

  const updateConfig = (next: TaskMatrixConfig) => {
    const tiers = taskMatrixToTiers(next, schema)
    const nextExpression = generateTaskExprFromConfig({ tiers }, schema)
    if (nextExpression) {
      const { requestRuleExpr } =
        splitBillingExprAndRequestRules(effectiveExpression)
      onExpressionChange(combineBillingExpr(nextExpression, requestRuleExpr))
    }
  }

  if (!config?.rows.length) {
    return (
      <Field>
        <FieldLabel>{t('Task pricing')}</FieldLabel>
        <Textarea
          aria-label={t('Billing expression')}
          value={effectiveExpression}
          onChange={(event) => onExpressionChange(event.target.value)}
        />
        {empty.rows.length > 0 && (
          <Button
            type='button'
            variant='outline'
            onClick={() => updateConfig(empty)}
          >
            {t('Start a new price table')}
          </Button>
        )}
      </Field>
    )
  }

  const updatePrice = (rowIndex: number, field: string, value: number) => {
    const safeValue = Number.isFinite(value) && value >= 0 ? value : 0
    updateConfig({
      rows: config.rows.map((row, index) =>
        index === rowIndex
          ? {
              ...row,
              unitPrices: {
                ...row.unitPrices,
                [field]:
                  safeValue / taskCharacterPriceScale(field, schema[field]),
              },
            }
          : row
      ),
    })
  }

  const updateFreeQuantity = (
    rowIndex: number,
    field: string,
    value: string
  ) => {
    const numeric = Number(value)
    const safeValue =
      Number.isFinite(numeric) && numeric >= 0 ? Math.floor(numeric) : 0
    updateConfig({
      rows: config.rows.map((row, index) =>
        index === rowIndex
          ? {
              ...row,
              freeQuantities: { ...row.freeQuantities, [field]: safeValue },
            }
          : row
      ),
    })
  }

  const updateConstant = (rowIndex: number, value: number) => {
    const safeValue = Number.isFinite(value) && value >= 0 ? value : 0
    updateConfig({
      rows: config.rows.map((row, index) =>
        index === rowIndex ? { ...row, constant: safeValue } : row
      ),
    })
  }

  if (schema.geometry_tokens?.unit === 'token' && schema.texture_tokens?.unit === 'token' &&
      numberFields.length === 2 && config.rows.length === 1 && config.rows[0].constant === 0) {
    const { meta } = getCurrencyDisplay()
    const rate = meta.kind === 'tokens' ? 1 : meta.exchangeRate
    const symbol = meta.kind === 'tokens' ? '$' : meta.symbol
    const row = config.rows[0]
    return (
      <Field className='rounded-lg border p-4'>
        <FieldLabel>{t('Price per 1K tokens')} ({symbol})</FieldLabel>
        <div className='grid grid-cols-2 gap-3'>
          {numberFields.map(([field, definition]) => (
            <label key={field} className='space-y-2 text-sm'>
              <span>{taskPriceLabel(definition.description, field, i18n.language)}</span>
              <DraftNumberInput
                type='text'
                inputMode='decimal'
                aria-label={field}
                value={Number(((row.unitPrices[field] || 0) * rate / 1000).toPrecision(12))}
                onValueChange={(amount) => updatePrice(0, field, amount * 1000 / rate)}
              />
            </label>
          ))}
        </div>
        {inheritedExpression !== undefined && expression && (
          <Button type='button' variant='ghost' size='sm' onClick={() => onExpressionChange('')}>{t('Reset')}</Button>
        )}
      </Field>
    )
  }

  return (
    <Field className='rounded-lg border p-4'>
      <FieldLabel>{t('Task pricing')}</FieldLabel>
      <FieldDescription>
        {t(
          'Configure task prices by usage fields such as duration, count, or resolution. The generated expression is used for billing.'
        )}
      </FieldDescription>
      <Alert className='mt-3'>
        <AlertDescription className='text-xs leading-5'>
          {t(
            'Prices are charged per usage unit. Token usage fields are priced per 1M tokens.'
          )}
        </AlertDescription>
      </Alert>
      {numberFields.some(([field, definition]) =>
        isTaskCharacterField(field, definition)
      ) && (
        <FieldDescription className='mt-2'>
          {t(
            'Speech prices are per 10K characters. Enter 3.5 for 3.5 per 10K characters. Free quantity is counted in individual characters.'
          )}
        </FieldDescription>
      )}
      <div className='mt-4 overflow-x-auto rounded-md border'>
        <table className='w-full min-w-[620px] text-sm'>
          <thead className='bg-muted/40'>
            <tr className='border-b'>
              <th className='px-3 py-2 text-left font-medium'>
                {t('Task condition')}
              </th>
              <th className='px-3 py-2 text-right font-medium'>
                {t('Fixed price')}
              </th>
              {numberFields.map(([field, definition]) => (
                <Fragment key={field}>
                  <th key={field} className='px-3 py-2 text-right font-medium'>
                    {taskPriceLabel(
                      definition.description,
                      field,
                      i18n.language
                    )}
                    <span className='text-muted-foreground ml-1 text-xs font-normal'>
                      /
                      {isTaskCharacterField(field, definition)
                        ? taskPriceLabel(
                            TASK_CHARACTER_PRICE_UNIT,
                            field,
                            i18n.language
                          )
                        : taskUsageUnitLabel(
                            definition,
                            i18n.language,
                            definition.unit || t('unit')
                          )}
                    </span>
                  </th>
                  {definition.unit === 'count' && (
                    <th
                      key={`${field}-free`}
                      className='px-3 py-2 text-right font-medium'
                    >
                      {t('Free quantity')}
                    </th>
                  )}
                </Fragment>
              ))}
            </tr>
          </thead>
          <tbody>
            {config.rows.map((row, index) => (
              <tr
                key={JSON.stringify(row.combination)}
                className='border-b last:border-b-0'
              >
                <td className='px-3 py-2 font-medium'>
                  {Object.entries(row.combination)
                    .map(([field, value]) =>
                      schema[field]?.type === 'boolean'
                        ? `${taskPriceLabel(schema[field].description, field, i18n.language)} · ${value === 'true' ? t('Yes') : t('No')}`
                        : taskEnumLabel(schema[field], value, i18n.language)
                    )
                    .join(' · ') || taskMatrixRowLabel(row.combination)}
                </td>
                <td className='px-3 py-2'>
                  <DraftNumberInput
                    type='text'
                    inputMode='decimal'
                    className='h-8 min-w-24 text-right font-mono'
                    value={row.constant || 0}
                    onValueChange={(value) => updateConstant(index, value)}
                    aria-label={`${t('Fixed price')} ${taskMatrixRowLabel(row.combination)}`}
                  />
                </td>
                {numberFields.map(([field]) => (
                  <Fragment key={field}>
                    <td key={field} className='px-3 py-2'>
                      <DraftNumberInput
                        type='text'
                        inputMode='decimal'
                        className='h-8 min-w-24 text-right font-mono'
                        value={
                          (row.unitPrices[field] || 0) *
                          taskCharacterPriceScale(field, schema[field])
                        }
                        onValueChange={(value) =>
                          updatePrice(index, field, value)
                        }
                        aria-label={`${field} ${taskMatrixRowLabel(row.combination)}`}
                      />
                    </td>
                    {schema[field].unit === 'count' && (
                      <td key={`${field}-free`} className='px-3 py-2'>
                        <Input
                          inputMode='numeric'
                          min={0}
                          step={1}
                          className='h-8 min-w-20 text-right font-mono'
                          value={String(row.freeQuantities[field] || 0)}
                          onChange={(event) =>
                            updateFreeQuantity(index, field, event.target.value)
                          }
                          aria-label={`${t('Free quantity')} ${field} ${taskMatrixRowLabel(row.combination)}`}
                        />
                      </td>
                    )}
                  </Fragment>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {enumFields.length === 0 && (
        <p className='text-muted-foreground mt-2 text-xs'>
          {t(
            'This model has no enum conditions, so one base pricing row is shown.'
          )}
        </p>
      )}
      <div className='mt-3 flex items-center justify-between gap-3'>
        <code className='bg-muted min-w-0 flex-1 truncate rounded px-2 py-1 text-xs'>
          {effectiveExpression ||
            t('Expression will be generated after entering prices')}
        </code>
        <Button
          type='button'
          variant='ghost'
          size='sm'
          onClick={() => {
            if (!schema) return
            if (inheritedExpression !== undefined) onExpressionChange('')
            else updateConfig(empty)
          }}
        >
          {t('Reset')}
        </Button>
      </div>
    </Field>
  )
}
