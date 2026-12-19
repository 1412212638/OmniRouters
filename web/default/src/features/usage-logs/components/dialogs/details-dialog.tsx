import type { TFunction } from 'i18next'
import {
  Copy,
  Check,
  Route,
  Settings2,
  AlertTriangle,
  Headphones,
  Monitor,
  Cloud,
  Globe,
  ShieldCheck,
  UserCog,
  Info,
  LogIn,
  ChevronDown,
  ChevronUp,
  X,
} from 'lucide-react'
import { useTranslation } from 'react-i18next'

import {
  CodeBlock,
  CodeBlockCopyButton,
} from '@/components/ai-elements/code-block'
import { StatusBadge, type StatusBadgeProps } from '@/components/status-badge'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import {
  Sheet,
  SheetClose,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { DynamicPricingBreakdown } from '@/features/pricing/components/dynamic-pricing-breakdown'
import { formatTierDisplayLabel } from '@/features/pricing/lib/tier-display-label'
import { useCopyToClipboard } from '@/hooks/use-copy-to-clipboard'
import { formatBillingCurrencyFromUSD } from '@/lib/currency'
import {
  formatLogQuota,
  formatTimestampToDate,
  formatTokens,
  formatUseTime,
} from '@/lib/format'
import { cn } from '@/lib/utils'

import { LOG_TYPE_ENUM } from '../../constants'
import type { UsageLog } from '../../data/schema'
import {
  parseLogOther,
  getParamOverrideActionLabel,
  parseAuditLine,
  decodeBillingExprB64,
  getTieredBillingSummary,
  getTaskUsageTokens,
  hasAnyCacheTokens,
  isViolationFeeLog,
  getResponseTimeColor,
  renderAuditContent,
} from '../../lib/format'
import {
  getLogTypeConfig,
  isPerCallBilling,
  isTimingLogType,
} from '../../lib/utils'
import { USAGE_BILLING_PATH, type LogOtherData } from '../../types'
import { ModelBadge } from '../model-badge'
import { RequestTracePanel } from './request-trace-panel'

// Maps a channel-update changed-field token (as recorded by the backend audit)
// to its i18n label key for display in the audit details.
const CHANNEL_FIELD_LABELS: Record<string, string> = {
  status: 'Status',
  models: 'Models',
  group: 'Group',
  type: 'Type',
  base_url: 'Base URL',
  key: 'Key',
}

function timingTextColorClass(
  variant: 'success' | 'warning' | 'danger'
): string {
  if (variant === 'success') return 'text-emerald-600'
  if (variant === 'warning') return 'text-amber-600'
  return 'text-rose-600'
}

function DetailRow(props: {
  label: React.ReactNode
  value: React.ReactNode
  mono?: boolean
  muted?: boolean
}) {
  return (
    <div className='grid min-w-0 grid-cols-[5.25rem_minmax(0,1fr)] gap-2 text-sm sm:grid-cols-[7rem_minmax(0,1fr)] sm:gap-3'>
      <span className='text-muted-foreground min-w-0 text-xs'>
        {props.label}
      </span>
      <span
        className={cn(
          'max-w-full min-w-0 text-xs break-all sm:wrap-break-word',
          props.mono && 'font-mono',
          props.muted && 'text-muted-foreground'
        )}
      >
        {props.value}
      </span>
    </div>
  )
}

function DetailSection(props: {
  icon?: React.ReactNode
  label: string
  variant?: 'default' | 'danger'
  children: React.ReactNode
}) {
  const isDanger = props.variant === 'danger'
  return (
    <section
      className={cn(
        'bg-card min-w-0 rounded-lg border p-3 sm:p-4',
        isDanger &&
          'border-red-200 bg-red-50 dark:border-red-900 dark:bg-red-950/20'
      )}
    >
      <h3
        className={cn(
          'mb-2 flex items-center gap-1.5 text-xs font-semibold',
          isDanger && 'text-red-500'
        )}
      >
        {props.icon}
        {props.label}
      </h3>
      <div className='flex min-w-0 flex-col gap-1.5'>{props.children}</div>
    </section>
  )
}

function formatRatio(ratio: number | undefined): string {
  if (ratio == null) return '-'
  return ratio.toFixed(4)
}

function getUsageBillingPathLabel(
  t: TFunction,
  adminInfo: LogOtherData['admin_info']
): string {
  switch (adminInfo?.usage_billing_path) {
    case USAGE_BILLING_PATH.LOCAL:
      return t('Local Billing')
    case USAGE_BILLING_PATH.OPENAI:
      return t('Upstream Response (billing-usage-openai)')
    case USAGE_BILLING_PATH.OPENAI_ESTIMATED:
      return t('Upstream Response (billing-usage-openai-estimated)')
    case USAGE_BILLING_PATH.ANTHROPIC:
      return t('Upstream Response (billing-usage-anthropic)')
    case USAGE_BILLING_PATH.ANTHROPIC_ESTIMATED:
      return t('Upstream Response (billing-usage-anthropic-estimated)')
    case USAGE_BILLING_PATH.GEMINI:
      return t('Upstream Response (billing-usage-gemini)')
    case USAGE_BILLING_PATH.GEMINI_ESTIMATED:
      return t('Upstream Response (billing-usage-gemini-estimated)')
    case USAGE_BILLING_PATH.UPSTREAM:
      return t('Upstream Response')
    default:
      return adminInfo?.local_count_tokens
        ? t('Local Billing')
        : t('Upstream Response')
  }
}

function isUsageBillingPathLocal(
  adminInfo: LogOtherData['admin_info']
): boolean {
  if (adminInfo?.usage_billing_path) {
    return adminInfo.usage_billing_path === USAGE_BILLING_PATH.LOCAL
  }
  return adminInfo?.local_count_tokens === true
}

function quotaSaturationKindLabel(
  kind: 'overflow' | 'underflow' | 'nan',
  t: (key: string) => string
): string {
  if (kind === 'overflow') return t('Overflow')
  if (kind === 'underflow') return t('Underflow')
  return t('Invalid (NaN)')
}

function BillingBreakdown(props: {
  log: UsageLog
  other: LogOtherData
  isAdmin: boolean
}) {
  const { t, i18n } = useTranslation()
  const { log, other, isAdmin } = props
  const isPerCall = isPerCallBilling(other.model_price)
  const isClaude = other.claude === true
  const isTieredExpr = other.billing_mode === 'tiered_expr'
  const tieredSummary = getTieredBillingSummary(other)
  const rows: Array<{ label: string; value: string }> = []
  const priceOpts = { digitsLarge: 4, digitsSmall: 6, abbreviate: false }
  const fmtPrice = (usd: number) => formatBillingCurrencyFromUSD(usd, priceOpts)
  const baseInputUSD = other.model_ratio != null ? other.model_ratio * 2.0 : 0

  if (isTieredExpr) {
    rows.push({
      label: t('Billing Mode'),
      value: t('Dynamic Pricing'),
    })
    if (tieredSummary) {
      rows.push({
        label: t('Matched Tier'),
        value: formatTierDisplayLabel(
          tieredSummary.tier,
          tieredSummary.tiers,
          t,
          i18n.language
        ),
      })
      for (const entry of tieredSummary.priceEntries) {
        rows.push({
          label: t(entry.shortLabel),
          value: `${fmtPrice(entry.price)}/M`,
        })
      }
    } else {
      const hasOnlyUnmatchedRequestRules =
        Array.isArray(other.request_rules) &&
        other.request_rules.length > 0 &&
        other.request_rules.every((rule) => rule.matched !== true)
      const matchedTier = other.matched_tier?.trim()
      const isBaseTierFallback = hasOnlyUnmatchedRequestRules
      if (isBaseTierFallback || matchedTier) {
        rows.push({
          label: t('Matched Tier'),
          value: isBaseTierFallback
            ? t('Base tier / off-peak fallback')
            : matchedTier || '',
        })
      }
    }
  } else if (isPerCall) {
    rows.push({ label: t('Billing Mode'), value: t('Per-call') })
    if (other.model_price != null) {
      rows.push({
        label: t('Model Price'),
        value: fmtPrice(other.model_price),
      })
    }
  } else {
    rows.push({ label: t('Billing Mode'), value: t('Per-token') })
    if (other.model_ratio != null) {
      rows.push({
        label: t('Input'),
        value: `${fmtPrice(baseInputUSD)}/M`,
      })
    }
    if (other.completion_ratio != null && other.model_ratio != null) {
      rows.push({
        label: t('Output'),
        value: `${fmtPrice(baseInputUSD * other.completion_ratio)}/M`,
      })
    }
  }

  const userGR = other.user_group_ratio
  const baseGR = other.base_group_ratio
  const modelGR = other.model_group_ratio
  const effectiveModelGR = other.effective_group_ratio
  const isUserGR = userGR != null && Number.isFinite(userGR) && userGR !== -1
  const effectiveGR = isUserGR ? userGR : other.group_ratio
  if (baseGR != null && Number.isFinite(baseGR)) {
    rows.push({
      label: t('Group Ratio'),
      value: `${formatRatio(baseGR)}x`,
    })
  }
  if (modelGR != null && Number.isFinite(modelGR)) {
    rows.push({
      label: t('Model ratio'),
      value: `${formatRatio(modelGR)}x`,
    })
  }
  if (effectiveModelGR != null && Number.isFinite(effectiveModelGR)) {
    rows.push({
      label: t('Effective ratio'),
      value: `${formatRatio(effectiveModelGR)}x`,
    })
  } else if (effectiveGR != null && Number.isFinite(effectiveGR)) {
    rows.push({
      label: isUserGR ? t('User Exclusive Ratio') : t('Group Ratio'),
      value: `${formatRatio(effectiveGR)}x`,
    })
  }

  if (!isTieredExpr && isClaude && hasAnyCacheTokens(other)) {
    if (other.cache_ratio != null && other.cache_ratio !== 1) {
      rows.push({
        label: t('Cache Read'),
        value: `${fmtPrice(baseInputUSD * other.cache_ratio)}/M`,
      })
    }
    if (
      other.cache_creation_ratio != null &&
      other.cache_creation_ratio !== 1
    ) {
      rows.push({
        label: t('Cache Creation'),
        value: `${fmtPrice(baseInputUSD * other.cache_creation_ratio)}/M`,
      })
    }
    if (
      other.cache_creation_ratio_5m != null &&
      other.cache_creation_ratio_5m !== 0
    ) {
      rows.push({
        label: t('Cache Creation (5m)'),
        value: `${fmtPrice(baseInputUSD * other.cache_creation_ratio_5m)}/M`,
      })
    }
    if (
      other.cache_creation_ratio_1h != null &&
      other.cache_creation_ratio_1h !== 0
    ) {
      rows.push({
        label: t('Cache Creation (1h)'),
        value: `${fmtPrice(baseInputUSD * other.cache_creation_ratio_1h)}/M`,
      })
    }
    if (
      other.cache_creation_ratio_12h != null &&
      other.cache_creation_ratio_12h !== 0
    ) {
      rows.push({
        label: t('Cache Creation (12h)'),
        value: `${fmtPrice(baseInputUSD * other.cache_creation_ratio_12h)}/M`,
      })
    }
  }

  if (!isTieredExpr) {
    if (other.audio_ratio != null && other.audio_ratio !== 1) {
      rows.push({
        label: t('Audio input'),
        value: `${fmtPrice(baseInputUSD * other.audio_ratio)}/M`,
      })
    }

    if (
      other.audio_completion_ratio != null &&
      other.audio_completion_ratio !== 1
    ) {
      rows.push({
        label: t('Audio output'),
        value: `${fmtPrice(baseInputUSD * other.audio_completion_ratio)}/M`,
      })
    }

    if (other.image_ratio != null && other.image_ratio !== 1) {
      rows.push({
        label: t('Image input'),
        value: `${fmtPrice(baseInputUSD * other.image_ratio)}/M`,
      })
    }
  }

  if (other.web_search && other.web_search_call_count) {
    rows.push({
      label: t('Web Search'),
      value: `${other.web_search_call_count}x${other.web_search_price ? ` (${fmtPrice(other.web_search_price)})` : ''}`,
    })
  }

  if (other.file_search && other.file_search_call_count) {
    rows.push({
      label: t('File Search'),
      value: `${other.file_search_call_count}x${other.file_search_price ? ` (${fmtPrice(other.file_search_price)})` : ''}`,
    })
  }

  if (other.image_generation_call && other.image_generation_call_price) {
    rows.push({
      label: t('Image Generation'),
      value: fmtPrice(other.image_generation_call_price),
    })
  }

  if (other.audio_input_seperate_price && other.audio_input_price) {
    rows.push({
      label: t('Audio Input Price'),
      value: fmtPrice(other.audio_input_price),
    })
  }

  if (isAdmin && other.admin_info) {
    rows.push({
      label: t('Billing Path'),
      value: getUsageBillingPathLabel(t, other.admin_info),
    })
  }

  if (other.original_quota != null && Number.isFinite(other.original_quota)) {
    rows.push({
      label: t('Original Cost'),
      value: formatLogQuota(other.original_quota),
    })
  }

  rows.push({
    label: t('Total Cost'),
    value: formatLogQuota(log.quota),
  })

  if (rows.length === 0) return null

  return (
    <DetailSection label={t('Billing Details')}>
      {rows.map((row) => (
        <DetailRow key={row.label} label={row.label} value={row.value} mono />
      ))}
    </DetailSection>
  )
}

function TokenBreakdown(props: {
  log: UsageLog
  other: LogOtherData
}) {
  const { t } = useTranslation()
  const { log, other } = props

  const taskTokens = getTaskUsageTokens(other)
  const promptTokens = log.prompt_tokens || 0
  const completionTokens = log.completion_tokens || taskTokens
  const cacheRead = other.cache_tokens || 0
  const cacheWrite = other.cache_creation_tokens || 0
  const cacheWrite5m = other.cache_creation_tokens_5m || 0
  const cacheWrite1h = other.cache_creation_tokens_1h || 0
  const cacheWrite12h = other.cache_creation_tokens_12h || 0
  const cacheWrite30m =
    cacheWrite12h > 0 ? Math.max(cacheWrite - cacheWrite12h, 0) : 0
  const splitCacheWriteTokens = cacheWrite5m + cacheWrite1h + cacheWrite12h
  const totalCacheWriteTokens =
    other.cache_write_tokens ??
    (cacheWrite > 0
      ? cacheWrite
      : splitCacheWriteTokens)
  const isAnthropicUsage =
    other.usage_semantic === 'anthropic' ||
    (other.usage_semantic == null && other.claude === true)
  const totalTokens =
    promptTokens +
    completionTokens +
    (isAnthropicUsage ? cacheRead + totalCacheWriteTokens : 0)
  const hasTokens =
    promptTokens > 0 ||
    completionTokens > 0 ||
    taskTokens > 0 ||
    cacheRead > 0 ||
    cacheWrite > 0 ||
    splitCacheWriteTokens > 0

  if (!hasTokens) return null

  const rows: Array<{ label: string; value: string }> = []

  rows.push({
    label: t('Input Tokens'),
    value: promptTokens.toLocaleString(),
  })
  rows.push({
    label: t('Output Tokens'),
    value: completionTokens.toLocaleString(),
  })
  if (cacheRead > 0) {
    rows.push({
      label: t('Cache Read'),
      value: cacheRead.toLocaleString(),
    })
  }

  if (
    cacheWrite > 0 &&
    cacheWrite5m === 0 &&
    cacheWrite1h === 0 &&
    cacheWrite12h === 0
  ) {
    rows.push({
      label: t('Cache Write'),
      value: cacheWrite.toLocaleString(),
    })
  }

  if (cacheWrite5m > 0) {
    rows.push({
      label: t('Cache Write (5m)'),
      value: cacheWrite5m.toLocaleString(),
    })
  }

  if (cacheWrite1h > 0) {
    rows.push({
      label: t('Cache Write (1h)'),
      value: cacheWrite1h.toLocaleString(),
    })
  }

  if (cacheWrite30m > 0) {
    rows.push({
      label: t('Cache Write (30m)'),
      value: cacheWrite30m.toLocaleString(),
    })
  }

  if (cacheWrite12h > 0) {
    rows.push({
      label: t('Cache Write (12h)'),
      value: cacheWrite12h.toLocaleString(),
    })
  }

  if (other.image && other.image_output) {
    rows.push({
      label: t('Image Tokens'),
      value: other.image_output.toLocaleString(),
    })
  }

  rows.push({
    label: t('Total Tokens'),
    value: totalTokens.toLocaleString(),
  })

  if (rows.length === 0) return null

  return (
    <DetailSection label={t('Token Breakdown')}>
      {rows.map((row) => (
        <DetailRow key={row.label} label={row.label} value={row.value} mono />
      ))}
    </DetailSection>
  )
}

function getReasoningVariant(effort: string): StatusBadgeProps['variant'] {
  if (effort === 'high') return 'orange'
  if (effort === 'medium') return 'yellow'
  return 'green'
}

interface LogDetailsSheetControls {
  open: boolean
  onOpenChange: (open: boolean) => void
  onPrevious?: () => void
  onNext?: () => void
  finalFocus: () => HTMLElement | true
}

function LogDetailsSheetFrame(
  props: LogDetailsSheetControls & {
    requestId: string
    upstreamRequestId?: string
    children: React.ReactNode
  }
) {
  const { t } = useTranslation()
  const { copiedText, copyToClipboard } = useCopyToClipboard({ notify: false })

  return (
    <Sheet open={props.open} onOpenChange={props.onOpenChange}>
      <SheetContent
        side='right'
        showCloseButton={false}
        finalFocus={props.finalFocus}
        className='w-full gap-0 shadow-xl max-sm:border-l-0 sm:max-w-[min(46rem,94vw)]'
      >
        <SheetHeader className='flex-row items-start justify-between gap-3 border-b px-4 py-3.5 sm:px-6'>
          <div className='flex min-w-0 flex-1 flex-col gap-1'>
            <SheetTitle className='font-semibold'>
              {t('Log Details')}
            </SheetTitle>
            <SheetDescription className='sr-only'>
              {t('View the complete details for this log entry')}
            </SheetDescription>
            {props.requestId && (
              <div className='text-muted-foreground flex min-w-0 items-center gap-1.5'>
                <span
                  className='min-w-0 truncate font-mono text-xs'
                  title={props.requestId}
                >
                  {props.requestId}
                </span>
                <Button
                  type='button'
                  variant='ghost'
                  size='icon-xs'
                  onClick={() => copyToClipboard(props.requestId)}
                  title={t('Copy to clipboard')}
                  aria-label={t('Copy to clipboard')}
                >
                  {copiedText === props.requestId ? <Check /> : <Copy />}
                </Button>
              </div>
            )}
            {props.upstreamRequestId && (
              <div className='text-muted-foreground flex min-w-0 items-center gap-1.5'>
                <span className='shrink-0 text-xs'>
                  {t('Upstream Request ID')}
                </span>
                <span
                  className='min-w-0 truncate font-mono text-xs'
                  title={props.upstreamRequestId}
                >
                  {props.upstreamRequestId}
                </span>
                <Button
                  type='button'
                  variant='ghost'
                  size='icon-xs'
                  onClick={() =>
                    copyToClipboard(props.upstreamRequestId ?? '')
                  }
                  title={t('Copy to clipboard')}
                  aria-label={t('Copy to clipboard')}
                >
                  {copiedText === props.upstreamRequestId ? (
                    <Check />
                  ) : (
                    <Copy />
                  )}
                </Button>
              </div>
            )}
          </div>
          <div className='flex shrink-0 items-center gap-0.5'>
            <Button
              type='button'
              variant='ghost'
              size='icon-sm'
              onClick={props.onPrevious}
              disabled={!props.onPrevious}
              title={t('Previous log')}
              aria-label={t('Previous log')}
            >
              <ChevronUp />
            </Button>
            <Button
              type='button'
              variant='ghost'
              size='icon-sm'
              onClick={props.onNext}
              disabled={!props.onNext}
              title={t('Next log')}
              aria-label={t('Next log')}
            >
              <ChevronDown />
            </Button>
            <SheetClose
              render={
                <Button
                  variant='ghost'
                  size='icon-sm'
                  aria-label={t('Close')}
                  title={t('Close')}
                />
              }
            >
              <X />
            </SheetClose>
          </div>
        </SheetHeader>
        {props.children}
      </SheetContent>
    </Sheet>
  )
}

interface UsageLogDetailsSheetProps extends LogDetailsSheetControls {
  log: UsageLog
  isAdmin: boolean
}

export function UsageLogDetailsSheet(props: UsageLogDetailsSheetProps) {
  const { t } = useTranslation()
  const { copiedText, copyToClipboard } = useCopyToClipboard({ notify: false })
  const details = props.log.content ?? ''
  const other = parseLogOther(props.log.other)
  const typeConfig = getLogTypeConfig(props.log.type)

  const isViolation = isViolationFeeLog(other)
  const isRefund = props.log.type === 6
  const isConsume = props.log.type === 2
  const precharge = other?.pre_consumed_quota
  const actualQuota = other?.actual_quota
  const isTaskAdjustment =
    (isConsume || isRefund) &&
    !!other?.task_id &&
    typeof precharge === 'number' &&
    typeof actualQuota === 'number'
  const isTaskSubmission =
    isConsume && other?.is_task === true && !isTaskAdjustment
  const isTaskRefund =
    isRefund && !!other?.task_id && !!other.reason && !isTaskAdjustment
  const taskStatus = other?.call_io_log?.output?.task_status
  const isPendingTask =
    taskStatus === 'SUBMITTED' ||
    taskStatus === 'QUEUED' ||
    taskStatus === 'IN_PROGRESS' ||
    taskStatus === 'NOT_START'
  const submissionChargeLabel = isPendingTask
    ? t('Pre-consumed')
    : t('Submission Charge')
  const seconds = other?.usage_facts?.seconds
  const resolution = other?.usage_facts?.resolution
  const showRequestTrace =
    (isConsume && !isViolation && !isTaskAdjustment) || props.log.type === 5
  const isTopup = props.log.type === 1
  const isManage = props.log.type === 3
  const isSubscription = other?.billing_source === 'subscription'
  const isTieredBilling =
    (isConsume || isTaskAdjustment) &&
    !isViolation &&
    other?.billing_mode === 'tiered_expr' &&
    !!other?.expr_b64
  const mappedModelName =
    props.isAdmin && other?.is_model_mapped ? other.upstream_model_name : ''
  const hasAudioTokens = other?.ws || other?.audio
  const showTiming = isTimingLogType(props.log.type)
  const requestEndTime = props.log.created_at
  const requestStartTime = Math.max(
    0,
    requestEndTime - Math.max(props.log.use_time, 0)
  )
  const showAdminIp =
    !!props.log.ip && (showTiming || (props.isAdmin && isTopup))
  const adminInfo = other?.admin_info
  const topupAuditFields =
    isTopup && props.isAdmin && adminInfo
      ? ([
          adminInfo.payment_method && {
            label: t('Order Payment Method'),
            value: adminInfo.payment_method,
          },
          adminInfo.callback_payment_method && {
            label: t('Callback Payment Method'),
            value: adminInfo.callback_payment_method,
          },
          adminInfo.caller_ip && {
            label: t('Callback Caller IP'),
            value: adminInfo.caller_ip,
          },
          adminInfo.server_ip && {
            label: t('Server IP'),
            value: adminInfo.server_ip,
          },
          adminInfo.node_name && {
            label: t('Node Name'),
            value: adminInfo.node_name,
          },
          adminInfo.version && {
            label: t('System Version'),
            value: adminInfo.version,
          },
        ].filter(Boolean) as Array<{ label: string; value: string }>)
      : []
  const showLegacyTopupWarning = isTopup && props.isAdmin && !adminInfo
  const showTopupAuditSection =
    isTopup &&
    props.isAdmin &&
    (topupAuditFields.length > 0 || showLegacyTopupWarning)
  const manageOperator = (() => {
    if (!isManage || !props.isAdmin || !adminInfo) return null
    const username = adminInfo.admin_username
    const id = adminInfo.admin_id
    const hasUsername = username != null && String(username).trim() !== ''
    const hasId = id != null && String(id).trim() !== ''
    if (!hasUsername && !hasId) return null
    if (hasUsername && hasId) return `${username} (ID: ${id})`
    if (hasUsername) return String(username)
    return `ID: ${id}`
  })()
  const authMethodLabel = (() => {
    if (!isManage || !props.isAdmin || !adminInfo?.auth_method) return ''
    if (adminInfo.auth_method === 'access_token') return t('Access Token')
    if (adminInfo.auth_method === 'session') return t('Session')
    return String(adminInfo.auth_method)
  })()

  // Localized operation text rendered from the language-independent op
  // descriptor (shared by audit type=3 and login type=7).
  const operationText = renderAuditContent(other, t)
  const displayDetails =
    props.log.type === LOG_TYPE_ENUM.SYSTEM
      ? (operationText ?? details)
      : details
  const auditRoute = isManage && props.isAdmin ? other?.audit_info : undefined
  // Channel update records which fields changed (stable field tokens); render
  // them with their localized labels for admins.
  const changedFieldTokens =
    isManage &&
    props.isAdmin &&
    Array.isArray(other?.op?.params?.changed_fields)
      ? (other.op.params.changed_fields as string[])
      : []
  const changedFieldsText = changedFieldTokens
    .map((field) => t(CHANNEL_FIELD_LABELS[field] ?? field))
    .join(', ')
  const showManageAuditSection =
    isManage && props.isAdmin && (operationText != null || auditRoute != null)

  // Login audit (type=7); visible to the log owner, not admin-only.
  const isLogin = props.log.type === 7
  const loginAuditFields = isLogin
    ? ([
        other?.login_method && {
          label: t('Login Method'),
          value: String(other.login_method),
        },
        props.log.ip && {
          label: t('IP Address'),
          value: props.log.ip,
        },
        other?.user_agent && {
          label: t('User Agent'),
          value: String(other.user_agent),
        },
      ].filter(Boolean) as Array<{ label: string; value: string }>)
    : []

  const conversionChain =
    other && Array.isArray(other.request_conversion)
      ? other.request_conversion.filter(Boolean)
      : []
  const conversionLabel =
    conversionChain.length <= 1
      ? t('Native format')
      : conversionChain.join(' -> ')
  const showConversion =
    props.isAdmin &&
    props.log.type !== 6 &&
    (other?.request_path || conversionChain.length > 0)

  const useChannel = other?.admin_info?.use_channel
  const channelChain =
    useChannel && useChannel.length > 0 ? useChannel.join(' → ') : undefined
  const auditData = props.isAdmin
    ? {
        request: {
          request_id: props.log.request_id || undefined,
          upstream_request_id: props.log.upstream_request_id || undefined,
          created_at: props.log.created_at,
          request_path: other?.request_path,
          request_conversion: conversionChain,
          stream: props.log.is_stream,
        },
        identity: {
          user_id: props.log.user_id,
          username: props.log.username || undefined,
          token_id: props.log.token_id || undefined,
          token_name: props.log.token_name || undefined,
          group: props.log.group || other?.group || undefined,
          ip: props.log.ip || undefined,
        },
        routing: {
          requested_model: props.log.model_name || undefined,
          upstream_model: mappedModelName || undefined,
          channel_id: props.log.channel || undefined,
          channel_name: props.log.channel_name || undefined,
          retry_chain: useChannel,
          multi_key_index: adminInfo?.is_multi_key
            ? adminInfo.multi_key_index
            : undefined,
        },
        result: {
          log_type: typeConfig.label,
          response_time_seconds: props.log.use_time || undefined,
          prompt_tokens: props.log.prompt_tokens || 0,
          completion_tokens: props.log.completion_tokens || 0,
          quota: props.log.quota || 0,
          stream_status: other?.stream_status,
          error: details || undefined,
        },
        billing: {
          source: other?.billing_source,
          path: adminInfo?.usage_billing_path,
          model_ratio: other?.model_ratio,
          group_ratio: other?.group_ratio,
          user_group_ratio: other?.user_group_ratio,
          model_price: other?.model_price,
          quota_saturation: adminInfo?.quota_saturation,
        },
        diagnostics: {
          param_override: other?.po,
          channel_affinity: adminInfo?.channel_affinity,
          node_name: adminInfo?.node_name,
        },
      }
    : null
  const compactAuditData = auditData
    ? JSON.parse(
        JSON.stringify(auditData, (_key, value) => {
          if (value === undefined || value === '' || value === null) {
            return undefined
          }
          if (Array.isArray(value) && value.length === 0) return undefined
          return value
        })
      )
    : null
  const rawLogData = props.isAdmin
    ? JSON.stringify(
        {
          ...props.log,
          other: other ?? {},
        },
        null,
        2
      )
    : ''
  const auditJson = compactAuditData
    ? JSON.stringify(compactAuditData, null, 2)
    : ''

  return (
    <LogDetailsSheetFrame
      open={props.open}
      onOpenChange={props.onOpenChange}
      onPrevious={props.onPrevious}
      onNext={props.onNext}
      finalFocus={props.finalFocus}
      requestId={props.log.request_id}
      upstreamRequestId={props.isAdmin ? props.log.upstream_request_id : undefined}
    >
      <Tabs
        key={props.log.id}
        defaultValue='details'
        className='[&>[data-slot=tabs-content]]:bg-muted/30 min-h-0 w-full min-w-0 flex-1 gap-0 [&>[data-slot=tabs-content]]:min-h-0 [&>[data-slot=tabs-content]]:overflow-y-auto [&>[data-slot=tabs-content]]:overscroll-contain [&>[data-slot=tabs-content]]:p-4 sm:[&>[data-slot=tabs-content]]:p-6'
      >
        <TabsList
          variant='line'
          className='w-full shrink-0 justify-start gap-3 overflow-x-auto border-b px-4 pt-1 pb-1.5 group-data-horizontal/tabs:h-11 sm:gap-4 sm:px-6 [&>[data-slot=tabs-trigger]]:flex-none'
        >
          <TabsTrigger value='details'>{t('Basic Information')}</TabsTrigger>
          {showRequestTrace && (
            <TabsTrigger value='trace'>{t('Request Trace')}</TabsTrigger>
          )}
          {props.isAdmin && (
            <>
              <TabsTrigger value='audit'>{t('Request Audit')}</TabsTrigger>
              <TabsTrigger value='raw'>{t('Raw Data')}</TabsTrigger>
            </>
          )}
        </TabsList>
        <TabsContent value='details' className='mt-0 min-w-0'>
          <div className='flex min-w-0 flex-col gap-3 sm:gap-4'>
            <DetailSection label={t('Overview')}>
              {props.log.model_name && (
                <DetailRow
                  label={t('Model')}
                  value={
                    <div className='max-w-full min-w-0 overflow-hidden'>
                      <ModelBadge
                        modelName={props.log.model_name}
                        actualModel={mappedModelName || undefined}
                        responseModel={
                          props.isAdmin
                            ? adminInfo?.response_model
                            : undefined
                        }
                      />
                    </div>
                  }
                />
              )}
              <DetailRow
                label={t('Status')}
                value={
                  <StatusBadge
                    label={t(typeConfig.label)}
                    variant={typeConfig.color as StatusBadgeProps['variant']}
                    size='sm'
                    copyable={false}
                  />
                }
              />
              <DetailRow
                label={t('Start Time')}
                value={formatTimestampToDate(requestStartTime)}
                mono
              />
              <DetailRow
                label={t('End Time')}
                value={formatTimestampToDate(requestEndTime)}
                mono
              />
              {(showTiming && props.log.use_time > 0) ||
              (props.log.is_stream && other?.frt != null && other.frt > 0) ? (
                <DetailRow
                  label={t('Response Time')}
                  value={
                    <span>
                      {props.log.use_time > 0 && (
                        <span
                          className={cn(
                            'font-medium',
                            timingTextColorClass(
                              getResponseTimeColor(
                                props.log.use_time,
                                props.log.completion_tokens
                              )
                            )
                          )}
                        >
                          {formatUseTime(props.log.use_time)}
                        </span>
                      )}
                      {props.log.is_stream && other?.frt != null && other.frt > 0 && (
                        <span className='text-muted-foreground'>
                          {props.log.use_time > 0 ? ' ' : ''}(FRT:{' '}
                          {formatUseTime(other.frt / 1000)})
                        </span>
                      )}
                    </span>
                  }
                />
              ) : null}
              {other?.request_path && (
                <DetailRow
                  label={t('Path')}
                  value={other.request_path}
                  mono
                />
              )}
              {(props.log.token_name || props.log.token_id > 0) && (
                <DetailRow
                  label={t('Token')}
                  value={props.log.token_name || `#${props.log.token_id}`}
                  mono
                />
              )}
              {props.isAdmin && props.log.token_id>0 && <DetailRow label={t('Token ID')} value={`#${props.log.token_id}`}/>}
              {(props.isAdmin || isTopup) && (props.log.organization_id??0)>0 && <DetailRow label={t('Organization')} value={[(props.log.organization_name || ''),`#${props.log.organization_id}`].join(' ')}/>}
              {props.isAdmin && other?.billing_source && (
                <DetailRow label={t('Billing source')} value={t(({organization: 'Organization wallet', wallet: 'Personal wallet', subscription: 'Subscription'} as Record<string,string>)[other.billing_source] ?? other.billing_source)} />
              )}
              {props.isAdmin && props.log.upstream_request_id && (
                <DetailRow
                  label={t('Upstream Request ID')}
                  value={props.log.upstream_request_id}
                  mono
                />
              )}

              {props.isAdmin && props.log.channel > 0 && (
                <DetailRow
                  label={t('Channel')}
                  value={
                    <span>
                      {props.log.channel}
                      {props.log.channel_name && (
                        <span className='text-muted-foreground'>
                          {' '}
                          ({props.log.channel_name})
                        </span>
                      )}
                    </span>
                  }
                  mono
                />
              )}

              {channelChain && props.isAdmin && (
                <DetailRow label={t('Retry Chain')} value={channelChain} mono />
              )}

              {(props.log.group || other?.group) && (
                <DetailRow
                  label={t('Group')}
                  value={props.log.group || other?.group || ''}
                  mono
                />
              )}

              {showAdminIp && (
                <DetailRow
                  label={t('IP Address')}
                  value={
                    <span className='flex items-center gap-1'>
                      <Globe
                        className='size-3 text-amber-500'
                        aria-hidden='true'
                      />
                      {props.log.ip}
                    </span>
                  }
                  mono
                />
              )}

              {other?.reasoning_effort && (
                <DetailRow
                  label={t('Reasoning Effort')}
                  value={
                    <StatusBadge
                      label={other.reasoning_effort}
                      variant={getReasoningVariant(other.reasoning_effort)}
                      size='sm'
                      copyable={false}
                    />
                  }
                />
              )}

              {other?.is_system_prompt_overwritten && (
                <DetailRow
                  label={t('System Prompt')}
                  value={
                    <StatusBadge
                      label={t('Overwritten')}
                      variant='orange'
                      size='sm'
                      copyable={false}
                    />
                  }
                />
              )}
            </DetailSection>

            {/* Request conversion (admin only, not for refund) */}
            {showConversion && (
              <DetailSection label={t('Request Conversion')}>
                <div className='relative min-w-0'>
                  <Button
                    variant='ghost'
                    size='sm'
                    className='absolute top-0 right-0 h-5 w-5 p-0'
                    onClick={() => copyToClipboard(conversionLabel)}
                    title={t('Copy to clipboard')}
                    aria-label={t('Copy to clipboard')}
                  >
                    {copiedText === conversionLabel ? (
                      <Check className='size-3 text-green-600' />
                    ) : (
                      <Copy className='size-3' />
                    )}
                  </Button>
                  <div className='min-w-0 space-y-1 pr-6'>
                    {other?.request_path && (
                      <DetailRow
                        label={t('Path')}
                        value={other.request_path}
                        mono
                      />
                    )}
                    <div className='flex min-w-0 items-center gap-1.5 text-xs'>
                      <Route
                        className='text-muted-foreground size-3'
                        aria-hidden='true'
                      />
                      <span className='min-w-0 break-all sm:wrap-break-word'>
                        {conversionLabel}
                      </span>
                    </div>
                  </div>
                </div>
              </DetailSection>
            )}

            {/* Quota saturation marker (admin only) */}
            {props.isAdmin && other?.admin_info?.quota_saturation && (
              <DetailSection
                icon={<AlertTriangle className='size-3.5' aria-hidden='true' />}
                label={t('Quota clamped')}
                variant='danger'
              >
                <p className='mb-1 text-xs wrap-break-word'>
                  {t('Quota saturation protection triggered')}
                </p>
                <DetailRow
                  label={t('Kind')}
                  value={quotaSaturationKindLabel(
                    other.admin_info.quota_saturation.kind,
                    t
                  )}
                />
                <DetailRow
                  label={t('Original value')}
                  value={String(other.admin_info.quota_saturation.original)}
                  mono
                />
                <DetailRow
                  label={t('Clamped to')}
                  value={String(other.admin_info.quota_saturation.clamped)}
                  mono
                />
                <DetailRow
                  label={t('Operation')}
                  value={other.admin_info.quota_saturation.op}
                  mono
                />
              </DetailSection>
            )}

            {/* Reject reason (admin only) */}
            {props.isAdmin && adminInfo?.reject_reason && (
              <DetailSection
                icon={<AlertTriangle className='size-3.5' aria-hidden='true' />}
                label={t('Reject Reason')}
                variant='danger'
              >
                <p className='text-xs wrap-break-word'>
                  {adminInfo.reject_reason}
                </p>
              </DetailSection>
            )}

            {/* Violation fee info */}
            {isViolation && other && (
              <DetailSection
                icon={<AlertTriangle className='size-3.5' aria-hidden='true' />}
                label={t('Violation Fee')}
                variant='danger'
              >
                {other.violation_fee_code && (
                  <DetailRow
                    label={t('Violation Code')}
                    value={other.violation_fee_code}
                    mono
                  />
                )}
                {other.violation_fee_marker && (
                  <DetailRow
                    label={t('Violation Marker')}
                    value={other.violation_fee_marker}
                  />
                )}
                <DetailRow
                  label={t('Fee Amount')}
                  value={formatLogQuota(other.fee_quota ?? props.log.quota)}
                  mono
                />
              </DetailSection>
            )}

            {(isTaskSubmission || isTaskAdjustment || isTaskRefund) &&
              other && (
                <DetailSection
                  label={
                    isTaskSubmission
                      ? t('Task Submission Billing')
                      : t('Task Settlement')
                  }
                >
                  {other.task_id && (
                    <DetailRow
                      label={t('Task ID')}
                      value={other.task_id}
                      mono
                    />
                  )}
                  {isTaskSubmission && (
                    <DetailRow
                      label={submissionChargeLabel}
                      value={formatLogQuota(props.log.quota)}
                      mono
                    />
                  )}
                  {isTaskAdjustment && (
                    <>
                      <DetailRow
                        label={t('Pre-consumed')}
                        value={formatLogQuota(precharge)}
                        mono
                      />
                      <DetailRow
                        label={t('Final Consumed')}
                        value={formatLogQuota(actualQuota)}
                        mono
                      />
                    </>
                  )}
                  {(isTaskAdjustment || isTaskRefund) && (
                    <DetailRow
                      label={
                        isRefund ? t('Refund Amount') : t('Additional Charge')
                      }
                      value={formatLogQuota(props.log.quota)}
                      mono
                    />
                  )}
                  {isTaskRefund && (
                    <DetailRow
                      label={t('Final Consumed')}
                      value={formatLogQuota(0)}
                      mono
                    />
                  )}
                  {(isTaskSubmission || isTaskAdjustment) &&
                    typeof seconds === 'number' && (
                      <DetailRow
                        label={t('Duration')}
                        value={formatUseTime(seconds)}
                        mono
                      />
                    )}
                  {typeof resolution === 'string' && resolution && (
                    <DetailRow
                      label={t('Resolution')}
                      value={resolution}
                      mono
                    />
                  )}
                  {other.reason && (
                    <DetailRow label={t('Reason')} value={other.reason} />
                  )}
                </DetailSection>
              )}
            {isRefund &&
              !isTaskAdjustment &&
              !isTaskRefund &&
              (other?.task_id || other?.reason) && (
                <DetailSection label={t('Refund Details')}>
                  {other.task_id && (
                    <DetailRow
                      label={t('Task ID')}
                      value={other.task_id}
                      mono
                    />
                  )}
                  {other.reason && (
                    <DetailRow label={t('Reason')} value={other.reason} />
                  )}
                </DetailSection>
              )}

            {/* Top-up audit info (type=1, admin only) */}
            {showTopupAuditSection && (
              <DetailSection
                icon={<ShieldCheck className='size-3.5' aria-hidden='true' />}
                label={t('Top-up Audit Info')}
              >
                {topupAuditFields.map((field) => (
                  <DetailRow
                    key={field.label}
                    label={field.label}
                    value={field.value}
                    mono
                  />
                ))}
                {showLegacyTopupWarning && (
                  <div className='flex items-start gap-1.5 text-xs text-amber-600 dark:text-amber-400'>
                    <Info
                      className='mt-0.5 size-3.5 shrink-0'
                      aria-hidden='true'
                    />
                    <span>
                      {t(
                        'This record was written by a pre-upgrade instance and lacks audit info. Upgrade the instance to record server IP, callback IP, payment method and system version.'
                      )}
                    </span>
                  </div>
                )}
              </DetailSection>
            )}

            {/* Manage operator (type=3, admin only) */}
            {manageOperator && (
              <DetailRow
                label={
                  <span className='flex items-center gap-1.5'>
                    <UserCog
                      className='text-muted-foreground size-3.5'
                      aria-hidden='true'
                    />
                    {t('Operator Admin')}
                  </span>
                }
                value={manageOperator}
                mono
              />
            )}

            {/* Operation audit info (type=3, admin only) */}
            {showManageAuditSection && (
              <DetailSection
                icon={<ShieldCheck className='size-3.5' aria-hidden='true' />}
                label={t('Operation Audit Info')}
              >
                {operationText != null && (
                  <DetailRow label={t('Operation')} value={operationText} />
                )}
                {authMethodLabel !== '' && (
                  <DetailRow
                    label={t('Authentication Method')}
                    value={authMethodLabel}
                  />
                )}
                {changedFieldsText !== '' && (
                  <DetailRow
                    label={t('Changed Fields')}
                    value={changedFieldsText}
                  />
                )}
                {auditRoute?.method && auditRoute?.route && (
                  <DetailRow
                    label={t('Request')}
                    value={`${auditRoute.method} ${auditRoute.route}`}
                    mono
                  />
                )}
                {auditRoute?.status != null && (
                  <DetailRow
                    label={t('Result')}
                    value={
                      auditRoute.success
                        ? `${t('Success')} (${auditRoute.status})`
                        : `${t('Failed')} (${auditRoute.status})`
                    }
                    mono
                  />
                )}
              </DetailSection>
            )}

            {/* Login audit info (type=7) */}
            {isLogin && loginAuditFields.length > 0 && (
              <DetailSection
                icon={<LogIn className='size-3.5' aria-hidden='true' />}
                label={t('Login Info')}
              >
                {operationText != null && (
                  <DetailRow label={t('Operation')} value={operationText} />
                )}
                {loginAuditFields.map((field) => (
                  <DetailRow
                    key={field.label}
                    label={field.label}
                    value={field.value}
                    mono
                  />
                ))}
              </DetailSection>
            )}

            {/* Audio/WebSocket token breakdown */}
            {hasAudioTokens && other && (
              <DetailSection
                icon={<Headphones className='size-3.5' aria-hidden='true' />}
                label={t('Audio Tokens')}
              >
                {other.audio_input != null && other.audio_input > 0 && (
                  <DetailRow
                    label={t('Audio Input')}
                    value={formatTokens(other.audio_input)}
                    mono
                  />
                )}
                {other.audio_output != null && other.audio_output > 0 && (
                  <DetailRow
                    label={t('Audio Output')}
                    value={formatTokens(other.audio_output)}
                    mono
                  />
                )}
                {other.text_input != null && other.text_input > 0 && (
                  <DetailRow
                    label={t('Text Input')}
                    value={formatTokens(other.text_input)}
                    mono
                  />
                )}
                {other.text_output != null && other.text_output > 0 && (
                  <DetailRow
                    label={t('Text Output')}
                    value={formatTokens(other.text_output)}
                    mono
                  />
                )}
              </DetailSection>
            )}

            {props.isAdmin && adminInfo?.response_model && (
              <DetailSection label={t('Response Model')}>
                <DetailRow
                  label={t('Request Model')}
                  value={adminInfo.response_model.requested_model}
                  mono
                />
                <DetailRow
                  label={t('Mapped Model')}
                  value={adminInfo.response_model.upstream_model}
                  mono
                />
                <DetailRow
                  label={t('Upstream returned model')}
                  value={adminInfo.response_model.returned_model}
                  mono
                />
                {adminInfo.response_model.client_model && (
                  <DetailRow
                    label={t('Client response model')}
                    value={adminInfo.response_model.client_model}
                    mono
                  />
                )}
                <p className='text-muted-foreground text-xs'>
                  {t(
                    'The returned model name is reported by the upstream provider and does not change billing.'
                  )}
                </p>
              </DetailSection>
            )}

            {/* Model mapping */}
            {mappedModelName && (
              <DetailSection label={t('Model Mapping')}>
                <DetailRow
                  label={t('Request Model')}
                  value={props.log.model_name}
                  mono
                />
                <DetailRow
                  label={t('Actual Model')}
                  value={mappedModelName}
                  mono
                />
              </DetailSection>
            )}

            {/* Token breakdown (for consume/error types with token data) */}
            {isDisplayableType(props.log.type) && other && (
              <TokenBreakdown log={props.log} other={other} />
            )}

            {/* Billing breakdown (consume type) */}
            {isConsume && other && !isViolation && (
              <BillingBreakdown
                log={props.log}
                other={other}
                isAdmin={props.isAdmin}
              />
            )}

            {/* Tiered pricing breakdown (when billing_mode is tiered_expr) */}
            {props.isAdmin && isTieredBilling && other?.expr_b64 && (
              <DetailSection label={t('Dynamic Pricing')}>
                <DynamicPricingBreakdown
                  compact
                  billingExpr={decodeBillingExprB64(other.expr_b64)}
                  matchedTierLabel={other.matched_tier}
                  requestRules={other.request_rules}
                  hideCacheColumns={!hasAnyCacheTokens(other)}
                />
              </DetailSection>
            )}

            {/* Admin billing mode indicator for non-consume */}
            {props.isAdmin &&
              !isConsume &&
              props.log.type !== 6 &&
              other?.admin_info && (
                <DetailRow
                  label={t('Billing Path')}
                  value={
                    <span className='flex items-center gap-1'>
                      {isUsageBillingPathLocal(other.admin_info) ? (
                        <Monitor className='size-3 text-blue-500' />
                      ) : (
                        <Cloud className='size-3 text-emerald-500' />
                      )}
                      <span className='text-xs'>
                        {getUsageBillingPathLabel(t, other.admin_info)}
                      </span>
                    </span>
                  }
                />
              )}

            {/* Stream status details */}
            {other?.stream_status && other.stream_status.status !== 'ok' && (
              <DetailSection label={t('Stream Status')}>
                <DetailRow
                  label={t('Status')}
                  value={
                    <StatusBadge
                      label={other.stream_status.status || t('Error')}
                      variant='red'
                      size='sm'
                      copyable={false}
                    />
                  }
                />
                {other.stream_status.end_reason && (
                  <DetailRow
                    label={t('End Reason')}
                    value={other.stream_status.end_reason}
                  />
                )}
                {(other.stream_status.error_count ?? 0) > 0 && (
                  <DetailRow
                    label={t('Soft Errors')}
                    value={String(other.stream_status.error_count)}
                  />
                )}
                {other.stream_status.end_error && (
                  <DetailRow
                    label={t('End Error')}
                    value={other.stream_status.end_error}
                  />
                )}
                {Array.isArray(other.stream_status.errors) &&
                  other.stream_status.errors.length > 0 && (
                    <pre className='bg-background/60 mt-1 max-h-32 overflow-y-auto rounded border p-2 font-mono text-[11px] leading-relaxed wrap-break-word whitespace-pre-wrap'>
                      {other.stream_status.errors.join('\n')}
                    </pre>
                  )}
              </DetailSection>
            )}

            {/* Subscription billing details */}
            {isSubscription && other && (
              <DetailSection label={t('Subscription Billing')}>
                {other.subscription_plan_id && (
                  <DetailRow
                    label={t('Plan')}
                    value={`#${other.subscription_plan_id} ${other.subscription_plan_title || ''}`.trim()}
                  />
                )}
                {other.subscription_id && (
                  <DetailRow
                    label={t('Instance')}
                    value={`#${other.subscription_id}`}
                    mono
                  />
                )}
                {other.subscription_pre_consumed != null && (
                  <DetailRow
                    label={t('Pre-consumed')}
                    value={formatLogQuota(other.subscription_pre_consumed)}
                    mono
                  />
                )}
                {other.subscription_post_delta != null &&
                  other.subscription_post_delta !== 0 && (
                    <DetailRow
                      label={t('Post Delta')}
                      value={formatLogQuota(other.subscription_post_delta)}
                      mono
                    />
                  )}
                {other.subscription_consumed != null && (
                  <DetailRow
                    label={t('Final Consumed')}
                    value={formatLogQuota(other.subscription_consumed)}
                    mono
                  />
                )}
                {other.subscription_remain != null && (
                  <DetailRow
                    label={t('Remaining')}
                    value={`${formatLogQuota(other.subscription_remain)}${other.subscription_total != null ? ` / ${formatLogQuota(other.subscription_total)}` : ''}`}
                    mono
                  />
                )}
              </DetailSection>
            )}

            {/* Param override */}
            {other?.po && Array.isArray(other.po) && other.po.length > 0 && (
              <DetailSection
                icon={<Settings2 className='size-3.5' aria-hidden='true' />}
                label={`${t('Param Override')} (${other.po.length})`}
              >
                {other.po.filter(Boolean).map((line, idx) => {
                  const parsed = parseAuditLine(line)
                  if (!parsed) return null
                  return (
                    <div
                      // Audit lines can repeat; the immutable log position distinguishes occurrences.
                      // eslint-disable-next-line react/no-array-index-key
                      key={`${line}:${idx}`}
                      className='bg-background/60 flex min-w-0 flex-col gap-1.5 rounded border p-2 sm:flex-row sm:items-start sm:gap-2'
                    >
                      <StatusBadge
                        variant='neutral'
                        label={getParamOverrideActionLabel(parsed.action, t)}
                        className='shrink-0 font-medium'
                        copyable={false}
                      />
                      <span className='min-w-0 font-mono text-[11px] leading-relaxed break-all sm:wrap-break-word'>
                        {parsed.content}
                      </span>
                    </div>
                  )
                })}
              </DetailSection>
            )}

            {/* Content */}
            {displayDetails && (
              <div className='space-y-1.5'>
                <Label className='text-xs font-semibold'>{t('Content')}</Label>
                <div className='bg-muted/30 relative min-w-0 overflow-hidden rounded-md border p-2.5'>
                  <Button
                    variant='ghost'
                    size='sm'
                    className='absolute top-1.5 right-1.5 h-5 w-5 p-0'
                    onClick={() => copyToClipboard(displayDetails)}
                    title={t('Copy to clipboard')}
                    aria-label={t('Copy to clipboard')}
                  >
                    {copiedText === displayDetails ? (
                      <Check className='size-3 text-green-600' />
                    ) : (
                      <Copy className='size-3' />
                    )}
                  </Button>
                  <p className='min-w-0 pr-6 text-xs leading-relaxed break-all whitespace-pre-wrap sm:wrap-break-word'>
                    {displayDetails}
                  </p>
                </div>
              </div>
            )}
          </div>
        </TabsContent>
        {showRequestTrace && (
          <TabsContent value='trace' className='mt-0 min-w-0'>
            <RequestTracePanel log={props.log} callIO={other?.call_io_log} />
          </TabsContent>
        )}
        {props.isAdmin && (
          <TabsContent value='audit' className='mt-0 min-w-0'>
            <CodeBlock
              code={auditJson}
              language='json'
              title={t('Request Audit')}
              enableCollapse={false}
              maxExpandedLines={32}
              showLineNumbers
            >
              <CodeBlockCopyButton />
            </CodeBlock>
          </TabsContent>
        )}
        {props.isAdmin && (
          <TabsContent value='raw' className='mt-0 min-w-0'>
            <CodeBlock
              code={rawLogData}
              language='json'
              title={t('Raw Data')}
              enableCollapse={false}
              maxExpandedLines={32}
              showLineNumbers
            >
              <CodeBlockCopyButton />
            </CodeBlock>
          </TabsContent>
        )}
      </Tabs>
    </LogDetailsSheetFrame>
  )
}

function isDisplayableType(type: number): boolean {
  return [0, 2, 5, 6].includes(type)
}
