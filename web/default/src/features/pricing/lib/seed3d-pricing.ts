import type { PricingModel } from '../types'
import { splitBillingExprAndRequestRules } from './billing-expr'
import { tryParseTaskMatrixConfig } from './task-expr'

// The plugin publishes one usage example per geometry or texture tier.
export function getSeed3DPrices(model: PricingModel) {
  const schema = model.billing_usage_schema
  const examples = model.billing_usage_examples
  if (!schema?.geometry_tokens || !schema.texture_tokens || !examples?.length || !model.billing_expr) return null
  const { billingExpr } = splitBillingExprAndRequestRules(model.billing_expr)
  const matrix = tryParseTaskMatrixConfig(billingExpr, schema)
  if (matrix?.rows.length !== 1 || matrix.rows[0].constant !== 0) return null
  const rates = matrix.rows[0].unitPrices
  function prices(field: string) {
    return (examples ?? []).filter(({ facts }) => Number(facts[field]) > 0).map(({ label, facts }) => ({
      label,
      price: Number(facts[field]) * (rates[field] ?? 0) / 1_000_000,
    }))
  }
  const geometry = prices('geometry_tokens')
  const textures = prices('texture_tokens')
  if (!geometry.length || !textures.length) return null
  return { geometry, textures }
}
