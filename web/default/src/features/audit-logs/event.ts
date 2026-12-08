import { renderAuditContent } from '@/features/usage-logs/lib/format'

import type { AuditLog } from './api'
import { actionLabels, type AuditDetails } from './details'

type Translate = (key: string, options?: Record<string, unknown>) => string

// The most specific route takes precedence over its parent module.
const resources: Record<string, string> = {
  'admin/organizations/user-keys': 'Organization keys',
  'admin/organizations': 'Organization directory',
  'user/self/account-invoices/funding': 'Funding records',
  'user/self/account-invoices': 'Invoice applications',
  'account-invoices/admin/funding': 'Funding records',
  'account-invoices/admin': 'Invoice management',
  'user/:id/tokens': 'API Keys',
  'user/:id/wallet/funding': 'Funding records',
  'user/self/wallet/funding': 'Funding records',
  'user/self/groups': 'Group',
  'user/self': 'Profile',
  'user/identity-verification': 'Real-name Verification',
  'user/:id/identity-verification': 'Real-name Verification',
  'user/access_tokens': 'Panel access tokens',
  'user/sessions': 'Login devices',
  'user/auth/refresh': 'Session',
  'user/2fa': 'Two-factor authentication',
  'user/passkey': 'Passkey',
  'user/topup': 'Recharge records',
  'user/models': 'Available models',
  'user/friends': 'Friends Hub',
  'user/groups': 'Group',
  'user/invoice-profile': 'Invoice Information',
  'user/phone': 'Mobile number',
  'user/sms': 'Mobile number',
  'user/oauth': 'OAuth',
  'user/auth': 'Session',
  'user/setting': 'Settings',
  'user/friends/rewards': 'Friends Hub',
  'organizations/:organization_id/wallet/transactions': 'Wallet transactions',
  'organizations/:organization_id/wallet/transfer': 'Organization wallet',
  'organizations/:organization_id/tokens': 'Organization keys',
  'organizations/:organization_id/members': 'Members',
  'organizations/:organization_id/invitations': 'Invitations',
  'organizations/invitations': 'Invitations',
  'organizations/:organization_id/logs': 'Usage Logs',
  'organizations/:organization_id/activity': 'Activity',
  'organizations/:organization_id/usage': 'Total Usage',
  organizations: 'Organizations',
  user: 'Users',
  tickets: 'Support Tickets',
  'option/model_pricing': 'Model Pricing',
  option: 'System Settings',
  channel: 'Channels',
  models: 'Models',
  vendors: 'Vendors',
  deployments: 'Deployments',
  token: 'API Keys',
  'billing-exports': 'Reconciliation Center',
  'subscription/admin/plans': 'Subscription Plans',
  'subscription/plans': 'Subscription Plans',
  subscription: 'Subscription',
  member_tiers: 'Member Tiers',
  email_settings: 'Email Settings',
  'plugin/task': 'Task Plugins',
  task_plugin_options: 'Task Plugins',
  task: 'Task Logs',
  mj: 'Task Logs',
  group: 'Group',
  prefill_group: 'Group',
  'usage/token': 'API Keys',
  log: 'Usage Logs',
  data: 'Dashboard',
  redemption: 'Redemption Codes',
  authz: 'Permissions',
  'system-task': 'System Tasks',
  'system-info': 'System Info',
  performance: 'Performance',
  'perf-metrics': 'Performance',
  pricing: 'Model Pricing',
  status: 'System Info',
  ratio_sync: 'Model Pricing',
  ratio_config: 'Model Pricing',
  marketing_email: 'Email Settings',
  'uptime/status': 'Status',
  oauth: 'OAuth',
  'custom-oauth-provider': 'OAuth',
}

// Commands that share an HTTP method can have very different meanings.
// Match the registered template, never the query string or request body.
const commands: Record<string, string> = {
  'POST channel': 'Create',
  'POST channel/:id/key': 'View channel key',
  'POST channel/fix': 'Repair',
  'POST channel/batch': 'Delete',
  'POST channel/fetch_models': 'Fetch',
  'GET channel/fetch_models/:id': 'Fetch',
  'POST channel/ollama/pull': 'Pull',
  'POST channel/ollama/pull/stream': 'Pull',
  'POST channel/upstream_updates/detect': 'Check for updates',
  'POST channel/upstream_updates/detect_all': 'Check for updates',
  'POST deployments': 'Create',
  'POST deployments/:id/extend': 'Extend',
  'POST models': 'Create',
  'POST vendors': 'Create',
  'POST prefill_group': 'Create',
  'POST redemption': 'Create',
  'POST redemption/batch': 'Delete',
  'POST subscription/admin/plans': 'Create',
  'POST subscription/admin/bind': 'Bind',
  'POST plugin/task': 'Upload',
  'POST system-task/log-cleanup': 'Log cleanup',
  'POST system-task/audit-cleanup': 'Audit cleanup',
  'GET user/self/account-invoices/funding/export': 'Export CSV',
  'GET account-invoices/admin/funding/export': 'Export CSV',
  'POST account-invoices/admin/historical': 'Create',
  'POST user/friends/cashback/transfer': 'Transfer',
  'POST user/aff_transfer': 'Transfer',
  'POST ratio_sync/fetch': 'Fetch',
  'POST option/marketing_email/send': 'Send',
  'POST performance/reset_stats': 'Reset',
  'POST custom-oauth-provider/discovery': 'Fetch',
  'POST user/2fa/setup': 'Enable two-factor authentication',
  'POST user/2fa/backup_codes': 'Regenerate backup codes',
  'POST user/passkey/register/begin': 'Register passkey',
  'POST user/passkey/verify/begin': 'Verify',
  'POST user/passkey/verify/finish': 'Verify',
  'POST user/sessions/revoke-others': 'Sign out other devices',
  'POST user/phone/:purpose/code': 'Send code',
  'POST user/sms/:purpose/code': 'Send code',
  'POST user/phone/:purpose': 'Verify',
  'POST user': 'Create',
  'POST user/manage': 'Manage',
  'POST user/:id/tokens': 'Create API key',
  'POST subscription/self/:id/token': 'Create API key',
  'POST subscription/admin/user_subscriptions/:id/invalidate': 'Invalidate',
  'POST member_tiers/admin/recalculate': 'Recalculate',
  'POST option/waffo-pancake/catalog': 'View',
  'POST option/waffo-pancake/save': 'Save',
  'POST option/waffo-pancake/subscription-product': 'Create',
  'POST option/waffo-pancake/subscription-product-options': 'View',
  'POST oauth/wechat/official/menu/sync': 'Sync menu to WeChat',
  'POST user/oauth/wechat/official/bind': 'Bind WeChat',
  'POST account-invoices/admin/:id/red-letter': 'Record a credit note',
  'POST user/:id/impersonate': 'Sign in as user',
  'GET user/self': 'View',
  'GET channel/test': 'Test',
  'GET channel/test/:id': 'Test',
  'GET channel/update_balance': 'Refresh',
  'GET channel/update_balance/:id': 'Refresh',
  'POST channel/:id/status': 'Update',
  'POST channel/status/batch': 'Update',
  'POST models/sync_upstream': 'Sync Upstream Models',
  'POST user/topup': 'Redeem',
  'POST user/:id/identity-verification/view': 'View',
  'POST user/:id/identity-verification/reset': 'Reset',
  'POST user/identity-verification/enterprise': 'Submit',
  'POST user/identity-verification/individual': 'Submit',
  'POST subscription/admin/users/:id/subscriptions': 'Create',
  'POST subscription/admin/users/:id/subscriptions/reset': 'Reset',
  'POST subscription/admin/plans/:id/subscriptions/reset': 'Reset',
  'POST email_settings/marketing_email/send': 'Send',
  'POST email_settings/marketing_email/delivery/test': 'Test',
  'POST plugin/task/:key/activate': 'Enable',
  'POST plugin/task/:key/dryrun': 'Test',
  'POST plugin/task/:key/status': 'Update',
  'POST deployments/settings/test-connection': 'Test',
  'POST deployments/test-connection': 'Test',
  'POST deployments/price-estimation': 'Calculate amount',
  'POST organizations': 'Create',
  'POST organizations/:organization_id/owner': 'Transfer ownership',
  'POST organizations/:organization_id/leave': 'Leave organization',
  'POST organizations/:organization_id/invitations': 'Create',
  'POST organizations/invitations/:invitation_id/accept': 'Accept',
  'POST organizations/:organization_id/tokens': 'Create',
  'POST organizations/:organization_id/tokens/:token_id/key': 'View',
  'POST organizations/:organization_id/wallet/transfer': 'Transfer',
  'POST tickets': 'Create',
  'POST tickets/:id/messages': 'Reply to ticket',
  'POST tickets/:id/read': 'Mark ticket as read',
  'POST tickets/:id/close': 'Close',
  'POST tickets/:id/reopen': 'Reopen',
  'PATCH tickets/:id/assign': 'Assign ticket',
  'PATCH tickets/:id/status': 'Update ticket status',
  'POST user/self/account-invoices': 'Apply for an invoice',
  'POST user/self/account-invoices/:id/actions': 'Update',
  'POST account-invoices/admin/:id/actions': 'Update',
  'POST account-invoices/admin/payments/verify': 'Payment verification',
  'POST account-invoices/admin/payments/refund': 'Refund',
  'POST account-invoices/admin/:id/email/retry': 'Retry invoice email',
  'GET user/self/account-invoices/:id/document': 'Download PDF',
  'GET account-invoices/admin/:id/document': 'Download PDF',
  'POST user/auth/refresh': 'Refresh',
  'POST billing-exports': 'Create',
  'POST billing-exports/:task_id/regenerate': 'Regenerate',
  'GET billing-exports/:task_id/:level': 'Download',
  'POST option/model_pricing/preview': 'Preview',
  'POST option/model_pricing/convert': 'Preview',
}

const fieldLabels: Record<string, string> = {
  name: 'Name',
  remain_quota: 'Remaining quota',
  unlimited_quota: 'Unlimited Quota',
  group: 'Group',
  status: 'Status',
  expired_time: 'Expiration time',
  model_limits_enabled: 'Model Limits',
  model_limits: 'Allowed Models',
  allow_ips: 'IP Restriction',
  allow_user_quota_query: 'Query Balance',
  cross_group_retry: 'Cross-group retry',
  auto_route_strategy: 'Routing Strategy',
  auto_groups: 'Auto group order',
  quota: 'Quota',
  models: 'Models',
  type: 'Type',
  key: 'Key',
  priority: 'Priority',
  weight: 'Weight',
}

export function auditFieldName(field: string, t: Translate) {
  return Object.hasOwn(fieldLabels, field) ? t(fieldLabels[field]) : field
}

const apiKeyActions: Record<string, string> = {
  'token.view': 'View API key',
  'token.update': 'Update API key',
  'token.create': 'Create API key',
  'token.delete': 'Delete API key',
  'user.token.create': 'Create API key',
  'user.token.update': 'Update API key',
}

function describeRoute(meta: AuditDetails, t: Translate) {
  const path =
    meta.route
      ?.split('?')[0]
      .replace(/^\/api\//, '')
      .replace(/\/$/, '') || ''
  const method = meta.method || ''
  const commandPath = path.replace(/^tickets\/admin(?=\/|$)/, 'tickets')
  const parts = path.split('/')
  while (parts.length && !Object.hasOwn(resources, parts.join('/'))) parts.pop()
  let resource = resources[parts.join('/')]
  if (path === 'admin/organizations/:organization_id/:section') {
    const section = String(meta.params?.section || '')
    const sections: Record<string, string> = {
      members: 'Members',
      keys: 'Organization keys',
      wallet: 'Wallet transactions',
      logs: 'Usage Logs',
      activity: 'Activity',
    }
    if (Object.hasOwn(sections, section)) resource = sections[section]
  }
  if (/^user\/(?:[^/]+\/)?(pay|amount)$/.test(path)) resource = 'Account Top-up'
  const payment = path.endsWith('/pay') ? 'Start payment' : 'Calculate amount'
  const isPayment = method === 'POST' && /\/(pay|amount)$/.test(path)
  const operation =
    commands[`${method} ${commandPath}`] || (isPayment ? payment : '')
  const verb =
    operation ||
    (
      {
        GET: 'View',
        HEAD: 'View',
        PATCH: 'Update',
        PUT: 'Update',
        DELETE: 'Delete',
      } as Record<string, string>
    )[method]
  if (resource && verb) {
    const label = t('{{operation}} · {{resource}}', {
      operation: t(verb),
      resource: t(resource),
    })
    const remainder = path
      .slice(parts.join('/').length)
      .split('/')
      .filter((segment) => segment && !segment.startsWith(':'))
    return !operation && remainder.length
      ? `${label} · ${remainder.join('/')}`
      : label
  }
  // A POST alone cannot distinguish a creation from a command or a query.
  return [resource && t(resource), method, meta.route?.split('?')[0]]
    .filter(Boolean)
    .join(' · ')
}

export function describeAuditEvent(
  item: AuditLog,
  meta: AuditDetails,
  t: Translate
) {
  const target =
    meta.target &&
    meta.target !== meta.route &&
    !meta.target.startsWith('/api/')
      ? meta.target
      : ''
  const params = meta.params || {}
  const id = params.id || meta.target?.match(/ #([0-9]+)$/)?.[1]
  let title = ''
  if (Object.hasOwn(apiKeyActions, item.action)) {
    const parsed = target.match(/^(.*) \(#(\d+)\)$/)
    const name = params.name ?? parsed?.[1]
    const tokenId = params.id ?? parsed?.[2] ?? id
    const batch = meta.route?.includes('/token/batch')
    let labelKey = apiKeyActions[item.action]
    if (batch) {
      labelKey =
        item.action === 'token.view'
          ? 'View API keys in bulk'
          : 'Delete API keys in bulk'
    }
    const label = t(labelKey)
    title = name
      ? t('{{operation}} “{{name}}”', { operation: label, name })
      : label
    if (tokenId) title += ` (#${tokenId})`
  } else if (item.action === 'request' || item.action === 'generic') {
    title = describeRoute(meta, t) || t(actionLabels[item.action])
    if (target) title += ` · ${target}`
  } else {
    const rendered = renderAuditContent(
      { op: { action: item.action, params } },
      (key, values) => {
        // Old events sometimes contain just an action code and no label parameters.
        if (
          typeof key !== 'string' ||
          [...key.matchAll(/{{(\w+)}}/g)].some(
            ([, field]) => values?.[field] == null
          )
        ) {
          return ''
        }
        return t(key, values)
      }
    )
    const label = Object.hasOwn(actionLabels, item.action)
      ? t(actionLabels[item.action])
      : ''
    title = rendered || label || describeRoute(meta, t) || item.action
    if (
      target &&
      !title.includes(target) &&
      (!rendered || !Object.keys(params).length)
    ) {
      title += ` · ${target}`
    }
  }
  const refs: string[] = []
  for (const [key, label] of [
    ['organization_id', 'Organization'],
    ['user_id', 'User'],
    ['target_user_id', 'User'],
    ['token_id', 'API Key'],
    ['invitation_id', 'Invitations'],
    ['topup_id', 'Recharge records'],
    ['plan_id', 'Subscription'],
  ]) {
    if (
      params[key] &&
      !(key === 'token_id' && Object.hasOwn(apiKeyActions, item.action))
    ) {
      refs.push(`${t(label)} #${params[key]}`)
    }
  }
  if (
    id &&
    !Object.hasOwn(apiKeyActions, item.action) &&
    !new RegExp(
      `(?:#|ID[:：] ?)${String(id).replaceAll(/[^0-9]/g, '')}(?![0-9])`
    ).test(title)
  ) {
    refs.push(`#${id}`)
  }
  if (refs.length) title += ` · ${[...new Set(refs)].join(' · ')}`
  const fields = Object.keys(meta.changes || {}).map((field) =>
    auditFieldName(field, t)
  )
  return { title, fields }
}
