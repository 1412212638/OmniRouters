import assert from 'node:assert/strict'
import { test } from 'node:test'

import { billingLogSearch, billingTime, periodBounds } from './format'

test('formats a Beijing month boundary in each billing interface language', () => {
  const timestamp = Date.parse('2026-11-30T16:00:00Z') / 1000
  const languages = {
    zhCN: 'zh-CN',
    zhTW: 'zh-TW',
    en: 'en',
    fr: 'fr',
    ja: 'ja',
    ru: 'ru',
    vi: 'vi',
  }
  for (const [language, locale] of Object.entries(languages)) {
    const expected = new Intl.DateTimeFormat(locale, {
      timeZone: 'Asia/Shanghai',
      dateStyle: 'medium',
      timeStyle: 'medium',
    }).format(timestamp * 1000)
    assert.equal(billingTime(timestamp, language), expected)
  }
})

test('links to the selected account up to the last included second', () => {
  const cutoff = Date.parse('2026-11-15T01:00:00+08:00') / 1000
  const period = periodBounds('2026-11', '2026-11', cutoff)
  const monthStart = Date.parse('2026-10-31T16:00:00Z')
  assert.equal(period.start * 1000, monthStart)
  assert.deepEqual(
    billingLogSearch({ organizationId: 71 }, period.start, period.end, ''),
    {
      billingOrgId: 71,
      startTime: monthStart,
      endTime: (cutoff - 1) * 1000,
      billingModelEmpty: true,
    }
  )
  const monthEnd = periodBounds('2026-10', '2026-10', cutoff)
  assert.equal(monthEnd.end * 1000, monthStart)
  assert.deepEqual(
    billingLogSearch({ userId: 2 }, monthEnd.start, monthEnd.end, 'model_%'),
    {
      billingUserId: 2,
      startTime: Date.parse('2026-09-30T16:00:00Z'),
      endTime: monthStart - 1000,
      model: 'model_%',
    }
  )
})
