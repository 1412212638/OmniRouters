import { ArrowRight01Icon, SearchIcon } from '@hugeicons/core-free-icons'
import { HugeiconsIcon } from '@hugeicons/react'
import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { ChevronDown, Filter } from 'lucide-react'
/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import {
  type ReactNode,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react'
import { useTranslation } from 'react-i18next'

import {
  ZenMuxCopyIcon,
  ZenMuxModelsIcon,
  ZenMuxRefreshCircleIcon,
  ZenMuxSearchIcon,
  ZenMuxSortIcon,
} from '@/assets/custom/zenmux-icons'
import {
  ZENMUX_MODALITY_ICONS,
  type ZenMuxIconComponent,
} from '@/assets/custom/zenmux-modality-icons'
import {
  DATA_TABLE_VIEW_MODES,
  DataTableViewModeToggle,
  useDataTableViewMode,
} from '@/components/data-table'
import { PublicLayout } from '@/components/layout'
import { PageTransition } from '@/components/page-transition'
import { Button } from '@/components/ui/button'
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from '@/components/ui/collapsible'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import { Slider } from '@/components/ui/slider'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import { getPerfMetricsSummary } from '@/features/performance-metrics/api'
import type { PerfModelSummary } from '@/features/performance-metrics/types'
import { useCopyToClipboard } from '@/hooks/use-copy-to-clipboard'
import { useStatus } from '@/hooks/use-status'
import { getLobeIcon } from '@/lib/lobe-icon'
import { cn } from '@/lib/utils'

import { ClassicPricing } from './classic-pricing'
import { ModelSquareCarousel } from './components/model-square-carousel'
import {
  DEFAULT_PRICING_PAGE_SIZE,
  DEFAULT_TOKEN_UNIT,
  EXCLUDED_GROUPS,
  FILTER_ALL,
} from './constants'
import { usePricingData } from './hooks/use-pricing-data'
import {
  getCatalogTaskPriceRows,
  getCatalogTokenModalityRows,
} from './lib/catalog-task-price'
import {
  formatTaskUnitPrice,
  getCardExamplePrice,
  getDynamicCatalogPriceRanges,
  getDynamicDisplayGroupRatio,
  getDynamicPricingSummary,
  type DynamicPriceEntry,
} from './lib/dynamic-price'
import {
  getAvailableGroups,
  getCatalogPricingRatios,
  getDisplayGroupRatio,
  getDisplayedModelName,
  isFreePricingModel,
  isTokenBasedModel,
} from './lib/model-helpers'
import { getSeedAudioMinuteRates } from './lib/seed-audio-pricing'
import { getSeed3DPrices } from './lib/seed3d-pricing'
import { withPluginPricing } from './lib/plugin-pricing'
import {
  formatPrice,
  formatRequestPrice,
  calculateTokenPrice,
  getSoraPricingDisplay,
  stripTrailingZeros,
} from './lib/price'
import { taskPriceLabel } from './lib/task-price-display'
import { formatToolPrice, getPricingToolPrices } from './lib/tool-price'
import type {
  Modality,
  PricingModel,
  PricingUsableGroup,
  PricingVendor,
  TokenUnit,
} from './types'

type FilterOption = {
  value: string
  label: string
  count: number
  icon?: ReactNode
  translateLabel?: boolean
}

type SidebarSectionId = 'input' | 'vendor' | 'group'

type CatalogPriceFilter = 'all' | 'discount' | 'free'
type CatalogSort =
  | 'newest'
  | 'name-asc'
  | 'input-price-asc'
  | 'input-price-desc'
  | 'output-price-asc'
  | 'output-price-desc'
  | 'request-price-asc'
  | 'request-price-desc'
  // Keep the old query values readable for bookmarked model-square URLs.
  | 'price-asc'
  | 'price-desc'
  | 'latency-asc'

function getModelContextLength(model: PricingModel): number {
  const numericLength = Number(model.context_length)
  if (Number.isFinite(numericLength) && numericLength > 0) {
    return numericLength
  }

  const display = model.context_length_display?.trim().replaceAll(',', '')
  const match = display?.match(/^(\d+(?:\.\d+)?)\s*(K|M|B)?/i)
  if (!match) return 0

  const value = Number(match[1])
  const multiplier =
    { k: 1_000, m: 1_000_000, b: 1_000_000_000 }[
      (match[2] || '').toLowerCase()
    ] || 1
  return Number.isFinite(value) && value > 0 ? value * multiplier : 0
}

type ModalityOption = {
  value: Modality
  label: string
  icon: ZenMuxIconComponent
}

const MODALITY_OPTIONS: ModalityOption[] = [
  { value: 'text', label: 'Text', icon: ZENMUX_MODALITY_ICONS.text },
  { value: 'image', label: 'Image', icon: ZENMUX_MODALITY_ICONS.image },
  { value: 'file', label: 'File', icon: ZENMUX_MODALITY_ICONS.file },
  { value: 'audio', label: 'Audio', icon: ZENMUX_MODALITY_ICONS.audio },
  { value: 'video', label: 'Video', icon: ZENMUX_MODALITY_ICONS.video },
  { value: '3d', label: '3D generation', icon: ZENMUX_MODALITY_ICONS['3d'] },
  {
    value: 'embedding',
    label: 'Embedding',
    icon: ZENMUX_MODALITY_ICONS.embedding,
  },
  { value: 'rerank', label: 'Rerank', icon: ZENMUX_MODALITY_ICONS.rerank },
  { value: 'speech', label: 'Speech', icon: ZENMUX_MODALITY_ICONS.speech },
  {
    value: 'transcription',
    label: 'Transcription',
    icon: ZENMUX_MODALITY_ICONS.transcription,
  },
  {
    value: 'decisions',
    label: 'Decisions',
    icon: ZENMUX_MODALITY_ICONS.decisions,
  },
]

const MODALITY_VALUES = MODALITY_OPTIONS.map((option) => option.value)
const TOP_MODALITY_OPTIONS = MODALITY_OPTIONS.filter(
  (option) => option.value !== 'file'
)
const LOAD_BATCH_SIZE = DEFAULT_PRICING_PAGE_SIZE
const FILTER_PREVIEW_COUNT = 8
const TOKEN_UNIT: TokenUnit = DEFAULT_TOKEN_UNIT
const VENDOR_ICON_ALIASES: Record<string, string> = {
  anthropic: 'Anthropic',
  bytedance: 'ByteDance',
  claude: 'Claude',
  deepseek: 'DeepSeek',
  google: 'Google',
  googlecloud: 'GoogleCloud',
  openai: 'OpenAI',
  openrouter: 'OpenRouter',
}

function normalizeModalities(values: Modality[] | undefined): Modality[] {
  if (!Array.isArray(values)) return []
  return MODALITY_VALUES.filter((value) => values.includes(value))
}

function hasModality(
  model: PricingModel,
  field: 'input_modalities' | 'output_modalities',
  value: string
): boolean {
  if (value === FILTER_ALL) return true
  return normalizeModalities(model[field]).includes(value as Modality)
}

function formatCreatedTime(timestamp: number | undefined): string {
  if (!timestamp || !Number.isFinite(timestamp)) return '-'
  const ms = timestamp < 1_000_000_000_000 ? timestamp * 1000 : timestamp
  const date = new Date(ms)
  if (Number.isNaN(date.getTime())) return '-'

  const pad = (value: number) => String(value).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(
    date.getDate()
  )} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

function normalizeSuccessRate(rate: number | undefined): number | null {
  if (rate === undefined || rate === null || !Number.isFinite(rate)) return null
  const normalized = rate <= 1 ? rate * 100 : rate
  return Math.max(0, Math.min(100, normalized))
}

function formatSuccessRate(rate: number | undefined): string {
  const normalized = normalizeSuccessRate(rate)
  return normalized === null ? '-' : `${normalized.toFixed(2)}%`
}

function getSearchText(model: PricingModel): string {
  return [
    model.model_name,
    getDisplayedModelName(model),
    model.description,
    model.vendor_name,
    model.developer_name,
    model.tags,
    ...(model.supported_endpoint_types || []),
    ...normalizeModalities(model.input_modalities),
    ...normalizeModalities(model.output_modalities),
  ]
    .filter(Boolean)
    .join(' ')
    .toLowerCase()
}

function sortByCreatedTime(a: PricingModel, b: PricingModel): number {
  const createdDiff = (b.created_time || 0) - (a.created_time || 0)
  if (createdDiff !== 0) return createdDiff
  return (a.model_name || '').localeCompare(b.model_name || '')
}

function getCatalogSortPrice(
  model: PricingModel,
  selectedGroup: string,
  usableGroup: PricingUsableGroup,
  kind: 'input' | 'output' | 'request'
): number | null {
  const ratio = getDisplayGroupRatio(model, selectedGroup, usableGroup)
  const dynamicSummary = getDynamicPricingSummary(model, {
    tokenUnit: 'M',
    groupRatioMultiplier: ratio,
  })

  if (kind === 'request') {
    const example = getCardExamplePrice(model, {
      tokenUnit: 'M',
      groupRatioMultiplier: ratio,
    })
    if (example) return example.total * ratio
    const requestEntry = dynamicSummary?.entries.find(
      (entry) => entry.field === 'fixedPrice' || entry.field === 'modelPrice'
    )
    if (requestEntry) {
      return requestEntry.value * ratio
    }
    if (isTokenBasedModel(model)) return null
    return Number.isFinite(Number(model.model_price))
      ? Number(model.model_price) * ratio
      : null
  }

  if (dynamicSummary) {
    const field = kind === 'input' ? 'inputPrice' : 'outputPrice'
    const entry = dynamicSummary.entries.find(
      (candidate) =>
        candidate.field === field &&
        (candidate.displayUnit === 'token' || candidate.unit === 'token')
    )
    if (entry) return entry.value * ratio
    return null
  }

  if (!isTokenBasedModel(model)) return null
  const price = calculateTokenPrice(model, kind, ratio)

  return Number.isFinite(price) && price >= 0 ? price : null
}

function compareNullableNumbers(
  left: number | null,
  right: number | null,
  direction: 'asc' | 'desc'
): number {
  if (left === null && right === null) return 0
  if (left === null) return 1
  if (right === null) return -1
  return direction === 'asc' ? left - right : right - left
}

function buildModalityOptions(
  models: PricingModel[],
  field: 'input_modalities' | 'output_modalities'
): FilterOption[] {
  return MODALITY_OPTIONS.map((option) => {
    const count = models.filter((model) =>
      normalizeModalities(model[field]).includes(option.value)
    ).length
    const Icon = option.icon

    return {
      value: option.value,
      label: option.label,
      count,
      translateLabel: true,
      icon: (
        <span className='inline-flex size-5 shrink-0 items-center justify-center'>
          <Icon className='size-3.5' />
        </span>
      ),
    }
  }).filter((option) => option.count > 0)
}

function buildVendorOptions(
  models: PricingModel[],
  vendors: PricingVendor[]
): FilterOption[] {
  const counts = new Map<number, number>()
  for (const model of models) {
    const ids =
      model.available_vendors?.map((vendor) => vendor.id) ||
      (model.vendor_id ? [model.vendor_id] : [])
    for (const vendorId of ids) {
      counts.set(vendorId, (counts.get(vendorId) || 0) + 1)
    }
  }

  return vendors
    .filter((vendor) => counts.has(vendor.id))
    .map((vendor) => ({
      value: String(vendor.id),
      label: vendor.name,
      count: counts.get(vendor.id) || 0,
      icon: renderVendorFilterIcon(vendor.name, vendor.icon),
    }))
    .sort((a, b) => b.count - a.count || a.label.localeCompare(b.label))
}

function renderVendorFilterIcon(name: string, icon?: string): ReactNode {
  const iconName = normalizeVendorIconName(icon || name)

  return (
    <span className='bg-background inline-flex size-5 shrink-0 items-center justify-center rounded-full dark:bg-white/5'>
      {iconName ? (
        getLobeIcon(iconName, 16)
      ) : (
        <span className='text-muted-foreground text-[10px] font-semibold'>
          {name.charAt(0).toUpperCase()}
        </span>
      )}
    </span>
  )
}

function normalizeVendorIconName(icon: string | undefined): string | undefined {
  const trimmed = icon?.trim()
  if (!trimmed) return undefined
  if (
    /^(https?:)?\/\//.test(trimmed) ||
    trimmed.startsWith('/') ||
    trimmed.startsWith('data:image/') ||
    trimmed.startsWith('blob:')
  ) {
    return trimmed
  }

  const [base, ...rest] = trimmed.split('.')
  const aliasKey = base.toLowerCase().replaceAll(/[\s_-]+/g, '')
  const normalizedBase = VENDOR_ICON_ALIASES[aliasKey] || base
  return [normalizedBase, ...rest].join('.')
}

function buildGroupOptions(
  models: PricingModel[],
  usableGroup: PricingUsableGroup
): FilterOption[] {
  return Object.entries(usableGroup)
    .filter(([value]) => !EXCLUDED_GROUPS.includes(value))
    .map(([value]) => ({
      value,
      label: value,
      count: models.filter((model) => isModelAvailableInGroup(model, value))
        .length,
    }))
    .filter((option) => option.count > 0)
    .sort((a, b) => b.count - a.count || a.label.localeCompare(b.label))
}

function isModelAvailableInGroup(model: PricingModel, group: string): boolean {
  const groups = model.enable_groups || []
  return groups.includes(group) || groups.includes('all')
}

function FilterButton(props: {
  active: boolean
  label: string
  count?: number
  icon?: ReactNode
  onClick: () => void
  className?: string
}) {
  return (
    <button
      type='button'
      onClick={props.onClick}
      className={cn(
        'flex h-9 w-full items-center justify-between gap-3 rounded-md border px-3.5 text-left text-sm font-normal shadow-none transition-colors',
        props.active
          ? 'border-border bg-white text-neutral-950 shadow-[0_2px_4px_rgba(0,0,0,0.05)] hover:bg-white dark:border-white/15 dark:bg-neutral-800 dark:text-neutral-50 dark:shadow-none dark:hover:bg-neutral-800'
          : 'border-border bg-neutral-100 text-neutral-500 hover:bg-neutral-200 hover:text-neutral-700 dark:border-white/10 dark:bg-neutral-900 dark:text-neutral-400 dark:hover:bg-neutral-800 dark:hover:text-neutral-100',
        props.className
      )}
    >
      <span className='flex min-w-0 items-center gap-2'>
        {props.icon}
        <span className='min-w-0 truncate'>{props.label}</span>
      </span>
      {props.count !== undefined && (
        <span
          className={cn(
            'shrink-0 font-mono text-[13px] tabular-nums',
            props.active
              ? 'text-neutral-500 dark:text-neutral-300'
              : 'text-neutral-400 dark:text-neutral-500'
          )}
        >
          {props.count}
        </span>
      )}
    </button>
  )
}

function FilterSection(props: {
  title: string
  options: FilterOption[]
  value: string
  onChange: (value: string) => void
  allLabel: string
  allCount: number
  open: boolean
  onOpenChange: (open: boolean) => void
  previewCount?: number
}) {
  const [visibleOptionCount, setVisibleOptionCount] = useState<number | null>(
    null
  )
  const { t } = useTranslation()
  const hasSelection = props.value !== FILTER_ALL
  const resetLabel = `${t('Reset')} ${props.title}`
  const toggleLabel = `${props.open ? t('Collapse') : t('Expand')} ${props.title}`
  const previewCount = props.previewCount ?? props.options.length
  const visibleCount = visibleOptionCount ?? previewCount
  const visibleOptions = props.options.slice(0, visibleCount)
  const selectedOption = hasSelection
    ? props.options.find((option) => option.value === props.value)
    : undefined
  const selectedOptionIsPreviewed =
    selectedOption &&
    visibleOptions.some((option) => option.value === selectedOption.value)
  const options =
    !selectedOptionIsPreviewed && selectedOption
      ? [...visibleOptions, selectedOption]
      : visibleOptions
  const hiddenOptionCount = Math.max(props.options.length - visibleCount, 0)
  const nextOptionCount = Math.min(previewCount, hiddenOptionCount)
  const canShowMore = hiddenOptionCount > 0
  const canShowLess = visibleOptionCount !== null && visibleCount > previewCount

  return (
    <Collapsible
      open={props.open}
      onOpenChange={props.onOpenChange}
      className='flex flex-col gap-2'
    >
      <div className='flex h-6 items-center justify-between gap-2'>
        <CollapsibleTrigger
          render={
            <button
              type='button'
              title={toggleLabel}
              aria-label={toggleLabel}
              className='group text-foreground hover:text-foreground/80 focus-visible:ring-ring/40 flex min-w-0 flex-1 items-center justify-between gap-2 rounded-md text-left text-sm font-semibold transition-colors outline-none focus-visible:ring-2'
            />
          }
        >
          <span className='min-w-0 truncate'>{props.title}</span>
          <ChevronDown
            className={cn(
              'text-muted-foreground size-4 shrink-0 transition-transform',
              props.open && 'rotate-180'
            )}
            aria-hidden='true'
          />
        </CollapsibleTrigger>
        {hasSelection && (
          <Button
            type='button'
            variant='ghost'
            size='icon-xs'
            title={resetLabel}
            aria-label={resetLabel}
            className='text-muted-foreground hover:text-foreground size-6 rounded-md'
            onClick={() => props.onChange(FILTER_ALL)}
          >
            <ZenMuxRefreshCircleIcon className='size-4' />
          </Button>
        )}
      </div>
      <CollapsibleContent className={cn(!props.open && 'hidden')}>
        <div className='flex flex-col gap-1'>
          <FilterButton
            active={props.value === FILTER_ALL}
            label={props.allLabel}
            count={props.allCount}
            onClick={() => props.onChange(FILTER_ALL)}
          />
          <div className='flex flex-col gap-1'>
            {options.map((option) => (
              <FilterButton
                key={option.value}
                active={props.value === option.value}
                label={option.translateLabel ? t(option.label) : option.label}
                count={option.count}
                icon={option.icon}
                onClick={() => props.onChange(option.value)}
              />
            ))}
          </div>
          {(canShowMore || canShowLess) && (
            <FilterButton
              active={false}
              label={
                canShowMore
                  ? t('Show {{count}} more', { count: nextOptionCount })
                  : t('Show less')
              }
              onClick={() => {
                if (canShowMore) {
                  setVisibleOptionCount(visibleCount + previewCount)
                  return
                }
                setVisibleOptionCount(null)
              }}
            />
          )}
        </div>
      </CollapsibleContent>
    </Collapsible>
  )
}

function ContextLengthFilter(props: {
  lengths: number[]
  value: number
  onChange: (value: number) => void
  onReset: () => void
}) {
  const { t } = useTranslation()
  const steps = [0, ...props.lengths]
  const max = steps.length - 1
  const selectedIndex = Math.max(0, steps.indexOf(props.value))
  const label = (value: number) =>
    value === 0 ? t('All') : formatCardTokens(value)
  const marks = [...new Set([0, Math.floor(max / 2), max])]
  const getMarkTransform = (index: number) => {
    if (index === 0) return undefined
    return index === max ? 'translateX(-100%)' : 'translateX(-50%)'
  }

  return (
    <section className='flex flex-col gap-2'>
      <div className='flex h-6 items-center justify-between gap-2'>
        <h2 className='text-foreground text-sm font-semibold'>
          {t('Context Length')}
        </h2>
        {props.value > 0 && (
          <Button
            type='button'
            variant='ghost'
            size='icon-xs'
            title={t('Reset')}
            aria-label={t('Reset')}
            className='text-muted-foreground hover:text-foreground size-6 rounded-md'
            onClick={props.onReset}
          >
            <ZenMuxRefreshCircleIcon className='size-4' />
          </Button>
        )}
      </div>
      <div className='px-1 pt-2'>
        <Slider
          min={0}
          max={Math.max(1, max)}
          step={1}
          disabled={max === 0}
          value={[selectedIndex]}
          onValueChange={(value) => {
            const nextValue = Array.isArray(value) ? value[0] : value
            if (typeof nextValue === 'number' && Number.isFinite(nextValue)) {
              props.onChange(steps[nextValue] ?? 0)
            }
          }}
          aria-label={t('Minimum context length')}
        />
        <div className='text-muted-foreground relative mt-2 h-5 text-xs'>
          {marks.map((index) => (
            <span
              key={index}
              className='absolute whitespace-nowrap'
              style={{
                left: `${max ? (index / max) * 100 : 0}%`,
                transform: getMarkTransform(index),
              }}
            >
              {label(steps[index])}
            </span>
          ))}
        </div>
        {props.value > 0 && (
          <div className='text-muted-foreground mt-1 text-center text-xs'>
            {t('At least {{value}}', { value: label(props.value) })}
          </div>
        )}
      </div>
    </section>
  )
}

function TopModalityTabs(props: {
  value: string
  counts: Record<string, number>
  total: number
  onChange: (value: string) => void
}) {
  const { t } = useTranslation()

  return (
    <div className='flex min-w-0 flex-nowrap items-center gap-2 overflow-x-auto pb-1'>
      <Button
        type='button'
        variant='ghost'
        size='sm'
        onClick={() => props.onChange(FILTER_ALL)}
        className={cn(
          "h-9 shrink-0 gap-2 rounded-md border px-3.5 text-sm font-normal whitespace-nowrap shadow-none [&_svg:not([class*='size-'])]:size-4",
          props.value === FILTER_ALL
            ? 'border-border bg-white text-neutral-950 shadow-[0_2px_4px_rgba(0,0,0,0.05)] hover:bg-white dark:border-white/15 dark:bg-neutral-800 dark:text-neutral-50 dark:shadow-none dark:hover:bg-neutral-800'
            : 'border-border bg-neutral-100 text-neutral-500 hover:bg-neutral-200 hover:text-neutral-700 dark:border-white/10 dark:bg-neutral-900 dark:text-neutral-400 dark:hover:bg-neutral-800 dark:hover:text-neutral-100'
        )}
      >
        <ZenMuxModelsIcon data-icon='inline-start' />
        <span>All</span>
        <span className='text-muted-foreground font-mono text-[13px] tabular-nums dark:text-neutral-300'>
          {props.total}
        </span>
      </Button>
      {TOP_MODALITY_OPTIONS.map((option) => {
        const Icon = option.icon
        const active = props.value === option.value
        const count = props.counts[option.value] || 0

        return (
          <Button
            key={option.value}
            type='button'
            variant='ghost'
            size='sm'
            onClick={() => props.onChange(option.value)}
            className={cn(
              "h-9 shrink-0 gap-2 rounded-md border px-3.5 text-sm font-normal whitespace-nowrap shadow-none [&_svg:not([class*='size-'])]:size-4",
              active
                ? 'border-border bg-white text-neutral-950 shadow-[0_2px_4px_rgba(0,0,0,0.05)] hover:bg-white dark:border-white/15 dark:bg-neutral-800 dark:text-neutral-50 dark:shadow-none dark:hover:bg-neutral-800'
                : 'border-border bg-neutral-100 text-neutral-500 hover:bg-neutral-200 hover:text-neutral-700 dark:border-white/10 dark:bg-neutral-900 dark:text-neutral-400 dark:hover:bg-neutral-800 dark:hover:text-neutral-100'
            )}
          >
            <Icon data-icon='inline-start' />
            {t(option.label)}
            {count > 0 && (
              <span className='text-muted-foreground font-mono text-[13px] tabular-nums dark:text-neutral-300'>
                {count}
              </span>
            )}
          </Button>
        )
      })}
    </div>
  )
}

function SuccessRateStrip(props: { perf?: PerfModelSummary }) {
  const normalized = normalizeSuccessRate(props.perf?.success_rate)
  const segments = 36
  const filled =
    normalized === null ? 0 : Math.round((normalized / 100) * segments)
  let tone = 'bg-muted'
  if (normalized !== null) {
    if (normalized >= 90) tone = 'bg-emerald-500'
    else if (normalized >= 80) tone = 'bg-amber-500'
    else tone = 'bg-destructive'
  }
  const segmentIds = Array.from(
    { length: segments },
    (_, index) => `segment-${index}`
  )

  return (
    <div className='min-w-0'>
      <div className='grid grid-cols-[repeat(36,minmax(0,1fr))] gap-0.5'>
        {segmentIds.map((id, index) => (
          <span
            key={id}
            className={cn(
              'h-2 rounded-[2px]',
              index < filled ? tone : 'bg-muted'
            )}
          />
        ))}
      </div>
    </div>
  )
}

function TinyModalities(props: { modalities: Modality[] | undefined }) {
  const { t } = useTranslation()
  const modalities = normalizeModalities(props.modalities)

  return (
    <span className='inline-flex min-w-0 flex-wrap items-center gap-1'>
      {modalities.length === 0 ? (
        <span className='text-muted-foreground/60 text-xs'>-</span>
      ) : (
        modalities.map((value) => {
          const option = MODALITY_OPTIONS.find((item) => item.value === value)
          const Icon = option?.icon
          return (
            <span
              key={value}
              title={t(option?.label || value)}
              className='text-muted-foreground bg-background inline-flex size-4 items-center justify-center rounded-[3px] border dark:border-white/10 dark:bg-neutral-900 dark:text-neutral-400'
            >
              {Icon && <Icon className='size-3' />}
            </span>
          )
        })
      )}
    </span>
  )
}

function InfoLine(props: {
  label: string
  children: ReactNode
  valueClassName?: string
}) {
  return (
    <div className='grid min-h-5 min-w-0 grid-cols-[max-content_minmax(0,1fr)] items-center gap-1 text-sm'>
      <span className='text-muted-foreground shrink-0 whitespace-nowrap'>
        {props.label}
      </span>
      <span className={cn('text-foreground min-w-0', props.valueClassName)}>
        {props.children}
      </span>
    </div>
  )
}

type CatalogPriceSummary =
  | {
      kind: 'paired'
      inputLabel?: string
      inputValue: string
      outputValue: string
      inputUnit: string
      inputFreeQuantity?: number
      inputFreeQuantityMax?: number
      referenceImageLabel?: string
      referenceImageValue?: string
      referenceImageUnit?: string
      referenceImageFreeQuantity?: number
      referenceImageFreeQuantityMax?: number
      referenceVideoLabel?: string
      referenceVideoValue?: string
      referenceVideoUnit?: string
      outputLabel?: string
      outputUnit: string
      textOutputLabel?: string
      textOutputValue?: string
      textOutputUnit?: string
      cacheValue?: string
      cacheUnit?: string
      cacheWriteValue?: string
      cacheWriteUnit?: string
    }
  | {
      kind: 'single'
      label: string
      value: string
      unit?: string
    }

function formatCardPriceRange(value: string): string {
  const separator = value.indexOf('-')
  return separator < 0
    ? value
    : `${value.slice(0, separator)}–${value.slice(separator + 1)}`
}

function usePriceRows(props: {
  model: PricingModel
  tokenUnit: TokenUnit
  priceRate: number
  usdExchangeRate: number
  selectedGroup?: string
  usableGroup: PricingUsableGroup
}): CatalogPriceSummary {
  const { t, i18n } = useTranslation()
  const pricingModel = {
    ...props.model,
    enable_groups: getAvailableGroups(props.model, props.usableGroup),
  }
  const taskPricingVariant = pricingModel.billing_plugin_variants?.find(
    (variant) =>
      variant.billing_mode === 'tiered_expr' &&
      Boolean(variant.billing_expr) &&
      Object.keys(variant.billing_usage_schema ?? {}).length > 0
  )
  const effectivePricingModel = taskPricingVariant
    ? withPluginPricing(pricingModel, taskPricingVariant)
    : pricingModel
  const modelPrices = getSeed3DPrices(effectivePricingModel)
  if (modelPrices) {
    const geometry = modelPrices.geometry.map((item) => item.price)
    const textures = modelPrices.textures.map((item) => item.price)
    const format = (price: number) => formatTaskUnitPrice(price, 'count', {
      tokenUnit: props.tokenUnit,
      groupRatioMultiplier: getDynamicDisplayGroupRatio(pricingModel, props.selectedGroup, props.usableGroup),
    })
    const low = format(Math.min(...geometry, ...textures))
    const high = format(Math.max(...geometry) + Math.max(...textures))
    return {
      kind: 'single',
      label: t('3D generation'),
      value: low === high ? low : `${low}–${high}`,
      unit: t('request'),
    }
  }
  const audioRates = getSeedAudioMinuteRates(effectivePricingModel)
  if (audioRates) {
    const rates = audioRates.map(({ rate }) => rate)
    const options = {
      tokenUnit: props.tokenUnit,
      groupRatioMultiplier: getDynamicDisplayGroupRatio(
        pricingModel,
        props.selectedGroup,
        props.usableGroup
      ),
    }
    const low = formatTaskUnitPrice(Math.min(...rates), 'minute', options)
    const high = formatTaskUnitPrice(Math.max(...rates), 'minute', options)
    return {
      kind: 'single',
      label: t('Audio generation'),
      value: low === high ? low : `${low}–${high}`,
      unit: t('minute'),
    }
  }
  const isTokenBased = isTokenBasedModel(effectivePricingModel)
  const tokenUnitLabel = props.tokenUnit === 'K' ? '1K tokens' : '1M tokens'
  const dynamicSummary =
    effectivePricingModel.billing_mode === 'tiered_expr' &&
    effectivePricingModel.billing_expr
      ? getDynamicPricingSummary(effectivePricingModel, {
          tokenUnit: props.tokenUnit,
          priceRate: props.priceRate,
          usdExchangeRate: props.usdExchangeRate,
          groupRatioMultiplier: getDynamicDisplayGroupRatio(
            pricingModel,
            props.selectedGroup
          ),
        })
      : null
  const taskInputEntry = dynamicSummary?.entries.find((entry) =>
    ['input_tokens', 'prompt_tokens'].includes(entry.field)
  )
  const taskOutputEntry = dynamicSummary?.entries.find((entry) =>
    ['tokens', 'output_tokens', 'completion_tokens'].includes(entry.field)
  )
  const taskPriceRows = dynamicSummary
    ? getCatalogTaskPriceRows(
        effectivePricingModel,
        dynamicSummary.entries,
        i18n.language,
        t('Count'),
        t('seconds'),
        t('Reference video input'),
        t('Generated video output'),
        t('Reference image input')
      )
    : null
  const catalogPriceRanges = dynamicSummary?.hasRequestRules
    ? getDynamicCatalogPriceRanges(pricingModel, {
        tokenUnit: props.tokenUnit,
        priceRate: props.priceRate,
        usdExchangeRate: props.usdExchangeRate,
        groupRatioMultiplier: getDynamicDisplayGroupRatio(
          pricingModel,
          props.selectedGroup
        ),
      })
    : dynamicSummary?.primaryRanges || null
  const soraSummary = getSoraPricingDisplay(pricingModel, {
    priceRate: props.priceRate,
    usdExchangeRate: props.usdExchangeRate,
    selectedGroup: props.selectedGroup,
  })

  if (
    dynamicSummary &&
    (dynamicSummary.isSpecialExpression ||
      (dynamicSummary.hasRequestRules && !catalogPriceRanges?.length) ||
      (dynamicSummary.entries.length === 0 && !catalogPriceRanges?.length))
  ) {
    return {
      kind: 'single',
      label: t('Billing'),
      value: t('Dynamic Pricing'),
    }
  }

  const modalityRows = dynamicSummary
    ? getCatalogTokenModalityRows(
        dynamicSummary.entries,
        tokenUnitLabel,
        t('Text output'),
        t('Video output')
      )
    : null
  if (modalityRows) return { kind: 'paired', ...modalityRows }

  if (taskInputEntry || taskOutputEntry) {
    return {
      kind: 'paired',
      inputValue: taskInputEntry
        ? formatCardPriceRange(taskInputEntry.formatted)
        : '-',
      outputValue: taskOutputEntry
        ? formatCardPriceRange(taskOutputEntry.formatted)
        : '-',
      inputUnit: taskInputEntry ? tokenUnitLabel : '',
      outputUnit: taskOutputEntry ? tokenUnitLabel : '',
    }
  }

  if (taskPriceRows) {
    return { kind: 'paired', ...taskPriceRows }
  }

  if (dynamicSummary?.requestPriceRange) {
    return {
      kind: 'single',
      label: t('Billing'),
      value: dynamicSummary.requestPriceRange,
      unit: t('request'),
    }
  }

  if (dynamicSummary && catalogPriceRanges && catalogPriceRanges.length > 0) {
    const inputRange = catalogPriceRanges.find(
      (entry) => entry.field === 'inputPrice'
    )
    const outputRange = catalogPriceRanges.find(
      (entry) => entry.field === 'outputPrice'
    )
    const cacheEntry = dynamicSummary.entries.find(
      (entry) => entry.field === 'cacheReadPrice'
    )
    const cacheWriteEntry =
      dynamicSummary.entries.find(
        (entry) => entry.field === 'cacheCreatePrice'
      ) ||
      dynamicSummary.entries.find(
        (entry) => entry.field === 'cacheCreate1hPrice'
      ) ||
      dynamicSummary.entries.find(
        (entry) => entry.field === 'cacheCreate12hPrice'
      )
    return {
      kind: 'paired',
      inputValue: inputRange?.formatted || t('Dynamic Pricing'),
      outputValue: outputRange?.formatted || '-',
      inputUnit: tokenUnitLabel,
      outputUnit: tokenUnitLabel,
      cacheValue: cacheEntry?.formatted,
      cacheUnit: tokenUnitLabel,
      cacheWriteValue: cacheWriteEntry?.formatted,
      cacheWriteUnit: tokenUnitLabel,
    }
  }

  if (dynamicSummary && dynamicSummary.entries.length > 0) {
    const inputEntry =
      dynamicSummary.primaryEntries.find(
        (entry) => entry.field === 'inputPrice'
      ) ||
      dynamicSummary.primaryEntries[0] ||
      dynamicSummary.secondaryEntries[0]
    const outputEntry =
      dynamicSummary.primaryEntries.find(
        (entry) => entry.field === 'outputPrice'
      ) ||
      dynamicSummary.primaryEntries[1] ||
      dynamicSummary.secondaryEntries.find(
        (entry) => entry.field !== 'cacheReadPrice'
      )
    const cacheEntry = dynamicSummary.entries.find(
      (entry) => entry.field === 'cacheReadPrice'
    )
    const cacheWriteEntry =
      dynamicSummary.entries.find(
        (entry) => entry.field === 'cacheCreatePrice'
      ) ||
      dynamicSummary.entries.find(
        (entry) => entry.field === 'cacheCreate1hPrice'
      ) ||
      dynamicSummary.entries.find(
        (entry) => entry.field === 'cacheCreate12hPrice'
      )
    const hasTokenPrimary = dynamicSummary.entries.some(
      (entry) => entry.field === 'inputPrice' || entry.field === 'outputPrice'
    )

    if (!hasTokenPrimary && cacheEntry) {
      return {
        kind: 'single',
        label: t('Cache Read'),
        value: cacheEntry.formatted,
        unit: tokenUnitLabel,
      }
    }

    const getEntryUnit = (entry: typeof inputEntry) => {
      if (entry?.displayUnit === 'request') return t('request')
      if (entry?.displayUnit === 'custom') return entry.unit || ''
      return tokenUnitLabel
    }

    return {
      kind: 'paired',
      inputValue: inputEntry?.formatted || t('Dynamic Pricing'),
      outputValue: outputEntry?.formatted || '-',
      inputUnit: getEntryUnit(inputEntry),
      outputUnit: getEntryUnit(outputEntry),
      cacheValue: cacheEntry?.formatted,
      cacheUnit:
        cacheEntry?.displayUnit === 'token' ? tokenUnitLabel : undefined,
      cacheWriteValue: cacheWriteEntry?.formatted,
      cacheWriteUnit:
        cacheWriteEntry?.displayUnit === 'token' ? tokenUnitLabel : undefined,
    }
  }

  if (soraSummary) {
    return {
      kind: 'single',
      label: t('Billing'),
      value: stripTrailingZeros(soraSummary.tierPriceRange),
      unit: t('seconds'),
    }
  }

  if (!isTokenBased) {
    return {
      kind: 'paired',
      inputValue: formatRequestPrice(
        pricingModel,
        false,
        props.priceRate,
        props.usdExchangeRate,
        props.selectedGroup
      ),
      outputValue: '-',
      inputUnit: t('request'),
      outputUnit: '',
    }
  }

  return {
    kind: 'paired',
    inputValue: formatPrice(
      pricingModel,
      'input',
      props.tokenUnit,
      false,
      props.priceRate,
      props.usdExchangeRate,
      props.selectedGroup
    ),
    outputValue: formatPrice(
      pricingModel,
      'output',
      props.tokenUnit,
      false,
      props.priceRate,
      props.usdExchangeRate,
      props.selectedGroup
    ),
    inputUnit: tokenUnitLabel,
    outputUnit: tokenUnitLabel,
    cacheValue:
      props.model.cache_ratio != null
        ? formatPrice(
            pricingModel,
            'cache',
            props.tokenUnit,
            false,
            props.priceRate,
            props.usdExchangeRate,
            props.selectedGroup
          )
        : undefined,
    cacheUnit: props.model.cache_ratio != null ? tokenUnitLabel : undefined,
    cacheWriteValue:
      props.model.create_cache_ratio != null
        ? formatPrice(
            pricingModel,
            'create_cache',
            props.tokenUnit,
            false,
            props.priceRate,
            props.usdExchangeRate,
            props.selectedGroup
          )
        : undefined,
    cacheWriteUnit:
      props.model.create_cache_ratio != null ? tokenUnitLabel : undefined,
  }
}

function formatCardTokens(value?: number): string {
  if (value === undefined || !Number.isFinite(value) || value <= 0) return '-'
  for (const [divisor, suffix] of [
    [1e9, 'B'],
    [1e6, 'M'],
    [1e3, 'K'],
  ] as const) {
    if (value >= divisor) {
      return `${Number((value / divisor).toFixed(2))}${suffix}`
    }
  }
  return String(value)
}

function CatalogModelDiscountBadge(props: { isFree: boolean; ratio: number }) {
  const { t } = useTranslation()
  if (!props.isFree && !(props.ratio >= 0 && props.ratio < 1)) return null

  return (
    <span
      className={cn(
        'inline-flex h-[22px] shrink-0 flex-nowrap items-center gap-1 whitespace-nowrap rounded px-2 text-[11px] font-medium',
        props.isFree ? 'font-bold text-white' : 'text-[#8b5e00]'
      )}
      style={
        props.isFree
          ? {
              background:
                'linear-gradient(284deg, rgb(232, 210, 13) -9.23%, rgb(252, 184, 11) -4.09%, rgb(231, 110, 14) 12.83%, rgb(242, 119, 37) 52.07%, rgb(245, 113, 36) 99.75%)',
            }
          : {
              background:
                'linear-gradient(135deg, rgb(255, 249, 227) 0%, rgb(251, 238, 205) 50%, rgb(248, 212, 128) 100%)',
            }
      }
    >
      {props.isFree && (
        <img
          alt=''
          className='size-[10px] shrink-0'
          src='data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIxMCIgaGVpZ2h0PSIxMCIgZmlsbD0ibm9uZSI+PHBhdGggZD0iTTQuNDQ0IDQuMjkySC43NFY4LjcxYzAgLjM0NS4yOC42MjMuNjI2LjYyM2gzLjA3N3YtNS4wNFptLjQ5NCAwSDguNjRWOC43MWEuNjI1LjYyNSAwIDAgMS0uNjI3LjYyM0g0LjkzOHYtNS4wNFptLS40OTQtMi4zNjlILjYyM0EuNjI2LjYyNiAwIDAgMCAwIDIuNTV2LjcyN2MwIC4zNDcuMjc5LjYyNi42MjMuNjI2aDMuODJ2LTEuOThabS40OTQgMGgzLjgyYy4zNDUgMCAuNjIzLjI4LjYyMy42Mjd2LjcyN2EuNjI2LjYyNiAwIDAgMS0uNjIzLjYyNmgtMy44MnYtMS45OFptLS40OTQtLjUzNEwzLjEzLjI2MmExLjEwMyAxLjEwMyAwIDAgMC0xLjMzOC0uMDNsLjIxMy0uMTY3Yy0uMjY5LjIxLS40OTEuNjYyLS40OTEgMS4wMDh2LjYxMWgyLjkyOVYxLjM5Wm0uNDk0LS4wMjRMNi4wNTguMjk2Yy4zNDQtLjMzLjk1My0uMzk0IDEuMzU5LS4xNDRMNy4zNjQuMTJjLjI5NC4xOC41MzMuNjA4LjUzMy45NTN2LjYxMWgtMi45NnYtLjMxOVoiIGZpbGw9IiNmZmYiLz48L3N2Zz4='
        />
      )}
      {props.isFree
        ? t('Free pricing')
        : t('Model discount badge', {
            percent: Number(((1 - props.ratio) * 100).toFixed(1)),
            fold: Number((props.ratio * 10).toFixed(1)),
          })}
    </span>
  )
}

function CatalogModelCard(props: {
  model: PricingModel
  perf?: PerfModelSummary
  priceRate: number
  usdExchangeRate: number
  selectedGroup?: string
  usableGroup: PricingUsableGroup
  onOpen: () => void
  showUsageMetrics: boolean
}) {
  const { t } = useTranslation()
  const { copyToClipboard } = useCopyToClipboard()
  const modelIconKey = props.model.icon || props.model.developer_icon || props.model.vendor_icon
  const modelIcon = modelIconKey ? getLobeIcon(modelIconKey, 30) : null
  const initial = props.model.model_name?.charAt(0).toUpperCase() || '?'
  const modelTitle = getDisplayedModelName(props.model)
  const priceRows = usePriceRows({
    model: props.model,
    tokenUnit: TOKEN_UNIT,
    priceRate: props.priceRate,
    usdExchangeRate: props.usdExchangeRate,
    selectedGroup: props.selectedGroup,
    usableGroup: props.usableGroup,
  })
  const { effectiveRatio: displayGroupRatio, discountRatio } = getCatalogPricingRatios(
    props.model,
    props.selectedGroup,
    props.usableGroup
  )
  const isFree = isFreePricingModel(props.model, displayGroupRatio)
  const hasDiscount =
    isFree || (discountRatio >= 0 && discountRatio < 1)
  let availableVendors = props.model.available_vendors || []
  if (availableVendors.length === 0) {
    availableVendors = [
      {
        id: props.model.vendor_id || 0,
        name: props.model.vendor_name || '?',
        icon: props.model.vendor_icon,
      },
    ]
  }
  const visibleVendors = availableVendors.slice(0, 4)
  const hiddenVendors = availableVendors.slice(4)

  return (
    <article className='group bg-background hover:bg-muted/20 flex min-h-[260px] min-w-0 flex-col border-b p-4 transition-colors sm:min-h-[300px] lg:min-h-[340px] lg:border-r 2xl:p-5 dark:border-white/10 dark:hover:bg-white/[0.03]'>
      <div className='flex items-start justify-between gap-3'>
        <div className='flex min-w-0 items-start gap-3'>
          <div className='bg-muted/60 flex size-10 shrink-0 items-center justify-center rounded-lg dark:bg-white/5'>
            {modelIcon || (
              <span className='text-muted-foreground text-sm font-bold'>
                {initial}
              </span>
            )}
          </div>
          <div className='min-w-0'>
            <div className='flex min-w-0 flex-wrap items-center gap-1.5'>
              <button
                type='button'
                onClick={props.onOpen}
                className='focus-visible:ring-ring/50 max-w-full min-w-0 cursor-pointer rounded-sm text-left focus-visible:ring-2 focus-visible:outline-none'
              >
                <h2 className='text-foreground min-w-0 truncate font-mono text-base leading-5 font-semibold underline-offset-2 hover:underline'>
                  {modelTitle}
                </h2>
              </button>
            </div>
            <div className='text-muted-foreground mt-0.5 flex min-w-0 items-center gap-1.5 text-xs'>
              <span className='truncate font-mono'>
                {props.model.model_name}
              </span>
              <Button
                type='button'
                variant='ghost'
                size='icon-xs'
                title={t('Copy')}
                className='text-muted-foreground size-5'
                onClick={() => copyToClipboard(props.model.model_name || '')}
              >
                <ZenMuxCopyIcon />
              </Button>
            </div>
          </div>
        </div>

        <div className='flex shrink-0 items-center gap-1'>
          <Button
            type='button'
            variant='ghost'
            size='icon'
            title={t('Details')}
            aria-label={t('Details')}
            className='text-muted-foreground hover:text-foreground'
            onClick={props.onOpen}
          >
            <HugeiconsIcon icon={ArrowRight01Icon} strokeWidth={2} />
          </Button>
        </div>
      </div>

      {props.showUsageMetrics && (
        <div className='mt-3 flex flex-wrap items-center gap-x-3 gap-y-1'>
          <div className='grid min-w-0 flex-1 grid-cols-[minmax(0,0.38fr)_minmax(0,0.62fr)] gap-x-2 tabular-nums'>
            <div className='flex min-w-0 flex-wrap items-baseline gap-x-1'>
              <span className='text-foreground/85 text-lg leading-6 font-bold'>
                {formatCardTokens(props.model.usage_tokens)}
              </span>
              <span className='text-muted-foreground text-xs'>
                {t('Model plaza token unit')}
              </span>
            </div>
            <div className='flex min-w-0 flex-wrap items-baseline gap-x-1'>
              <span className='text-foreground/85 text-lg leading-6 font-bold'>
                {props.perf?.cache_rate !== undefined &&
                Number.isFinite(props.perf.cache_rate)
                  ? `${props.perf.cache_rate.toFixed(2)}%`
                  : '-'}
              </span>
              <span className='text-muted-foreground text-xs'>
                {t('Cache hit rate')}
              </span>
            </div>
          </div>
        </div>
      )}

      <div className='mt-3 flex h-[22px] justify-end'>
        {hasDiscount && (
          <CatalogModelDiscountBadge
            isFree={isFree}
            ratio={discountRatio}
          />
        )}
      </div>

      <p className='text-foreground/90 mt-1 line-clamp-2 min-h-[2.5rem] text-sm leading-5'>
        {props.model.description || t('No description available.')}
      </p>

      <div className='mt-4 grid min-w-0 grid-cols-1 gap-x-3 gap-y-2.5 sm:grid-cols-2 2xl:gap-x-5'>
        <InfoLine label={`${t('Input Types')}:`}>
          <TinyModalities modalities={props.model.input_modalities} />
        </InfoLine>
        <InfoLine label={`${t('Output Types')}:`}>
          <TinyModalities modalities={props.model.output_modalities} />
        </InfoLine>
        {priceRows.kind === 'paired' &&
          (priceRows.referenceImageValue || priceRows.referenceVideoValue ? (
            <>
              {priceRows.referenceImageValue && (
                <InfoLine
                  label={`${priceRows.referenceImageLabel || t('Reference image input')}:`}
                  valueClassName='truncate'
                >
                  <span
                    className={cn(
                      'font-mono font-medium',
                      hasDiscount && 'text-success'
                    )}
                  >
                    {priceRows.referenceImageFreeQuantity &&
                    priceRows.referenceImageFreeQuantity > 0
                      ? `${t('First')} ${priceRows.referenceImageFreeQuantity} ${priceRows.referenceImageUnit || t('Count')} ${t('free')}; ${t('then')} ${priceRows.referenceImageValue}/${priceRows.referenceImageUnit || t('Count')}`
                      : priceRows.referenceImageValue}
                  </span>
                  {priceRows.referenceImageUnit &&
                    !(
                      priceRows.referenceImageFreeQuantity &&
                      priceRows.referenceImageFreeQuantity > 0
                    ) && (
                      <span className='text-muted-foreground ml-1 text-xs'>
                        /{priceRows.referenceImageUnit}
                      </span>
                    )}
                </InfoLine>
              )}
              {priceRows.referenceVideoValue && (
                <InfoLine
                  label={`${priceRows.referenceVideoLabel || t('Reference video input')}:`}
                  valueClassName='truncate'
                >
                  <span
                    className={cn(
                      'font-mono font-medium',
                      hasDiscount && 'text-success'
                    )}
                  >
                    {priceRows.referenceVideoValue}
                  </span>
                  {priceRows.referenceVideoUnit && (
                    <span className='text-muted-foreground ml-1 text-xs'>
                      /{priceRows.referenceVideoUnit}
                    </span>
                  )}
                </InfoLine>
              )}
            </>
          ) : (
            <InfoLine
              label={`${priceRows.inputLabel || t('Input')}:`}
              valueClassName='truncate'
            >
              <span
                className={cn(
                  'font-mono font-medium',
                  hasDiscount && 'text-success'
                )}
              >
                {priceRows.inputFreeQuantity && priceRows.inputFreeQuantity > 0
                  ? `${t('First')} ${priceRows.inputFreeQuantity} ${priceRows.inputUnit || t('Count')} ${t('free')}; ${t('then')} ${priceRows.inputValue}/${priceRows.inputUnit || t('Count')}`
                  : priceRows.inputValue}
              </span>
              {priceRows.inputUnit && (
                <span className='text-muted-foreground ml-1 text-xs'>
                  /{priceRows.inputUnit}
                </span>
              )}
            </InfoLine>
          ))}
        {priceRows.kind === 'paired' && priceRows.textOutputValue && (
          <InfoLine
            label={`${priceRows.textOutputLabel || t('Text output')}:`}
            valueClassName='truncate'
          >
            <span
              className={cn(
                'font-mono font-medium',
                hasDiscount && 'text-success'
              )}
            >
              {priceRows.textOutputValue}
            </span>
            {priceRows.textOutputUnit && (
              <span className='text-muted-foreground ml-1 text-xs'>
                /{priceRows.textOutputUnit}
              </span>
            )}
          </InfoLine>
        )}
        {priceRows.kind === 'paired' && (
          <InfoLine
            label={`${priceRows.outputLabel || t('Output')}:`}
            valueClassName='truncate'
          >
            <span
              className={cn(
                'font-mono font-medium',
                hasDiscount && 'text-success'
              )}
            >
              {priceRows.outputValue}
            </span>
            {priceRows.outputUnit && (
              <span className='text-muted-foreground ml-1 text-xs'>
                /{priceRows.outputUnit}
              </span>
            )}
          </InfoLine>
        )}
        {priceRows.kind === 'paired' && priceRows.cacheValue && (
          <InfoLine label={`${t('Cache Read')}:`} valueClassName='truncate'>
            <span
              className={cn(
                'font-mono font-medium',
                hasDiscount && 'text-emerald-600 dark:text-emerald-400'
              )}
            >
              {priceRows.cacheValue}
            </span>
            {priceRows.cacheUnit && (
              <span className='text-muted-foreground ml-1 text-xs'>
                /{priceRows.cacheUnit}
              </span>
            )}
          </InfoLine>
        )}
        {priceRows.kind === 'paired' && priceRows.cacheWriteValue && (
          <InfoLine label={`${t('Cache Write')}:`} valueClassName='truncate'>
            <span
              className={cn(
                'font-mono font-medium',
                hasDiscount && 'text-emerald-600 dark:text-emerald-400'
              )}
            >
              {priceRows.cacheWriteValue}
            </span>
            {priceRows.cacheWriteUnit && (
              <span className='text-muted-foreground ml-1 text-xs'>
                /{priceRows.cacheWriteUnit}
              </span>
            )}
          </InfoLine>
        )}
        {priceRows.kind === 'single' && (
          <div className='min-w-0 sm:col-span-2'>
            <InfoLine label={`${priceRows.label}:`} valueClassName='truncate'>
              <span
                className={cn(
                  'font-mono font-medium',
                  hasDiscount && 'text-success'
                )}
              >
                {priceRows.value}
              </span>
              {priceRows.unit && (
                <span className='text-muted-foreground ml-1 text-xs'>
                  /{priceRows.unit}
                </span>
              )}
            </InfoLine>
          </div>
        )}
      </div>

      <div className='mt-auto grid min-w-0 grid-cols-1 gap-x-3 gap-y-2.5 pt-2.5 sm:grid-cols-2'>
        <InfoLine label={`${t('Context')}:`}>
          {props.model.context_length_display ||
            formatCardTokens(props.model.context_length)}
        </InfoLine>
        <InfoLine label={`${t('Max output')}:`}>
          {props.model.max_output_tokens_display ||
            formatCardTokens(props.model.max_output_tokens)}
        </InfoLine>
      </div>

      <div className='mt-2.5 grid min-w-0 grid-cols-1 gap-4 pt-2.5 sm:grid-cols-[minmax(0,1fr)_minmax(158px,50%)]'>
        <div className='min-w-0 space-y-2'>
          <div className='text-muted-foreground text-sm'>
            {t('Available from {{count}} providers', {
              count:
                props.model.available_vendors?.length ||
                (props.model.vendor_id ? 1 : 0),
            })}
          </div>
          <div className='flex min-w-0 items-center gap-1.5'>
            {visibleVendors.map((vendor) => (
              <div
                key={vendor.id}
                title={vendor.name}
                className='bg-muted/60 flex size-5 shrink-0 items-center justify-center rounded-full dark:bg-white/5'
              >
                {vendor.icon ? (
                  getLobeIcon(vendor.icon, 16)
                ) : (
                  <span className='text-muted-foreground text-[10px] font-semibold'>
                    {vendor.name.charAt(0)}
                  </span>
                )}
              </div>
            ))}
            {hiddenVendors.length > 0 && (
              <TooltipProvider delay={0}>
                <Tooltip>
                  <TooltipTrigger
                    render={
                      <span
                        tabIndex={0}
                        aria-label={`+${hiddenVendors.length}`}
                        className='text-muted-foreground inline-flex cursor-help items-center rounded px-0.5 text-xs outline-none focus-visible:ring-2 focus-visible:ring-blue-500/50'
                      />
                    }
                  >
                    +{hiddenVendors.length}
                  </TooltipTrigger>
                  <TooltipContent
                    side='top'
                    className='border-border bg-popover text-popover-foreground max-w-64 p-2'
                  >
                    <div className='space-y-1'>
                      {hiddenVendors.map((vendor) => (
                        <div
                          key={vendor.id}
                          className='flex items-center gap-2 text-xs'
                        >
                          <span className='bg-muted/60 inline-flex size-5 shrink-0 items-center justify-center rounded-full dark:bg-white/5'>
                            {vendor.icon ? (
                              getLobeIcon(vendor.icon, 14)
                            ) : (
                              <span className='text-muted-foreground text-[10px] font-semibold'>
                                {vendor.name.charAt(0)}
                              </span>
                            )}
                          </span>
                          <span className='truncate'>{vendor.name}</span>
                        </div>
                      ))}
                    </div>
                  </TooltipContent>
                </Tooltip>
              </TooltipProvider>
            )}
          </div>
        </div>

        <div className='min-w-0 space-y-2'>
          <div className='flex items-center justify-between gap-2 text-xs'>
            <span className='text-muted-foreground truncate'>
              {formatCreatedTime(props.model.created_time)}
            </span>
            <span className='text-foreground shrink-0 font-mono tabular-nums'>
              {formatSuccessRate(props.perf?.success_rate)}
            </span>
          </div>
          <SuccessRateStrip perf={props.perf} />
        </div>
      </div>
    </article>
  )
}

function CatalogSkeleton(props: { viewMode: 'card' | 'table' }) {
  const filterIds = ['input', 'context', 'vendor', 'group', 'other']
  const cardIds = Array.from({ length: 9 }, (_, index) => `model-${index}`)
  const tableColumns = [
    { key: 'model', width: 220 },
    { key: 'provider', width: 110 },
    { key: 'input-type', width: 90 },
    { key: 'output-type', width: 90 },
    { key: 'input-price', width: 150 },
    { key: 'output-price', width: 160 },
    { key: 'context', width: 110 },
    { key: 'max-output', width: 100 },
  ]
  return (
    <div className='bg-background grid min-h-[calc(100svh-4rem)] grid-cols-1 lg:grid-cols-[248px_minmax(0,1fr)]'>
      <aside className='hidden border-r p-4 lg:block'>
        <div className='space-y-7'>
          {filterIds.map((id) => (
            <div key={id} className='space-y-2'>
              <Skeleton className='h-4 w-24' />
              <Skeleton className='h-8 w-full' />
              <Skeleton className='h-8 w-full' />
              <Skeleton className='h-8 w-4/5' />
            </div>
          ))}
        </div>
      </aside>
      <main className='min-w-0'>
        <div className='border-b px-5 py-7'>
          <Skeleton className='h-8 w-36' />
          <Skeleton className='mt-3 h-4 w-24' />
        </div>
        {props.viewMode === 'table' ? (
          <div className='overflow-x-auto rounded-md border'>
            <div className='bg-muted/30 flex min-w-[1050px] gap-6 border-b px-4 py-3'>
              {tableColumns.map(({ key, width }) => (
                <Skeleton
                  key={key}
                  className='h-4 shrink-0'
                  style={{ width }}
                />
              ))}
            </div>
            {cardIds.map((id) => (
              <div
                key={id}
                className='flex min-w-[1050px] items-center gap-6 border-b px-4 py-4 last:border-0'
              >
                {tableColumns.map(({ key, width }) => (
                  <Skeleton
                    key={key}
                    className='h-5 shrink-0'
                    style={{ width }}
                  />
                ))}
              </div>
            ))}
          </div>
        ) : (
          <div className='grid min-w-0 grid-cols-1 xl:grid-cols-3'>
            {cardIds.map((id) => (
              <div key={id} className='min-w-0 space-y-4 border-r border-b p-5'>
                <Skeleton className='h-10 w-3/4' />
                <Skeleton className='h-10 w-full' />
                <Skeleton className='h-16 w-full' />
                <Skeleton className='h-8 w-full' />
              </div>
            ))}
          </div>
        )}
      </main>
    </div>
  )
}

type CatalogTablePriceColumn = {
  id: string
  label: string
  group: 'input' | 'output' | 'cache' | 'media' | 'usage' | 'tools'
  toolName?: string
}

function getCatalogTableDynamicEntries(
  model: PricingModel,
  options: {
    priceRate: number
    usdExchangeRate: number
    selectedGroup?: string
    usableGroup: PricingUsableGroup
  }
): DynamicPriceEntry[] {
  const pricingModel = {
    ...model,
    enable_groups: getAvailableGroups(model, options.usableGroup),
  }
  const taskPricingVariant = pricingModel.billing_plugin_variants?.find(
    (variant) =>
      variant.billing_mode === 'tiered_expr' &&
      Boolean(variant.billing_expr) &&
      Object.keys(variant.billing_usage_schema ?? {}).length > 0
  )
  const effectivePricingModel = taskPricingVariant
    ? withPluginPricing(pricingModel, taskPricingVariant)
    : pricingModel
  return (
    getDynamicPricingSummary(effectivePricingModel, {
      tokenUnit: TOKEN_UNIT,
      priceRate: options.priceRate,
      usdExchangeRate: options.usdExchangeRate,
      groupRatioMultiplier: getDynamicDisplayGroupRatio(
        pricingModel,
        options.selectedGroup
      ),
    })?.entries ?? []
  )
}

function getCatalogTablePriceColumns(
  models: PricingModel[],
  options: {
    priceRate: number
    usdExchangeRate: number
    selectedGroup?: string
    usableGroup: PricingUsableGroup
  },
  t: (key: string) => string,
  language: string
): CatalogTablePriceColumn[] {
  const columns = new Map<string, CatalogTablePriceColumn>()
  const add = (column: CatalogTablePriceColumn) => {
    if (!columns.has(column.id)) columns.set(column.id, column)
  }

  add({ id: 'input', label: t('Input'), group: 'input' })
  add({ id: 'output', label: t('Output'), group: 'output' })
  const cachePriceLabels: Record<string, string> = {
    cacheReadPrice: t('General Cache Read'),
    cacheCreatePrice: t('General Cache Write'),
    imageCachePrice: t('Image Cache'),
    cacheCreate1hPrice: t('Cache Write (1h)'),
    cacheCreate12hPrice: t('Cache Write (12h)'),
  }

  for (const model of models) {
    const entries = getCatalogTableDynamicEntries(model, options)
    for (const entry of entries) {
      if (
        [
          'inputPrice',
          'outputPrice',
          'input_tokens',
          'prompt_tokens',
          'output_tokens',
          'completion_tokens',
          'text_output_tokens',
          'video_output_tokens',
          'fixedPrice',
          'characters',
        ].includes(entry.field)
      ) {
        continue
      }
      const definition = model.billing_usage_schema?.[entry.field]
      const label =
        cachePriceLabels[entry.field] ||
        (definition?.description
          ? taskPriceLabel(definition.description, entry.field, language)
          : t(entry.label))
      let group: CatalogTablePriceColumn['group'] = 'usage'
      if (/cache/i.test(entry.field)) {
        group = 'cache'
      } else if (/image|audio|video/i.test(entry.field)) {
        group = 'media'
      } else if (/input|prompt/i.test(entry.field)) {
        group = 'input'
      } else if (/output|completion|generated/i.test(entry.field)) {
        group = 'output'
      }
      add({ id: entry.field, label, group })
    }

    if (model.cache_ratio != null) {
      add({
        id: 'cacheReadPrice',
        label: cachePriceLabels.cacheReadPrice,
        group: 'cache',
      })
    }
    if (model.create_cache_ratio != null) {
      add({
        id: 'cacheCreatePrice',
        label: cachePriceLabels.cacheCreatePrice,
        group: 'cache',
      })
    }
    if (model.image_ratio != null) {
      add({ id: 'image_ratio', label: t('Image input'), group: 'media' })
    }
    if (model.audio_ratio != null) {
      add({ id: 'audio_input_ratio', label: t('Audio input'), group: 'media' })
    }
    if (model.audio_ratio != null && model.audio_completion_ratio != null) {
      add({
        id: 'audio_output_ratio',
        label: t('Audio output'),
        group: 'media',
      })
    }
    for (const tool of getPricingToolPrices(model)) {
      add({
        id: `tool:${tool.name}`,
        label: t(tool.label),
        group: 'tools',
        toolName: tool.name,
      })
    }
  }

  return [...columns.values()]
}

function CatalogTablePriceCell(props: {
  value?: string
  unit?: string
  freeQuantity?: number
  discounted: boolean
  emptyAsDash?: boolean
}) {
  const { t } = useTranslation()
  if (!props.value && !props.emptyAsDash) return null
  const unit = props.unit || t('Count')
  const hasFreeQuantity = Number(props.freeQuantity) > 0
  return (
    <div className='min-w-[100px] text-right tabular-nums'>
      <span
        className={cn(
          'block whitespace-nowrap font-mono text-xs font-semibold',
          props.discounted && 'text-success'
        )}
      >
        {props.value || '-'}
      </span>
      {hasFreeQuantity && (
        <span className='text-muted-foreground block text-[10px] whitespace-nowrap'>
          {t('First')} {props.freeQuantity} {unit} {t('free')}
        </span>
      )}
      {props.unit && (
        <span className='text-muted-foreground block text-[10px] whitespace-nowrap'>
          /{props.unit}
        </span>
      )}
    </div>
  )
}

function getCatalogDynamicEntryUnit(
  entry: DynamicPriceEntry,
  model: PricingModel,
  language: string,
  t: (key: string) => string
): string | undefined {
  if (entry.displayUnit === 'token') {
    return TOKEN_UNIT === 'K' ? '1K tokens' : '1M tokens'
  }
  if (entry.displayUnit === 'request') return t('request')
  const definition = model.billing_usage_schema?.[entry.field]
  if (entry.unitLabel) {
    return taskPriceLabel(entry.unitLabel, entry.unit || entry.field, language)
  }
  if (entry.unit === 'second') return t('seconds')
  if (entry.unit === 'count') return t('Count')
  return entry.unit
    ? taskPriceLabel(definition?.unitLabel, entry.unit, language) || entry.unit
    : undefined
}

function CatalogModelTableRow(props: {
  model: PricingModel
  perf?: PerfModelSummary
  priceColumns: CatalogTablePriceColumn[]
  priceRate: number
  usdExchangeRate: number
  selectedGroup?: string
  usableGroup: PricingUsableGroup
  onOpen: () => void
  showUsageMetrics: boolean
}) {
  const { t, i18n } = useTranslation()
  const priceOptions = {
    priceRate: props.priceRate,
    usdExchangeRate: props.usdExchangeRate,
    selectedGroup: props.selectedGroup,
    usableGroup: props.usableGroup,
  }
  const priceRows = usePriceRows({
    model: props.model,
    tokenUnit: TOKEN_UNIT,
    ...priceOptions,
  })
  const dynamicEntries = getCatalogTableDynamicEntries(
    props.model,
    priceOptions
  )
  const dynamicEntryMap = new Map(
    dynamicEntries.map((entry) => [entry.field, entry])
  )
  const effectiveModel = {
    ...props.model,
    enable_groups: getAvailableGroups(props.model, props.usableGroup),
  }
  const { effectiveRatio: displayGroupRatio, discountRatio } = getCatalogPricingRatios(
    effectiveModel,
    props.selectedGroup,
    props.usableGroup
  )
  const isFree = isFreePricingModel(props.model, displayGroupRatio)
  const hasDiscount =
    isFree || (discountRatio >= 0 && discountRatio < 1)
  const modelIconKey = props.model.icon || props.model.developer_icon || props.model.vendor_icon
  const modelIcon = modelIconKey ? getLobeIcon(modelIconKey, 24) : null
  const initial = props.model.model_name?.charAt(0).toUpperCase() || '?'
  const modelTitle = getDisplayedModelName(props.model)
  const vendors = props.model.available_vendors?.length
    ? props.model.available_vendors
    : []
  const vendorNames = vendors.map((vendor) => vendor.name).filter(Boolean)
  const providerName = vendorNames[0] ||
    props.model.vendor_name ||
    props.model.developer_name ||
    '-'
  const providerCount = vendors.length || (props.model.vendor_id ? 1 : 0)

  const renderPriceColumn = (column: CatalogTablePriceColumn) => {
    if (column.id === 'input') {
      if (priceRows.kind === 'single') {
        if (
          priceRows.label === t('Cache Read') &&
          dynamicEntryMap.has('cacheReadPrice')
        ) {
          return null
        }
        return (
          <CatalogTablePriceCell
            value={priceRows.value}
            unit={priceRows.unit}
            discounted={hasDiscount}
          />
        )
      }
      const hasReferencePrice =
        priceRows.referenceImageValue || priceRows.referenceVideoValue
      return hasReferencePrice ? (
        <div className='space-y-1'>
          {priceRows.referenceImageValue && (
            <CatalogTablePriceCell
              value={priceRows.referenceImageValue}
              unit={priceRows.referenceImageUnit}
              freeQuantity={priceRows.referenceImageFreeQuantity}
              discounted={hasDiscount}
            />
          )}
          {priceRows.referenceVideoValue && (
            <CatalogTablePriceCell
              value={priceRows.referenceVideoValue}
              unit={priceRows.referenceVideoUnit}
              discounted={hasDiscount}
            />
          )}
        </div>
      ) : (
        <CatalogTablePriceCell
          value={priceRows.inputValue}
          unit={priceRows.inputUnit}
          freeQuantity={priceRows.inputFreeQuantity}
          discounted={hasDiscount}
          emptyAsDash
        />
      )
    }

    if (column.id === 'output') {
      if (priceRows.kind === 'single') return null
      return (
        <div className='space-y-1'>
          {priceRows.textOutputValue && (
            <CatalogTablePriceCell
              value={priceRows.textOutputValue}
              unit={priceRows.textOutputUnit}
              discounted={hasDiscount}
            />
          )}
          <CatalogTablePriceCell
            value={priceRows.outputValue}
            unit={priceRows.outputUnit}
            discounted={hasDiscount}
            emptyAsDash
          />
        </div>
      )
    }

    if (column.id.startsWith('tool:')) {
      const tool = getPricingToolPrices(props.model).find(
        (item) => item.name === column.toolName
      )
      return tool ? (
        <CatalogTablePriceCell
          value={`${formatToolPrice(tool.price_per_1k, displayGroupRatio)}/${t('1K calls')}`}
          discounted={hasDiscount}
        />
      ) : null
    }

    const entry = dynamicEntryMap.get(column.id)
    if (entry) {
      return (
        <CatalogTablePriceCell
          value={entry.formatted}
          unit={getCatalogDynamicEntryUnit(
            entry,
            props.model,
            i18n.language,
            t
          )}
          freeQuantity={entry.freeQuantity}
          discounted={hasDiscount}
        />
      )
    }

    if (column.id === 'cacheReadPrice' && priceRows.kind === 'paired') {
      return (
        <CatalogTablePriceCell
          value={priceRows.cacheValue}
          unit={priceRows.cacheUnit}
          discounted={hasDiscount}
          emptyAsDash
        />
      )
    }
    if (column.id === 'cacheCreatePrice' && priceRows.kind === 'paired') {
      return (
        <CatalogTablePriceCell
          value={priceRows.cacheWriteValue}
          unit={priceRows.cacheWriteUnit}
          discounted={hasDiscount}
          emptyAsDash
        />
      )
    }

    const tokenUnit = TOKEN_UNIT
    if (column.id === 'image_ratio' && props.model.image_ratio != null) {
      return (
        <CatalogTablePriceCell
          value={formatPrice(
            effectiveModel,
            'image',
            tokenUnit,
            false,
            props.priceRate,
            props.usdExchangeRate,
            props.selectedGroup
          )}
          unit={tokenUnit === 'K' ? '1K tokens' : '1M tokens'}
          discounted={hasDiscount}
        />
      )
    }
    if (column.id === 'audio_input_ratio' && props.model.audio_ratio != null) {
      return (
        <CatalogTablePriceCell
          value={formatPrice(
            effectiveModel,
            'audio_input',
            tokenUnit,
            false,
            props.priceRate,
            props.usdExchangeRate,
            props.selectedGroup
          )}
          unit={tokenUnit === 'K' ? '1K tokens' : '1M tokens'}
          discounted={hasDiscount}
        />
      )
    }
    if (
      column.id === 'audio_output_ratio' &&
      props.model.audio_ratio != null &&
      props.model.audio_completion_ratio != null
    ) {
      return (
        <CatalogTablePriceCell
          value={formatPrice(
            effectiveModel,
            'audio_output',
            tokenUnit,
            false,
            props.priceRate,
            props.usdExchangeRate,
            props.selectedGroup
          )}
          unit={tokenUnit === 'K' ? '1K tokens' : '1M tokens'}
          discounted={hasDiscount}
        />
      )
    }

    return null
  }

  return (
    <TableRow className='align-middle'>
      <TableCell className='bg-background sticky left-0 z-10 max-w-[280px] min-w-[240px] border-r py-3 shadow-[4px_0_8px_-8px_color-mix(in_oklch,var(--foreground)_45%,transparent)]'>
        <div className='flex min-w-0 items-center gap-2.5'>
          <div className='bg-muted/60 flex size-8 shrink-0 items-center justify-center rounded-md dark:bg-white/5'>
            {modelIcon || (
              <span className='text-muted-foreground text-xs font-bold'>
                {initial}
              </span>
            )}
          </div>
          <div className='min-w-0'>
            <button
              type='button'
              onClick={props.onOpen}
              title={modelTitle}
              className='text-foreground block max-w-full truncate text-left font-mono text-sm font-semibold underline-offset-2 hover:underline focus-visible:rounded-sm focus-visible:outline-2'
            >
              {modelTitle}
            </button>
            <span className='text-muted-foreground block truncate font-mono text-xs'>
              {props.model.model_name}
            </span>
          </div>
        </div>
      </TableCell>
      <TableCell className='border-border/60 min-w-[140px] border-r'>
        <span
          className='text-foreground block truncate text-xs'
          title={vendorNames.join(', ') || providerName}
        >
          {providerName}
        </span>
        {providerCount > 1 && (
          <span className='text-muted-foreground block text-[10px]'>
            {t('Available from {{count}} providers', { count: providerCount })}
          </span>
        )}
      </TableCell>
      {props.priceColumns.map((column) => (
        <TableCell
          key={column.id}
          className='border-border/60 min-w-[148px] border-r px-3 py-2'
        >
          {renderPriceColumn(column)}
        </TableCell>
      ))}
      <TableCell className='border-border/60 min-w-[100px] border-r text-right text-xs tabular-nums'>
        {props.model.context_length_display ||
          formatCardTokens(props.model.context_length)}
      </TableCell>
      <TableCell className='border-border/60 min-w-[100px] border-r text-right text-xs tabular-nums'>
        {props.model.max_output_tokens_display ||
          formatCardTokens(props.model.max_output_tokens)}
      </TableCell>
      <TableCell className='border-border/60 min-w-[112px] border-r'>
        <CatalogModelDiscountBadge isFree={isFree} ratio={discountRatio} />
      </TableCell>
      {props.showUsageMetrics && (
        <TableCell className='border-border/60 min-w-[114px] border-r'>
          <div className='flex flex-col gap-1 text-xs tabular-nums'>
            <span>
              <span className='text-muted-foreground'>
                {t('Success rate')}:{' '}
              </span>
              {formatSuccessRate(props.perf?.success_rate)}
            </span>
            <span>
              <span className='text-muted-foreground'>
                {t('Cache hit rate')}:{' '}
              </span>
              {props.perf?.cache_rate !== undefined &&
              Number.isFinite(props.perf.cache_rate)
                ? `${props.perf.cache_rate.toFixed(2)}%`
                : '-'}
            </span>
          </div>
        </TableCell>
      )}
    </TableRow>
  )
}

function CatalogModelTable(props: {
  models: PricingModel[]
  columnModels: PricingModel[]
  perfMap: Map<string, PerfModelSummary>
  priceRate: number
  usdExchangeRate: number
  selectedGroup?: string
  usableGroup: PricingUsableGroup
  onModelClick: (modelName: string) => void
  showUsageMetrics: boolean
}) {
  const { t, i18n } = useTranslation()
  const priceColumns = getCatalogTablePriceColumns(
    props.columnModels,
    props,
    t,
    i18n.language
  )
  const groupedPriceColumns = [
    {
      id: 'input',
      label: t('Input'),
      columns: priceColumns.filter((column) => column.group === 'input'),
    },
    {
      id: 'output',
      label: t('Output'),
      columns: priceColumns.filter((column) => column.group === 'output'),
    },
    {
      id: 'cache',
      label: t('Cache'),
      columns: priceColumns.filter((column) => column.group === 'cache'),
    },
    {
      id: 'media',
      label: t('Modality'),
      columns: priceColumns.filter((column) => column.group === 'media'),
    },
    {
      id: 'usage',
      label: t('Usage'),
      columns: priceColumns.filter((column) => column.group === 'usage'),
    },
    {
      id: 'tools',
      label: t('Tools'),
      columns: priceColumns.filter((column) => column.group === 'tools'),
    },
  ].filter((group) => group.columns.length > 0)
  const displayPriceColumns = groupedPriceColumns.flatMap(
    (group) => group.columns
  )
  const trailingColumns = [
    { id: 'context', label: t('Context'), className: 'min-w-[100px]' },
    { id: 'max-output', label: t('Max output'), className: 'min-w-[100px]' },
    { id: 'discount', label: t('Discount'), className: 'min-w-[112px]' },
    ...(props.showUsageMetrics
      ? [
          {
            id: 'performance',
            label: t('Performance'),
            className: 'min-w-[114px]',
          },
        ]
      : []),
  ]

  return (
    <Table
      aria-label={t('Models')}
      className='min-w-max border-separate border-spacing-0'
    >
      <TableHeader className='bg-muted'>
        <TableRow className='hover:bg-transparent'>
          <TableHead
            rowSpan={2}
            className='bg-muted sticky left-0 z-30 min-w-[240px] border-r'
          >
            {t('Model')}
          </TableHead>
          <TableHead
            rowSpan={2}
            className='border-border/60 min-w-[140px] border-r'
          >
            {t('Provider')}
          </TableHead>
          {groupedPriceColumns.map((group) => (
            <TableHead
              key={group.id}
              colSpan={group.columns.length}
              className='border-border/60 border-r border-b text-center'
            >
              {group.label}
            </TableHead>
          ))}
          {trailingColumns.map((column) => (
            <TableHead
              key={column.id}
              rowSpan={2}
              className={cn(
                column.className,
                'border-r border-border/60 text-right'
              )}
            >
              {column.label}
            </TableHead>
          ))}
        </TableRow>
        <TableRow className='hover:bg-transparent'>
          {displayPriceColumns.map((column) => (
            <TableHead
              key={column.id}
              className='border-border/60 min-w-[148px] border-r text-right text-xs'
            >
              {column.label}
            </TableHead>
          ))}
        </TableRow>
      </TableHeader>
      <TableBody>
        {props.models.map((model) => (
          <CatalogModelTableRow
            key={model.model_name}
            model={model}
            perf={props.perfMap.get(model.model_name || '')}
            priceColumns={displayPriceColumns}
            priceRate={props.priceRate}
            usdExchangeRate={props.usdExchangeRate}
            selectedGroup={props.selectedGroup}
            usableGroup={props.usableGroup}
            onOpen={() => props.onModelClick(model.model_name || '')}
            showUsageMetrics={props.showUsageMetrics}
          />
        ))}
      </TableBody>
    </Table>
  )
}

function getModelSquareTheme(
  status: Record<string, unknown> | null | undefined
): 'catalog' | 'classic' {
  return status?.model_square_theme === 'classic' ? 'classic' : 'catalog'
}

export function Pricing() {
  const { status } = useStatus()

  if (getModelSquareTheme(status) === 'classic') {
    return <ClassicPricing />
  }

  return <CatalogPricing />
}

function CatalogPricing() {
  const { t } = useTranslation()
  const { status } = useStatus()
  const showUsageMetrics = status?.model_square_show_usage_metrics === true
  const [viewMode, setViewMode] = useDataTableViewMode({
    storageKey: 'model-square-view-mode',
    defaultMode: DATA_TABLE_VIEW_MODES.CARD,
  })
  const navigate = useNavigate()
  const [searchInput, setSearchInput] = useState('')
  const [inputFilter, setInputFilter] = useState<string>(FILTER_ALL)
  const [contextLengthFilter, setContextLengthFilter] = useState(0)
  const [outputFilter, setOutputFilter] = useState<string>(FILTER_ALL)
  const [vendorFilter, setVendorFilter] = useState<string>(FILTER_ALL)
  const [groupFilter, setGroupFilter] = useState<string>(FILTER_ALL)
  const [priceFilter, setPriceFilter] = useState<CatalogPriceFilter>('all')
  const [mobileFiltersOpen, setMobileFiltersOpen] = useState(false)
  const [sortBy, setSortBy] = useState<CatalogSort>('newest')
  const [sidebarSectionOpen, setSidebarSectionOpen] = useState<
    Record<SidebarSectionId, boolean>
  >({
    input: true,
    vendor: true,
    group: true,
  })
  const [visibleState, setVisibleState] = useState({
    filterKey: '',
    count: LOAD_BATCH_SIZE,
  })
  const sentinelRef = useRef<HTMLDivElement | null>(null)

  const handleModelClick = useCallback(
    (modelName: string) => {
      if (!modelName) return
      navigate({
        to: '/pricing/$modelId',
        params: { modelId: modelName },
      })
    },
    [navigate]
  )

  const {
    models,
    vendors,
    usableGroup,
    isLoading,
    priceRate,
    usdExchangeRate,
  } = usePricingData()

  const contextLengths = useMemo(
    () =>
      [
        ...new Set(
          models
            .map(getModelContextLength)
            .filter((value) => Number.isFinite(value) && value > 0)
        ),
      ].sort((a, b) => a - b),
    [models]
  )

  useEffect(() => {
    if (
      !isLoading &&
      contextLengthFilter > 0 &&
      !contextLengths.includes(contextLengthFilter)
    ) {
      setContextLengthFilter(0)
    }
  }, [contextLengths, contextLengthFilter, isLoading])

  const perfQuery = useQuery({
    queryKey: ['perf-metrics-summary', 24],
    queryFn: () => getPerfMetricsSummary(24),
    staleTime: 60 * 1000,
    retry: false,
  })

  const perfMap = useMemo(() => {
    const map = new Map<string, PerfModelSummary>()
    for (const model of perfQuery.data?.data?.models ?? []) {
      map.set(model.model_name, model)
    }
    return map
  }, [perfQuery.data])

  const inputOptions = useMemo(
    () => buildModalityOptions(models, 'input_modalities'),
    [models]
  )
  const outputOptions = useMemo(
    () => buildModalityOptions(models, 'output_modalities'),
    [models]
  )
  const vendorOptions = useMemo(
    () => buildVendorOptions(models, vendors),
    [models, vendors]
  )
  const groupOptions = useMemo(
    () => buildGroupOptions(models, usableGroup),
    [models, usableGroup]
  )

  const outputCounts = useMemo(
    () =>
      Object.fromEntries(
        outputOptions.map((option) => [option.value, option.count])
      ),
    [outputOptions]
  )

  const searchQuery = searchInput.trim().toLowerCase()
  const filteredModels = useMemo(() => {
    return models
      .filter((model) => {
        if (searchQuery && !getSearchText(model).includes(searchQuery)) {
          return false
        }
        if (!hasModality(model, 'input_modalities', inputFilter)) {
          return false
        }
        if (
          contextLengthFilter > 0 &&
          getModelContextLength(model) < contextLengthFilter
        ) {
          return false
        }
        if (!hasModality(model, 'output_modalities', outputFilter)) {
          return false
        }
        if (
          vendorFilter !== FILTER_ALL &&
          !(model.available_vendors || []).some(
            (vendor) => String(vendor.id) === vendorFilter
          ) &&
          String(model.vendor_id || '') !== vendorFilter
        ) {
          return false
        }
        if (
          groupFilter !== FILTER_ALL &&
          !isModelAvailableInGroup(model, groupFilter)
        ) {
          return false
        }
        const { effectiveRatio, discountRatio } = getCatalogPricingRatios(
          model,
          groupFilter,
          usableGroup
        )
        const isFree = isFreePricingModel(model, effectiveRatio)
        if (priceFilter === 'free' && !isFree) return false
        if (
          priceFilter === 'discount' &&
          (isFree || !(discountRatio > 0 && discountRatio < 1))
        ) {
          return false
        }
        return true
      })
      .sort((left, right) => {
        let result = 0

        if (sortBy === 'name-asc') {
          result = getDisplayedModelName(left).localeCompare(
            getDisplayedModelName(right)
          )
        } else if (
          sortBy === 'price-asc' ||
          sortBy === 'price-desc' ||
          sortBy === 'input-price-asc' ||
          sortBy === 'input-price-desc' ||
          sortBy === 'output-price-asc' ||
          sortBy === 'output-price-desc' ||
          sortBy === 'request-price-asc' ||
          sortBy === 'request-price-desc'
        ) {
          let sortKind: 'input' | 'output' | 'request' = 'input'
          if (sortBy.startsWith('output')) sortKind = 'output'
          if (sortBy.startsWith('request')) sortKind = 'request'
          const sortDirection =
            sortBy.endsWith('desc') || sortBy === 'price-desc' ? 'desc' : 'asc'
          result = compareNullableNumbers(
            getCatalogSortPrice(left, groupFilter, usableGroup, sortKind),
            getCatalogSortPrice(right, groupFilter, usableGroup, sortKind),
            sortDirection
          )
        } else if (sortBy === 'latency-asc') {
          const leftLatency = perfMap.get(left.model_name)?.avg_latency_ms
          const rightLatency = perfMap.get(right.model_name)?.avg_latency_ms
          result = compareNullableNumbers(
            Number.isFinite(leftLatency) && Number(leftLatency) > 0
              ? Number(leftLatency)
              : null,
            Number.isFinite(rightLatency) && Number(rightLatency) > 0
              ? Number(rightLatency)
              : null,
            'asc'
          )
        } else {
          result = sortByCreatedTime(left, right)
        }

        return result || sortByCreatedTime(left, right)
      })
  }, [
    contextLengthFilter,
    groupFilter,
    inputFilter,
    models,
    outputFilter,
    perfMap,
    priceFilter,
    searchQuery,
    sortBy,
    usableGroup,
    vendorFilter,
  ])

  const filterKey = [
    searchQuery,
    inputFilter,
    outputFilter,
    vendorFilter,
    groupFilter,
    contextLengthFilter,
    priceFilter,
    sortBy,
  ].join('|')

  const visibleCount =
    visibleState.filterKey === filterKey ? visibleState.count : LOAD_BATCH_SIZE

  useEffect(() => {
    const sentinel = sentinelRef.current
    if (!sentinel) return

    const observer = new IntersectionObserver(
      (entries) => {
        const entry = entries[0]
        if (!entry?.isIntersecting) return
        setVisibleState((current) => {
          const currentCount =
            current.filterKey === filterKey ? current.count : LOAD_BATCH_SIZE
          return {
            filterKey,
            count: Math.min(
              currentCount + LOAD_BATCH_SIZE,
              filteredModels.length
            ),
          }
        })
      },
      { rootMargin: '640px 0px' }
    )

    observer.observe(sentinel)
    return () => observer.disconnect()
  }, [filterKey, filteredModels.length])

  const visibleModels = filteredModels.slice(0, visibleCount)
  const hasActiveFilters =
    Boolean(searchQuery) ||
    inputFilter !== FILTER_ALL ||
    contextLengthFilter > 0 ||
    outputFilter !== FILTER_ALL ||
    vendorFilter !== FILTER_ALL ||
    groupFilter !== FILTER_ALL ||
    priceFilter !== 'all'

  const clearFilters = useCallback(() => {
    setSearchInput('')
    setInputFilter(FILTER_ALL)
    setContextLengthFilter(0)
    setOutputFilter(FILTER_ALL)
    setVendorFilter(FILTER_ALL)
    setGroupFilter(FILTER_ALL)
    setPriceFilter('all')
  }, [])

  const setSidebarSectionExpanded = useCallback(
    (section: SidebarSectionId, open: boolean) => {
      setSidebarSectionOpen((current) => ({
        ...current,
        [section]: open,
      }))
    },
    []
  )

  if (isLoading) {
    return (
      <PublicLayout stickyHeader showMainContainer={false}>
        <CatalogSkeleton viewMode={viewMode} />
      </PublicLayout>
    )
  }

  return (
    <PublicLayout stickyHeader showMainContainer={false}>
      <PageTransition className='bg-background text-foreground min-h-svh'>
        <div className='grid min-h-[calc(100svh-var(--app-header-height,3rem))] grid-cols-1 lg:grid-cols-[248px_minmax(0,1fr)]'>
          <aside className='bg-background/95 hidden border-b p-4 lg:sticky lg:top-[var(--app-header-height,3rem)] lg:block lg:h-[calc(100svh-var(--app-header-height,3rem))] lg:overflow-y-auto lg:border-r lg:border-b-0'>
            <div className='space-y-7'>
              <FilterSection
                title={t('Input Types')}
                options={inputOptions}
                value={inputFilter}
                onChange={setInputFilter}
                allLabel={t('All')}
                allCount={models.length}
                open={sidebarSectionOpen.input}
                onOpenChange={(open) =>
                  setSidebarSectionExpanded('input', open)
                }
              />
              <ContextLengthFilter
                lengths={contextLengths}
                value={contextLengthFilter}
                onChange={setContextLengthFilter}
                onReset={() => setContextLengthFilter(0)}
              />
              <FilterSection
                title={t('Vendor')}
                options={vendorOptions}
                value={vendorFilter}
                onChange={setVendorFilter}
                allLabel={t('All')}
                allCount={vendorOptions.length}
                open={sidebarSectionOpen.vendor}
                onOpenChange={(open) =>
                  setSidebarSectionExpanded('vendor', open)
                }
                previewCount={FILTER_PREVIEW_COUNT}
              />
              <FilterSection
                title={t('Group')}
                options={groupOptions}
                value={groupFilter}
                onChange={setGroupFilter}
                allLabel={t('All')}
                allCount={groupOptions.length}
                open={sidebarSectionOpen.group}
                onOpenChange={(open) =>
                  setSidebarSectionExpanded('group', open)
                }
                previewCount={FILTER_PREVIEW_COUNT}
              />
              {hasActiveFilters && (
                <Button
                  type='button'
                  variant='outline'
                  size='sm'
                  className='w-full'
                  onClick={clearFilters}
                >
                  {t('Clear all filters')}
                </Button>
              )}
            </div>
          </aside>

          <main className='min-w-0'>
            <header className='border-b px-4 py-5 sm:px-6 lg:px-8'>
              <div className='flex flex-col gap-4 xl:flex-row xl:items-start xl:justify-between'>
                <div className='min-w-0'>
                  <h1 className='text-2xl leading-8 font-bold'>
                    {t('Models')}
                  </h1>
                  <p className='text-muted-foreground mt-1 text-sm'>
                    {t('{{count}} models', { count: models.length })}
                  </p>
                </div>

                <div className='flex w-full flex-wrap items-center gap-2 xl:w-auto xl:justify-end'>
                  <label className='border-border bg-background text-muted-foreground focus-within:ring-ring/20 flex h-8 min-w-[180px] flex-1 items-center rounded-[6px] border transition-colors focus-within:ring-2 sm:max-w-[220px] xl:flex-none'>
                    <ZenMuxSearchIcon className='ml-3 size-3.5 shrink-0' />
                    <input
                      type='text'
                      aria-label={t('Search models')}
                      value={searchInput}
                      onChange={(event) => setSearchInput(event.target.value)}
                      className='text-foreground h-full min-w-0 flex-1 bg-transparent px-2 text-sm outline-none'
                    />
                  </label>

                  <ToggleGroup
                    value={[priceFilter]}
                    onValueChange={(value) => {
                      const nextValue = value[0] as
                        | CatalogPriceFilter
                        | undefined
                      if (nextValue) setPriceFilter(nextValue)
                    }}
                    variant='default'
                    size='sm'
                    className='bg-muted/60 h-8 rounded-[6px] border p-0.5'
                  >
                    <ToggleGroupItem
                      value='all'
                      aria-label={t('All')}
                      className='aria-pressed:bg-background h-7 rounded-[4px] px-3 aria-pressed:shadow-sm'
                    >
                      {t('All')}
                    </ToggleGroupItem>
                    <ToggleGroupItem
                      value='discount'
                      aria-label={t('Discount')}
                      className='aria-pressed:bg-background h-7 rounded-[4px] px-3 aria-pressed:shadow-sm'
                    >
                      {t('Discount')}
                    </ToggleGroupItem>
                    <ToggleGroupItem
                      value='free'
                      aria-label={t('Free pricing')}
                      className='aria-pressed:bg-background h-7 rounded-[4px] px-3 aria-pressed:shadow-sm'
                    >
                      {t('Free pricing')}
                    </ToggleGroupItem>
                  </ToggleGroup>

                  <DropdownMenu>
                    <DropdownMenuTrigger
                      render={
                        <Button
                          type='button'
                          variant='outline'
                          size='sm'
                          className='h-8 rounded-[6px] px-3 text-sm font-normal'
                        />
                      }
                    >
                      <ZenMuxSortIcon data-icon='inline-start' />
                      {sortBy === 'newest' && t('Latest')}
                      {sortBy === 'name-asc' && t('Name (A-Z)')}
                      {(sortBy === 'price-asc' ||
                        sortBy === 'input-price-asc') &&
                        t('Input Price: Low to High')}
                      {(sortBy === 'price-desc' ||
                        sortBy === 'input-price-desc') &&
                        t('Input Price: High to Low')}
                      {sortBy === 'output-price-asc' &&
                        t('Output Price: Low to High')}
                      {sortBy === 'output-price-desc' &&
                        t('Output Price: High to Low')}
                      {sortBy === 'request-price-asc' &&
                        t('Per-request Price: Low to High')}
                      {sortBy === 'request-price-desc' &&
                        t('Per-request Price: High to Low')}
                      {sortBy === 'latency-asc' && t('Latency ↑')}
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align='end' className='min-w-36'>
                      <DropdownMenuGroup>
                        <DropdownMenuRadioGroup
                          value={sortBy}
                          onValueChange={(value) =>
                            setSortBy(value as CatalogSort)
                          }
                        >
                          <DropdownMenuRadioItem value='newest'>
                            {t('Latest')}
                          </DropdownMenuRadioItem>
                          <DropdownMenuRadioItem value='name-asc'>
                            {t('Name (A-Z)')}
                          </DropdownMenuRadioItem>
                          <DropdownMenuRadioItem value='input-price-asc'>
                            {t('Input Price: Low to High')}
                          </DropdownMenuRadioItem>
                          <DropdownMenuRadioItem value='input-price-desc'>
                            {t('Input Price: High to Low')}
                          </DropdownMenuRadioItem>
                          <DropdownMenuRadioItem value='output-price-asc'>
                            {t('Output Price: Low to High')}
                          </DropdownMenuRadioItem>
                          <DropdownMenuRadioItem value='output-price-desc'>
                            {t('Output Price: High to Low')}
                          </DropdownMenuRadioItem>
                          <DropdownMenuRadioItem value='request-price-asc'>
                            {t('Per-request Price: Low to High')}
                          </DropdownMenuRadioItem>
                          <DropdownMenuRadioItem value='request-price-desc'>
                            {t('Per-request Price: High to Low')}
                          </DropdownMenuRadioItem>
                          <DropdownMenuRadioItem value='latency-asc'>
                            {t('Latency ↑')}
                          </DropdownMenuRadioItem>
                        </DropdownMenuRadioGroup>
                      </DropdownMenuGroup>
                    </DropdownMenuContent>
                  </DropdownMenu>

                  <DataTableViewModeToggle
                    value={viewMode}
                    onChange={setViewMode}
                  />

                  <Button
                    type='button'
                    variant='outline'
                    size='icon-sm'
                    aria-label={t('Filter')}
                    title={t('Filter')}
                    className='relative h-8 w-8 shrink-0 rounded-[6px] lg:hidden'
                    onClick={() => setMobileFiltersOpen(true)}
                  >
                    <Filter className='size-3.5' />
                    {hasActiveFilters && (
                      <span className='bg-primary absolute -top-1 -right-1 size-2 rounded-full' />
                    )}
                  </Button>
                </div>
              </div>

              <div className='mt-5'>
                <TopModalityTabs
                  value={outputFilter}
                  counts={outputCounts}
                  total={models.length}
                  onChange={setOutputFilter}
                />
              </div>
            </header>

            <Sheet open={mobileFiltersOpen} onOpenChange={setMobileFiltersOpen}>
              <SheetContent
                side='right'
                className='w-[min(90vw,360px)] overflow-y-auto sm:max-w-md'
              >
                <SheetHeader className='border-b px-4 pt-4 pb-3'>
                  <SheetTitle>{t('Filter')}</SheetTitle>
                </SheetHeader>
                <div className='px-4 py-5'>
                  <div className='flex flex-col gap-7'>
                    <FilterSection
                      title={t('Input Types')}
                      options={inputOptions}
                      value={inputFilter}
                      onChange={setInputFilter}
                      allLabel={t('All')}
                      allCount={models.length}
                      open={sidebarSectionOpen.input}
                      onOpenChange={(open) =>
                        setSidebarSectionExpanded('input', open)
                      }
                    />
                    <ContextLengthFilter
                      lengths={contextLengths}
                      value={contextLengthFilter}
                      onChange={setContextLengthFilter}
                      onReset={() => setContextLengthFilter(0)}
                    />
                    <FilterSection
                      title={t('Vendor')}
                      options={vendorOptions}
                      value={vendorFilter}
                      onChange={setVendorFilter}
                      allLabel={t('All')}
                      allCount={vendorOptions.length}
                      open={sidebarSectionOpen.vendor}
                      onOpenChange={(open) =>
                        setSidebarSectionExpanded('vendor', open)
                      }
                      previewCount={FILTER_PREVIEW_COUNT}
                    />
                    <FilterSection
                      title={t('Group')}
                      options={groupOptions}
                      value={groupFilter}
                      onChange={setGroupFilter}
                      allLabel={t('All')}
                      allCount={groupOptions.length}
                      open={sidebarSectionOpen.group}
                      onOpenChange={(open) =>
                        setSidebarSectionExpanded('group', open)
                      }
                      previewCount={FILTER_PREVIEW_COUNT}
                    />
                    {hasActiveFilters && (
                      <Button
                        type='button'
                        variant='outline'
                        size='sm'
                        onClick={clearFilters}
                      >
                        {t('Clear all filters')}
                      </Button>
                    )}
                  </div>
                </div>
              </SheetContent>
            </Sheet>

            {filteredModels.length === 0 ? (
              <div className='flex min-h-[420px] flex-col items-center justify-center px-6 text-center'>
                <HugeiconsIcon
                  icon={SearchIcon}
                  strokeWidth={1.8}
                  className='text-muted-foreground/45 mb-3 size-10'
                />
                <h2 className='text-base font-semibold'>
                  {t('No models found')}
                </h2>
                <p className='text-muted-foreground mt-1 max-w-sm text-sm'>
                  {t('No models match your current filters.')}
                </p>
                {hasActiveFilters && (
                  <Button
                    type='button'
                    variant='outline'
                    size='sm'
                    className='mt-5'
                    onClick={clearFilters}
                  >
                    {t('Clear all filters')}
                  </Button>
                )}
              </div>
            ) : (
              <>
                {viewMode === DATA_TABLE_VIEW_MODES.CARD ? (
                  <div className='grid min-w-0 grid-cols-1 xl:grid-cols-3'>
                    <ModelSquareCarousel
                      items={
                        (status?.model_square_carousel as
                          | import('@/features/auth/types').ModelSquareCarouselItem[]
                          | undefined) ?? []
                      }
                    />
                    {visibleModels.map((model) => (
                      <CatalogModelCard
                        key={model.model_name}
                        model={model}
                        perf={perfMap.get(model.model_name || '')}
                        priceRate={priceRate}
                        usdExchangeRate={usdExchangeRate}
                        selectedGroup={groupFilter}
                        usableGroup={usableGroup}
                        onOpen={() => handleModelClick(model.model_name || '')}
                        showUsageMetrics={showUsageMetrics}
                      />
                    ))}
                  </div>
                ) : (
                  <div className='min-w-0 overflow-hidden rounded-md border'>
                    <CatalogModelTable
                      models={visibleModels}
                      columnModels={filteredModels}
                      perfMap={perfMap}
                      priceRate={priceRate}
                      usdExchangeRate={usdExchangeRate}
                      selectedGroup={groupFilter}
                      usableGroup={usableGroup}
                      onModelClick={handleModelClick}
                      showUsageMetrics={showUsageMetrics}
                    />
                  </div>
                )}

                <div
                  ref={sentinelRef}
                  className='text-muted-foreground flex h-20 items-center justify-center border-t text-sm'
                >
                  {visibleModels.length < filteredModels.length
                    ? t('Loading more...')
                    : t('{{count}} models shown', {
                        count: filteredModels.length,
                      })}
                </div>
              </>
            )}
          </main>
        </div>
      </PageTransition>
    </PublicLayout>
  )
}
