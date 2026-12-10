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
import { resolveLocalizedText, type LocalizedText } from '@/lib/localized-text'

import type {
  BillingUsageFieldSchema,
  BillingUsageSchema,
  PricingModel,
} from '../types'

import {
  splitBillingExprAndRequestRules,
  type ParsedTaskTier,
  type TaskTierCondition,
} from './billing-expr'
import { formatBillingCondition } from './billing-expression/condition-display'
import { compileBillingExpression } from './billing-expression/parser'
import { visitExpression } from './billing-expression/types'
import { getTaskPricingDisplayTiers } from './task-matrix-display'

const PROVIDER_HIDDEN_TASK_MODELS = new Set([
  'agent-mv-1.0',
  'agent-mv-2.0',
  'agent-explain-comic-1.0',
  'agent-short-play-1.0',
  'agent-video-replicate-1.0',
  'agent-general-film-1.0',
  'agent-ecommerce-ad-1.0',
  'agent-drama-ad-1.0',
])

export function shouldHideTaskModelProvider(model: Pick<PricingModel, 'model_name'>): boolean {
  return PROVIDER_HIDDEN_TASK_MODELS.has(model.model_name || '')
}

const SIMPLE_TASK_TOKEN_FIELDS = new Set(['input_tokens', 'output_tokens'])

export function getSimpleTaskTokenFields(
  schema: BillingUsageSchema | undefined
): string[] | null {
  if (!schema) return null
  const fields = Object.entries(schema)
  const tokenFields = fields.map(([field]) => field)

  if (
    tokenFields.length === 0 ||
    fields.some(
      ([, definition]) =>
        definition.type !== 'number' || definition.unit !== 'token'
    ) ||
    tokenFields.some((field) => !SIMPLE_TASK_TOKEN_FIELDS.has(field))
  ) {
    return null
  }

  return tokenFields
}

function resolveTaskLocalizedText(
  value: LocalizedText,
  language: string
): string {
  if (!value || typeof value === 'string') return value || ''
  const languageTag = language.replace('_', '-')
  const normalizedLanguage =
    languageTag === 'zhCN'
      ? 'zh'
      : languageTag === 'zhTW'
        ? 'zh-TW'
        : languageTag
  const exact = value[normalizedLanguage]
  if (exact) return exact
  const baseLanguage = normalizedLanguage.split('-')[0]
  return value[baseLanguage] || resolveLocalizedText(value, normalizedLanguage)
}

export function taskPriceLabel(
  description: LocalizedText | undefined,
  field: string,
  language: string
): string {
  const localized =
    typeof description === 'object' && description
      ? { ...description, en: description.en?.trim() || field }
      : description
  return resolveTaskLocalizedText(localized, language) || field
}

export function taskEnumLabel(
  definition: BillingUsageFieldSchema | undefined,
  value: string,
  language: string
): string {
  return taskPriceLabel(definition?.enumLabels?.[value], value, language)
}

export function taskUsageUnitLabel(
  definition: { unit?: string; unitLabel?: LocalizedText } | undefined,
  language: string,
  fallback: string
): string {
  if (definition?.unit !== 'count') return fallback
  return resolveTaskLocalizedText(definition.unitLabel, language) || fallback
}

export function taskPricingConditions(
  conditions: TaskTierCondition[],
  schema: BillingUsageSchema | undefined,
  language: string,
  t: (key: string) => string
): string {
  return conditions
    .map((condition, index) => ({ ...condition, index }))
    .sort((left, right) => {
      const leftIsResolution = /resolution|分辨率/i.test(left.field)
      const rightIsResolution = /resolution|分辨率/i.test(right.field)
      if (leftIsResolution !== rightIsResolution) {
        return leftIsResolution ? -1 : 1
      }
      return left.index - right.index
    })
    .map(({ field, value }) => {
      const definition = schema?.[field]
      const label = taskPriceLabel(definition?.description, field, language)
      if (definition?.type === 'boolean') {
        return `${label}: ${value === 'true' ? t('Yes') : t('No')}`
      }
      const optionLabel = taskEnumLabel(definition, value, language)
      return optionLabel !== value ? optionLabel : `${label}: ${optionLabel}`
    })
    .join(' · ')
}

export function hasSimpleTaskPricing(model: PricingModel): boolean {
  if (
    !model.billing_usage_schema ||
    model.billing_mode !== 'tiered_expr' ||
    !model.billing_expr
  ) {
    return false
  }
  const split = splitBillingExprAndRequestRules(model.billing_expr)
  if (split.requestRuleExpr?.trim()) return false
  const tiers = getTaskPricingDisplayTiers(
    split.billingExpr,
    model.billing_usage_schema
  )
  return tiers.length === 1 && !tiers[0].conditionText
}

export function taskTierConditions(
  tier: ParsedTaskTier,
  schema: BillingUsageSchema | undefined,
  language: string,
  t: (key: string) => string
): string {
  const usage = taskPricingConditions(tier.conditions, schema, language, t)
  const time = tier.conditionText
    ? (formatBillingCondition(tier.conditionText, t, language) ??
      tier.conditionText)
    : ''
  return [usage, time].filter(Boolean).join(' · ')
}

export function pricingDisplayFallbackKey(
  expression: string,
  schema: BillingUsageSchema | null | undefined
): string {
  const compiled = compileBillingExpression(expression)
  let missingUsageMetadata = false
  if (compiled.status === 'ready') {
    visitExpression(compiled.ast, (node) => {
      if (node.kind !== 'call' || node.name !== 'u') return
      const key = node.args[0]
      if (
        !schema ||
        key.kind !== 'literal' ||
        typeof key.value !== 'string' ||
        !Object.hasOwn(schema, key.value)
      ) {
        missingUsageMetadata = true
      }
    })
  }
  return missingUsageMetadata
    ? 'Task usage metadata is unavailable. Pricing details cannot be displayed.'
    : 'This expression cannot be expanded into a price table. View the original expression below.'
}
