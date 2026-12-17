import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { expect, it, vi } from 'vitest'

import { ChannelMonthlyUsageDialog } from '../components/dialogs/channel-monthly-usage-dialog'
import { costSchema } from '../lib/channel-cost'
import {
  CHANNEL_FORM_DEFAULT_VALUES,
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
