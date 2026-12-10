import { EXCLUDED_GROUPS, FILTER_ALL, QUOTA_TYPE_VALUES } from '../constants'
import type { PricingModel, PricingUsableGroup } from '../types'

// ----------------------------------------------------------------------------
// Model Helper Utilities
// ----------------------------------------------------------------------------

/**
 * Get available groups for a model
 */
export function getAvailableGroups(
  model: PricingModel,
  usableGroup: PricingUsableGroup
): string[] {
  const modelEnableGroups = Array.isArray(model.enable_groups)
    ? model.enable_groups
    : []

  return Object.keys(usableGroup)
    .filter((g) => !EXCLUDED_GROUPS.includes(g))
    .filter(
      (g) => modelEnableGroups.includes(g) || modelEnableGroups.includes('all')
    )
}

/**
 * Read a configured group ratio while preserving valid zero ratios.
 */
export function getConfiguredGroupRatio(
  groupRatio: Record<string, number>,
  group: string
): number {
  const ratio = groupRatio[group]
  return typeof ratio === 'number' && Number.isFinite(ratio) ? ratio : 1
}

export function getGroupDiscountRatio(model: PricingModel, group: string, effectiveRatio: number) {
  return model.modelFactorsByGroup?.[group] ?? effectiveRatio
}

/**
 * Resolve the group ratio used by model square summary prices.
 *
 * When no specific group is selected, the model square shows the best price
 * available to the viewer. When a group filter is active, it mirrors classic
 * and shows that group's price.
 */
export function getCatalogPricingRatios(
  model: PricingModel,
  selectedGroup?: string,
  usableGroup?: PricingUsableGroup
) {
  const modelEnableGroups = Array.isArray(model.enable_groups)
    ? model.enable_groups
    : []
  const groupRatio = model.group_ratio || {}

  const availableGroups = usableGroup
    ? getAvailableGroups(model, usableGroup)
    : modelEnableGroups.filter((group) => group !== 'all')

  const ratiosFor = (group: string) => {
    const effectiveRatio = getConfiguredGroupRatio(groupRatio, group)
    return {
      effectiveRatio,
      discountRatio: getGroupDiscountRatio(model, group, effectiveRatio),
    }
  }

  if (
    selectedGroup &&
    selectedGroup !== FILTER_ALL &&
    availableGroups.includes(selectedGroup) &&
    (modelEnableGroups.includes(selectedGroup) ||
      modelEnableGroups.includes('all'))
  ) {
    return ratiosFor(selectedGroup)
  }

  let cheapestGroup: string | undefined
  let minRatio = Number.POSITIVE_INFINITY

  for (const group of availableGroups) {
    const ratio = groupRatio[group]
    if (
      typeof ratio === 'number' &&
      Number.isFinite(ratio) &&
      ratio < minRatio
    ) {
      cheapestGroup = group
      minRatio = ratio
    }
  }

  return cheapestGroup === undefined
    ? { effectiveRatio: 1, discountRatio: 1 }
    : ratiosFor(cheapestGroup)
}

export function getDisplayGroupRatio(
  model: PricingModel,
  selectedGroup?: string,
  usableGroup?: PricingUsableGroup
): number {
  return getCatalogPricingRatios(model, selectedGroup, usableGroup).effectiveRatio
}

/**
 * Replace model placeholder in endpoint path
 */
export function replaceModelInPath(path: string, modelName: string): string {
  return path.replaceAll('{model}', modelName)
}

/**
 * Prefix a model name with its configured developer for public catalog views.
 * Channel suppliers remain separate metadata and do not affect this label.
 */
export function getDisplayedModelName(model: PricingModel, t?: (key: string) => string): string {
  const modelName = model.model_name || ''
  if (modelName === 'agent-ecommerce-ad-1.0') return t?.('E-commerce Ad Film') ?? 'E-commerce Ad Film'
  if (modelName === 'agent-drama-ad-1.0') return t?.('Drama Ads') ?? 'Drama Ads'
  const identityName = (model.developer_name || model.vendor_name)?.trim()
  if (!identityName) return modelName

  const normalizedIdentity = identityName.toLowerCase()
  if (modelName.toLowerCase().startsWith(`${normalizedIdentity}/`)) {
    return modelName
  }

  return `${normalizedIdentity}/${modelName}`
}

/**
 * Check if model is token-based pricing
 */
export function isTokenBasedModel(model: PricingModel): boolean {
  return model.quota_type === QUOTA_TYPE_VALUES.TOKEN
}

export function isFreePricingModel(
  model: PricingModel,
  displayRatio: number
): boolean {
  if (displayRatio === 0) return true
  // Dynamic pricing can use zero placeholders for otherwise paid requests.
  if (
    model.billing_mode === 'tiered_expr' ||
    model.billing_expr?.trim() ||
    model.sora_per_request_pricing?.enabled
  )
    return false
  if (isTokenBasedModel(model)) {
    return (
      model.model_ratio === 0 &&
      Number.isFinite(model.completion_ratio) &&
      model.completion_ratio >= 0
    )
  }
  return (
    model.quota_type === QUOTA_TYPE_VALUES.REQUEST && model.model_price === 0
  )
}
