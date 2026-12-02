import { zodResolver } from '@hookform/resolvers/zod'
import { useQuery } from '@tanstack/react-query'
import { AlertTriangle, Plus, Save, Trash2 } from 'lucide-react'
import {
  forwardRef,
  useCallback,
  useEffect,
  useImperativeHandle,
  useMemo,
  useState,
} from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { sideDrawerContentClassName } from '@/components/drawer-layout'
import { Alert, AlertDescription } from '@/components/ui/alert'
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import {
  Field,
  FieldContent,
  FieldDescription,
  FieldGroup,
  FieldLabel,
  FieldTitle,
} from '@/components/ui/field'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
} from '@/components/ui/input-group'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Switch } from '@/components/ui/switch'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import { getTaskPluginOptions } from '@/features/channels/api'
import { combineBillingExpr, splitBillingExprAndRequestRules } from '@/features/pricing/lib/billing-expr'
import { getTaskPluginUsageSchema } from '@/features/pricing/lib/task-plugin-usage'
import type { BillingUsageSchema } from '@/features/pricing/types'
import { cn } from '@/lib/utils'

import { previewModelPricingConversion } from '../api'
import {
  EMPTY_LANE_ENABLED,
  EMPTY_LANE_PRICES,
  EMPTY_SORA_TIERS,
  buildPreviewRows,
  createInitialLaneState,
  createModelPricingSchema,
  hasValue,
  laneConfigs,
  numericDraftRegex,
  ratioFieldByLane,
  toNumberOrNull,
  type LaneKey,
  type ModelPricingFormValues,
  type ModelRatioData,
  type PricingMode,
} from './model-pricing-core'
import { PriceInput, PriceLane } from './model-pricing-inputs'
import { formatPricingNumber } from './pricing-format'
import { TaskUsagePricingEditor } from './task-usage-pricing-editor'
import { TieredPricingEditor } from './tiered-pricing-editor'
import {
  cloneSoraResolutionTiers,
  serializeSoraPerRequestPricing,
  type SoraResolutionTierDraft,
} from './utils'

export type { ModelRatioData } from './model-pricing-core'

type ModelPricingSheetProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
  editData?: ModelRatioData | null
  onSave?: () => void | Promise<void>
  isSaving?: boolean
}

type ModelPricingEditorPanelProps = Omit<
  ModelPricingSheetProps,
  'open' | 'onOpenChange'
> & {
  className?: string
}

export type ModelPricingEditorPanelHandle = {
  commitDraft: () => Promise<ModelRatioData | null>
}

export const ModelPricingSheet = forwardRef<
  ModelPricingEditorPanelHandle,
  ModelPricingSheetProps
>(function ModelPricingSheet(
  { open, onOpenChange, editData, onSave, isSaving },
  ref
) {
  const { t } = useTranslation()
  const title = editData ? t('Edit model pricing') : t('Add model pricing')
  const description = editData?.name || t('New model')

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent
        side='right'
        className={sideDrawerContentClassName('sm:max-w-2xl')}
      >
        <SheetHeader className='sr-only'>
          <SheetTitle>{title}</SheetTitle>
          <SheetDescription>{description}</SheetDescription>
        </SheetHeader>
        <ModelPricingEditorPanel
          ref={ref}
          editData={editData}
          onSave={onSave}
          isSaving={isSaving}
          className='h-full rounded-none border-0'
        />
      </SheetContent>
    </Sheet>
  )
})

export const ModelPricingEditorPanel = forwardRef<
  ModelPricingEditorPanelHandle,
  ModelPricingEditorPanelProps
>(function ModelPricingEditorPanel(
  { editData, className, onSave, isSaving },
  ref
) {
  const { t } = useTranslation()
  const [pricingMode, setPricingMode] = useState<PricingMode>('per-token')
  const [pricingScope, setPricingScope] = useState<'ordinary' | 'plugin'>(
    'ordinary'
  )
  const [promptPrice, setPromptPrice] = useState('')
  const [lanePrices, setLanePrices] = useState<Record<LaneKey, string>>({
    ...EMPTY_LANE_PRICES,
  })
  const [laneEnabled, setLaneEnabled] = useState<Record<LaneKey, boolean>>({
    ...EMPTY_LANE_ENABLED,
  })
  const [soraPerRequestPricingEnabled, setSoraPerRequestPricingEnabled] =
    useState(false)
  const [soraResolutionTiers, setSoraResolutionTiers] = useState<
    (SoraResolutionTierDraft & { id: string })[]
  >([])
  const [soraAudioGenerationSurcharge, setSoraAudioGenerationSurcharge] =
    useState('')
  const [billingExpr, setBillingExpr] = useState('')
  const [requestRuleExpr, setRequestRuleExpr] = useState('')
  const [pluginBillingExpressions, setPluginBillingExpressions] = useState<
    Record<string, string>
  >({})
  const [editorReloadToken, setEditorReloadToken] = useState(0)
  const [isPreviewingConversion, setIsPreviewingConversion] = useState(false)
  const [conversionPreview, setConversionPreview] = useState<{
    billingExpr: string
    requestRuleExpr: string
  } | null>(null)
  const isEditMode = !!editData

  const taskPluginOptionsQuery = useQuery({
    queryKey: ['task-plugin-options'],
    queryFn: getTaskPluginOptions,
    staleTime: 60_000,
  })

  const form = useForm<ModelPricingFormValues>({
    resolver: zodResolver(createModelPricingSchema(t)),
    defaultValues: {
      name: '',
      price: '',
      ratio: '',
      cacheRatio: '',
      createCacheRatio: '',
      completionRatio: '',
      imageRatio: '',
      audioRatio: '',
      audioCompletionRatio: '',
    },
  })

  useEffect(() => {
    const nextLaneState = createInitialLaneState(editData)

    if (editData) {
      form.reset({
        name: editData.name,
        price: editData.price || '',
        ratio: editData.ratio || '',
        cacheRatio: editData.cacheRatio || '',
        createCacheRatio: editData.createCacheRatio || '',
        completionRatio: editData.completionRatio || '',
        imageRatio: editData.imageRatio || '',
        audioRatio: editData.audioRatio || '',
        audioCompletionRatio: editData.audioCompletionRatio || '',
      })
      let nextPricingMode: PricingMode = 'per-token'
      if (editData.billingMode === 'tiered_expr') {
        nextPricingMode = 'tiered_expr'
      } else if (editData.price || editData.soraPerRequestPricingEnabled) {
        nextPricingMode = 'per-request'
      }
      setPricingMode(nextPricingMode)
      setPricingScope('ordinary')
      setSoraPerRequestPricingEnabled(
        Boolean(editData.soraPerRequestPricingEnabled)
      )
      setSoraResolutionTiers(
        cloneSoraResolutionTiers(editData.soraResolutionTiers).map((tier) => ({
          ...tier,
          id: crypto.randomUUID(),
        }))
      )
      setSoraAudioGenerationSurcharge(
        editData.soraAudioGenerationSurcharge || ''
      )
      setBillingExpr(editData.billingExpr || '')
      setRequestRuleExpr(editData.requestRuleExpr || '')
      setPluginBillingExpressions({
        ...(editData.pluginBillingExpressions || {}),
      })
    } else {
      form.reset({
        name: '',
        price: '',
        ratio: '',
        cacheRatio: '',
        createCacheRatio: '',
        completionRatio: '',
        imageRatio: '',
        audioRatio: '',
        audioCompletionRatio: '',
      })
      setPricingMode('per-token')
      setPricingScope('ordinary')
      setSoraPerRequestPricingEnabled(false)
      setSoraResolutionTiers([])
      setSoraAudioGenerationSurcharge('')
      setBillingExpr('')
      setRequestRuleExpr('')
      setPluginBillingExpressions({})
    }

    setPromptPrice(nextLaneState.promptPrice)
    setLanePrices(nextLaneState.prices)
    setLaneEnabled(nextLaneState.enabled)
    setEditorReloadToken((token) => token + 1)
  }, [editData, form])

  const watchedModelName = form.watch('name').trim()
  const pluginRows = useMemo(() => {
    const rows = new Map<
      string,
      {
        key: string
        name: string
        usageSchema?: BillingUsageSchema
        stale?: boolean
      }
    >()

    for (const plugin of taskPluginOptionsQuery.data || []) {
      if (
        !plugin.models.some(
          (model) => model.toLowerCase() === watchedModelName.toLowerCase()
        )
      ) {
        continue
      }
      rows.set(plugin.key, {
        key: plugin.key,
        name: plugin.name,
        usageSchema: getTaskPluginUsageSchema(plugin, watchedModelName),
      })
    }

    for (const pluginKey of Object.keys(pluginBillingExpressions)) {
      if (!rows.has(pluginKey)) {
        rows.set(pluginKey, {
          key: pluginKey,
          name: pluginKey,
          stale: true,
        })
      }
    }

    return [...rows.values()].sort((left, right) =>
      left.name.localeCompare(right.name)
    )
  }, [pluginBillingExpressions, taskPluginOptionsQuery.data, watchedModelName])

  const hasTaskPluginPricing =
    taskPluginOptionsQuery.isLoading || pluginRows.length > 0

  useEffect(() => {
    if (
      pricingScope === 'plugin' &&
      !taskPluginOptionsQuery.isLoading &&
      pluginRows.length === 0
    ) {
      setPricingScope('ordinary')
    }
  }, [pluginRows.length, pricingScope, taskPluginOptionsQuery.isLoading])

  const setFormValue = (field: keyof ModelPricingFormValues, value: string) => {
    form.setValue(field, value, {
      shouldDirty: true,
      shouldValidate: true,
    })
  }

  const deriveLaneRatio = (
    lane: LaneKey,
    price: string,
    nextPromptPrice = promptPrice,
    nextLanePrices = lanePrices
  ) => {
    const priceNumber = toNumberOrNull(price)
    if (priceNumber === null) return ''

    if (lane === 'audioOutput') {
      const audioInputPrice = toNumberOrNull(nextLanePrices.audioInput)
      if (audioInputPrice === null || audioInputPrice === 0) return ''
      return formatPricingNumber(priceNumber / audioInputPrice)
    }

    const inputPrice = toNumberOrNull(nextPromptPrice)
    if (inputPrice === null || inputPrice === 0) return ''
    return formatPricingNumber(priceNumber / inputPrice)
  }

  const syncLaneRatios = (
    nextPromptPrice = promptPrice,
    nextLanePrices = lanePrices,
    nextLaneEnabled = laneEnabled
  ) => {
    const inputPrice = toNumberOrNull(nextPromptPrice)
    setFormValue(
      'ratio',
      inputPrice !== null ? formatPricingNumber(inputPrice / 2) : ''
    )

    laneConfigs.forEach(({ key }) => {
      const ratioField = ratioFieldByLane[key]
      if (!nextLaneEnabled[key]) {
        setFormValue(ratioField, '')
        return
      }
      setFormValue(
        ratioField,
        deriveLaneRatio(
          key,
          nextLanePrices[key],
          nextPromptPrice,
          nextLanePrices
        )
      )
    })
  }

  const handlePromptPriceChange = (value: string) => {
    if (!numericDraftRegex.test(value)) return
    setPromptPrice(value)
    syncLaneRatios(value, lanePrices, laneEnabled)
  }

  const handleLanePriceChange = (lane: LaneKey, value: string) => {
    if (!numericDraftRegex.test(value)) return
    const nextLanePrices = { ...lanePrices, [lane]: value }
    setLanePrices(nextLanePrices)

    if (laneEnabled[lane]) {
      setFormValue(
        ratioFieldByLane[lane],
        deriveLaneRatio(lane, value, promptPrice, nextLanePrices)
      )
    }

    if (lane === 'audioInput' && laneEnabled.audioOutput) {
      setFormValue(
        'audioCompletionRatio',
        deriveLaneRatio(
          'audioOutput',
          nextLanePrices.audioOutput,
          promptPrice,
          nextLanePrices
        )
      )
    }
  }

  const handleLaneToggle = (lane: LaneKey, checked: boolean) => {
    const nextEnabled = { ...laneEnabled, [lane]: checked }
    let nextPrices = lanePrices

    if (!checked) {
      nextPrices = { ...nextPrices, [lane]: '' }
      setFormValue(ratioFieldByLane[lane], '')
      if (lane === 'audioInput') {
        nextEnabled.audioOutput = false
        nextPrices.audioOutput = ''
        setFormValue('audioCompletionRatio', '')
      }
    }

    setLaneEnabled(nextEnabled)
    setLanePrices(nextPrices)

    if (checked) {
      setFormValue(
        ratioFieldByLane[lane],
        deriveLaneRatio(lane, nextPrices[lane], promptPrice, nextPrices)
      )
    }
  }

  const handleModeChange = (value: string) => {
    const nextMode = value as PricingMode
    setPricingMode(nextMode)
    if (nextMode === 'tiered_expr' && !billingExpr) {
      setBillingExpr('tier("base", p * 0 + c * 0)')
    }
  }

  const handleSoraToggle = (checked: boolean) => {
    setSoraPerRequestPricingEnabled(checked)
    if (checked && soraResolutionTiers.length === 0) {
      setSoraResolutionTiers(
        EMPTY_SORA_TIERS.map((tier) => ({ ...tier, id: crypto.randomUUID() }))
      )
    }
  }

  const handleSoraTierChange = (
    index: number,
    field: keyof SoraResolutionTierDraft,
    value: string
  ) => {
    if (field === 'multiplier' && !numericDraftRegex.test(value)) {
      return
    }
    setSoraResolutionTiers((current) =>
      current.map((tier, tierIndex) =>
        tierIndex === index ? { ...tier, [field]: value } : tier
      )
    )
  }

  const handleAddSoraTier = () => {
    setSoraResolutionTiers((current) => [
      ...current,
      { value: '', multiplier: '', id: crypto.randomUUID() },
    ])
  }

  const handleRemoveSoraTier = (index: number) => {
    setSoraResolutionTiers((current) =>
      current.filter((_, tierIndex) => tierIndex !== index)
    )
  }

  const handleSoraAudioGenerationSurchargeChange = (value: string) => {
    if (!numericDraftRegex.test(value)) {
      return
    }
    setSoraAudioGenerationSurcharge(value)
  }

  const watchedValues = form.watch()
  const previewRows = useMemo(
    () =>
      buildPreviewRows(
        watchedValues,
        pricingMode,
        billingExpr,
        requestRuleExpr,
        promptPrice,
        lanePrices,
        laneEnabled,
        soraPerRequestPricingEnabled,
        soraResolutionTiers,
        soraAudioGenerationSurcharge,
        t
      ),
    [
      billingExpr,
      laneEnabled,
      lanePrices,
      pricingMode,
      promptPrice,
      requestRuleExpr,
      soraAudioGenerationSurcharge,
      soraPerRequestPricingEnabled,
      soraResolutionTiers,
      t,
      watchedValues,
    ]
  )

  const warnings = useMemo(() => {
    const nextWarnings: string[] = []
    const hasConflict =
      !!editData?.price &&
      [
        editData.ratio,
        editData.completionRatio,
        editData.cacheRatio,
        editData.createCacheRatio,
        editData.imageRatio,
        editData.audioRatio,
        editData.audioCompletionRatio,
      ].some(hasValue)

    if (hasConflict) {
      nextWarnings.push(
        t(
          'This model has both fixed-price and token-price settings. Saving the current mode will rewrite the conflicting fields.'
        )
      )
    }

    if (
      pricingMode === 'per-token' &&
      toNumberOrNull(promptPrice) === null &&
      laneConfigs.some(
        ({ key }) => laneEnabled[key] && hasValue(lanePrices[key])
      )
    ) {
      nextWarnings.push(
        t('Input price is required before saving dependent prices.')
      )
    }

    if (
      pricingMode === 'per-token' &&
      laneEnabled.audioOutput &&
      !hasValue(lanePrices.audioInput)
    ) {
      nextWarnings.push(t('Audio output price requires an audio input price.'))
    }

    if (pricingMode === 'per-request' && soraPerRequestPricingEnabled) {
      if (!hasValue(watchedValues.price)) {
        nextWarnings.push(
          t('Base price per second is required when Sora pricing is enabled.')
        )
      }
      try {
        serializeSoraPerRequestPricing(
          soraPerRequestPricingEnabled,
          soraResolutionTiers,
          soraAudioGenerationSurcharge
        )
      } catch (error) {
        nextWarnings.push(
          t(
            error instanceof Error
              ? error.message
              : 'Invalid Sora pricing configuration'
          )
        )
      }
    }

    return nextWarnings
  }, [
    editData,
    laneEnabled,
    lanePrices,
    pricingMode,
    promptPrice,
    soraAudioGenerationSurcharge,
    soraPerRequestPricingEnabled,
    soraResolutionTiers,
    t,
    watchedValues.price,
  ])

  const taskUsageSchema = useMemo(() => {
    const row = pluginRows.find(
      (item) => Object.keys(item.usageSchema || {}).length > 0
    )
    return row?.usageSchema
  }, [pluginRows])

  const validatePricingValues = useCallback(() => {
    if (
      pricingMode === 'per-token' &&
      toNumberOrNull(promptPrice) === null &&
      laneConfigs.some(
        ({ key }) => laneEnabled[key] && hasValue(lanePrices[key])
      )
    ) {
      form.setError('ratio', {
        message: t('Input price is required before saving dependent prices.'),
      })
      return false
    }

    if (
      pricingMode === 'per-token' &&
      laneEnabled.audioOutput &&
      !hasValue(lanePrices.audioInput)
    ) {
      form.setError('audioRatio', {
        message: t('Audio output price requires an audio input price.'),
      })
      return false
    }

    if (pricingMode === 'per-request' && soraPerRequestPricingEnabled) {
      const values = form.getValues()
      if (!hasValue(values.price)) {
        form.setError('price', {
          message: t(
            'Base price per second is required when Sora pricing is enabled.'
          ),
        })
        return false
      }

      try {
        serializeSoraPerRequestPricing(
          soraPerRequestPricingEnabled,
          soraResolutionTiers,
          soraAudioGenerationSurcharge
        )
      } catch (error) {
        form.setError('price', {
          message: t(
            error instanceof Error
              ? error.message
              : 'Invalid Sora pricing configuration'
          ),
        })
        return false
      }
    }

    return true
  }, [
    form,
    laneEnabled,
    lanePrices,
    pricingMode,
    promptPrice,
    soraAudioGenerationSurcharge,
    soraPerRequestPricingEnabled,
    soraResolutionTiers,
    t,
  ])

  const buildSubmitData = useCallback(
    (values: ModelPricingFormValues) => {
      const data: ModelRatioData = {
        name: values.name.trim(),
        billingMode: pricingMode,
        price: values.price || '',
        ratio: values.ratio || '',
        cacheRatio: values.cacheRatio || '',
        createCacheRatio: values.createCacheRatio || '',
        completionRatio: values.completionRatio || '',
        imageRatio: values.imageRatio || '',
        audioRatio: values.audioRatio || '',
        audioCompletionRatio: values.audioCompletionRatio || '',
        soraPerRequestPricingEnabled,
        soraResolutionTiers: cloneSoraResolutionTiers(soraResolutionTiers),
        soraAudioGenerationSurcharge,
      }

      if (pricingMode === 'tiered_expr') {
        data.billingExpr = billingExpr
        data.requestRuleExpr = requestRuleExpr
      }

      data.pluginBillingExpressions = Object.fromEntries(
        Object.entries(pluginBillingExpressions)
          .map(([key, expression]) => [key, expression.trim()] as const)
          .filter(([, expression]) => expression !== '')
      )

      return data
    },
    [
      billingExpr,
      pluginBillingExpressions,
      pricingMode,
      requestRuleExpr,
      soraAudioGenerationSurcharge,
      soraPerRequestPricingEnabled,
      soraResolutionTiers,
    ]
  )

  useImperativeHandle(
    ref,
    () => ({
      commitDraft: async () => {
        const isValid = await form.trigger()
        if (!isValid || !validatePricingValues()) return null
        return buildSubmitData(form.getValues())
      },
    }),
    [form, validatePricingValues, buildSubmitData]
  )

  const showActions = Boolean(onSave)
  const previewConversion = useCallback(async () => {
    const name = form.getValues('name').trim()
    if (!name) {
      toast.error(t('Model name is required'))
      return
    }
    setIsPreviewingConversion(true)
    try {
      const values = form.getValues()
      const pricing: Record<string, unknown> = {}
      const fields: Array<[keyof ModelPricingFormValues, string]> = [
        ['price', 'ModelPrice'],
        ['ratio', 'ModelRatio'],
        ['cacheRatio', 'CacheRatio'],
        ['createCacheRatio', 'CreateCacheRatio'],
        ['completionRatio', 'CompletionRatio'],
        ['imageRatio', 'ImageRatio'],
        ['audioRatio', 'AudioRatio'],
        ['audioCompletionRatio', 'AudioCompletionRatio'],
      ]
      for (const [field, key] of fields) {
        const rawValue = values[field]
        if (rawValue === undefined || rawValue === '') continue
        const value = Number(rawValue)
        if (Number.isFinite(value)) pricing[key] = value
      }
      const response = await previewModelPricingConversion(name, pricing)
      if (response.success && response.data?.expression) {
        const split = splitBillingExprAndRequestRules(response.data.expression)
        setConversionPreview(split)
      } else {
        toast.info(
          response.data?.unsupported_reason ||
            response.message ||
            t('Conversion preview unavailable')
        )
      }
    } catch (error) {
      toast.error(
        error instanceof Error ? error.message : t('Conversion preview failed')
      )
    } finally {
      setIsPreviewingConversion(false)
    }
  }, [form, t])

  const applyConversionPreview = useCallback(() => {
    if (!conversionPreview) return
    setBillingExpr(conversionPreview.billingExpr)
    setRequestRuleExpr(conversionPreview.requestRuleExpr)
    setPricingMode('tiered_expr')
    setConversionPreview(null)
    toast.success(t('Conversion preview applied to draft'))
  }, [conversionPreview, t])

  return (
    <div
      className={cn(
        'bg-background flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border',
        className
      )}
    >
      <div className='border-b p-4'>
        <div className='flex flex-wrap items-start justify-between gap-3'>
          <div className='min-w-0'>
            <h3 className='truncate text-base font-medium'>
              {isEditMode ? t('Edit model pricing') : t('Add model pricing')}
            </h3>
          </div>
          {isEditMode && pricingMode !== 'tiered_expr' && (
            <Button
              type='button'
              variant='outline'
              size='sm'
              className='mt-3'
              onClick={previewConversion}
              disabled={isPreviewingConversion}
            >
              {isPreviewingConversion
                ? t('Previewing...')
                : t('Preview expression conversion')}
            </Button>
          )}
        </div>
      </div>

      <Form {...form}>
        <form
          onSubmit={(event) => event.preventDefault()}
          className='flex min-h-0 flex-1 flex-col'
          autoComplete='off'
        >
          <div className='min-h-0 flex-1 overflow-y-auto p-4 pb-6'>
            <div className='grid items-start gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(220px,260px)]'>
              <FieldGroup>
                {warnings.length > 0 && (
                  <Alert variant='destructive'>
                    <AlertTriangle data-icon='inline-start' />
                    <AlertDescription>
                      <div className='flex flex-col gap-1'>
                        {warnings.map((warning) => (
                          <span key={warning}>{warning}</span>
                        ))}
                      </div>
                    </AlertDescription>
                  </Alert>
                )}

                <FormField
                  control={form.control}
                  name='name'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Model name')}</FormLabel>
                      <FormControl>
                        <Input
                          placeholder={t('gpt-4')}
                          {...field}
                          disabled={isEditMode}
                        />
                      </FormControl>
                      <FormDescription>
                        {t(
                          'The exact model identifier as used in API requests.'
                        )}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                {hasTaskPluginPricing && (
                  <div
                    role='tablist'
                    aria-label={t('Pricing mode')}
                    className='bg-muted grid h-9 w-full grid-cols-2 rounded-lg p-1'
                  >
                    <button
                      type='button'
                      role='tab'
                      aria-selected={pricingScope === 'ordinary'}
                      onClick={() => setPricingScope('ordinary')}
                      className={cn(
                        'rounded-md px-2 text-sm font-medium transition-colors',
                        pricingScope === 'ordinary'
                          ? 'bg-background text-foreground shadow-sm'
                          : 'text-muted-foreground hover:text-foreground'
                      )}
                    >
                      {t('OpenAI Compatible')}
                    </button>
                    <button
                      type='button'
                      role='tab'
                      aria-selected={pricingScope === 'plugin'}
                      onClick={() => setPricingScope('plugin')}
                      className={cn(
                        'rounded-md px-2 text-sm font-medium transition-colors',
                        pricingScope === 'plugin'
                          ? 'bg-background text-foreground shadow-sm'
                          : 'text-muted-foreground hover:text-foreground'
                      )}
                    >
                      {t('Task plugin pricing')}
                    </button>
                  </div>
                )}

                <Tabs
                  value={pricingMode}
                  onValueChange={handleModeChange}
                  className={cn(
                    'gap-4',
                    hasTaskPluginPricing &&
                      pricingScope !== 'ordinary' &&
                      'hidden'
                  )}
                >
                  <TabsList className='grid w-full grid-cols-3'>
                    <TabsTrigger value='per-token'>
                      {t('Per-token')}
                    </TabsTrigger>
                    <TabsTrigger value='per-request'>
                      {t('Per-request')}
                    </TabsTrigger>
                    <TabsTrigger value='tiered_expr'>
                      {t('Expression')}
                    </TabsTrigger>
                  </TabsList>

                  <TabsContent value='per-token' className='pt-0'>
                    <FieldGroup className='gap-5'>
                      <Field>
                        <FieldLabel>{t('Input price')}</FieldLabel>
                        <PriceInput
                          value={promptPrice}
                          placeholder='3'
                          onChange={handlePromptPriceChange}
                        />
                        <FieldDescription>
                          {t('USD price per 1M input tokens.')}
                        </FieldDescription>
                      </Field>

                      <div className='grid gap-3 sm:grid-cols-[repeat(auto-fit,minmax(400px,1fr))]'>
                        {laneConfigs.map((lane) => {
                          const disabled =
                            lane.key === 'audioOutput' &&
                            (!laneEnabled.audioInput ||
                              !hasValue(lanePrices.audioInput))
                          return (
                            <PriceLane
                              key={lane.key}
                              title={t(lane.titleKey)}
                              description={t(lane.descriptionKey)}
                              placeholder={lane.placeholder}
                              value={lanePrices[lane.key]}
                              enabled={laneEnabled[lane.key]}
                              disabled={disabled}
                              onEnabledChange={(checked) =>
                                handleLaneToggle(lane.key, checked)
                              }
                              onChange={(value) =>
                                handleLanePriceChange(lane.key, value)
                              }
                            />
                          )
                        })}
                      </div>
                    </FieldGroup>
                  </TabsContent>

                  <TabsContent value='per-request' className='pt-0'>
                    <FieldGroup className='gap-5'>
                      <FormField
                        control={form.control}
                        name='price'
                        render={({ field }) => (
                          <FormItem className='contents'>
                            <Field>
                              <FieldLabel>
                                {soraPerRequestPricingEnabled
                                  ? t('Base price per second')
                                  : t('Fixed price')}
                              </FieldLabel>
                              <FormControl>
                                <InputGroup>
                                  <InputGroupAddon>$</InputGroupAddon>
                                  <InputGroupInput
                                    inputMode='decimal'
                                    placeholder={
                                      soraPerRequestPricingEnabled
                                        ? '0.03'
                                        : '0.01'
                                    }
                                    {...field}
                                    onChange={(event) => {
                                      const value = event.target.value
                                      if (numericDraftRegex.test(value)) {
                                        field.onChange(value)
                                      }
                                    }}
                                  />
                                  <InputGroupAddon align='inline-end'>
                                    {soraPerRequestPricingEnabled
                                      ? '/s'
                                      : t('per request')}
                                  </InputGroupAddon>
                                </InputGroup>
                              </FormControl>
                              <FieldDescription>
                                {soraPerRequestPricingEnabled
                                  ? t(
                                      'Final price = (base per-second price x seconds x resolution multiplier + optional audio generation surcharge) x group ratio.'
                                    )
                                  : t(
                                      'Cost in USD per request, regardless of tokens used.'
                                    )}
                              </FieldDescription>
                              <FormMessage />
                            </Field>
                          </FormItem>
                        )}
                      />

                      <Field className='rounded-lg border p-4'>
                        <div className='flex items-start justify-between gap-3'>
                          <FieldContent>
                            <FieldTitle>
                              {t('Sora parameter pricing')}
                            </FieldTitle>
                            <FieldDescription>
                              {t(
                                'Enable resolution-based multipliers for Sora requests.'
                              )}
                            </FieldDescription>
                          </FieldContent>
                          <Switch
                            checked={soraPerRequestPricingEnabled}
                            onCheckedChange={handleSoraToggle}
                          />
                        </div>
                      </Field>

                      {soraPerRequestPricingEnabled && (
                        <Field className='rounded-lg border p-4'>
                          <div className='mb-3 flex items-start justify-between gap-3'>
                            <FieldContent>
                              <FieldTitle>{t('Resolution tiers')}</FieldTitle>
                              <FieldDescription>
                                {t(
                                  'Configure the resolution names and their pricing multipliers.'
                                )}
                              </FieldDescription>
                            </FieldContent>
                            <Button
                              type='button'
                              variant='outline'
                              size='sm'
                              onClick={handleAddSoraTier}
                            >
                              <Plus data-icon='inline-start' />
                              {t('Add tier')}
                            </Button>
                          </div>
                          <div className='flex flex-col gap-2'>
                            {soraResolutionTiers.map((tier, index) => (
                              <div
                                key={tier.id}
                                className='grid gap-2 sm:grid-cols-[minmax(0,1fr)_160px_auto]'
                              >
                                <Input
                                  value={tier.value}
                                  placeholder={t('e.g. 720p')}
                                  onChange={(event) =>
                                    handleSoraTierChange(
                                      index,
                                      'value',
                                      event.target.value
                                    )
                                  }
                                />
                                <InputGroup>
                                  <InputGroupAddon>
                                    {t('Multiplier')}
                                  </InputGroupAddon>
                                  <InputGroupInput
                                    inputMode='decimal'
                                    value={tier.multiplier}
                                    placeholder='1'
                                    onChange={(event) =>
                                      handleSoraTierChange(
                                        index,
                                        'multiplier',
                                        event.target.value
                                      )
                                    }
                                  />
                                  <InputGroupAddon align='inline-end'>
                                    x
                                  </InputGroupAddon>
                                </InputGroup>
                                <Button
                                  type='button'
                                  variant='ghost'
                                  size='icon'
                                  onClick={() => handleRemoveSoraTier(index)}
                                  aria-label={t('Remove tier')}
                                >
                                  <Trash2 />
                                </Button>
                              </div>
                            ))}
                          </div>
                          <div className='mt-4 grid gap-2 border-t pt-4 sm:grid-cols-[minmax(0,1fr)_180px] sm:items-start'>
                            <div>
                              <FieldTitle>
                                {t('Audio generation surcharge')}
                              </FieldTitle>
                              <FieldDescription>
                                {t(
                                  'Fixed USD amount added once when audio_generation is true or Enabled. Leave empty to disable the surcharge.'
                                )}
                              </FieldDescription>
                            </div>
                            <InputGroup>
                              <InputGroupAddon>$</InputGroupAddon>
                              <InputGroupInput
                                inputMode='decimal'
                                value={soraAudioGenerationSurcharge}
                                placeholder='0.05'
                                onChange={(event) =>
                                  handleSoraAudioGenerationSurchargeChange(
                                    event.target.value
                                  )
                                }
                              />
                              <InputGroupAddon align='inline-end'>
                                {t('per request')}
                              </InputGroupAddon>
                            </InputGroup>
                          </div>
                        </Field>
                      )}
                    </FieldGroup>
                  </TabsContent>

                  {taskUsageSchema && pricingMode === 'tiered_expr' && (
                    <TaskUsagePricingEditor
                      schema={taskUsageSchema}
                      expression={billingExpr}
                      onExpressionChange={(nextExpression) => {
                        setBillingExpr(nextExpression)
                        setPricingMode('tiered_expr')
                      }}
                    />
                  )}
                  <TabsContent value='tiered_expr' className='pt-0'>
                    <FieldGroup className='gap-5'>
                      <TieredPricingEditor
                        key={editorReloadToken}
                        modelName={watchedValues.name}
                        billingExpr={billingExpr}
                        requestRuleExpr={requestRuleExpr}
                        usageFields={Object.keys(taskUsageSchema || {})}
                        onBillingExprChange={setBillingExpr}
                        onRequestRuleExprChange={setRequestRuleExpr}
                      />
                    </FieldGroup>
                  </TabsContent>
                </Tabs>

                {(pluginRows.length > 0 ||
                  taskPluginOptionsQuery.isLoading) && (
                  <Field
                    className={cn(
                      'rounded-lg border p-4',
                      pricingScope !== 'plugin' && 'hidden'
                    )}
                  >
                    <FieldContent>
                      <FieldTitle>{t('Task plugin pricing')}</FieldTitle>
                      <FieldDescription>
                        {t(
                          'Override the model expression for compatible task plugins. Leave empty to use the model expression.'
                        )}
                      </FieldDescription>
                    </FieldContent>

                    {taskPluginOptionsQuery.isLoading ? (
                      <div className='text-muted-foreground text-sm'>
                        {t('Loading task plugins...')}
                      </div>
                    ) : null}
                    {!taskPluginOptionsQuery.isLoading &&
                      pluginRows.length === 0 && (
                        <div className='text-muted-foreground text-sm'>
                          {t('No task plugins expose this model.')}
                        </div>
                      )}
                    {!taskPluginOptionsQuery.isLoading &&
                      pluginRows.length > 0 && (
                        <div className='flex flex-col gap-3'>
                          {pluginRows.map((plugin) => {
                            const usageKeys = Object.keys(
                              plugin.usageSchema || {}
                            )
                            return (
                              <div
                                key={plugin.key}
                                className='flex min-w-0 flex-col gap-2 rounded-md border p-3'
                              >
                                <div className='flex min-w-0 items-center justify-between gap-3'>
                                  <div className='min-w-0'>
                                    <div className='truncate text-sm font-medium'>
                                      {plugin.name}
                                    </div>
                                    <div className='text-muted-foreground truncate font-mono text-xs'>
                                      {plugin.key}
                                    </div>
                                  </div>
                                  {plugin.stale && (
                                    <span className='text-destructive shrink-0 text-xs'>
                                      {t('Unavailable')}
                                    </span>
                                  )}
                                </div>
                                {(!plugin.usageSchema ||
                                  Object.keys(plugin.usageSchema).length ===
                                    0) && (
                                  <Textarea
                                    value={
                                      pluginBillingExpressions[plugin.key] || ''
                                    }
                                    placeholder='u("seconds") * 0.3'
                                    className='min-h-20 font-mono text-xs'
                                    onChange={(event) =>
                                      setPluginBillingExpressions(
                                        (current) => ({
                                          ...current,
                                          [plugin.key]: event.target.value,
                                        })
                                      )
                                    }
                                  />
                                )}
                                {plugin.usageSchema &&
                                  Object.keys(plugin.usageSchema).length >
                                    0 && (
                                    <TaskUsagePricingEditor
                                      schema={plugin.usageSchema}
                                      inheritedExpression={
                                        pricingMode === 'tiered_expr'
                                          ? combineBillingExpr(billingExpr, requestRuleExpr)
                                          : undefined
                                      }
                                      expression={
                                        pluginBillingExpressions[plugin.key] ||
                                        ''
                                      }
                                      onExpressionChange={(nextExpression) =>
                                        setPluginBillingExpressions(
                                          (current) => ({
                                            ...current,
                                            [plugin.key]: nextExpression,
                                          })
                                        )
                                      }
                                    />
                                  )}
                                <FieldDescription className='text-xs leading-5'>
                                  {usageKeys.length > 0
                                    ? t('Available usage fields: {{fields}}', {
                                        fields: usageKeys.join(', '),
                                      })
                                    : t(
                                        'Use the usage fields declared by this plugin. The expression is validated when saved.'
                                      )}
                                </FieldDescription>
                              </div>
                            )
                          })}
                        </div>
                      )}
                  </Field>
                )}
              </FieldGroup>

              <aside className='bg-muted/20 sticky top-0 rounded-lg border'>
                <div className='border-b px-3 py-2'>
                  <div className='text-sm font-medium'>{t('Preview')}</div>
                </div>
                <div className='divide-y'>
                  {previewRows.map((row) => (
                    <div key={row.key} className='grid gap-1 px-3 py-2.5'>
                      <span className='text-muted-foreground text-xs'>
                        {row.label}
                      </span>
                      <span
                        className={cn(
                          'min-w-0 text-sm',
                          row.multiline
                            ? 'font-mono text-xs leading-5 break-words whitespace-pre-wrap'
                            : 'truncate'
                        )}
                      >
                        {row.value}
                      </span>
                    </div>
                  ))}
                </div>
              </aside>
            </div>
          </div>
          {showActions && (
            <div className='bg-background/95 supports-[backdrop-filter]:bg-background/80 shrink-0 border-t p-3 backdrop-blur'>
              <div className='flex flex-col-reverse gap-2 sm:flex-row sm:justify-end'>
                {onSave && (
                  <Button
                    type='button'
                    onClick={onSave}
                    disabled={isSaving}
                    className='w-full sm:w-auto'
                  >
                    <Save data-icon='inline-start' />
                    {isSaving ? t('Saving...') : t('Save model prices')}
                  </Button>
                )}
              </div>
            </div>
          )}
        </form>
      </Form>
      <AlertDialog
        open={conversionPreview !== null}
        onOpenChange={(open) => !open && setConversionPreview(null)}
      >
        <AlertDialogContent className='max-w-2xl'>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {t('Preview expression conversion')}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {t(
                'Review the generated expression before applying it to the draft. It will not be saved automatically.'
              )}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <div className='space-y-3 text-sm'>
            <div>
              <div className='mb-1 font-medium'>{t('Billing expression')}</div>
              <pre className='bg-muted max-h-40 overflow-auto rounded-md p-3 break-words whitespace-pre-wrap'>
                {conversionPreview?.billingExpr || t('None')}
              </pre>
            </div>
            {conversionPreview?.requestRuleExpr && (
              <div>
                <div className='mb-1 font-medium'>
                  {t('Request rule expression')}
                </div>
                <pre className='bg-muted max-h-32 overflow-auto rounded-md p-3 break-words whitespace-pre-wrap'>
                  {conversionPreview.requestRuleExpr}
                </pre>
              </div>
            )}
          </div>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('Cancel')}</AlertDialogCancel>
            <Button onClick={applyConversionPreview}>
              {t('Apply to draft')}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
})
