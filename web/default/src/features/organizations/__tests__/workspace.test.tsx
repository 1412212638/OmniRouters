import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { PropsWithChildren } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { useAuthStore } from '@/stores/auth-store'

import { Organizations } from '..'
import { ActivityRow } from '../list-controls'
import { useWorkspaceStore } from '../workspace-store'

const { get, request } = vi.hoisted(() => ({ get: vi.fn(), request: vi.fn() }))
vi.mock('@/lib/api', () => ({ api: { get, request } }))
vi.mock('@/components/layout', () => ({
  Main: ({ children }: PropsWithChildren) => <main>{children}</main>,
}))
vi.mock('@tanstack/react-router', () => ({
  Link: ({ children }: PropsWithChildren) => <a>{children}</a>,
}))
vi.mock('react-i18next', async (importOriginal) => ({
  ...(await importOriginal<typeof import('react-i18next')>()),
  useTranslation: () => ({ t: (s: string) => s }),
}))

function mount(role: string, usageFails = false) {
  const paths: string[] = []
  get.mockImplementation(async (path: string) => {
    paths.push(path)
    const suffix = path.replace('/api/organizations/12', '').split('?')[0]
    if (suffix === '/usage' && usageFails) {
      usageFails = false
      throw new Error('offline')
    }
    const data: Record<string, unknown> = {
      '': {
        organization: {
          id: 12,
          name: 'Team',
          group: 'default',
          extra_groups: ['vip'],
          quota: 200,
          request_count: 7,
        },
        membership: { role, monthly_quota_limit: 0 },
      },
      '/usage': { members: [{ used_quota: 34 }], monthly_used_quota: 34 },
      '/pricing': [
        { name: 'default', ratio: 1, models: [] },
        {
          name: 'vip',
          ratio: 7.2,
          models: [{ name: 'contract-model', factor: 0.15, exclusive: true }],
        },
      ],
      '/members': [],
      '/invitations': [],
      '/wallet/transactions': { items: [], total: 0 },
      '/tokens': { items: [], total: 0 },
      '/activity': { items: [], total: 0 },
      '/logs': { items: [], total: 0 },
    }
    if (!(suffix in data)) throw new Error(`Unexpected URL ${path}`)
    return { data: { success: true, data: data[suffix] } }
  })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <Organizations manageCurrent />
    </QueryClientProvider>
  )
  return paths
}
describe('organization workspace', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    useAuthStore.getState().auth.setUser({ id: 4, username: 'test', role: 1 })
    useWorkspaceStore.getState().selectOrganization(4, 12)
  })
  it('shows changed negotiated rates including free and removed rates, and tolerates legacy activity', () => {
    const row = {
      id: 1,
      action: 'organization_routing_updated',
      actor_id: 4,
      actor_name: 'operator',
      target_id: 12,
      target_name: '',
      created_at: 1700000000,
      changes: JSON.stringify({
        old_model_ratios: { vip: { free: 0.15, retired: 2, same: 0.6 } },
        model_ratios: { vip: { free: 0, same: 0.6 } },
      }),
    }
    const view = render(<ActivityRow row={row} organizationName='Team' />)
    expect(screen.getByRole('article')).toHaveTextContent('Team #12')
    expect(screen.getByText('vip / free').nextElementSibling).toHaveTextContent(
      '×0.15 → ×0'
    )
    expect(
      screen.getByText('vip / retired').nextElementSibling
    ).toHaveTextContent('×2 → —')
    expect(screen.queryByText('vip / same')).toBeNull()
    view.rerender(
      <ActivityRow row={{ ...row, changes: 'invalid legacy value' }} />
    )
    expect(screen.getByRole('article')).toHaveTextContent('operator')
  })
  it('loads the active tab, allows retry, and distinguishes an empty history', async () => {
    const calls = mount('owner', true)
    const retry = await screen.findByRole('button', { name: 'Retry' })
    expect(calls).toEqual([
      '/api/organizations/12',
      '/api/organizations/12/usage',
    ])
    fireEvent.click(retry)
    await waitFor(() => expect(screen.queryByRole('alert')).toBeNull())
    fireEvent.click(screen.getByRole('tab', { name: 'Members' }))
    await screen.findByText('Invitations')
    await waitFor(() =>
      expect(calls).toContain('/api/organizations/12/invitations')
    )
    expect(calls).toContain('/api/organizations/12/members')
    fireEvent.click(screen.getByRole('tab', { name: 'Activity log' }))
    await screen.findByText('No records found')
    expect(calls.at(-1)).toBe('/api/organizations/12/activity?p=1&page_size=20')
    expect(
      calls.some(
        (p) =>
          p.includes('/wallet/') || p.includes('/tokens') || p.includes('/logs')
      )
    ).toBe(false)
  })
  it('keeps management tabs and queries out of the member view', async () => {
    const calls = mount('member')
    await screen.findByRole('tab', { name: 'Usage Logs' })
    for (const name of ['Members', 'Activity log', 'Wallet']) {
      expect(screen.queryByRole('tab', { name })).toBeNull()
    }
    fireEvent.click(screen.getByRole('tab', { name: 'Usage Logs' }))
    await screen.findByText('No records found')
    expect(screen.queryByLabelText('User ID')).toBeNull()
    expect(calls).toEqual([
      '/api/organizations/12',
      '/api/organizations/12/usage',
      '/api/organizations/12/logs?p=1&page_size=20',
    ])
  })
  it('shows the negotiated model factor and effective group rate to members', async () => {
    mount('member')
    fireEvent.click(
      await screen.findByRole('tab', { name: 'Groups and pricing' })
    )
    fireEvent.change(await screen.findByRole('combobox', { name: 'Group' }), {
      target: { value: 'vip' },
    })
    const row = await screen.findByRole('row', { name: /contract-model/ })
    expect(row).toHaveTextContent('Organization rate')
    expect(row).toHaveTextContent('×0.15')
    expect(row).toHaveTextContent('×1.08')
  })
  it('retains the amount and reuses the transfer ID after a lost response', async () => {
    mount('owner')
    request
      .mockRejectedValueOnce(new Error('connection lost'))
      .mockResolvedValueOnce({ data: { success: true } })
    fireEvent.click(await screen.findByRole('tab', { name: 'Wallet' }))
    const amount = await screen.findByRole('spinbutton', {
      name: /Transfer amount/,
    })
    fireEvent.change(amount, { target: { value: '1' } })
    const submit = async () => {
      fireEvent.click(
        screen.getByRole('button', { name: 'Transfer to organization' })
      )
      fireEvent.click(await screen.findByRole('button', { name: 'Confirm' }))
    }
    await submit()
    await waitFor(() => expect(request).toHaveBeenCalledTimes(1))
    expect(amount).toHaveValue(1)
    await submit()
    await waitFor(() => expect(amount).toHaveValue(null))
    const [first, second] = request.mock.calls
    expect(first[0].data.request_id).toBeTruthy()
    expect(second[0].data).toEqual(first[0].data)
  })
})
