import type { BillingUsageSchema, PricingModel } from '../types'
import { readConditionalTaskPricing } from './billing-expression/task-display'

// Only reference-to-audio requests can carry a billable reference video.
const scenarios = [
  ['text_to_audio', false, 'Text to audio'],
  ['reference_to_audio', false, 'Reference to audio (without video)'],
  ['reference_to_audio', true, 'Reference to audio (with video)'],
  ['dub_video', false, 'Video dubbing'],
  ['separate_audio', false, 'Audio stem separation'],
] as const

export function isSeedAudioPricingSchema(
  schema?: BillingUsageSchema
): schema is BillingUsageSchema {
  const actions = schema?.audio_task?.enum
  return (
    schema?.audio_seconds?.type === 'number' &&
    schema.audio_seconds.unit === 'second' &&
    schema.has_reference_video?.type === 'boolean' &&
    actions?.length === 4 &&
    scenarios.every(([action]) => actions.includes(action))
  )
}

export function emptySeedAudioPrices() {
  return scenarios.map(([action, video, label]) => ({
    action,
    video,
    label,
    rate: 0,
    constant: 0,
  }))
}

export function readSeedAudioPrices(
  expression: string,
  schema: BillingUsageSchema
) {
  const rows = emptySeedAudioPrices()
  if (!expression.trim()) return rows
  // Resolve the affine coefficients directly in minutes, without rounding the stored prices.
  const tiers = readConditionalTaskPricing(expression, schema, 'audio', {
    audio_seconds: 60,
  })
  if (
    !tiers?.length ||
    tiers.some(
      (tier) =>
        tier.conditionText ||
        Object.keys(tier.unitPrices).some(
          (field) => field !== 'audio_seconds'
        ) ||
        tier.conditions.some(
          ({ field }) =>
            field !== 'audio_task' && field !== 'has_reference_video'
        )
    )
  )
    return null

  for (const row of rows) {
    const tier = tiers.find(({ conditions }) =>
      conditions.every(
        ({ field, value }) =>
          value === (field === 'audio_task' ? row.action : String(row.video))
      )
    )
    if (!tier) return null
    row.rate = tier.unitPrices.audio_seconds ?? 0
    row.constant = tier.constant
  }
  return rows
}

export function writeSeedAudioPrices(
  rows: ReturnType<typeof emptySeedAudioPrices>
) {
  return rows
    .map(({ action, video, rate, constant }, index) => {
      const label =
        action === 'reference_to_audio' && video
          ? 'reference_to_audio_with_video'
          : action
      const price = `tier("${label}", ${constant} + u("audio_seconds") / 60.0 * ${rate})`
      if (index === rows.length - 1) return price
      const reference =
        action === 'reference_to_audio'
          ? ` && u("has_reference_video") == ${video}`
          : ''
      return `u("audio_task") == "${action}"${reference} ? ${price}`
    })
    .join(' : ')
}

export function getSeedAudioMinuteRates(model: PricingModel) {
  if (
    model.billing_mode !== 'tiered_expr' ||
    !model.billing_expr?.trim() ||
    !isSeedAudioPricingSchema(model.billing_usage_schema)
  )
    return null
  const rows = readSeedAudioPrices(
    model.billing_expr,
    model.billing_usage_schema
  )
  return rows && rows.every((row) => row.constant === 0) ? rows : null
}
