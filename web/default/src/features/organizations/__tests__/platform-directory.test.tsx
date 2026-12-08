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
  SectionPageLayout: Object.assign(
    ({ children }: PropsWithChildren) => <main>{children}</main>,
    {
      Title: ({ children }: PropsWithChildren) => <h1>{children}</h1>,
      Content: ({ children }: PropsWithChildren) => <div>{children}</div>,
    }
  ),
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
  get.mockImplementation(async (path: string) => {
    if (path === detail) {
      return {
        data: {
          success: true,
          data: {
            id: 7,
            name: 'Example',
            owner_name: 'owner',
            owner_user_id: 21,
            quota: 25,
            suspended,
          },
        },
      }
    }
    const items = path.startsWith(`${detail}/members?`)
      ? [
          {
            user_id: 21,
            username: 'team-owner',
            role: 'owner',
            monthly_quota_limit: 0,
            created_at: 1796688000,
          },
        ]
      : []
    return { data: { success: true, data: { items, total: items.length } } }
  })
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
  expect(
    await screen.findByRole('columnheader', { name: 'Monthly limit' })
  ).toBeVisible()
  expect(
    screen.getByRole('row', { name: /team-owner.*Unlimited/ })
  ).toBeVisible()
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
