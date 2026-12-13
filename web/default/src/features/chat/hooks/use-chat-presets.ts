import { useMemo } from 'react'

import type { SystemStatus } from '@/features/auth/types'
import { useStatus } from '@/hooks/use-status'

import {
  type ChatPreset,
  parseChatConfig,
  type RawChatConfig,
} from '../lib/chat-links'

function extractServerAddress(status: SystemStatus | null) {
  const fromStatus =
    (status?.server_address as string | undefined) ??
    (status?.serverAddress as string | undefined) ??
    status?.data?.server_address ??
    (status?.data as Record<string, unknown> | undefined)?.serverAddress

  if (fromStatus && typeof fromStatus === 'string') {
    return fromStatus
  }

  if (typeof window !== 'undefined') {
    return window.location.origin
  }

  return ''
}

function extractChats(status: SystemStatus | null): RawChatConfig {
  const raw =
    status?.Chats ?? status?.chats ?? status?.data?.Chats ?? status?.data?.chats

  return raw as RawChatConfig
}

export function useChatPresets(): {
  chatPresets: ChatPreset[]
  serverAddress: string
  loading: boolean
} {
  const { status, loading, isPlaceholderData } = useStatus()

  const serverAddress = useMemo(() => extractServerAddress(status), [status])

  const chatPresets = useMemo(() => {
    // Only resolve credential-bearing links from the current session's response.
    return isPlaceholderData ? [] : parseChatConfig(extractChats(status))
  }, [status, isPlaceholderData])

  return {
    chatPresets,
    serverAddress,
    loading: loading || isPlaceholderData,
  }
}
