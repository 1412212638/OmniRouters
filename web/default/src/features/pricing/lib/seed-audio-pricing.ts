import type { PricingModel } from '../types'
import { readConditionalTaskPricing } from './billing-expression/task-display'

// Only reference-to-audio requests can carry a billable reference video.
const scenarios = [
  ['text_to_audio', false, 'Text to audio'],
  ['reference_to_audio', false, 'Reference to audio (without video)'],
  ['reference_to_audio', true, 'Reference to audio (with video)'],
  ['dub_video', false, 'Video dubbing'],
  ['separate_audio', false, 'Audio stem separation'],
] as const

export function getSeedAudioMinuteRates(model: PricingModel) {
  const schema = model.billing_usage_schema
  const actions = schema?.audio_task?.enum
  if (
    model.billing_mode !== 'tiered_expr' ||
    !model.billing_expr ||
    schema?.audio_seconds?.unit !== 'second' ||
    schema.has_reference_video?.type !== 'boolean' ||
    !actions ||
    actions.length !== 4 ||
    !scenarios.every(([action]) => actions.includes(action))
  )
    return null

  // A minute price is valid only when the charge is proportional to duration.
  const tiers = readConditionalTaskPricing(model.billing_expr, schema, 'audio')
  if (
    !tiers?.length ||
    tiers.some(
      (tier) =>
        tier.conditionText ||
        tier.constant !== 0 ||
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

  const rows = []
  for (const [action, video, label] of scenarios) {
    const tier = tiers.find(({ conditions }) =>
      conditions.every(
        ({ field, value }) =>
          value === (field === 'audio_task' ? action : String(video))
      )
    )
    if (!tier) return null
    const rate = tier.unitPrices.audio_seconds * 60
    if (!Number.isFinite(rate)) return null
    rows.push({ label, rate })
  }
  return rows
}
