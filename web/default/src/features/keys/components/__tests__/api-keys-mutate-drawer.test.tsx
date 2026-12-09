import assert from 'node:assert/strict'
import { after, afterEach, describe, test } from 'node:test'

import { Window } from 'happy-dom'

const domWindow = new Window()
const domGlobals = [
  'window',
  'document',
  'navigator',
  'HTMLElement',
  'HTMLButtonElement',
  'HTMLInputElement',
  'HTMLFormElement',
  'SVGElement',
  'Node',
  'NodeFilter',
  'Element',
  'Event',
  'KeyboardEvent',
  'PointerEvent',
  'MouseEvent',
  'FocusEvent',
  'CustomEvent',
  'MutationObserver',
  'ResizeObserver',
  'requestAnimationFrame',
  'cancelAnimationFrame',
  'getComputedStyle',
] as const

for (const key of domGlobals) {
  Object.defineProperty(globalThis, key, {
    configurable: true,
    value: domWindow[key],
  })
}

const { act } = await import('react')
const { createRoot } = await import('react-dom/client')
const { createInstance } = await import('i18next')
const { I18nextProvider, initReactI18next } = await import('react-i18next')
const { QueryClient, QueryClientProvider } =
  await import('@tanstack/react-query')
const { api } = await import('@/lib/api')
const { ApiKeysProvider } = await import('../api-keys-provider')
const { ApiKeysMutateDrawer } = await import('../api-keys-mutate-drawer')

const i18n = createInstance()
await i18n.use(initReactI18next).init({
  lng: 'en',
  resources: { en: { translation: {} } },
})

const reactTestGlobals = globalThis as typeof globalThis & {
  IS_REACT_ACT_ENVIRONMENT?: boolean
}
reactTestGlobals.IS_REACT_ACT_ENVIRONMENT = true

type ApiMethod = (
  url: string,
  config?: { params?: Record<string, string> }
) => Promise<{ data: unknown }>
type MockableApi = {
  get: ApiMethod
  post: ApiMethod
}
type RenderedDrawer = {
  host: HTMLDivElement
  queryClient: InstanceType<typeof QueryClient>
  root: ReturnType<typeof createRoot>
}

const apiClient = api as unknown as MockableApi
const originalGet = apiClient.get
const originalPost = apiClient.post
let renderedDrawer: RenderedDrawer | null = null

function installApiFixtures(createdPayloads: Array<Record<string, unknown>>) {
  apiClient.get = async (url, config) => {
    switch (url) {
      case '/api/status':
        return { data: { data: { default_use_auto_group: true } } }
      case '/api/user/models':
        return {
          data: {
            success: true,
            data:
              config?.params?.group === 'vip'
                ? ['vip-model', 'shared-model']
                : ['default-model', 'shared-model'],
          },
        }
      case '/api/pricing':
        return {
          data: {
            success: true,
            data: [
              {
                id: 1,
                model_name: 'default-model',
                enable_groups: ['default'],
              },
              { id: 2, model_name: 'vip-model', enable_groups: ['vip'] },
              { id: 3, model_name: 'shared-model', enable_groups: ['all'] },
              {
                id: 4,
                model_name: 'research-model',
                enable_groups: ['research'],
              },
            ],
            vendors: [],
            group_ratio: {},
          },
        }
      case '/api/user/self/groups':
        return {
          data: {
            success: true,
            data: {
              auto: { desc: 'Automatic routing', ratio: 'auto' },
              default: { desc: 'Standard access', ratio: 1 },
              vip: { desc: 'Priority access', ratio: 2 },
            },
          },
        }
      case '/api/token/auto-groups':
        return {
          data: {
            success: true,
            data: { groups: ['vip', 'default'], max_count: 3 },
          },
        }
      default:
        throw new Error(`Unexpected GET ${url}`)
    }
  }
  apiClient.post = async (url, data) => {
    assert.equal(url, '/api/token/')
    assert.ok(data && typeof data === 'object')
    createdPayloads.push(data as Record<string, unknown>)
    return { data: { success: true, data: {} } }
  }
}

async function waitForCondition(
  condition: () => boolean,
  failureMessage: string
): Promise<void> {
  if (condition()) return

  await new Promise<void>((resolve, reject) => {
    const observer = new MutationObserver(() => {
      if (!condition()) return
      clearTimeout(timeoutId)
      observer.disconnect()
      resolve()
    })
    const timeoutId = setTimeout(() => {
      observer.disconnect()
      if (condition()) {
        resolve()
        return
      }
      reject(
        new Error(
          `${failureMessage}; busy=${document.querySelector('[aria-busy]')?.getAttribute('aria-busy')}; disabled=${findButton('Save changes', false)?.disabled}; ${document.body.textContent}`
        )
      )
    }, 1500)

    observer.observe(document, {
      attributes: true,
      childList: true,
      characterData: true,
      subtree: true,
    })
  })
}

async function renderCreateDrawer(): Promise<void> {
  const host = document.createElement('div')
  document.body.append(host)
  const root = createRoot(host)
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const freshAt = Date.now() + 60_000
  queryClient.setQueryData(
    ['status'],
    { default_use_auto_group: true },
    { updatedAt: freshAt }
  )
  queryClient.setQueryData(
    ['user-groups', undefined, null],
    {
      success: true,
      data: {
        auto: { desc: 'Automatic routing', ratio: 'auto' },
        default: { desc: 'Standard access', ratio: 1 },
        vip: { desc: 'Priority access', ratio: 2 },
      },
    },
    { updatedAt: freshAt }
  )
  queryClient.setQueryData(
    ['token-auto-groups'],
    {
      success: true,
      data: { groups: ['vip', 'default'], max_count: 3 },
    },
    { updatedAt: freshAt }
  )
  renderedDrawer = { host, queryClient, root }

  await act(async () =>
    root.render(
      <QueryClientProvider client={queryClient}>
        <I18nextProvider i18n={i18n}>
          <ApiKeysProvider>
            <ApiKeysMutateDrawer open onOpenChange={() => undefined} />
          </ApiKeysProvider>
        </I18nextProvider>
      </QueryClientProvider>
    )
  )
  await act(async () =>
    waitForCondition(() => {
      const saveButton = findButton('Save changes', false)
      return saveButton !== null && !saveButton.disabled
    }, 'API key drawer did not finish initializing')
  )
}

function findButton(text: string, required: true): HTMLButtonElement
function findButton(text: string, required: false): HTMLButtonElement | null
function findButton(text: string, required = true): HTMLButtonElement | null {
  const button = [
    ...document.querySelectorAll<HTMLButtonElement>('button'),
  ].find((candidate) => candidate.textContent?.includes(text))
  if (required) assert.ok(button, `Expected button containing "${text}"`)
  return button ?? null
}

function getControlByLabel<T extends HTMLElement>(labelText: string): T {
  const label = [...document.querySelectorAll<HTMLLabelElement>('label')].find(
    (candidate) => candidate.textContent?.trim() === labelText
  )
  assert.ok(label, `Expected label "${labelText}"`)
  assert.ok(label.htmlFor)
  const control =
    label.control ??
    label
      .closest('[data-slot="form-item"]')
      ?.querySelector<HTMLElement>(
        '[data-slot="form-control"], input, textarea, button[role="combobox"], [role="group"]'
      )
  assert.ok(control)
  return control as T
}

async function changeInput(input: HTMLInputElement, value: string) {
  await act(async () => {
    const valueSetter = Object.getOwnPropertyDescriptor(
      domWindow.HTMLInputElement.prototype,
      'value'
    )?.set
    assert.ok(valueSetter)
    valueSetter.call(input, value)
    input.dispatchEvent(
      new domWindow.Event('input', { bubbles: true }) as unknown as Event
    )
  })
}

async function selectComboboxOption(
  trigger: HTMLButtonElement,
  optionDescription: string
) {
  await act(async () => trigger.click())
  const option = [
    ...document.querySelectorAll<HTMLElement>('[data-slot="command-item"]'),
  ].find((candidate) => candidate.textContent?.includes(optionDescription))
  assert.ok(option, `Expected option containing "${optionDescription}"`)
  await act(async () => option.click())
}

afterEach(async () => {
  apiClient.get = originalGet
  apiClient.post = originalPost
  domWindow.localStorage.clear()
  if (renderedDrawer) {
    await act(async () => renderedDrawer?.root.unmount())
    renderedDrawer.queryClient.clear()
    renderedDrawer.host.remove()
    renderedDrawer = null
  }
  document.body.replaceChildren()
})

after(() => {
  domWindow.close()
})

describe('API keys mutate drawer Auto group integration', () => {
  test('filters model limit choices to the selected group and unions Auto groups', async () => {
    const createdPayloads: Array<Record<string, unknown>> = []
    installApiFixtures(createdPayloads)
    await renderCreateDrawer()

    await act(async () => findButton('Advanced Settings', true).click())
    const input = document.querySelector<HTMLInputElement>(
      'input[placeholder="Select models (empty for allow all)"]'
    )
    assert.ok(input)
    async function press(key: string) {
      await act(async () => {
        input?.focus()
        input?.dispatchEvent(
          new KeyboardEvent('keydown', { key, bubbles: true })
        )
      })
    }
    async function readOptions() {
      await press('ArrowDown')
      const options = [
        ...document.querySelectorAll('[data-slot="combobox-item"]'),
      ].map((item) => item.textContent?.trim())
      await press('Escape')
      return options
    }
    assert.deepEqual(await readOptions(), [
      'default-model',
      'shared-model',
      'vip-model',
    ])
    const autoOrderControl = getControlByLabel<HTMLElement>('Auto group order')
    const addGroupTrigger = autoOrderControl.querySelector<HTMLButtonElement>(
      'button[role="combobox"]'
    )
    assert.ok(addGroupTrigger)
    await selectComboboxOption(addGroupTrigger, 'Priority access')
    assert.deepEqual(await readOptions(), ['shared-model', 'vip-model'])
    const groupTrigger = getControlByLabel<HTMLButtonElement>('Group')
    await selectComboboxOption(groupTrigger, 'Standard access')
    assert.deepEqual(await readOptions(), ['default-model', 'shared-model'])
  })

  test('inherits the root Auto order and sends an empty override for every batch-created key', async () => {
    const createdPayloads: Array<Record<string, unknown>> = []
    installApiFixtures(createdPayloads)
    await renderCreateDrawer()

    const groupTrigger = getControlByLabel<HTMLButtonElement>('Group')
    assert.equal(groupTrigger.textContent?.includes('auto'), true)
    assert.equal(
      document.body.textContent?.includes(
        'Using the complete global Auto order (2 groups)'
      ),
      true
    )
    assert.deepEqual(
      [
        ...document.querySelectorAll('[data-slot="global-auto-order-name"]'),
      ].map((item) => item.textContent),
      ['vip', 'default']
    )
    assert.equal(findButton('Restore global Auto', true).disabled, true)

    await changeInput(getControlByLabel<HTMLInputElement>('Name'), 'batch')
    await changeInput(getControlByLabel<HTMLInputElement>('Quantity'), '2')
    await act(async () => findButton('Save changes', true).click())
    await act(async () =>
      waitForCondition(
        () => createdPayloads.length === 2,
        'batch API keys were not created'
      )
    )

    assert.equal(createdPayloads.length, 2)
    assert.equal(createdPayloads[0]?.name, 'batch')
    for (const payload of createdPayloads) {
      assert.equal(payload.group, 'auto')
      assert.deepEqual(payload.auto_groups, [])
      assert.equal(payload.cross_group_retry, true)
    }
  })

  test('preserves an unsaved custom order and mode after Auto to ordinary to Auto changes', async () => {
    const createdPayloads: Array<Record<string, unknown>> = []
    installApiFixtures(createdPayloads)
    await renderCreateDrawer()

    const autoOrderControl = getControlByLabel<HTMLElement>('Auto group order')
    const addGroupTrigger = autoOrderControl.querySelector<HTMLButtonElement>(
      'button[role="combobox"]'
    )
    assert.ok(addGroupTrigger)
    await selectComboboxOption(addGroupTrigger, 'Priority access')

    assert.ok(document.querySelector('button[aria-label="Remove vip"]'))
    assert.equal(
      document.body.textContent?.includes('1 / 3 groups selected'),
      true
    )
    assert.equal(findButton('Restore global Auto', true).disabled, false)

    const groupTrigger = getControlByLabel<HTMLButtonElement>('Group')
    await selectComboboxOption(groupTrigger, 'Standard access')
    assert.equal(
      document.querySelector('button[aria-label="Remove vip"]'),
      null
    )
    await selectComboboxOption(groupTrigger, 'Automatic routing')

    assert.ok(document.querySelector('button[aria-label="Remove vip"]'))
    assert.equal(
      document.body.textContent?.includes('1 / 3 groups selected'),
      true
    )
    assert.equal(findButton('Restore global Auto', true).disabled, false)

    await changeInput(getControlByLabel<HTMLInputElement>('Name'), 'custom')
    await act(async () => findButton('Save changes', true).click())
    await act(async () =>
      waitForCondition(
        () => createdPayloads.length === 1,
        'custom-order API key was not created'
      )
    )
    assert.deepEqual(createdPayloads[0]?.auto_groups, ['vip'])
  })
})
