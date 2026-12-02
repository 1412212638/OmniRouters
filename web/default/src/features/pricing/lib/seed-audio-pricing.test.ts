import assert from 'node:assert/strict'
import { test } from 'node:test'

import { useSystemConfigStore } from '@/stores/system-config-store'
import type { PricingModel } from '../types'
import {
  formatTaskUnitPrice,
  getDynamicDisplayGroupRatio,
} from './dynamic-price'
import { getSeedAudioMinuteRates } from './seed-audio-pricing'

const model: PricingModel = {
  id: 1,
  model_name: 'doubao-seed-audio-1.5',
  quota_type: 0,
  model_ratio: 1,
  completion_ratio: 1,
  enable_groups: ['base', 'discount'],
  group_ratio: { base: 1, discount: 0.5 },
  billing_mode: 'tiered_expr',
  billing_expr:
    'u("audio_seconds") / 60.0 * (u("audio_task") == "dub_video" ? 4.0 : u("audio_task") == "separate_audio" ? 0.35 : u("has_reference_video") == true ? 6.0 : 1.0)',
  billing_usage_schema: {
    audio_seconds: { type: 'number', unit: 'second' },
    audio_task: {
      enum: [
        'text_to_audio',
        'reference_to_audio',
        'dub_video',
        'separate_audio',
      ],
    },
    has_reference_video: { type: 'boolean' },
  },
}

test('SeedAudio minute prices cover only reachable tasks and use the configured expression and group', () => {
  const previous = useSystemConfigStore.getState().config
  useSystemConfigStore
    .getState()
    .setConfig({
      currency: {
        ...previous.currency,
        quotaDisplayType: 'CNY',
        usdExchangeRate: 1,
      },
    })
  try {
    const rows = getSeedAudioMinuteRates(model)
    assert.ok(rows)
    const amounts = (group: string) =>
      rows.map(({ rate }) =>
        formatTaskUnitPrice(rate, 'minute', {
          tokenUnit: 'M',
          groupRatioMultiplier: getDynamicDisplayGroupRatio(model, group),
        })
      )
    assert.deepEqual(amounts('base'), ['¥1', '¥1', '¥6', '¥4', '¥0.35'])
    assert.deepEqual(amounts('discount'), [
      '¥0.5',
      '¥0.5',
      '¥3',
      '¥2',
      '¥0.175',
    ])
    const custom = {
      ...model,
      billing_expr:
        'u("audio_seconds") / 60 * (u("audio_task") == "text_to_audio" ? 0 : 2)',
    }
    assert.deepEqual(
      getSeedAudioMinuteRates(custom)?.map((r) => r.rate),
      [0, 2, 2, 2, 2]
    )
  } finally {
    useSystemConfigStore.getState().setConfig(previous)
  }
})

test('unconfigured, fixed-plus-duration and nonlinear prices have no advertised minute rate', () => {
  for (const expression of [
    '',
    '1 + u("audio_seconds")',
    'u("audio_seconds") * u("audio_seconds")',
  ]) {
    assert.equal(
      getSeedAudioMinuteRates({ ...model, billing_expr: expression }),
      null
    )
  }
})
