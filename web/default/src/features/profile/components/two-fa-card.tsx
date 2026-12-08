import { Shield, AlertTriangle, RefreshCw } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { StatusBadge } from '@/components/status-badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useDialogs } from '@/hooks/use-dialog'

import { useTwoFA } from '../hooks'
import { TwoFABackupDialog } from './dialogs/two-fa-backup-dialog'
import { TwoFADisableDialog } from './dialogs/two-fa-disable-dialog'
import { TwoFASetupDialog } from './dialogs/two-fa-setup-dialog'

type DialogKey = 'setup' | 'disable' | 'backup'

export function TwoFASetting() {
  const { t } = useTranslation()
  const { status, loading, refetch } = useTwoFA()
  const dialogs = useDialogs<DialogKey>()

  if (loading) return <Skeleton className='h-16 w-full' />

  if (!status.enrollment_enabled && !status.enabled) {
    return null
  }

  return (
    <>
      <div className='flex flex-wrap items-center justify-between gap-3 py-4'>
        <div className='flex min-w-0 items-start gap-3'>
          <span className='bg-muted rounded-lg p-2'>
            <Shield className='size-4' />
          </span>
          <div className='min-w-0'>
            <div className='flex flex-wrap items-center gap-2'>
              <h3 className='text-sm font-medium'>
                {t('Two-Step Verification')}
              </h3>
              <StatusBadge
                label={status.enabled ? t('Enabled') : t('Disabled')}
                variant={status.enabled ? 'success' : 'neutral'}
                showDot
                copyable={false}
              />
              {status.locked && (
                <StatusBadge
                  label={t('Locked')}
                  variant='danger'
                  showDot
                  copyable={false}
                />
              )}
            </div>
            <p className='text-muted-foreground mt-1 text-xs'>
              {status.enabled
                ? t('Backup codes remaining: {{count}}', {
                    count: status.backup_codes_remaining,
                  })
                : t('Add an extra layer of security to your account')}
            </p>
          </div>
        </div>
        <div className='flex flex-wrap gap-2'>
          {status.enabled ? (
            <>
              <Button
                size='sm'
                variant='outline'
                onClick={() => dialogs.open('backup')}
              >
                <RefreshCw data-icon='inline-start' />
                {t('Regenerate Backup Codes')}
              </Button>
              <Button
                size='sm'
                variant='outline'
                onClick={() => dialogs.open('disable')}
              >
                <AlertTriangle data-icon='inline-start' />
                {t('Disable 2FA')}
              </Button>
            </>
          ) : (
            <Button size='sm' onClick={() => dialogs.open('setup')}>
              {t('Enable')}
            </Button>
          )}
        </div>
      </div>

      {/* Dialogs */}
      <TwoFASetupDialog
        open={dialogs.isOpen('setup')}
        onOpenChange={(open) =>
          open ? dialogs.open('setup') : dialogs.close('setup')
        }
        onSuccess={refetch}
      />

      <TwoFADisableDialog
        open={dialogs.isOpen('disable')}
        onOpenChange={(open) =>
          open ? dialogs.open('disable') : dialogs.close('disable')
        }
        onSuccess={refetch}
      />

      <TwoFABackupDialog
        open={dialogs.isOpen('backup')}
        onOpenChange={(open) =>
          open ? dialogs.open('backup') : dialogs.close('backup')
        }
        onSuccess={refetch}
      />
    </>
  )
}
