import {
  createFileRoute,
  useNavigate,
  useParams,
  useSearch,
} from '@tanstack/react-router'
import type { AxiosRequestConfig } from 'axios'
import i18next from 'i18next'
import { useEffect, useRef } from 'react'
import { toast } from 'sonner'

import { OAuthCallbackScreen } from '@/features/auth/components/oauth-callback-screen'
import { OAUTH_BIND_STORAGE_KEY } from '@/features/auth/constants'
import {
  localLoginTarget,
  takeOAuthLoginRedirect,
} from '@/features/auth/lib/login-redirect'
import {
  getOAuthSessionStorage,
  resolveOAuthCallbackMode,
} from '@/features/auth/lib/oauth-callback-mode'
import { api, getSelf, setDashboardAccessToken } from '@/lib/api'
import { useAuthStore, type AuthUser } from '@/stores/auth-store'

type OAuthRequestConfig = AxiosRequestConfig & {
  skipBusinessError?: boolean
}

function OAuthCallback() {
  const navigate = useNavigate()
  const { provider } = useParams({ from: '/oauth/$provider' }) as {
    provider: string
  }
  const search = useSearch({ from: '/oauth/$provider' }) as {
    code?: string
    state?: string
    redirect?: string
    bind?: string | boolean
  }
  const callbackState = search.state ?? ''
  const resolveMode = (): 'login' | 'bind' => {
    if (search.bind === 'true' || search.bind === true) return 'bind'
    if (typeof window === 'undefined') return 'login'
    return resolveOAuthCallbackMode(provider, callbackState, {
      opener: window.opener,
      storage: getOAuthSessionStorage(window),
    })
  }
  const mode = resolveMode()
  const handledCallback = useRef<string | null>(null)
  const callbackKey = JSON.stringify([
    provider,
    callbackState,
    search.code,
    mode,
  ])

  useEffect(() => {
    // Each authorization code is single use, including on StrictMode's second effect run.
    if (handledCallback.current === callbackKey) return
    handledCallback.current = callbackKey
    ;(async () => {
      const safeNavigate = (target: string) => {
        const from = window.location.href
        const fallback = () => {
          if (
            window.location.href === from &&
            new URL(target, from).href !== from
          ) {
            window.location.replace(target)
          }
        }
        void navigate({ href: target, replace: true }).catch(fallback)
        setTimeout(fallback, 100)
      }

      const isBindingFlow = mode === 'bind'
      const takeLoginTarget = () => {
        if (isBindingFlow) return undefined
        return (
          takeOAuthLoginRedirect(
            getOAuthSessionStorage(window),
            provider,
            callbackState
          ) ?? localLoginTarget(search.redirect)
        )
      }
      const retryLogin = () => {
        const redirect = takeLoginTarget()
        safeNavigate(
          redirect
            ? `/sign-in?${new URLSearchParams({ redirect })}`
            : '/sign-in'
        )
      }
      if (!search.code) {
        toast.error(i18next.t('Missing code'))
        retryLogin()
        return
      }
      const notifyBindingResult = (status: 'success' | 'error') => {
        if (typeof window === 'undefined') return
        try {
          window.localStorage.setItem(
            OAUTH_BIND_STORAGE_KEY,
            JSON.stringify({
              provider,
              status,
              timestamp: Date.now(),
            })
          )
        } catch (_error) {
          // ignore storage write failures
          void _error
        }
      }

      const closeBindingWindow = () => {
        if (typeof window === 'undefined') return
        window.close()
        setTimeout(() => {
          if (!window.closed) {
            window.location.replace('/_authenticated/profile/')
          }
        }, 200)
      }

      const finalizeLogin = async (): Promise<boolean> => {
        try {
          const selfResponse = (await getSelf()) as {
            success?: boolean
            data?: AuthUser | null
          }
          if (selfResponse?.success && selfResponse.data) {
            useAuthStore.getState().auth.setUser(selfResponse.data)
            try {
              if (
                typeof window !== 'undefined' &&
                selfResponse.data?.id != null
              ) {
                window.localStorage.setItem('uid', String(selfResponse.data.id))
              }
            } catch (_error) {
              void _error
            }
            return true
          }
        } catch (_error) {
          void _error
        }
        return false
      }

      const redirectAfterLogin = () => {
        safeNavigate(takeLoginTarget() ?? '/dashboard')
        toast.success(i18next.t('Signed in successfully!'))
      }

      const handleBindingFailure = (message: string) => {
        notifyBindingResult('error')
        toast.error(message)
      }

      const handleLoginFailure = async (message: string) => {
        if (await finalizeLogin()) {
          redirectAfterLogin()
          return
        }
        toast.error(message)
        retryLogin()
      }

      try {
        const config: OAuthRequestConfig = {
          params: { code: search.code, state: search.state },
          skipBusinessError: true,
        }
        const res = await api.get(`/api/oauth/${provider}`, config)
        if (res?.data?.success) {
          const { message } = res.data
          const oauthData = (res.data?.data ?? null) as
            | (AuthUser & { access_token?: string; user?: AuthUser })
            | null
          const loginUser = (oauthData?.user ?? oauthData) as AuthUser | null
          // Check if this is a bind operation
          if (message === 'bind') {
            toast.success(i18next.t('Binding successful!'))
            notifyBindingResult('success')
            if (isBindingFlow) {
              // Close the callback window if we opened a new tab for binding
              closeBindingWindow()
            } else {
              safeNavigate('/_authenticated/profile/')
            }
            return
          }
          // Otherwise it's a login, use payload user if available
          if (loginUser) {
            const accessToken = oauthData?.access_token
            if (accessToken) {
              setDashboardAccessToken(accessToken)
            }
            useAuthStore.getState().auth.setUser(loginUser)
            try {
              if (typeof window !== 'undefined' && loginUser.id != null) {
                window.localStorage.setItem('uid', String(loginUser.id))
              }
            } catch (_error) {
              void _error
            }
            redirectAfterLogin()
            return
          }
          if (await finalizeLogin()) {
            redirectAfterLogin()
            return
          }
          toast.error(res?.data?.message || i18next.t('OAuth failed'))
          retryLogin()
          return
        }
        const message = res?.data?.message || 'OAuth failed'
        if (!res?.data?.success && !isBindingFlow) {
          // When logging in with an already bound GitHub account, backend may return this message
          if (message === '该 GitHub 账户已被绑定') {
            if (await finalizeLogin()) {
              redirectAfterLogin()
              return
            }
          }
        }
        if (isBindingFlow) {
          handleBindingFailure(message)
        } else {
          await handleLoginFailure(message)
        }
        return
      } catch (error) {
        const message = ((error &&
          typeof error === 'object' &&
          'response' in error &&
          (error as { response?: { data?: { message?: string } } }).response
            ?.data?.message) ??
          (error instanceof Error ? error.message : undefined) ??
          'OAuth failed') as string

        if (isBindingFlow) {
          handleBindingFailure(message)
          return
        }
        await handleLoginFailure(message)
        return
      }
    })()
  }, [callbackKey, callbackState, mode, navigate, provider, search])

  return <OAuthCallbackScreen provider={provider} mode={mode} />
}

export const Route = createFileRoute('/oauth/$provider')({
  component: OAuthCallback,
})
