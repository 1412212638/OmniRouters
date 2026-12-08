import { Main } from '@/components/layout'
import {
  CardStaggerContainer,
  CardStaggerItem,
} from '@/components/page-transition'
import { useStatus } from '@/hooks/use-status'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

import { CheckinCalendarCard } from './components/checkin-calendar-card'
import { ProfileHeader } from './components/profile-header'
import {
  ProfileSettingsCard,
  type ProfileSettingsTab,
} from './components/profile-settings-card'
import { useProfile } from './hooks'

export function Profile({
  settingsTab,
  onSettingsTabChange,
}: {
  settingsTab: ProfileSettingsTab
  onSettingsTabChange: (tab: ProfileSettingsTab) => void
}) {
  const { profile, loading, refreshProfile } = useProfile()
  const { status } = useStatus()
  const permissions = useAuthStore((s) => s.auth.user?.permissions)
  const canConfigureSidebar =
    (profile?.role ?? 0) >= ROLE.ADMIN &&
    permissions?.sidebar_settings !== false

  return (
    <Main>
      <div className='min-h-0 flex-1 overflow-auto px-3 py-3 sm:px-6 sm:py-6'>
        <CardStaggerContainer className='mx-auto flex w-full max-w-5xl flex-col gap-4 sm:gap-6'>
          <CardStaggerItem>
            <ProfileHeader profile={profile} loading={loading} />
          </CardStaggerItem>
          <CardStaggerItem>
            <ProfileSettingsCard
              profile={profile}
              loading={loading}
              onProfileUpdate={refreshProfile}
              activeTab={settingsTab}
              onTabChange={onSettingsTabChange}
              passkeyEnabled={status?.passkey_login === true}
              canConfigureSidebar={canConfigureSidebar}
            />
          </CardStaggerItem>
          {status?.checkin_enabled === true && (
            <CardStaggerItem>
              <CheckinCalendarCard
                checkinEnabled
                turnstileEnabled={
                  !!(status.turnstile_check && status.turnstile_site_key)
                }
                turnstileSiteKey={status.turnstile_site_key || ''}
              />
            </CardStaggerItem>
          )}
        </CardStaggerContainer>
      </div>
    </Main>
  )
}
