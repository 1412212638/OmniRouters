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
import type { BillingUsageExample, BillingUsageSchema } from '../types'
import {
  parseTaskTiersFromExpr,
  splitBillingExprAndRequestRules,
  type ParsedTaskTier,
  type TaskTierCondition,
} from './billing-expr'
import { readConditionalTaskPricing } from './billing-expression/task-display'
import {
  getTaskConditionFields,
  getTaskConditionCombinations,
  taskMatrixRowLabel,
  tryParseTaskMatrixConfig,
} from './task-expr'

/**
 * Marketplace display helper: expand a recognized task matrix (flat/uniform
 * or a full enum partition) into one row per combination. Returns null when
 * the schema has no enum fields or the expression is not a recognized matrix,
 * so callers keep the raw parsed-tier display.
 */
export function getTaskMatrixDisplayTiers(
  expression: string | null | undefined,
  schema: BillingUsageSchema | null | undefined
): ParsedTaskTier[] | null {
  if (!schema) return null
  if (getTaskConditionFields(schema).length === 0) return null

  const matrix = tryParseTaskMatrixConfig(expression, schema)
  if (!matrix) return null

  return matrix.rows.map((row) => ({
    label: taskMatrixRowLabel(row.combination),
    conditions: Object.entries(row.combination)
      .sort(([left], [right]) => left.localeCompare(right))
      .map(([field, value]) => ({ field, value })),
    constant: row.constant,
    unitPrices: { ...row.unitPrices },
    freeQuantities: { ...row.freeQuantities },
  }))
}

/** Display explicit conditions for a fallback only when its complement is unique.
 * Unlike the editor matrix, unrelated schema fields do not expand the price table.
 */
export function getTaskPricingDisplayTiers(
  expression: string | null | undefined,
  schema: BillingUsageSchema | null | undefined,
  examples?: BillingUsageExample[]
): ParsedTaskTier[] {
  const tiers = parseTaskTiersFromExpr(expression || '', schema, true)
  const base = tiers.length === 1 ? tiers[0] : undefined
  if (schema?.credits?.pricingDisplay === 'per_video_second' && examples?.length &&
      base && base.constant === 0 && !base.conditions.length && !base.conditionText &&
      Object.keys(base.unitPrices).length === 1 && base.unitPrices.credits !== undefined) {
    const durationField = schema.video_seconds ? 'video_seconds' : schema.audio_seconds ? 'audio_seconds' : 'billable_seconds'
    return examples.flatMap(({ label, facts }) => {
      const seconds = Number(facts.billable_seconds ?? facts.audio_seconds)
      const credits = Number(facts.credits)
      if (!Number.isFinite(seconds) || seconds <= 0 || !Number.isFinite(credits) || credits < 0) return []
      // For composition jobs the legacy billable duration includes the composition's equivalent seconds.
      const rate = credits / seconds
      const unitPrices = { [durationField]: rate * base.unitPrices.credits }
      if (facts.compose_count === 1 && typeof facts.video_seconds === 'number') {
        unitPrices.compose_count = Math.max(0, credits - rate * facts.video_seconds) * base.unitPrices.credits
      }
      const conditions = Object.entries(facts)
        .filter(([field]) => schema[field]?.enum || (field === 'lip_sync' && schema[field]?.type === 'boolean'))
        .map(([field, value]) => ({ field, value: String(value) }))
      return [{ ...base, label, conditions, unitPrices }]
    })
  }
  if (tiers.length === 0 && expression && schema) {
    const { billingExpr } = splitBillingExprAndRequestRules(expression)
    return readConditionalTaskPricing(billingExpr, schema) ?? []
  }
  const fallback = tiers.at(-1)
  if (
    schema &&
    tiers.length === 1 &&
    fallback &&
    !fallback.conditions.length &&
    !fallback.conditionText
  ) {
    const conditions = getTaskConditionFields(schema).flatMap(([field, definition]) =>
      definition.enum?.length === 1 ? [{ field, value: definition.enum[0] }] : []
    )
    if (conditions.length) return [{ ...fallback, conditions }]
  }
  if (!schema || tiers.length < 2 || !fallback) return tiers
  const previous = tiers.slice(0, -1)
  const fields = [
    ...new Set(
      previous.flatMap((tier) =>
        tier.conditions.map((condition) => condition.field)
      )
    ),
  ].sort()
  if (fields.some((field) => !schema[field])) return tiers
  const visibleSchema = Object.fromEntries(
    fields.map((field) => [field, schema[field]])
  )
  const combinations: TaskTierCondition[][] = getTaskConditionCombinations(
    visibleSchema
  ).map((row) =>
    Object.entries(row).map(([field, value]) => ({ field, value }))
  )
  const remaining = combinations.filter(
    (combination) =>
      !previous.some((tier) =>
        tier.conditions.every((condition) =>
          combination.some(
            (value) =>
              value.field === condition.field && value.value === condition.value
          )
        )
      )
  )
  if (remaining.length !== 1) return tiers
  return [...previous, { ...fallback, conditions: remaining[0] }]
}
