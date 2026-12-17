import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import {
  fireEvent,
  render,
  renderHook,
  screen,
  waitFor,
} from '@testing-library/react'
import { useForm } from 'react-hook-form'
import { expect, it, vi } from 'vitest'

import { ChannelFinance } from '../components/dialogs/channel-finance'
import { ChannelMonthlyUsageDialog } from '../components/dialogs/channel-monthly-usage-dialog'
import { ChannelCostEditor } from '../components/drawers/channel-cost-editor'
import {
  costSchema,
  parsePurchaseTime,
  purchaseTime,
  readCost,
} from '../lib/channel-cost'
import {
  CHANNEL_FORM_DEFAULT_VALUES,
  type ChannelFormValues,
  transformChannelToFormDefaults,
  transformFormDataToCreatePayload,
  transformFormDataToUpdatePayload,
} from '../lib/channel-form'
import type { Channel } from '../types'

const { get, put } = vi.hoisted(() => ({ get: vi.fn(), put: vi.fn() }))
vi.mock('@/lib/api', () => ({ api: { get, put } }))
vi.mock('@/lib/admin-permissions', async (original) => ({
  ...(await original<typeof import('@/lib/admin-permissions')>()),
  hasPermission: () => true,
}))
vi.mock('react-i18next', async (original) => ({
  ...(await original<typeof import('react-i18next')>()),
  useTranslation: () => ({ t: (s: string) => s, i18n: { language: 'en' } }),
}))

it('round-trips model prices and zero overrides through create and edit', () => {
  const cost_config = {
    enabled: true,
    rate: 6.7,
    discount: 0.5,
    rules: [
      { unit: 'ratio' as const, model: '6.3', price: 0.6 },
      {
        unit: 'tokens' as const,
        model: 'llm',
        price: 2,
        output: 8,
        read: 0,
        write: 1,
      },
    ],
  }
  const { channel } = transformFormDataToCreatePayload({
    ...CHANNEL_FORM_DEFAULT_VALUES,
    cost_config,
  })
  const defaults = transformChannelToFormDefaults({
    ...channel,
    channel_info: { multi_key_mode: 'random' },
    id: 7,
  } as Channel)
  expect(defaults.cost_config).toEqual(cost_config)
  const edited = transformFormDataToUpdatePayload(defaults, 7)
  expect(JSON.parse(edited.cost_config ?? 'null')).toEqual(cost_config)
  expect(
    costSchema.safeParse({
      ...cost_config,
      rules: [cost_config.rules[0], cost_config.rules[0]],
    }).success
  ).toBe(false)
})

it('selects the Beijing price period and submits only the edited terms', () => {
  const at = parsePurchaseTime('2026-12-16T00:00')
  expect(at * 1000).toBe(Date.UTC(2026, 11, 15, 16))
  expect(purchaseTime(at)).toBe('2026-12-16T00:00:00')
  const initial = { enabled: true, rate: 1, discount: 0.6, rules: [] }
  const next = { ...initial, discount: 0.55, effective_at: at }
  const raw = JSON.stringify({
    ...initial,
    revision: 2,
    history: [{ ...next, discount: 0.58 }, next],
  })
  expect(readCost(raw, at - 1).discount).toBe(0.6)
  expect(readCost(raw, at).discount).toBe(0.55)
  const { result } = renderHook(() =>
    useForm<ChannelFormValues>({
      defaultValues: {
        ...CHANNEL_FORM_DEFAULT_VALUES,
        cost_config: readCost(raw),
      },
    })
  )
  const form = result.current
  render(<ChannelCostEditor form={form} models={[]} saved={raw} isEditing />)
  fireEvent.click(screen.getByRole('button', { name: 'Tomorrow at midnight' }))
  expect(purchaseTime(form.getValues('cost_config.effective_at') ?? 0)).toBe(
    `${purchaseTime(Date.now() / 1000 + 86400).slice(0, 10)}T00:00:00`
  )
  fireEvent.click(screen.getByText('Purchase price history'))
  fireEvent.click(screen.getByRole('button', { name: 'Edit this period' }))
  const payload = transformFormDataToUpdatePayload(form.getValues(), 7)
  expect(JSON.parse(payload.cost_config ?? 'null')).toEqual({
    ...next,
    revision: 2,
  })
  fireEvent.click(screen.getByRole('button', { name: 'On save' }))
  expect(form.getValues('cost_config.effective_at')).toBeUndefined()
  fireEvent.change(screen.getByLabelText('Effective time (UTC+8)'), {
    target: { value: '2025-01-01T18:20' },
  })
  expect(form.getValues('cost_config.effective_at')).toBe(
    parsePurchaseTime('2025-01-01T00:00')
  )
})

it('shows partial estimates and opens only the selected model’s issues', async () => {
  const summary = {
    label: 'gpt-6.3-astra',
    sales: '110',
    covered_sales: '100',
    cost: '60',
    profit: '40',
    margin: '40',
    missing: 1,
    partial: true,
    pending: 0,
    historical: 2,
    actual: null,
  }
  const issue = {
    id: 'missing-cost',
    model: summary.label,
    channel_id: 61,
    day: '2026-12-15',
    customer: '#2',
    group: 'pro',
    count: 1,
    reason: 'missing_ratio',
    request_id: 'req-missing',
  }
  get.mockImplementation(async (_path: string, { params }) => ({
    data: {
      success: true,
      data: params.issues
        ? { rows: [issue], more: false }
        : { total: summary, rows: [summary], currency: '¥', through: 123 },
    },
  }))
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <ChannelFinance id={61} />
    </QueryClientProvider>
  )
  await screen.findByText(summary.label)
  expect(screen.getAllByText('Partial estimate')).toHaveLength(2)
  expect(screen.getAllByText('¥100.00')).toHaveLength(2)
  expect(screen.getAllByText('¥40.00')).toHaveLength(2)
  fireEvent.click(screen.getAllByRole('button', { name: 'Missing costs 1' })[1])
  await screen.findByText('Missing or invalid base cost or sales multiplier')
  expect(screen.getByText(/req-missing/)).toBeTruthy()
  expect(get).toHaveBeenLastCalledWith('/api/channel/61/finance', {
    params: expect.objectContaining({
      dimension: 'model',
      label: summary.label,
      issues: 1,
      offset: 0,
    }),
  })
})

it('opens the channel profit tab and saves a versioned supplier statement', async () => {
  const summary = {
    label: '6.3',
    sales: '432',
    cost: '445',
    profit: '-13',
    margin: '-3.009',
    missing: 0,
    historical: 0,
    pending: 0,
    actual: null,
  }
  get.mockImplementation(async (path: string) => ({
    data: {
      success: true,
      data: path.endsWith('/finance')
        ? { total: summary, rows: [summary], currency: '¥', through: 123 }
        : { months: [], through: 123, tracking_since: 123 },
    },
  }))
  put.mockResolvedValue({ data: { success: true } })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <ChannelMonthlyUsageDialog
        channel={{ id: 7, name: 'supplier' } as Channel}
        onOpenChange={() => {}}
      />
    </QueryClientProvider>
  )
  fireEvent.click(
    await screen.findByRole('tab', { name: 'Profit and reconciliation' })
  )
  await screen.findByText('6.3')
  expect(
    screen.getAllByText('¥-13.00')[0].classList.contains('text-destructive')
  ).toBe(true)
  fireEvent.change(screen.getByLabelText(/Supplier bill before refunds/), {
    target: { value: '351' },
  })
  fireEvent.change(screen.getByLabelText('Supplier refunds'), {
    target: { value: '10' },
  })
  fireEvent.click(screen.getByRole('button', { name: 'Save statement' }))
  await waitFor(() =>
    expect(put).toHaveBeenCalledWith(
      '/api/channel/7/statement',
      expect.objectContaining({ amount: '351', refund: '10', revision: 0 }),
      expect.anything()
    )
  )
})
