import { Plus, Trash2 } from 'lucide-react'
import { useFieldArray, useWatch, type UseFormReturn } from 'react-hook-form'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import {
  Field,
  FieldGroup,
  FieldLabel,
  FieldDescription,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { Switch } from '@/components/ui/switch'
import { getCurrencyLabel } from '@/lib/currency'

import type { ChannelFormValues } from '../../lib/channel-form'

function multiplier(rate: number, discount: number) {
  const product = rate * discount
  return Number.isFinite(product) ? `${Number(product.toFixed(8))}×` : '—'
}

export function ChannelCostEditor(props: {
  form: UseFormReturn<ChannelFormValues>
  models: string[]
}) {
  const { t } = useTranslation()
  const form = props.form
  const { fields, append, remove } = useFieldArray({
    control: form.control,
    name: 'cost_config.rules',
  })
  const cost = useWatch({ control: form.control, name: 'cost_config' })
  const errors = form.formState.errors.cost_config
  const currency = getCurrencyLabel()
  const options = [
    ['ratio', t('Model multiplier')],
    ['request', t('Per request')],
    ['second', t('Per second')],
    ['credits', t('Per credit')],
    ['tokens', t('Per 1M tokens')],
  ]
  return (
    <FieldGroup className='rounded-xl border p-4'>
      <Field orientation='horizontal'>
        <FieldLabel htmlFor='cost-enabled'>{t('Purchase costs')}</FieldLabel>
        <Switch
          id='cost-enabled'
          checked={!!cost?.enabled}
          onCheckedChange={(enabled) =>
            form.setValue('cost_config.enabled', enabled, { shouldDirty: true })
          }
        />
      </Field>
      {cost?.enabled && (
        <>
          <FieldGroup className='grid grid-cols-2 gap-3'>
            <Field data-invalid={!!errors?.rate}>
              <FieldLabel htmlFor='purchase-rate'>
                {t('Cost group multiplier')}
              </FieldLabel>
              <Input
                id='purchase-rate'
                type='number'
                min='0'
                step='any'
                aria-invalid={!!errors?.rate}
                {...form.register('cost_config.rate', { valueAsNumber: true })}
              />
            </Field>
            <Field data-invalid={!!errors?.discount}>
              <FieldLabel htmlFor='purchase-discount'>
                {t('Default model multiplier')}
              </FieldLabel>
              <Input
                id='purchase-discount'
                type='number'
                min='0'
                step='any'
                aria-invalid={!!errors?.discount}
                {...form.register('cost_config.discount', {
                  valueAsNumber: true,
                })}
              />
            </Field>
          </FieldGroup>
          <FieldDescription>
            {t('Set exchange rate to 1 for same-currency purchases.')}{' '}
            {t('Default purchase multiplier')}{' '}
            <strong>{multiplier(cost.rate, cost.discount)}</strong> ·{' '}
            {t(
              'Model rules replace the default. Direct prices include conversion and discounts.'
            )}{' '}
            ({currency})
          </FieldDescription>
          <datalist id='purchase-models'>
            {props.models.map((model) => (
              <option key={model} value={model} />
            ))}
          </datalist>
          {fields.map((field, i) => {
            const path = `cost_config.rules.${i}` as const
            const rule = cost.rules[i]
            if (!rule) return null
            const inputs =
              rule.unit === 'tokens'
                ? ([
                    ['price', t('Input')],
                    ['output', t('Output')],
                    ['read', t('Cache Read')],
                    ['write', t('Cache Write')],
                  ] as const)
                : ([
                    [
                      'price',
                      rule.unit === 'ratio'
                        ? t('Model multiplier')
                        : t('Unit price'),
                    ],
                  ] as const)
            return (
              <FieldGroup className='gap-3 border-t pt-4' key={field.id}>
                <div className='flex flex-wrap items-center gap-2'>
                  <Input
                    className='min-w-32 flex-1'
                    aria-label={t('Model ID')}
                    placeholder={t('Model ID')}
                    list='purchase-models'
                    {...form.register(`${path}.model`)}
                  />
                  <NativeSelect
                    aria-label={t('Pricing unit')}
                    value={rule.unit}
                    onChange={(e) =>
                      form.setValue(
                        `${path}.unit`,
                        e.target.value as typeof rule.unit,
                        { shouldDirty: true }
                      )
                    }
                  >
                    {options.map(([value, label]) => (
                      <NativeSelectOption key={value} value={value}>
                        {label}
                      </NativeSelectOption>
                    ))}
                  </NativeSelect>
                  <Button
                    type='button'
                    variant='ghost'
                    size='icon-sm'
                    aria-label={t('Remove')}
                    onClick={() => remove(i)}
                  >
                    <Trash2 />
                  </Button>
                </div>
                <FieldGroup className='grid grid-cols-2 gap-3 sm:grid-cols-4'>
                  {inputs.map(([key, name]) => (
                    <Field key={key}>
                      <FieldLabel htmlFor={field.id + key}>{name}</FieldLabel>
                      <Input
                        id={field.id + key}
                        type='number'
                        min='0'
                        step='any'
                        {...form.register(`${path}.${key}`, {
                          valueAsNumber: true,
                        })}
                      />
                    </Field>
                  ))}
                  {rule.unit === 'ratio' && (
                    <span className='self-end pb-2 text-sm tabular-nums'>
                      {multiplier(cost.rate, rule.price)}
                    </span>
                  )}
                </FieldGroup>
              </FieldGroup>
            )
          })}
          {errors && (
            <p role='alert' className='text-destructive text-sm'>
              {t('Check prices, positive exchange rate and unique model IDs.')}
            </p>
          )}
          <Button
            type='button'
            variant='outline'
            className='self-start'
            onClick={() =>
              append({ model: '', unit: 'ratio', price: cost.discount })
            }
          >
            <Plus data-icon='inline-start' />
            {t('Add model rule')}
          </Button>
        </>
      )}
    </FieldGroup>
  )
}
