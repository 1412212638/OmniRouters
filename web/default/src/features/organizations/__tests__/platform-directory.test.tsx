import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { PropsWithChildren } from 'react'
import { expect, it, vi } from 'vitest'

import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

import { PlatformOrganizations } from '../platform-directory'

const { get, patch } = vi.hoisted(() => ({ get: vi.fn(), patch: vi.fn() }))
vi.mock('@/lib/api', () => ({ api: { get, patch } }))
vi.mock('@/components/layout', () => ({
  Main: ({ children }: PropsWithChildren) => <main>{children}</main>,
}))
vi.mock('@tanstack/react-router', () => ({
  Link: ({ children }: PropsWithChildren) => <a>{children}</a>,
}))
vi.mock('react-i18next', async (original) => ({
  ...(await original<typeof import('react-i18next')>()),
  useTranslation: () => ({ t: (s: string) => s }),
}))

it('loads only the selected records and requires a reason to suspend the selected organization', async () => {
  useAuthStore
    .getState()
    .auth.setUser({ id: 100, username: 'root', role: ROLE.SUPER_ADMIN })
  let suspended = false
  const detail = '/api/admin/organizations/7'
  get.mockImplementation(async (path: string) => ({
    data: {
      success: true,
      data:
        path === detail
          ? {
              id: 7,
              name: 'Example',
              owner_name: 'owner',
              owner_user_id: 21,
              quota: 25,
              suspended,
            }
          : { items: [], total: 0 },
    },
  }))
  patch.mockImplementation(async () => {
    suspended = true
    return { data: { success: true } }
  })
  render(
    <QueryClientProvider
      client={
        new QueryClient({ defaultOptions: { queries: { retry: false } } })
      }
    >
      <PlatformOrganizations organization={7} />
    </QueryClientProvider>
  )
  fireEvent.click(await screen.findByRole('tab', { name: 'Organization keys' }))
  await waitFor(() =>
    expect(get).toHaveBeenCalledWith(`${detail}/keys?p=1&page_size=20`)
  )
  expect(get).not.toHaveBeenCalledWith(`${detail}/wallet?p=1&page_size=20`)
  fireEvent.click(screen.getByRole('button', { name: 'Suspend organization' }))
  const confirm = await screen.findByRole('button', { name: 'Confirm' })
  expect(confirm).toBeDisabled()
  fireEvent.change(screen.getByRole('textbox', { name: 'Reason' }), {
    target: { value: '  manual review  ' },
  })
  fireEvent.click(confirm)
  await waitFor(() =>
    expect(patch).toHaveBeenCalledWith(`${detail}/status`, {
      suspended: true,
      reason: 'manual review',
    })
  )
  await screen.findByRole('button', { name: 'Restore organization' })
})
