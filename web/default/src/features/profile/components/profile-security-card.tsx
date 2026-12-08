import { KeyRound, Shield, Trash2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { TitledCard } from '@/components/ui/titled-card'
import { useDialogs } from '@/hooks/use-dialog'

import type { UserProfile } from '../types'
import { ChangePasswordDialog } from './dialogs/change-password-dialog'
import { DeleteAccountDialog } from './dialogs/delete-account-dialog'
import { TwoFASetting } from './two-fa-card'

interface ProfileSecurityCardProps {
  profile: UserProfile | null
  loading: boolean
}

type DialogKey = 'password' | 'delete'

export function ProfileSecurityCard({
  profile,
  loading,
}: ProfileSecurityCardProps) {
  const { t } = useTranslation()
  const dialogs = useDialogs<DialogKey>()

  if (loading) {
    return (
      <Card data-card-hover='false' className='gap-0 overflow-hidden py-0'>
        <CardHeader className='border-b p-3 !pb-3 sm:p-5 sm:!pb-5'>
          <Skeleton className='h-6 w-32' />
          <Skeleton className='mt-2 h-4 w-48' />
        </CardHeader>
        <CardContent className='space-y-3 p-3 sm:p-5'>
          {['password', 'two-fa', 'delete'].map((action) => (
            <Skeleton key={action} className='h-16 w-full' />
          ))}
        </CardContent>
      </Card>
    )
  }

  if (!profile) return null

  return (
    <>
      <TitledCard
        title={t('Account security')}
        icon={<Shield className='size-4' />}
        disableHoverEffect
        contentClassName='py-0 sm:py-0'
      >
        <div className='divide-border flex flex-col divide-y'>
          <div className='flex flex-wrap items-center justify-between gap-3 py-4'>
            <div className='flex items-start gap-3'>
              <span className='bg-muted rounded-lg p-2'>
                <KeyRound className='size-4' />
              </span>
              <div>
                <h3 className='text-sm font-medium'>{t('Password')}</h3>
                <p className='text-muted-foreground mt-1 text-xs'>
                  {t('Update your password to keep your account secure')}
                </p>
              </div>
            </div>
            <Button
              size='sm'
              variant='outline'
              onClick={() => dialogs.open('password')}
            >
              {t('Change Password')}
            </Button>
          </div>
          <TwoFASetting />
          <div className='flex flex-wrap items-center justify-between gap-3 py-4'>
            <div className='flex items-start gap-3'>
              <span className='bg-destructive/10 text-destructive rounded-lg p-2'>
                <Trash2 className='size-4' />
              </span>
              <div>
                <h3 className='text-sm font-medium'>{t('Delete Account')}</h3>
                <p className='text-muted-foreground mt-1 text-xs'>
                  {t('Permanently delete your account and all data')}
                </p>
              </div>
            </div>
            <Button
              size='sm'
              variant='outline'
              onClick={() => dialogs.open('delete')}
            >
              {t('Delete')}
            </Button>
          </div>
        </div>
      </TitledCard>

      {/* Dialogs */}
      <ChangePasswordDialog
        open={dialogs.isOpen('password')}
        onOpenChange={(open) =>
          open ? dialogs.open('password') : dialogs.close('password')
        }
        username={profile.username}
      />

      <DeleteAccountDialog
        open={dialogs.isOpen('delete')}
        onOpenChange={(open) =>
          open ? dialogs.open('delete') : dialogs.close('delete')
        }
        username={profile.username}
      />
    </>
  )
}
