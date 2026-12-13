import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, cleanup, renderHook, waitFor } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'

import type { SystemStatus } from '@/features/auth/types'
import { useChatPresets } from '@/features/chat/hooks/use-chat-presets'
import * as api from '@/lib/api'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

import { useSidebarConfig } from '../use-sidebar-config'
import { useSidebarData } from '../use-sidebar-data'
import { systemStatusQueryOptions } from '../use-status'
import { useTopNavLinks } from '../use-top-nav-links'

const user = {
  id: 7,
  role: ROLE.USER,
  username: 'example',
  permissions: { sidebar_settings: true },
  sidebar_modules: JSON.stringify({ chat: { enabled: false } }),
}

function renderNavigation(client: QueryClient) {
  return renderHook(
    () => {
      const sidebar = useSidebarConfig(useSidebarData().navGroups)
      const studio = sidebar.find((group) => group.id === 'studio')
      const header = useTopNavLinks().find((link) => link.dropdownItems)
      const { chatPresets } = useChatPresets()
      return {
        sidebar: studio?.items.map((item) => item.url ?? item.type) ?? [],
        header: header?.dropdownItems?.map((item) => item.href),
        target: header?.href,
        presets: chatPresets.map((preset) => preset.name),
      }
    },
    {
      wrapper: ({ children }) => (
        <QueryClientProvider client={client}>{children}</QueryClientProvider>
      ),
    }
  )
}

afterEach(() => {
  cleanup()
  useAuthStore.getState().auth.reset()
  localStorage.removeItem('status')
  vi.restoreAllMocks()
})

it('refreshes presets on login and ignores inaccessible legacy preferences', async () => {
  const client = new QueryClient()
  client.setQueryData<SystemStatus>(systemStatusQueryOptions().queryKey, {})
  vi.spyOn(api, 'getStatus').mockResolvedValue({
    chats: [{ Studio: 'https://studio.example/' }],
  })
  const { result } = renderNavigation(client)
  expect(result.current.presets).toEqual([])
  act(() => useAuthStore.getState().auth.setUser(user))
  await waitFor(() => expect(result.current.presets).toEqual(['Studio']))
  expect(result.current.sidebar).toContain('chat-presets')
  expect(result.current.header).toEqual(['/playground', '/image-playground'])
  act(() => useAuthStore.getState().auth.reset())
  await waitFor(() => expect(result.current.presets).toEqual([]))
})

it.each([
  { chat: { image: false }, expected: ['/playground'] },
  { chat: { playground: false }, expected: ['/image-playground'] },
  { chat: { enabled: false }, expected: [] },
  { chat: { playground: false, image: false }, expected: [] },
])('applies $chat to both menus for visitors', ({ chat, expected }) => {
  const client = new QueryClient()
  client.setQueryData<SystemStatus>(systemStatusQueryOptions().queryKey, {
    SidebarModulesAdmin: JSON.stringify({ chat }),
  })
  const { result } = renderNavigation(client)
  expect(
    result.current.sidebar.filter((item) => item !== 'chat-presets')
  ).toEqual(expected)
  expect(result.current.header).toEqual(expected.length ? expected : undefined)
  expect(result.current.target).toBe(expected[0])
})

it('keeps the header switch independent of sidebar visibility', () => {
  const client = new QueryClient()
  client.setQueryData<SystemStatus>(systemStatusQueryOptions().queryKey, {
    HeaderNavModules: '{"playground":false}',
  })
  const { result } = renderNavigation(client)
  expect(result.current.sidebar).toContain('/image-playground')
  expect(result.current.header).toBeUndefined()
})

it('honors editable administrator preferences on both menus', () => {
  useAuthStore.getState().auth.setUser({ ...user, role: ROLE.ADMIN })
  const client = new QueryClient()
  client.setQueryData<SystemStatus>(systemStatusQueryOptions().queryKey, {})
  const { result } = renderNavigation(client)
  expect(result.current.sidebar).toEqual([])
  expect(result.current.header).toBeUndefined()
})
