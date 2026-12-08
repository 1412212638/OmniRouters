import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, within } from '@testing-library/react'
import { expect, it, vi } from 'vitest'

import { ChannelMonthlyUsageDialog } from '../components/dialogs/channel-monthly-usage-dialog'
import type { Channel } from '../types'

const { get } = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/lib/api', () => ({ api: { get } }))
vi.mock('react-i18next', async (original) => ({
  ...(await original<typeof import('react-i18next')>()),
  useTranslation: () => ({ t: (s: string) => s, i18n: { language: 'en' } }),
}))

it('retries a failed month report, expands the model breakdown and pages back six months', async () => {
  const metrics = {
    net_quota: -500000,
    input_tokens: 100,
    output_tokens: 8,
    cache_read: 75,
    cache_write: 0,
    charge_events: 2,
    token_events: 1,
    read_events: 1,
    write_events: 0,
    cache_only_hours: 0,
  }
  get.mockRejectedValueOnce(new Error('offline'))
  get.mockImplementation(async (_path, { params }) => ({
    data: {
      success: true,
      data: {
        through: Date.now() / 1000,
        tracking_since: Date.now() / 1000,
        months: [
          {
            ...metrics,
            month: params.end_month,
            models: [{ ...metrics, model_name: 'test-model' }],
          },
        ],
      },
    },
  }))
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <ChannelMonthlyUsageDialog
        channel={{ id: 7, name: 'Example' } as Channel}
        onOpenChange={() => {}}
      />
    </QueryClientProvider>
  )
  fireEvent.click(await screen.findByRole('button', { name: 'Retry' }))
  const table = await screen.findByRole('table')
  fireEvent.click(within(table).getByRole('button', { expanded: false }))
  const modelRow = screen.getByRole('row', { name: /test-model/ })
  const values = within(modelRow)
    .getAllByRole('cell')
    .map((cell) => cell.textContent)
  expect(values[0]).toContain('-')
  expect(values.slice(1)).toEqual(['100', '8', '75', '—'])
  fireEvent.click(screen.getByRole('button', { name: 'Previous' }))
  await screen.findByRole('table')
  expect(screen.queryByText('test-model')).toBeNull()
  const ends = get.mock.calls.map((call) => call[1].params.end_month)
  const date = new Date(`${ends[0]}-01T00:00:00Z`)
  date.setUTCMonth(date.getUTCMonth() - 6)
  expect(ends.at(-1)).toBe(date.toISOString().slice(0, 7))
  expect(get.mock.calls[0][0]).toBe('/api/channel/7/monthly_usage')
})
