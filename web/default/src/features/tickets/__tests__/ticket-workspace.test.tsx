import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { PropsWithChildren } from 'react'
import { beforeEach, describe, it, expect, vi } from 'vitest'

import { TicketsPage } from '..'

const { get, post } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }))
vi.mock('@/lib/api', () => ({ api: { get, post } }))
vi.mock('@/components/layout', () => {
  const Wrapper = ({ children }: PropsWithChildren) => <div>{children}</div>
  return {
    SectionPageLayout: Object.assign(Wrapper, {
      Title: Wrapper,
      Description: Wrapper,
      Actions: Wrapper,
      Content: Wrapper,
    }),
  }
})
vi.mock('react-i18next', async (importOriginal) => ({
  ...(await importOriginal<typeof import('react-i18next')>()),
  useTranslation: () => ({ t: (s: string) => s }),
}))
const ticket = {
  id: 17,
  title: 'Billing issue',
  status: 'open',
  priority: 'normal',
  category: 'billing',
  admin_unread_count: 1,
  user_unread_count: 1,
  last_reply_at: 123,
  created_at: 123,
  updated_at: 123,
}
const ok = (data: unknown) => ({ data: { success: true, data } })
const detail = () =>
  ok({
    ticket,
    unread_version: 3,
    messages: [
      { id: 123, sender_role: 'user', content: 'Help', created_at: 123 },
    ],
  })
function mount(admin: boolean, linked?: number) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <TicketsPage
        admin={admin}
        ticketId={linked}
        onSelectTicket={linked ? () => {} : undefined}
      />
    </QueryClientProvider>
  )
}
describe('ticket workspace', () => {
  beforeEach(() => {
    get.mockReset()
    post.mockReset()
    post.mockResolvedValue(ok(null))
  })
  it('does not acknowledge the inbox or a failed detail load', async () => {
    let failDetail = true
    get.mockImplementation(async (url: string) => {
      if (!url.endsWith('/17')) return ok({ items: [ticket], total: 1 })
      if (failDetail) return { data: { success: false } }
      return detail()
    })
    mount(true)
    const row = await screen.findByRole('button', { name: /Billing issue/ })
    expect(get).toHaveBeenCalledTimes(1)
    fireEvent.click(row)
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Failed to load ticket'
    )
    expect(post).not.toHaveBeenCalled()
    failDetail = false
    fireEvent.click(screen.getByRole('button', { name: 'Retry' }))
    await screen.findByText('Help')
    await waitFor(() =>
      expect(post).toHaveBeenCalledWith('/api/tickets/admin/17/read', {
        version: 3,
      })
    )
  })
  it('opens an emailed ticket outside the list and distinguishes a failed inbox from an empty one', async () => {
    let failList = true
    get.mockImplementation(async (url: string) => {
      if (url.endsWith('/17')) return detail()
      return failList
        ? { data: { success: false } }
        : ok({ items: [], total: 0 })
    })
    mount(false, 17)
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Failed to load tickets'
    )
    expect(await screen.findByText('Help')).toBeVisible()
    failList = false
    fireEvent.click(screen.getByRole('button', { name: 'Retry' }))
    expect(await screen.findByText('No Tickets Found')).toBeVisible()
    await waitFor(() =>
      expect(post).toHaveBeenCalledWith('/api/tickets/17/read', { version: 3 })
    )
  })
  it('separates private and public drafts and retries an unconfirmed reply with the same ID', async () => {
    get.mockImplementation(async (url: string) =>
      url.endsWith('/17') ? detail() : ok({ items: [ticket], total: 1 })
    )
    const sent: Array<{
      request_id: string
      content: string
      internal: boolean
    }> = []
    post.mockImplementation(
      async (
        url: string,
        data: { request_id: string; content: string; internal: boolean }
      ) => {
        if (url.endsWith('/messages')) {
          sent.push(data)
          if (sent.length === 1) throw new Error('lost response')
        }
        return ok(null)
      }
    )
    mount(true)
    fireEvent.click(
      await screen.findByRole('button', { name: /Billing issue/ })
    )
    const mode = await screen.findByRole('combobox', { name: 'Reply mode' })
    fireEvent.change(mode, { target: { value: 'note' } })
    fireEvent.change(
      screen.getByPlaceholderText('Only visible to support staff'),
      { target: { value: 'Internal investigation' } }
    )
    fireEvent.change(mode, { target: { value: 'public' } })
    const area = screen.getByPlaceholderText('Write a reply...')
    expect(area).toHaveValue('')
    fireEvent.change(area, { target: { value: 'We have replied' } })
    fireEvent.click(screen.getByRole('button', { name: 'Send to user' }))
    await waitFor(() => expect(sent).toHaveLength(1))
    await waitFor(() => expect(area).toBeEnabled())
    expect(area).toHaveValue('We have replied')
    fireEvent.click(screen.getByRole('button', { name: 'Send to user' }))
    await waitFor(() => expect(area).toHaveValue(''))
    expect(sent[0].request_id).toBeTruthy()
    expect(sent[1]).toEqual(sent[0])
    fireEvent.change(mode, { target: { value: 'note' } })
    expect(
      screen.getByPlaceholderText('Only visible to support staff')
    ).toHaveValue('Internal investigation')
    expect(
      screen.getByRole('button', { name: 'Save internal note' })
    ).toBeEnabled()
  })
})
