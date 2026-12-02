import { Link } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { useStatus } from '@/hooks/use-status'

import { AuthLayout } from '../auth-layout'
import { PhoneAuthForm } from '../components/phone-auth-form'
import { ForgotPasswordForm } from './components/forgot-password-form'

export function ForgotPassword() {
  const { t } = useTranslation()
  const { status } = useStatus()
  const standardForm = <ForgotPasswordForm className='space-y-0' />

  return (
    <AuthLayout variant='modern'>
      <div className='w-full space-y-8'>
        <div className='space-y-3'>
          <h2 className='text-center text-2xl font-semibold tracking-tight sm:text-left'>
            {t('Forgot password')}
          </h2>
          <p className='text-muted-foreground text-left text-sm sm:text-base'>
            {t(
              status?.sms_auth_enabled
                ? 'Reset your password with your linked email or mobile number.'
                : 'Enter your registered email and we will send you a link to reset your password.'
            )}
          </p>
          <p className='text-muted-foreground text-left text-sm sm:text-base'>
            {t("Don't have an account?")}{' '}
            <Link
              to='/sign-up'
              className='hover:text-primary font-medium underline underline-offset-4'
            >
              {t('Sign up')}
            </Link>
            .
          </p>
        </div>

        {status?.sms_auth_enabled ? (
          <PhoneAuthForm purpose='reset'>{standardForm}</PhoneAuthForm>
        ) : (
          standardForm
        )}
      </div>
    </AuthLayout>
  )
}
