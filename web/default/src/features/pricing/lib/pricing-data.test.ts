import assert from 'node:assert/strict'
import { describe, test } from 'node:test'

import type { PricingModel } from '../types'
import { getCatalogPricingRatios } from './model-helpers'
import { getPricingQueryKey, resolveModelGroupRatios } from './pricing-data'

const model: PricingModel = {
  id: 1,
  model_name: 'example-model',
  quota_type: 0,
  model_ratio: 1,
  completion_ratio: 1,
  enable_groups: ['default'],
}

describe('pricing data resolution', () => {
  test('multiplies the group and model factors even with a legacy pricing response', () => {
    const ratios = resolveModelGroupRatios(
      { ...model, model_group_ratio: { default: 0.6 } },
      { default: 0.8 },
      { default: { 'example-model': 0.6 } }
    )

    assert.equal(ratios.default, 0.48)
  })

  test('falls back to generic and model-specific ratios for older responses', () => {
    const ratios = resolveModelGroupRatios(
      model,
      { default: 0.8 },
      { default: { 'example-model': 0.6 } }
    )

    assert.equal(ratios.default, 0.48)
  })

  test('applies the configured discount exactly once to the tier output price', () => {
    const ratios = resolveModelGroupRatios(
      { ...model, model_group_ratio: { 'openai-1': 1.08 } },
      { 'openai-1': 7.2, openai: 7.2 },
      { 'openai-1': { 'example-model': 0.15 } }
    )
    assert.equal(ratios['openai-1'], 1.08)
    assert.equal(40 * ratios['openai-1'], 43.2)
    assert.equal(ratios.openai, 7.2)
  })

  test('shows the model discount for the group supplying the displayed price', () => {
    const pricedModel = {
      ...model,
      enable_groups: ['openai', 'openai-1'],
      group_ratio: { openai: 7.2, 'openai-1': 1.08 },
      modelFactorsByGroup: { 'openai-1': 0.15 },
    }
    assert.deepEqual(getCatalogPricingRatios(pricedModel), {
      effectiveRatio: 1.08, discountRatio: 0.15,
    })
    assert.deepEqual(getCatalogPricingRatios(pricedModel, 'openai'), {
      effectiveRatio: 7.2, discountRatio: 7.2,
    })
  })

  test('isolates pricing query caches by user and workspace', () => {
    assert.notDeepEqual(
      getPricingQueryKey(7, null),
      getPricingQueryKey(8, null)
    )
    assert.notDeepEqual(getPricingQueryKey(7, null), getPricingQueryKey(7, 42))
  })
})
