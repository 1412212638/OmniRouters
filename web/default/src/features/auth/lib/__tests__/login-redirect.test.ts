import assert from 'node:assert/strict'
import { describe, test } from 'node:test'

import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
} from '@tanstack/react-router'

import {
  localLoginTarget,
  loginRedirectSearch,
  rememberOAuthLoginRedirect,
  takeOAuthLoginRedirect,
} from '../login-redirect'
import {
  markOAuthBindPopup,
  resolveOAuthCallbackMode,
  type OAuthModeStorage,
} from '../oauth-callback-mode'

const invoice = '/account-invoices?invoice=42#document'

function fakeStorage(): OAuthModeStorage {
  const values = new Map<string, string>()
  return {
    getItem: (key) => values.get(key) ?? null,
    setItem: (key, value) => {
      values.set(key, value)
    },
  }
}

describe('post-login destination', () => {
  test('an invoice link survives OTP, returning to sign-in, and final navigation', async () => {
    const root = createRootRoute()
    const routes = ['/sign-in', '/otp'].map((path) =>
      createRoute({
        getParentRoute: () => root,
        path,
        validateSearch: loginRedirectSearch,
      })
    )
    const invoiceRoute = createRoute({
      getParentRoute: () => root,
      path: '/account-invoices',
    })
    const router = createRouter({
      routeTree: root.addChildren([...routes, invoiceRoute]),
      history: createMemoryHistory({ initialEntries: ['/sign-in'] }),
    })
    let target = invoice
    for (const to of ['/otp', '/sign-in', '/otp']) {
      await router.navigate({ to, search: { redirect: target } })
      await router.load()
      const search = loginRedirectSearch.parse(router.state.location.search)
      assert.equal(search.redirect, invoice)
      target = search.redirect
    }
    await router.navigate({ href: target, replace: true })
    await router.load()
    assert.equal(router.state.matches.at(-1)?.routeId, '/account-invoices')
    assert.deepEqual({ ...router.state.location.search }, { invoice: 42 })
    assert.equal(router.state.location.hash, 'document')
  })

  test('accepts site-local paths and ignores malformed or external destinations', () => {
    assert.equal(
      localLoginTarget('/profile?tab=billing#email'),
      '/profile?tab=billing#email'
    )
    for (const input of [
      undefined,
      4,
      '',
      'https://other.invalid',
      '//other.invalid',
      '/\\other.invalid',
      '/a/..//other.invalid',
      '/a\tb',
    ]) {
      assert.equal(
        loginRedirectSearch.parse({ redirect: input }).redirect,
        undefined
      )
    }
  })
})

describe('OAuth login continuation', () => {
  test('the exact provider and state can recover a destination once', () => {
    const storage = fakeStorage()
    rememberOAuthLoginRedirect(storage, 'custom-sso', 'state-1', invoice)
    assert.equal(
      takeOAuthLoginRedirect(storage, 'github', 'state-1'),
      undefined
    )
    assert.equal(
      takeOAuthLoginRedirect(storage, 'custom-sso', 'state-2'),
      undefined
    )
    assert.equal(
      takeOAuthLoginRedirect(storage, 'custom-sso', 'state-1'),
      invoice
    )
    assert.equal(
      takeOAuthLoginRedirect(storage, 'custom-sso', 'state-1'),
      undefined
    )
  })

  test('starting a new login replaces an earlier destination, even for a plain login', () => {
    const storage = fakeStorage()
    rememberOAuthLoginRedirect(storage, 'oidc', 'first', invoice)
    rememberOAuthLoginRedirect(storage, 'telegram', 'second', '/profile')
    assert.equal(takeOAuthLoginRedirect(storage, 'oidc', 'first'), undefined)
    rememberOAuthLoginRedirect(storage, 'github', 'third')
    assert.equal(
      takeOAuthLoginRedirect(storage, 'telegram', 'second'),
      undefined
    )
    assert.equal(takeOAuthLoginRedirect(storage, 'github', 'third'), undefined)
  })

  test('binding and login keep independent state in the same storage', () => {
    const storage = fakeStorage()
    const context = { storage, opener: { closed: false } }
    rememberOAuthLoginRedirect(storage, 'oidc', 'login-state', invoice)
    markOAuthBindPopup(storage, 'oidc', 'bind-state')
    assert.equal(
      resolveOAuthCallbackMode('oidc', 'bind-state', context),
      'bind'
    )
    assert.equal(
      takeOAuthLoginRedirect(storage, 'oidc', 'bind-state'),
      undefined
    )
    assert.equal(
      resolveOAuthCallbackMode('oidc', 'login-state', context),
      'login'
    )
    assert.equal(
      takeOAuthLoginRedirect(storage, 'oidc', 'login-state'),
      invoice
    )
    assert.equal(
      resolveOAuthCallbackMode('oidc', 'bind-state', context),
      'bind'
    )
  })

  test('plain login works when browser storage is blocked or its contents are malformed', () => {
    const blocked: OAuthModeStorage = {
      getItem() {
        throw new Error('blocked')
      },
      setItem() {
        throw new Error('blocked')
      },
    }
    for (const storage of [
      null,
      blocked,
      { getItem: () => '{', setItem: () => {} },
    ]) {
      rememberOAuthLoginRedirect(storage, 'github', 'state', invoice)
      assert.equal(
        takeOAuthLoginRedirect(storage, 'github', 'state'),
        undefined
      )
    }
  })
})
