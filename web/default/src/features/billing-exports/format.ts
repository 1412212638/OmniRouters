import type { TFunction } from 'i18next'

import { toIntlLocale } from '@/i18n/languages'

import type { BillingScope } from './types'

const billingSources: Record<string, string> = {
  wallet: 'Wallet',
  subscription: 'Subscription',
  organization: 'Organization wallet',
  wallet_topup: 'Top-up order',
  subscription_order: 'Subscription order',
  wallet_paid: 'Paid funding',
  wallet_gift: 'Promotional credit',
  wallet_adjustment: 'Balance adjustment',
  wallet_unclassified: 'Unclassified funding',
  wallet_transfer_out: 'Transfer to organization',
  wallet_tool_fee: 'Wallet tool fee',
  organization_topup: 'Organization top-up',
  organization_transfer_in: 'Transfer into organization',
  unverified_funding_source: 'Unverified billing source',
}

export function sourceLabel(source: string, t: TFunction) {
  return t(billingSources[source] ?? source)
}

export function unitLabel(unit: string, symbol: string, t: TFunction) {
  if (unit === 'Tokens') return t('Subscription tokens')
  if (unit === 'Custom currency' && symbol) return symbol
  return t(unit)
}

export function billingTime(seconds: number, language: string) {
  return new Intl.DateTimeFormat(toIntlLocale(language), {
    timeZone: 'Asia/Shanghai',
    dateStyle: 'medium',
    timeStyle: 'medium',
  }).format(seconds * 1000)
}

/** The usage-log URL takes milliseconds and includes its last second. */
export function billingLogSearch(
  scope: BillingScope,
  start: number,
  end: number,
  model?: string
) {
  return {
    ...(scope.organizationId !== undefined
      ? { billingOrgId: scope.organizationId }
      : { billingUserId: scope.userId }),
    startTime: start * 1000,
    endTime: (end - 1) * 1000,
    ...(model === '' ? { billingModelEmpty: true } : { model }),
  }
}

export function periodBounds(
  startMonth: string,
  endMonth: string,
  asOf: number
) {
  const start = Date.parse(`${startMonth}-01T00:00:00+08:00`) / 1000
  const [year, month] = endMonth.split('-').map(Number)
  const nextMonth = Date.UTC(year, month, 1) / 1000 - 8 * 3600
  return { start, end: Math.min(nextMonth, asOf) }
}
