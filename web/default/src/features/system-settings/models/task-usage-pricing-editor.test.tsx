import assert from 'node:assert/strict'
import { after, test } from 'node:test'

import { Window } from 'happy-dom'

import type { BillingUsageSchema } from '@/features/pricing/types'

const dom = new Window({ url: 'http://localhost' })
for (const key of [
  'window',
  'document',
  'navigator',
  'HTMLElement',
  'Element',
  'Event',
  'MouseEvent',
  'Node',
  'MutationObserver',
  'ResizeObserver',
  'getComputedStyle',
  'requestAnimationFrame',
  'cancelAnimationFrame',
] as const) {
  Object.defineProperty(globalThis, key, {
    configurable: true,
    value: key === 'window' ? dom : dom[key],
  })
}
Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })
const { act, useState } = await import('react')
const { createRoot } = await import('react-dom/client')
const { createInstance } = await import('i18next')
const { I18nextProvider } = await import('react-i18next')
const { TaskUsagePricingEditor } = await import('./task-usage-pricing-editor')
const { TaskPricingSection } =
  await import('@/features/pricing/components/task-pricing-section')
const { renderToStaticMarkup } = await import('react-dom/server')
const {
  tryParseTaskMatrixConfig,
  evaluateTaskVisualConfig,
  taskMatrixToTiers,
} = await import('@/features/pricing/lib/task-expr')
const i18n = createInstance()
await i18n.init({ lng: 'en', resources: {} })

after(() => dom.close())

test('Seed3D edits per thousand tokens and quotes combined and standalone tasks', async () => {
  const { meta } = await import(
    new URL('../../../../../../plugins/tasks/doubao/plugin.js', import.meta.url).href
  )
  const { schema, examples } = meta.usageProfiles.find((profile: { models: string[] }) =>
    profile.models.includes('doubao-seed3d-3.0')
  )
  const host = document.createElement('div')
  document.body.append(host)
  const root = createRoot(host)
  let expression = ''
  async function render() {
    await act(async () => {
      root.render(
        <I18nextProvider i18n={i18n}>
          <TaskUsagePricingEditor schema={schema} expression={expression}
            onExpressionChange={(value) => { expression = value }} />
        </I18nextProvider>
      )
    })
  }
  try {
    await render()
    assert.equal(host.querySelectorAll('input').length, 2)
    const setter = Object.getOwnPropertyDescriptor(dom.HTMLInputElement.prototype, 'value')?.set
    assert.ok(setter)
    for (const [field, price] of [['geometry_tokens', '0.08'], ['texture_tokens', '0.1']]) {
      const input = host.querySelector<HTMLInputElement>(`input[aria-label="${field}"]`)
      assert.ok(input)
      await act(async () => {
        input.focus()
        setter.call(input, price)
        input.dispatchEvent(new Event('input', { bubbles: true }))
      })
      await act(async () => input.blur())
      await render()
      assert.equal(input.value, price)
    }
    const html = renderToStaticMarkup(
      <I18nextProvider i18n={i18n}>
        <TaskPricingSection
          model={{
            id: 0, model_name: 'doubao-seed3d-3.0', quota_type: 0, model_ratio: 1,
            completion_ratio: 1, enable_groups: [], billing_expr: expression,
            billing_usage_schema: schema, billing_usage_examples: examples,
          }}
          priceRate={1} usdExchangeRate={1} groupRatio={0.5}
        />
      </I18nextProvider>
    )
    assert.ok(html.includes('Mesh texturing'))
    assert.ok(html.includes('$2.56'), html)
    assert.ok(html.includes('$1.2'))
    assert.ok(html.includes('$7.28'))
  } finally {
    await act(async () => root.unmount())
    host.remove()
  }
})

test('speech model details render output per 10K characters with customer discounts', () => {
  for (const [ratio, expected] of [
    [1, '$3.5'],
    [0.6, '$2.1'],
  ] as const) {
    const html = renderToStaticMarkup(
      <I18nextProvider i18n={i18n}>
        <TaskPricingSection
          model={{
            id: 0,
            model_name: 'speech-2.8-hd',
            quota_type: 0,
            model_ratio: 1,
            completion_ratio: 1,
            enable_groups: [],
            billing_expr: 'tier("base", u("characters") * 0.00035)',
            billing_usage_schema: {
              characters: { type: 'number', unit: 'count' },
            },
          }}
          priceRate={1}
          usdExchangeRate={1}
          groupRatio={ratio}
        />
      </I18nextProvider>
    )
    assert.ok(html.includes('Output'))
    assert.ok(html.includes(`${expected} / 10K characters`))
  }
})

test('speech editor loads legacy prices per 10K characters and saves equivalent actual-character billing', async () => {
  const schema: BillingUsageSchema = {
    characters: {
      type: 'number',
      unit: 'count',
      unitLabel: { en: 'characters' },
    },
  }
  let saved = 'tier("base", u("characters") * 0.00035)'
  function Harness() {
    const [expression, setExpression] = useState(saved)
    return (
      <TaskUsagePricingEditor
        schema={schema}
        expression={expression}
        onExpressionChange={(next) => {
          saved = next
          setExpression(next)
        }}
      />
    )
  }
  const host = document.createElement('div')
  document.body.append(host)
  const root = createRoot(host)
  try {
    const render = async (key: string) => {
      await act(async () =>
        root.render(
          <I18nextProvider i18n={i18n}>
            <Harness key={key} />
          </I18nextProvider>
        )
      )
    }
    const inputFor = () => {
      const input = host.querySelector<HTMLInputElement>(
        'input[aria-label="characters base"]'
      )
      assert.ok(input)
      return input
    }
    await render('initial')
    assert.equal(inputFor().value, '3.5')
    assert.ok(host.textContent?.includes('10K characters'))
    assert.equal(
      saved,
      'tier("base", u("characters") * 0.00035)',
      'opening must preserve stored prices'
    )
    const setter = Object.getOwnPropertyDescriptor(
      dom.HTMLInputElement.prototype,
      'value'
    )?.set
    assert.ok(setter)
    const input = inputFor()
    await act(async () => {
      input.focus()
      setter.call(input, '7')
      input.dispatchEvent(new Event('input', { bubbles: true }))
    })
    await act(async () => input.blur())
    const config = tryParseTaskMatrixConfig(saved, schema)
    assert.ok(config)
    assert.equal(config.rows[0].unitPrices.characters, 0.0007)
    for (const [characters, expected] of [
      [100, 0.07],
      [1000, 0.7],
      [10000, 7],
    ]) {
      const result = evaluateTaskVisualConfig(
        { tiers: taskMatrixToTiers(config, schema) },
        { characters },
        schema
      )
      assert.ok(result)
      assert.ok(Math.abs(result.total - expected) < 1e-10)
    }
    await render('reopened')
    assert.equal(inputFor().value, '7')
  } finally {
    await act(async () => root.unmount())
    host.remove()
  }
})

test('task prices retain typed decimals through expression updates, blur and reopening', async () => {
  const schema: BillingUsageSchema = {
    resolution: { enum: ['720p', '1080p'] },
    billable_tokens: { type: 'number', unit: 'token' },
    seconds: { type: 'number', unit: 'second' },
    images: { type: 'number', unit: 'count', freeQuantity: 1 },
  }
  let saved = ''
  function Harness() {
    const [expression, setExpression] = useState(saved)
    return (
      <TaskUsagePricingEditor
        schema={schema}
        expression={expression}
        onExpressionChange={(next) => {
          saved = next
          setExpression(next)
        }}
      />
    )
  }
  const host = document.createElement('div')
  document.body.append(host)
  const root = createRoot(host)
  const inputFor = (label: string) => {
    const input = host.querySelector<HTMLInputElement>(
      `input[aria-label="${label}"]`
    )
    assert.ok(input, label)
    return input
  }
  // Use the native setter to simulate browser edits without updating React's tracker.
  const setValue = Object.getOwnPropertyDescriptor(
    dom.HTMLInputElement.prototype,
    'value'
  )?.set
  assert.ok(setValue)
  const edit = async (label: string, drafts: string[]) => {
    const input = inputFor(label)
    await act(async () => input.focus())
    for (const draft of drafts) {
      await act(async () => {
        setValue.call(input, draft)
        input.dispatchEvent(new Event('input', { bubbles: true }))
      })
      assert.equal(
        inputFor(label),
        input,
        'expression updates must not remount'
      )
      assert.equal(input.value, draft, `keep intermediate text ${draft}`)
    }
    await act(async () => input.blur())
    return input
  }
  const render = async (key: string) => {
    await act(async () =>
      root.render(
        <I18nextProvider i18n={i18n}>
          <Harness key={key} />
        </I18nextProvider>
      )
    )
  }
  try {
    await render('initial')
    assert.equal(saved, '', 'opening must not change existing settings')
    await edit('Fixed price 720p', ['0', '0.', '0.1'])
    await edit('billable_tokens 720p', ['2', '2.', '2.3'])
    await edit('seconds 720p', ['0', '0.', '0.0', '0.04', '0.042'])
    await edit('images 720p', ['0.02']) // Pasted fractional image price.
    await edit('Free quantity images 720p', ['5'])
    await edit('billable_tokens 1080p', ['0', '0.', '0.1'])
    const parsed = tryParseTaskMatrixConfig(saved, schema)
    assert.ok(parsed)
    assert.equal(parsed.rows[0].constant, 0.1)
    assert.deepEqual(parsed.rows[0].unitPrices, {
      billable_tokens: 2.3,
      images: 0.02,
      seconds: 0.042,
    })
    assert.equal(parsed.rows[0].freeQuantities.images, 5)
    assert.equal(parsed.rows[1].constant, 0)
    assert.equal(parsed.rows[1].unitPrices.billable_tokens, 0.1)
    const result = evaluateTaskVisualConfig(
      { tiers: taskMatrixToTiers(parsed, schema) },
      {
        resolution: '720p',
        billable_tokens: 1_000_000,
        seconds: 10,
        images: 7,
      },
      schema
    )
    assert.ok(result)
    assert.ok(Math.abs(result.total - 2.86) < 1e-10)
    const expressionBeforeReload = saved
    await render('reopened')
    assert.equal(saved, expressionBeforeReload)
    for (const [label, value] of [
      ['Fixed price 720p', '0.1'],
      ['billable_tokens 720p', '2.3'],
      ['seconds 720p', '0.042'],
      ['images 720p', '0.02'],
      ['Free quantity images 720p', '5'],
      ['billable_tokens 1080p', '0.1'],
    ]) {
      assert.equal(inputFor(label).value, value)
    }
    // Zero prices stay valid, and existing finite/non-negative guards remain active.
    await edit('Fixed price 720p', [''])
    assert.equal(inputFor('Fixed price 720p').value, '0')
    await edit('seconds 720p', ['-2'])
    assert.equal(inputFor('seconds 720p').value, '0')
    await edit('images 720p', ['1e999'])
    assert.equal(inputFor('images 720p').value, '0')
    const reset = [...host.querySelectorAll('button')].find(
      (button) => button.textContent === 'Reset'
    )
    assert.ok(reset)
    await act(async () => reset.click())
    assert.equal(inputFor('billable_tokens 720p').value, '0')
    assert.equal(inputFor('Free quantity images 720p').value, '1')
  } finally {
    await act(async () => root.unmount())
    host.remove()
  }
})

test('SeedAudio editor opens the saved minute expression and edits only the selected reference scenario', async () => {
  const schema: BillingUsageSchema = {
    audio_seconds: { type: 'number', unit: 'second' },
    audio_task: {
      enum: [
        'text_to_audio',
        'reference_to_audio',
        'separate_audio',
        'dub_video',
      ],
    },
    has_reference_video: { type: 'boolean' },
  }
  const original =
    'u("audio_seconds") / 60.0 * (u("audio_task") == "dub_video" ? 4.0 : u("audio_task") == "separate_audio" ? 0.35 : u("has_reference_video") == true ? 6.0 : 1.0)'
  let saved = original
  function Harness() {
    const [value, setValue] = useState(saved)
    return (
      <TaskUsagePricingEditor
        schema={schema}
        expression={value}
        onExpressionChange={(next) => {
          saved = next
          setValue(next)
        }}
      />
    )
  }
  const host = document.createElement('div')
  document.body.append(host)
  const root = createRoot(host)
  const render = (key: string) =>
    act(async () => {
      root.render(
        <I18nextProvider i18n={i18n}>
          <Harness key={key} />
        </I18nextProvider>
      )
    })
  const minuteFields = () =>
    [...host.querySelectorAll<HTMLInputElement>('input[aria-label$="Price per minute"]')]
  try {
    await render('initial')
    assert.deepEqual(
      minuteFields().map((el) => el.value),
      ['1', '1', '6', '4', '0.35']
    )
    assert.equal(saved, original)
    const input = minuteFields()[2]
    const setter = Object.getOwnPropertyDescriptor(
      dom.HTMLInputElement.prototype,
      'value'
    )?.set
    assert.ok(setter)
    await act(async () => {
      input.focus()
      setter.call(input, '5.25')
      input.dispatchEvent(new Event('input', { bubbles: true }))
    })
    await act(async () => input.blur())
    await render('reopened')
    assert.deepEqual(
      minuteFields().map((el) => el.value),
      ['1', '1', '5.25', '4', '0.35']
    )
    const { evaluateBillingExpression } =
      await import('@/features/pricing/lib/billing-expression/runtime')
    for (const [task, video, expected] of [
      ['text_to_audio', false, 0.5],
      ['reference_to_audio', false, 0.5],
      ['reference_to_audio', true, 2.625],
      ['dub_video', false, 2],
      ['separate_audio', false, 0.175],
    ] as const) {
      const result = evaluateBillingExpression(saved, {
        usage: {
          audio_seconds: 30,
          audio_task: task,
          has_reference_video: video,
        },
      })
      assert.ok(result.status === 'success')
      assert.equal(result.cost, expected)
    }
    saved =
      'u("audio_task") == "reference_to_audio" ? tier("ref", 2 + u("audio_seconds") * 0.1) : tier("other", u("audio_seconds") * 1)'
    await render('legacy')
    assert.deepEqual(
      minuteFields().map((el) => el.value),
      ['60', '6', '6', '60', '60']
    )
    assert.deepEqual(
      Array.from(
        host.querySelectorAll<HTMLInputElement>(
          'input[aria-label$="Fixed price"]'
        ),
        (el) => el.value
      ),
      ['0', '2', '2', '0', '0']
    )
    saved = 'u("audio_seconds") * u("audio_seconds")'
    await render('custom')
    assert.equal(minuteFields().length, 0)
    assert.equal(host.querySelector('textarea')?.value, saved)
  } finally {
    await act(async () => root.unmount())
    host.remove()
  }
})

test('Vidu MV plugin table edits one customer price per usage credit', async () => {
  const { meta } = await import(
    new URL('../../../../../../plugins/tasks/vidu/plugin.js', import.meta.url)
      .href
  )
  const { schema } = meta.usageProfiles.find((profile: { models: string[] }) =>
    profile.models.includes('agent-mv-1.0')
  )
  const inherited = 'tier("usage", u("credits") * 0.05)'
  let saved = ''
  function Harness() {
    const [value, setValue] = useState(saved)
    return (
      <TaskUsagePricingEditor
        schema={schema}
        expression={value}
        inheritedExpression={inherited}
        onExpressionChange={(next) => {
          saved = next
          setValue(next)
        }}
      />
    )
  }
  const host = document.createElement('div')
  document.body.append(host)
  const root = createRoot(host)
  const render = (key: string) =>
    act(async () => {
      root.render(
        <I18nextProvider i18n={i18n}>
          <Harness key={key} />
        </I18nextProvider>
      )
    })
  const inputs = () =>
    [...host.querySelectorAll<HTMLInputElement>('input[aria-label^="credits "]')]
  try {
    await render('open')
    assert.deepEqual(
      inputs().map((el) => el.value),
      ['0.05']
    )
    assert.equal(saved, '')
    const input = inputs()[0]
    const setter = Object.getOwnPropertyDescriptor(
      dom.HTMLInputElement.prototype,
      'value'
    )?.set
    assert.ok(setter)
    await act(async () => {
      input.focus()
      setter.call(input, '0.06')
      input.dispatchEvent(new Event('input', { bubbles: true }))
    })
    await act(async () => input.blur())
    await render('reopened')
    assert.deepEqual(
      inputs().map((el) => el.value),
      ['0.06']
    )
    const { evaluateBillingExpression } =
      await import('@/features/pricing/lib/billing-expression/runtime')
    const result = evaluateBillingExpression(saved, { usage: { credits: 10 } })
    assert.ok(result.status === 'success')
    assert.equal(result.cost, 0.6)
    const reset = [...host.querySelectorAll('button')].find(
      (button) => button.textContent === 'Reset'
    )
    assert.ok(reset)
    await act(async () => reset.click())
    assert.equal(saved, '')
    assert.equal(inputs()[0].value, '0.05')
    saved = 'tier("legacy", u("audio_seconds") * 0.25)'
    await render('legacy')
    assert.ok(saved.includes('audio_seconds'))
    const switchPrice = [...host.querySelectorAll('button')].find(
      (button) => button.textContent === 'Switch to credit pricing'
    )
    assert.ok(switchPrice)
    await act(async () => switchPrice.click())
    assert.equal(inputs()[0].value, '0.05')
    assert.equal(saved, inherited)
  } finally {
    await act(async () => root.unmount())
    host.remove()
  }
})
