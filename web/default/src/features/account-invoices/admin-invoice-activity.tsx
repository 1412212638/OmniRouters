import { useTranslation } from 'react-i18next'

import { formatTimestampToDate } from '@/lib/format'
import { getRoleLabelKey, ROLE } from '@/lib/roles'

import { formatInvoiceAmount } from './amount'
import { deliveryErrorKeys, type InvoiceActionLog } from './types'

const actionLabels: Readonly<Record<string, string>> = {
  apply: 'Application submitted',
  create: 'Application submitted',
  start_processing: 'Started processing',
  request_info: 'Returned for more information',
  reject: 'Application rejected',
  issue: 'Invoice recorded',
  cancel: 'Application canceled',
  resubmit: 'Application resubmitted',
  register_historical: 'Offline invoice registered',
  red_letter: 'Credit note recorded',
  verify_payment: 'Payment verified',
  record_refund: 'Refund recorded',
  email_retry: 'Email retry requested',
  email_sent: 'Accepted by email provider',
  email_failed: 'Email failed to send',
  email_uncertain: 'Email outcome unknown',
}

export function AdminInvoiceActivity({
  actions,
}: {
  actions?: InvoiceActionLog[]
}) {
  const { t, i18n } = useTranslation()
  if (!actions?.length) return null

  function operator(log: InvoiceActionLog) {
    const account = [
      log.actor_display_name !== log.actor_name
        ? log.actor_display_name
        : undefined,
      log.actor_name,
      log.actor_id ? `#${log.actor_id}` : undefined,
    ]
      .filter(Boolean)
      .join(' · ')
    switch (log.actor_kind) {
      case 'system':
        return t('System')
      case 'delegated':
        return t('Administrator {{account}} acting for account #{{id}}', {
          account,
          id: log.user_id,
        })
      case 'admin':
        return t('Administrator {{account}}', { account })
      case 'account':
        return `${t('Account session')} · ${account}`
      case 'self':
        return t('User {{account}}', { account })
      default:
        return account
          ? t('Account {{account}}', { account })
          : t('Operator unavailable')
    }
  }

  return (
    <section className='flex flex-col gap-2'>
      <h3 className='text-sm font-semibold'>{t('Activity history')}</h3>
      <ol className='divide-y rounded-lg border'>
        {actions.map((log) => (
          <li
            key={log.id}
            className='flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1 px-3 py-2.5'
          >
            <div className='flex min-w-0 flex-1 flex-col gap-1'>
              <div className='flex flex-wrap items-baseline gap-x-2'>
                <strong className='font-medium'>
                  {t(actionLabels[log.action] ?? log.action)}
                </strong>
                {log.amount_fen !== undefined &&
                  ['red_letter', 'verify_payment', 'record_refund'].includes(
                    log.action
                  ) && (
                    <span className='tabular-nums'>
                      {formatInvoiceAmount(
                        log.amount_fen,
                        i18n.resolvedLanguage || i18n.language
                      )}
                    </span>
                  )}
              </div>
              <span className='text-muted-foreground text-xs break-words'>
                {operator(log)}
                {!!log.actor_role &&
                  (log.actor_role === ROLE.SUPER_ADMIN ||
                    (log.actor_kind === 'self' &&
                      log.actor_role !== ROLE.USER)) && (
                    <> · {t(getRoleLabelKey(log.actor_role))}</>
                  )}
                {log.actor_current_username && (
                  <>
                    {' '}
                    ·{' '}
                    {t('Current username: {{name}}', {
                      name: log.actor_current_username,
                    })}
                  </>
                )}
              </span>
              {!!log.email_attempt && (
                <span className='text-muted-foreground text-xs'>
                  {t('Email attempt {{number}}', { number: log.email_attempt })}
                </span>
              )}
              {log.email_error_code &&
                deliveryErrorKeys[log.email_error_code] && (
                  <p className='text-muted-foreground text-xs'>
                    {t(deliveryErrorKeys[log.email_error_code])}
                  </p>
                )}
              {log.note && (
                <p className='break-words whitespace-pre-wrap'>{log.note}</p>
              )}
              {log.reference && (
                <p className='text-muted-foreground break-all'>
                  {log.reference}
                </p>
              )}
            </div>
            <time
              className='text-muted-foreground text-xs tabular-nums'
              dateTime={new Date(log.created_at * 1000).toISOString()}
            >
              {formatTimestampToDate(log.created_at)}
            </time>
          </li>
        ))}
      </ol>
    </section>
  )
}
