import { Plus, Trash2 } from 'lucide-react'
import { useMemo } from 'react'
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

import {
  parsePurchaseTime,
  purchaseTime,
  purchaseTimeline,
} from '../../lib/channel-cost'
import type { ChannelFormValues } from '../../lib/channel-form'

function multiplier(rate: number, discount: number) {
  const product = rate * discount
  return Number.isFinite(product) ? `${Number(product.toFixed(8))}×` : '—'
}

export function ChannelCostEditor(props: {
  form: UseFormReturn<ChannelFormValues>
  models: string[]
  isEditing: boolean
  saved?: string | null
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
  const versions = useMemo(() => purchaseTimeline(props.saved), [props.saved])
  const now = Date.now() / 1000
  const current = versions.find((v) => v.effective_at <= now)
  const effective = cost?.effective_at
  const firstPrice = versions.length <= 1 && !current?.enabled
  const setTime = (time?: number) =>
    form.setValue('cost_config.effective_at', time, {
      shouldDirty: true,
      shouldValidate: true,
    })
  const tomorrow = purchaseTime(now + 86400).slice(0, 10)
  function periodStatus(at: number) {
    if (at === current?.effective_at) return t('In effect')
    return at > now ? t('Scheduled price') : t('Past price')
  }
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
      {props.isEditing && (cost?.enabled || !firstPrice) && (
        <Field data-invalid={!!errors?.effective_at}>
          <FieldLabel htmlFor='purchase-start'>
            {t('Effective time (UTC+8)')}
          </FieldLabel>
          <div className='flex flex-wrap gap-2'>
            <Button
              type='button'
              size='sm'
              variant={effective === undefined ? 'default' : 'outline'}
              onClick={() => setTime()}
            >
              {firstPrice ? t('Include retained history') : t('On save')}
            </Button>
            <Button
              type='button'
              size='sm'
              variant='outline'
              onClick={() => setTime(parsePurchaseTime(`${tomorrow}T00:00`))}
            >
              {t('Tomorrow at midnight')}
            </Button>
            <Input
              id='purchase-start'
              type='datetime-local'
              step='1'
              className='min-w-48 flex-1'
              min='2000-01-01T00:00'
              aria-invalid={!!errors?.effective_at}
              value={
                effective && Number.isFinite(effective)
                  ? purchaseTime(effective)
                  : ''
              }
              onChange={(event) => {
                const value = event.target.value
                const time = parsePurchaseTime(value)
                const existing = versions.some((v) => v.effective_at === time)
                setTime(
                  time < now && !existing
                    ? parsePurchaseTime(`${value.slice(0, 10)}T00:00`)
                    : time
                )
              }}
            />
          </div>
          <FieldDescription>
            {t(
              'Prices apply until the next change. Backdate to 00:00 to recalculate historical estimates.'
            )}
          </FieldDescription>
          {errors?.effective_at && (
            <p role='alert' className='text-destructive text-sm'>
              {t('Choose a valid start time or use the default.')}
            </p>
          )}
        </Field>
      )}
      {props.isEditing && !firstPrice && (
        <details className='text-sm'>
          <summary className='cursor-pointer font-medium'>
            {t('Purchase price history')}
          </summary>
          {versions.map((v) => (
            <div key={v.effective_at} className='mt-3 space-y-1 border-t pt-3'>
              <div className='flex flex-wrap items-center justify-between gap-2'>
                <span className='tabular-nums'>
                  {v.effective_at
                    ? purchaseTime(v.effective_at).replace('T', ' ')
                    : t('Initial price')}
                  {' · '}
                  {periodStatus(v.effective_at)}
                </span>
                <Button
                  type='button'
                  variant='outline'
                  size='sm'
                  onClick={() =>
                    form.setValue(
                      'cost_config',
                      {
                        ...v,
                        effective_at: v.effective_at || undefined,
                      },
                      { shouldDirty: true, shouldValidate: true }
                    )
                  }
                >
                  {v.effective_at ? t('Edit this period') : t('Copy price')}
                </Button>
              </div>
              {v.enabled ? (
                <div className='text-muted-foreground space-y-1 break-all tabular-nums'>
                  <p>
                    {v.rate} × {v.discount} = {multiplier(v.rate, v.discount)}
                  </p>
                  {v.rules.map((rule) => (
                    <p key={rule.model}>
                      {rule.model} ·{' '}
                      {options.find(([unit]) => unit === rule.unit)?.[1]}{' '}
                      {rule.price}
                      {rule.unit === 'tokens' && (
                        <>
                          {' '}
                          · {t('Output')} {rule.output} · {t('Cache Read')}{' '}
                          {rule.read} · {t('Cache Write')} {rule.write}
                        </>
                      )}
                    </p>
                  ))}
                </div>
              ) : (
                <p className='text-muted-foreground'>{t('Unpriced costs')}</p>
              )}
            </div>
          ))}
        </details>
      )}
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
          {(errors?.rate || errors?.discount || errors?.rules) && (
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
