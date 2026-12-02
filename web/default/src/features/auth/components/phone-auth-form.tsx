import { useEffect, useState } from 'react'
import { LogIn } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { PasswordInput } from '@/components/password-input'
import { Turnstile } from '@/components/turnstile'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useStatus } from '@/hooks/use-status'
import { api, setDashboardAccessToken } from '@/lib/api'
import { useAuthStore } from '@/stores/auth-store'

import { useAuthRedirect } from '../hooks/use-auth-redirect'
import { useTurnstile } from '../hooks/use-turnstile'
import { getInitialAffiliateCode } from '../lib/storage'
import type { LoginResponse } from '../types'

type Purpose = 'register' | 'login' | 'reset' | 'bind'
const actions = {
  register: 'Register with mobile number',
  login: 'Sign in with SMS',
  reset: 'Reset password by SMS',
  bind: 'Bind mobile number',
} as const
export function PhoneAuthForm({
  purpose,
  maskedPhone,
  redirectTo,
  children,
}: {
  purpose: Purpose
  maskedPhone?: string
  redirectTo?: string
  children?: React.ReactNode
}) {
  const { t } = useTranslation()
  const { handleLoginSuccess, redirectTo2FA, redirectToLogin } =
    useAuthRedirect()
  const bot = useTurnstile()
  const { status } = useStatus()
  const [byPassword, setByPassword] = useState(false)
  const [open, setOpen] = useState(false)
  const [phone, setPhone] = useState('')
  const [code, setCode] = useState('')
  const [oldCode, setOldCode] = useState('')
  const [password, setPassword] = useState('')
  const [affiliate, setAffiliate] = useState(getInitialAffiliateCode)
  const [busy, setBusy] = useState(false)
  const [until, setUntil] = useState({ new: 0, old: 0 })
  const [now, setNow] = useState(Date.now)
  const privateForm = purpose === 'bind'
  const changing = privateForm && !!maskedPhone
  const title = changing ? 'Change mobile number' : actions[purpose]
  const base = privateForm ? '/api/user/phone/' : '/api/user/sms/'
  useEffect(() => {
    if (Math.max(until.old, until.new) <= Date.now()) return
    const timer = setInterval(() => {
      const current = Date.now()
      setNow(current)
      if (current >= Math.max(until.old, until.new)) clearInterval(timer)
    }, 500)
    return () => clearInterval(timer)
  }, [until])
  async function send(old: boolean) {
    if (!/^1[3-9][0-9]{9}$/.test(phone)) {
      toast.error(t('Enter an 11-digit mainland China mobile number'))
      return
    }
    if (!privateForm && !bot.validateTurnstile()) return
    setBusy(true)
    try {
      const res = await api.post(
        `${base + (old ? 'old' : purpose)}/code`,
        { phone },
        { params: { turnstile: bot.turnstileToken } }
      )
      if (!res.data.success) throw new Error(res.data.message)
      const current = Date.now()
      setNow(current)
      setUntil((v) => ({ ...v, [old ? 'old' : 'new']: current + 60000 }))
      toast.success(
        t('If eligible, you will receive a code within a few minutes.')
      )
    } catch (e) {
      toast.error(
        e instanceof Error ? e.message : t('Failed to send verification code')
      )
    } finally {
      setBusy(false)
    }
  }
  async function submit(e: React.FormEvent) {
    e.preventDefault()
    if (byPassword && !bot.validateTurnstile()) return
    setBusy(true)
    try {
      const { data } = await api.post<LoginResponse>(
        byPassword ? '/api/user/login' : base + purpose,
        byPassword
          ? { username: phone, password, by_phone: true }
          : { phone, code, old_code: oldCode, password, aff_code: affiliate },
        { params: { turnstile: bot.turnstileToken } }
      )
      if (!data.success) throw new Error(data.message)
      if (purpose === 'login') {
        if (data.data?.require_2fa) {
          redirectTo2FA(redirectTo)
          return
        }
        if (data.data?.access_token) {
          setDashboardAccessToken(data.data.access_token)
        }
        await handleLoginSuccess(data.data?.user, redirectTo)
      } else {
        const messages = {
          register: 'Account created! Please sign in',
          bind: 'Mobile number saved. Please sign in again.',
          reset: 'Password updated. Please sign in again.',
        } as const
        toast.success(t(messages[purpose]))
        if (privateForm) {
          setDashboardAccessToken()
          useAuthStore.getState().auth.reset()
        }
        redirectToLogin()
      }
    } catch (e) {
      toast.error(e instanceof Error ? e.message : t('Operation failed'))
    } finally {
      setBusy(false)
    }
  }
  function codeField(old: boolean) {
    const seconds = Math.max(
      0,
      Math.ceil(((old ? until.old : until.new) - now) / 1000)
    )
    const id = old ? 'sms-old-code' : 'sms-code'
    return (
      <div className='flex flex-col gap-2'>
        <Label htmlFor={id}>
          {old
            ? t('Code sent to {{phone}}', { phone: maskedPhone })
            : t('SMS verification code')}
        </Label>
        <div className='grid grid-cols-[minmax(0,1fr)_auto] items-stretch gap-2'>
          <Input
            id={id}
            placeholder={t('Enter verification code')}
            inputMode='numeric'
            maxLength={6}
            pattern='[0-9]{6}'
            autoComplete='one-time-code'
            required
            value={old ? oldCode : code}
            onChange={(e) =>
              old ? setOldCode(e.target.value) : setCode(e.target.value)
            }
          />
          <Button
            type='button'
            variant='outline'
            className='h-auto px-3'
            disabled={busy || seconds > 0}
            onClick={() => void send(old)}
          >
            {seconds > 0
              ? t('Retry in {{seconds}}s', { seconds })
              : t('Send code')}
          </Button>
        </div>
      </div>
    )
  }
  return (
    <div className='flex flex-col gap-3'>
      {purpose !== 'login' && (
        <Button
          type='button'
          variant='outline'
          aria-expanded={open}
          onClick={() => setOpen(!open)}
        >
          {t(open ? 'Back' : title)}
          {maskedPhone ? ` · ${maskedPhone}` : ''}
        </Button>
      )}
      {!open && children}
      {(purpose === 'login' || open) && (
        <form className='grid min-w-0 gap-4' onSubmit={submit}>
          <div className='flex flex-col gap-2'>
            <Label htmlFor='sms-phone'>
              {t(changing ? 'New mobile number (+86)' : 'Mobile number (+86)')}
            </Label>
            <Input
              id='sms-phone'
              type='tel'
              autoComplete='tel-national'
              inputMode='tel'
              maxLength={11}
              pattern='1[3-9][0-9]{9}'
              required
              value={phone}
              onChange={(e) => {
                setPhone(e.target.value)
                setCode('')
                setOldCode('')
              }}
            />
          </div>
          {changing && codeField(true)}
          {!byPassword && codeField(false)}
          {(purpose === 'reset' || purpose === 'register' || byPassword) && (
            <div className='flex flex-col gap-2'>
              <Label htmlFor='sms-password'>
                {t(byPassword ? 'Password' : 'New password')}
              </Label>
              <PasswordInput
                id='sms-password'
                autoComplete={byPassword ? 'current-password' : 'new-password'}
                required
                minLength={byPassword ? undefined : 8}
                maxLength={byPassword ? undefined : 20}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
              />
            </div>
          )}
          {purpose === 'register' && (
            <div className='flex flex-col gap-2'>
              <Label htmlFor='sms-aff'>{t('Invitation code (optional)')}</Label>
              <Input
                id='sms-aff'
                value={affiliate}
                onChange={(e) => setAffiliate(e.target.value)}
              />
            </div>
          )}
          {!privateForm && bot.isTurnstileEnabled && (
            <Turnstile
              siteKey={bot.turnstileSiteKey}
              onVerify={bot.setTurnstileToken}
              onExpire={() => bot.setTurnstileToken('')}
            />
          )}
          <Button type='submit' className='mt-2 w-full' disabled={busy}>
            {purpose === 'login' && <LogIn data-icon='inline-start' />}
            {t(purpose === 'login' ? 'Sign in' : title)}
          </Button>
          {purpose === 'login' && status?.password_login_enabled !== false && (
            <Button
              variant='link'
              type='button'
              className='justify-self-center'
              onClick={() => setByPassword((v) => !v)}
            >
              {t(byPassword ? 'Sign in with SMS' : 'Use password instead')}
            </Button>
          )}
        </form>
      )}
    </div>
  )
}
