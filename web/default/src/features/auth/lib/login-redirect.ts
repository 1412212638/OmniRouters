import { z } from 'zod'

import type { OAuthModeStorage } from './oauth-callback-mode'

const oauthLoginRedirectKey = 'oauth_login_redirect'

/** Keep the query and fragment of a site-local destination across login steps. */
export function localLoginTarget(value: unknown): string | undefined {
  if (
    typeof value !== 'string' ||
    !value.startsWith('/') ||
    value.startsWith('//') ||
    /[\\\p{Cc}]/u.test(value)
  ) {
    return undefined
  }
  const { pathname, search, hash } = new URL(value, 'https://local.invalid')
  if (pathname.startsWith('//')) return undefined
  return pathname + search + hash
}

export const loginRedirectSearch = z.object({
  redirect: z.string().transform(localLoginTarget).optional().catch(undefined),
})

export function rememberOAuthLoginRedirect(
  storage: OAuthModeStorage | null,
  provider: string,
  state: string | undefined,
  redirectTo?: string
) {
  const redirect = localLoginTarget(redirectTo)
  try {
    storage?.setItem(
      oauthLoginRedirectKey,
      provider && state && redirect
        ? JSON.stringify({ provider, state, redirect })
        : ''
    )
  } catch {
    // Browser storage may be unavailable. The provider can still sign the user in.
  }
}

export function takeOAuthLoginRedirect(
  storage: OAuthModeStorage | null,
  provider: string,
  state: string
): string | undefined {
  if (!storage || !provider || !state) return undefined
  try {
    const raw = storage.getItem(oauthLoginRedirectKey)
    if (!raw) return undefined
    const pending = JSON.parse(raw)
    if (pending?.provider !== provider || pending.state !== state) {
      return undefined
    }
    storage.setItem(oauthLoginRedirectKey, '')
    return localLoginTarget(pending.redirect)
  } catch {
    return undefined
  }
}
