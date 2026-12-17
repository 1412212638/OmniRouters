import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { StaticDataTable } from '@/components/data-table'
import { Badge } from '@/components/ui/badge'
import { formatBillingCurrencyFromUSD } from '@/lib/currency'

import { splitBillingExprAndRequestRules } from '../lib/billing-expr'
import {
  isTaskCharacterField,
  taskCharacterPriceScale,
  TASK_CHARACTER_PRICE_UNIT,
} from '../lib/task-character-pricing'
import { getTaskPricingDisplayTiers } from '../lib/task-matrix-display'
import { getSeed3DPrices } from '../lib/seed3d-pricing'
import {
  taskPriceLabel,
  taskPricingConditions,
  taskUsageUnitLabel,
} from '../lib/task-price-display'
import type { BillingUsageSchema, PricingModel } from '../types'

type TaskPricingSectionProps = {
  discountRatio?: number
  model: PricingModel
  priceRate: number
  usdExchangeRate: number
  groupRatio?: number
  title?: string
}

function formatTaskPrice(
  value: number,
  props: Pick<TaskPricingSectionProps, 'priceRate' | 'usdExchangeRate'>,
  unit?: string
) {
  const usd = value
  const display = (usd * props.priceRate) / props.usdExchangeRate
  return formatBillingCurrencyFromUSD(display, {
    digitsLarge: unit === 'second' ? 6 : 4,
    digitsSmall: 6,
    abbreviate: false,
  })
}

function TaskUsageHeader({
  schema,
  field,
}: {
  schema: BillingUsageSchema
  field: string
}) {
  const { t, i18n } = useTranslation()
  const definition = schema[field]
  if (isTaskCharacterField(field, definition)) return t('Output')
  return taskPriceLabel(definition?.description, field, i18n.language)
}

export function TaskPricingSection(props: TaskPricingSectionProps) {
  const { t, i18n } = useTranslation()
  const schema = props.model.billing_usage_schema
  const expression = props.model.billing_expr
  const tiers = useMemo(() => {
    if (!schema || !expression) return []
    const { billingExpr } = splitBillingExprAndRequestRules(expression)
    return getTaskPricingDisplayTiers(billingExpr, schema, props.model.billing_usage_examples).filter((tier) => {
      // Conditions describe a possible tier, but an unpriced tier should not
      // appear as a row full of dashes in the public pricing table.
      return (
        (schema.credits?.pricingDisplay === 'per_video_second' && Object.keys(tier.unitPrices).length > 0) ||
        tier.constant > 0 ||
        Object.values(tier.unitPrices).some((price) => Number(price) > 0) ||
        Object.values(tier.freeQuantities || {}).some(
          (quantity) => Number(quantity) > 0
        )
      )
    })
  }, [expression, schema, props.model.billing_usage_examples])
  const numberFields = useMemo(() => {
    return Object.entries(schema || {}).filter(
      ([field, definition]) =>
        definition.type === 'number' &&
        definition.unit &&
        tiers.some(
          (tier) =>
            (schema?.credits?.pricingDisplay === 'per_video_second' && Object.hasOwn(tier.unitPrices, field)) ||
            Number(tier.unitPrices[field]) > 0 ||
            Number(tier.freeQuantities?.[field]) > 0
        )
    )
  }, [schema, tiers])

  const prices = getSeed3DPrices(props.model)
  if (prices) {
    const format = (price: number) =>
      formatTaskPrice(price * (props.groupRatio ?? 1), props)
    const rows = [...prices.geometry, { label: t('Mesh texturing'), price: 0 }]
    return (
      <section className='space-y-3'>
        <h3 className='text-sm font-semibold'>{t('Estimated cost per 3D model')}</h3>
        <StaticDataTable
          className='rounded-lg border'
          tableClassName='text-xs'
          data={rows}
          getRowKey={(row) => row.label}
          columns={[
            { id: 'geometry', header: t('Geometry quality'), cell: (row) => row.label },
            { id: 'mesh', header: t('Mesh only'), cell: (row) => prices.geometry.includes(row) ? format(row.price) : '—' },
            ...prices.textures.map((texture) => ({
              id: texture.label,
              header: texture.label.toUpperCase(),
              cell: (row: (typeof rows)[number]) => format(row.price + texture.price),
            })),
          ]}
        />
        <p className='text-muted-foreground text-xs'>{t('Final charges use actual geometry and texture tokens.')}</p>
      </section>
    )
  }
  if (
    !schema ||
    !expression ||
    tiers.length === 0 ||
    numberFields.length === 0
  ) {
    return null
  }

  const showFixedPrice = tiers.some((tier) => tier.constant > 0)
  const combinedVideoSecondsField = Object.entries(schema || {}).find(
    ([, definition]) =>
      definition.pricingDisplay === 'input_output_video_seconds'
  )?.[0]
  const ratio = props.groupRatio ?? 1
  const discountedPriceClassName = (props.discountRatio ?? ratio) < 1 ? 'text-success' : undefined
  const title = props.title || t('Task pricing')
  let description = t('Prices are charged according to the task usage fields shown below.')
  if (schema.credits?.pricingDisplay === 'per_video_second') {
    description = t('Video prices are estimates based on output duration. Final charges follow actual generation usage.')
  } else if (combinedVideoSecondsField) {
    description = t('With a reference video, its duration and the generated video duration are billed together.')
  }
  return (
    <section className='space-y-3'>
      <div className='flex items-center justify-between gap-3'>
        <h3 className='text-foreground text-sm font-semibold'>{title}</h3>
        <Badge variant='secondary'>{t('Usage based')}</Badge>
      </div>
      <p className='text-muted-foreground text-xs leading-5'>
        {description}
      </p>
      <StaticDataTable
        className='rounded-lg border'
        tableClassName='text-xs'
        data={tiers}
        getRowKey={(tier, index) => `${tier.label}-${index}`}
        columns={[
          {
            id: 'condition',
            header: t('Task condition'),
            className: 'text-muted-foreground px-3 py-2',
            cellClassName: 'max-w-[220px] whitespace-normal px-3 py-2',
            cell: (tier) =>
              taskPricingConditions(
                tier.conditions,
                schema,
                i18n.language,
                t
              ) || t('Default'),
          },
          ...(showFixedPrice
            ? [
                {
                  id: 'constant',
                  header: t('Fixed price'),
                  className: 'text-muted-foreground px-3 py-2 text-right',
                  cellClassName: 'px-3 py-2 text-right font-mono',
                  cell: (tier: (typeof tiers)[number]) => (
                    <span className={discountedPriceClassName}>
                      {tier.constant > 0
                        ? formatTaskPrice(tier.constant * ratio, props)
                        : '-'}
                    </span>
                  ),
                },
              ]
            : []),
          ...numberFields.flatMap(([field, definition]) => {
            const headers =
              field === combinedVideoSecondsField
                ? [
                    {
                      id: `${field}-input`,
                      label: t('Reference video input'),
                    },
                    {
                      id: `${field}-output`,
                      label: t('Generated video output'),
                    },
                  ]
                : [
                    {
                      id: field,
                      label: <TaskUsageHeader schema={schema} field={field} />,
                    },
                  ]
            return headers.map(({ id, label }) => ({
              id,
              header: label,
              className: 'text-muted-foreground px-3 py-2 text-right',
              cellClassName: 'px-3 py-2 text-right font-mono',
              cell: (tier: (typeof tiers)[number]) => {
                const value = Number(tier.unitPrices[field] || 0)
                const freeQuantity =
                  definition.unit === 'count'
                    ? Math.max(Number(tier.freeQuantities?.[field] || 0), 0)
                    : 0
                let unitLabel = t('credit')
                if (definition.unit === 'token') unitLabel = t('1M tokens')
                else if (definition.unit === 'second') unitLabel = t('seconds')
                else if (definition.unit === 'count') {
                  unitLabel = taskUsageUnitLabel(
                    definition,
                    i18n.language,
                    t('Count')
                  )
                }
                const priceUnit = isTaskCharacterField(field, definition)
                  ? taskPriceLabel(
                      TASK_CHARACTER_PRICE_UNIT,
                      field,
                      i18n.language
                    )
                  : unitLabel
                const displayValue =
                  value * taskCharacterPriceScale(field, definition)
                if (freeQuantity > 0 && value > 0) {
                  return (
                    <span className={discountedPriceClassName}>
                      {`${t('First')} ${freeQuantity} ${unitLabel} ${t('free')}; ${t('then')} ${formatTaskPrice(displayValue * ratio, props)} / ${priceUnit}`}
                    </span>
                  )
                }
                if (freeQuantity > 0) {
                  return (
                    <span className={discountedPriceClassName}>
                      {t('Free')}
                    </span>
                  )
                }
                return (
                  <span className={discountedPriceClassName}>
                    {value > 0 || (schema.credits?.pricingDisplay === 'per_video_second' && Object.hasOwn(tier.unitPrices, field))
                      ? `${formatTaskPrice(displayValue * ratio, props, definition.unit)} / ${priceUnit}`
                      : '-'}
                  </span>
                )
              },
            }))
          }),
        ]}
      />
    </section>
  )
}
