import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { PropsWithChildren } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { useAuthStore } from '@/stores/auth-store'

import { Organizations } from '..'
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
        organization: { id: 12, name: 'Team', quota: 200, request_count: 7 },
        membership: { role, monthly_quota_limit: 0 },
      },
      '/usage': { members: [{ used_quota: 34 }], monthly_used_quota: 34 },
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
