import type { PricingModel } from '../types'

export function getPricingQueryKey(
  userId: number | undefined,
  organizationId: number | null
) {
  return [
    'pricing',
    userId ?? 'anonymous',
    organizationId ?? 'personal',
  ] as const
}

export function resolveModelGroupRatios(
  model: PricingModel,
  groupRatios: Record<string, number>,
  groupModelRatios: Record<string, Record<string, number>>
): Record<string, number> {
  return Object.fromEntries(
    Object.entries(groupRatios).map(([group, base]) => {
      const modelRatio = groupModelRatios[group]?.[model.model_name]
      const effective = modelRatio === undefined
        ? model.model_group_ratio?.[group] ?? base
        : base * modelRatio
      return [group, effective]
    })
  )
}
