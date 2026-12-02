import { zodResolver } from '@hookform/resolvers/zod'
import { Link } from '@tanstack/react-router'
import { Loader2, LogIn, Mail, KeyRound, Smartphone } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import type { z } from 'zod'

import { Dialog } from '@/components/dialog'
import { PasswordInput } from '@/components/password-input'
import { Turnstile } from '@/components/turnstile'
import { Button } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { login, wechatLoginByCode } from '@/features/auth/api'
import { OAuthProviders } from '@/features/auth/components/oauth-providers'
import { PhoneAuthForm } from '@/features/auth/components/phone-auth-form'
import { WeChatOfficialLoginView } from '@/features/auth/components/wechat-official-login-view'
import { loginFormSchema } from '@/features/auth/constants'
import { useAuthRedirect } from '@/features/auth/hooks/use-auth-redirect'
import { useTurnstile } from '@/features/auth/hooks/use-turnstile'
import {
  getAffiliateCode,
  getInitialAffiliateCode,
  saveAffiliateCode,
} from '@/features/auth/lib/storage'
import { beginPasskeyLogin, finishPasskeyLogin } from '@/features/auth/passkey'
import type { AuthFormProps } from '@/features/auth/types'
import { useStatus } from '@/hooks/use-status'
import {
  buildAssertionResult,
  prepareCredentialRequestOptions,
  isPasskeySupported as detectPasskeySupport,
} from '@/lib/passkey'
import { cn } from '@/lib/utils'

export function UserAuthForm({
  className,
  redirectTo,
  loginMode = 'options',
  onLoginModeChange,
  ...props
}: AuthFormProps) {
  const { t } = useTranslation()
  const [isLoading, setIsLoading] = useState(false)
  const [affiliateCode, setAffiliateCode] = useState(getInitialAffiliateCode)
  const [wechatCode, setWeChatCode] = useState('')
  const [passkeySupported, setPasskeySupported] = useState(false)
  const [isPasskeyLoading, setIsPasskeyLoading] = useState(false)
  const [isWeChatDialogOpen, setIsWeChatDialogOpen] = useState(false)
  const [isWeChatSubmitting, setIsWeChatSubmitting] = useState(false)
  const loginFailedMessage = t('Login failed')

  const { status } = useStatus()
  const passkeyLoginEnabled = Boolean(
    status?.passkey_login ?? status?.data?.passkey_login
  )
  const passwordLoginEnabled =
    status?.password_login_enabled ??
    status?.data?.password_login_enabled ??
    true
  const {
    isTurnstileEnabled,
    turnstileSiteKey,
    turnstileToken,
    setTurnstileToken,
    validateTurnstile,
  } = useTurnstile()
  const { handleLoginSuccess, redirectTo2FA } = useAuthRedirect()

  const passkeyButtonDisabled = isPasskeyLoading || !passkeySupported
  const emailLoginExpanded = loginMode === 'email'
  const hasWeChatLogin = Boolean(status?.wechat_login)
  const hasOfficialWeChatLogin = Boolean(
    status?.wechat_official_login ?? status?.data?.wechat_official_login
  )

  useEffect(() => {
    detectPasskeySupport()
      .then(setPasskeySupported)
      .catch(() => setPasskeySupported(false))
  }, [])

  const form = useForm<z.infer<typeof loginFormSchema>>({
    resolver: zodResolver(loginFormSchema),
    defaultValues: {
      username: '',
      password: '',
    },
  })

  const wechatQrCodeUrl = useMemo(() => {
    return (
      status?.wechat_qrcode ||
      status?.wechat_qr_code ||
      status?.wechat_qrcode_image_url ||
      status?.wechat_qr_code_image_url ||
      status?.wechat_account_qrcode_image_url ||
      status?.WeChatAccountQRCodeImageURL ||
      status?.data?.wechat_qrcode ||
      status?.data?.WeChatAccountQRCodeImageURL ||
      ''
    )
  }, [status])

  if (loginMode === 'phone') {
    return <PhoneAuthForm purpose='login' redirectTo={redirectTo} />
  }
  if (loginMode === 'wechat') {
    return (
      <WeChatOfficialLoginView
        onSuccess={async (data) => {
          await handleLoginSuccess(data as { id?: number } | null, redirectTo)
        }}
      />
    )
  }

  async function onSubmit(data: z.infer<typeof loginFormSchema>) {
    if (!passwordLoginEnabled) {
      return
    }

    if (!validateTurnstile()) return

    setIsLoading(true)
    try {
      const res = await login({
        username: data.username,
        password: data.password,
        turnstile: turnstileToken,
      })

      if (res.success) {
        if (res.data?.require_2fa) {
          redirectTo2FA(redirectTo)
          return
        }

        await handleLoginSuccess(res.data as { id?: number } | null, redirectTo)
        toast.success(t('Welcome back!'))
      }
    } catch {
      // Errors are handled by global interceptor
    } finally {
      setIsLoading(false)
    }
  }

  const handleOpenWeChatDialog = () => {
    setIsWeChatDialogOpen(true)
  }

  const handleWeChatDialogChange = (open: boolean) => {
    setIsWeChatDialogOpen(open)
    if (!open) {
      setWeChatCode('')
      setIsWeChatSubmitting(false)
    }
  }

  async function handleWeChatLogin() {
    if (!wechatCode.trim()) {
      toast.error(t('Please enter the verification code'))
      return
    }

    setIsWeChatSubmitting(true)
    try {
      const res = await wechatLoginByCode(wechatCode, getAffiliateCode())
      if (res?.success) {
        await handleLoginSuccess(res.data as { id?: number } | null, redirectTo)
        toast.success(t('Signed in via WeChat'))
        handleWeChatDialogChange(false)
      } else {
        toast.error(res?.message || loginFailedMessage)
      }
    } catch {
      toast.error(loginFailedMessage)
    } finally {
      setIsWeChatSubmitting(false)
    }
  }

  async function handlePasskeyLogin() {
    if (!passkeySupported) {
      toast.error(t('Passkey is not supported on this device'))
      return
    }

    if (!navigator?.credentials) {
      toast.error(t('Passkey is not available in this browser'))
      return
    }

    setIsPasskeyLoading(true)
    try {
      const begin = await beginPasskeyLogin()
      if (!begin.success) {
        throw new Error(begin.message || t('Failed to start Passkey login'))
      }

      const publicKey = prepareCredentialRequestOptions(
        begin.data?.options ?? begin.data
      )

      const credential = (await navigator.credentials.get({
        publicKey,
      })) as PublicKeyCredential | null

      if (!credential) {
        toast.info(t('Passkey login was cancelled'))
        return
      }

      const assertion = buildAssertionResult(credential)
      if (!assertion) {
        throw new Error(t('Invalid Passkey response'))
      }

      const finish = await finishPasskeyLogin(assertion)
      if (!finish.success) {
        throw new Error(finish.message || t('Failed to complete Passkey login'))
      }

      if (!finish.data) {
        throw new Error(t('Missing user data from Passkey login response'))
      }

      await handleLoginSuccess(
        finish.data as { id?: number } | null,
        redirectTo
      )
      toast.success(t('Signed in with Passkey'))
    } catch (error: unknown) {
      if (error instanceof DOMException && error.name === 'NotAllowedError') {
        toast.info(t('Passkey login was cancelled or timed out'))
      } else if (error instanceof Error) {
        toast.error(error.message)
      } else {
        toast.error(t('Passkey login failed'))
      }
    } finally {
      setIsPasskeyLoading(false)
    }
  }

  return (
    <Form {...form}>
      <form
        onSubmit={form.handleSubmit(onSubmit)}
        className={cn('grid gap-4', className)}
        {...props}
      >
        {!emailLoginExpanded && (
          <OAuthProviders
            redirectTo={redirectTo}
            status={status}
            disabled={isLoading}
            onWeChatLogin={hasWeChatLogin ? handleOpenWeChatDialog : undefined}
            onOfficialWeChatLogin={
              hasOfficialWeChatLogin
                ? () => onLoginModeChange?.('wechat')
                : undefined
            }
            isWeChatLoading={isWeChatSubmitting}
            showDivider={false}
            buttonClassName='border-0 bg-muted hover:bg-muted/80'
          />
        )}

        {loginMode === 'options' &&
          status?.sms_auth_enabled &&
          !isWeChatDialogOpen && (
            <Button
              type='button'
              variant='outline'
              className='h-11 w-full justify-center gap-2 rounded-lg'
              onClick={() => onLoginModeChange?.('phone')}
            >
              <Smartphone data-icon='inline-start' />
              {t('Sign in with SMS')}
            </Button>
          )}
        {passwordLoginEnabled && (
          <div className='contents'>
            {!emailLoginExpanded ? (
              <Button
                type='button'
                onClick={() => onLoginModeChange?.('email')}
                className='h-11 w-full justify-center gap-2 rounded-lg'
              >
                <Mail className='h-4 w-4' />
                {t('Sign in with email')}
              </Button>
            ) : (
              <>
                <FormField
                  control={form.control}
                  name='username'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Username or Email')}</FormLabel>
                      <FormControl>
                        <Input
                          placeholder={t('Enter your username or email')}
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name='password'
                  render={({ field }) => (
                    <FormItem className='relative'>
                      <FormLabel>{t('Password')}</FormLabel>
                      <FormControl>
                        <PasswordInput
                          placeholder={t('Enter password')}
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                      <Link
                        to='/forgot-password'
                        className='text-muted-foreground absolute end-0 -top-0.5 z-10 text-sm font-medium hover:opacity-75'
                      >
                        {t('Forgot password?')}
                      </Link>
                    </FormItem>
                  )}
                />

                <Button
                  type='submit'
                  className='mt-2 w-full justify-center gap-2'
                  disabled={isLoading}
                >
                  {isLoading ? <Loader2 className='animate-spin' /> : <LogIn />}
                  {t('Sign in')}
                </Button>

                {isTurnstileEnabled && (
                  <div className='mt-2'>
                    <Turnstile
                      siteKey={turnstileSiteKey}
                      onVerify={setTurnstileToken}
                    />
                  </div>
                )}
              </>
            )}
          </div>
        )}

        {!emailLoginExpanded && passkeyLoginEnabled && (
          <div className='mt-2 space-y-1'>
            <Button
              type='button'
              variant='outline'
              disabled={passkeyButtonDisabled}
              onClick={handlePasskeyLogin}
              className='h-11 w-full justify-center gap-2 rounded-lg'
            >
              {isPasskeyLoading ? (
                <Loader2 className='h-4 w-4 animate-spin' />
              ) : (
                <KeyRound className='h-4 w-4' />
              )}
              {t('Sign in with Passkey')}
            </Button>
            {!passkeySupported && (
              <p className='text-muted-foreground text-xs'>
                {t('Passkey is not supported on this device.')}
              </p>
            )}
          </div>
        )}

        {!emailLoginExpanded && (
          <div className='border-border/70 mt-2 border-t pt-4'>
            <FormItem>
              <FormLabel>
                {t(
                  'Invitation code (only applies when creating a new account)'
                )}
              </FormLabel>
              <FormControl>
                <Input
                  value={affiliateCode}
                  onChange={(event) => {
                    const nextCode = event.target.value
                    setAffiliateCode(nextCode)
                    saveAffiliateCode(nextCode.trim())
                  }}
                  placeholder={t('Enter invitation code (optional)')}
                  autoComplete='off'
                />
              </FormControl>
            </FormItem>
          </div>
        )}
      </form>

      {hasWeChatLogin && (
        <Dialog
          open={isWeChatDialogOpen}
          onOpenChange={handleWeChatDialogChange}
          title={t('WeChat sign in')}
          description={t(
            'Scan the QR code to follow the official account and reply with “验证码” to receive your verification code.'
          )}
          contentClassName='max-w-sm'
          headerClassName='text-left'
          contentHeight='auto'
          bodyClassName='space-y-4'
          footer={
            <>
              <Button
                type='button'
                variant='outline'
                onClick={() => handleWeChatDialogChange(false)}
                disabled={isWeChatSubmitting}
              >
                {t('Cancel')}
              </Button>
              <Button
                type='button'
                onClick={handleWeChatLogin}
                disabled={isWeChatSubmitting || !wechatCode.trim()}
                className='gap-2'
              >
                {isWeChatSubmitting ? (
                  <Loader2 className='h-4 w-4 animate-spin' />
                ) : null}
                {t('Confirm')}
              </Button>
            </>
          }
        >
          {wechatQrCodeUrl ? (
            <div className='flex justify-center'>
              <img
                src={wechatQrCodeUrl}
                alt={t('WeChat login QR code')}
                className='h-40 w-40 rounded-md border object-contain'
              />
            </div>
          ) : (
            <p className='text-muted-foreground text-sm'>
              {t('QR code is not configured. Please contact support.')}
            </p>
          )}
          <div className='grid gap-2'>
            <Label htmlFor='wechat-code'>{t('Verification code')}</Label>
            <Input
              id='wechat-code'
              placeholder={t('Enter the verification code')}
              value={wechatCode}
              onChange={(event) => setWeChatCode(event.target.value)}
              autoComplete='one-time-code'
            />
          </div>
        </Dialog>
      )}
    </Form>
  )
}
