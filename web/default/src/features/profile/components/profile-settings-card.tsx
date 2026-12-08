import { useQuery } from '@tanstack/react-query'
import { Fingerprint, Link2, Settings, ShieldCheck } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { TitledCard } from '@/components/ui/titled-card'

import { getIdentityVerification } from '../api'
import { profileSettingsTabs } from '../constants'
import type { UserProfile } from '../types'
import { LanguagePreferencesCard } from './language-preferences-card'
import { PasskeyCard } from './passkey-card'
import { ProfileSecurityCard } from './profile-security-card'
import { SessionAccess } from './session-access'
import { SidebarModulesCard } from './sidebar-modules-card'
import { AccountBindingsTab } from './tabs/account-bindings-tab'
import { IdentityVerificationTab } from './tabs/identity-verification-tab'
import { NotificationTab } from './tabs/notification-tab'

export type ProfileSettingsTab = (typeof profileSettingsTabs)[number]

interface ProfileSettingsCardProps {
  activeTab: ProfileSettingsTab
  onTabChange: (tab: ProfileSettingsTab) => void
  profile: UserProfile | null
  loading: boolean
  onProfileUpdate: () => void
  passkeyEnabled: boolean
  canConfigureSidebar: boolean
}

export function ProfileSettingsCard({
  profile,
  loading,
  onProfileUpdate,
  activeTab,
  onTabChange,
  passkeyEnabled,
  canConfigureSidebar,
}: ProfileSettingsCardProps) {
  const { t } = useTranslation()
  const identityVerification = useQuery({
    queryKey: ['identity-verification'],
    queryFn: getIdentityVerification,
    enabled: !loading && !!profile,
  })
  const showIdentity =
    identityVerification.data?.success === true &&
    identityVerification.data.data?.enabled === true
  const tabs = [
    {
      value: 'bindings',
      icon: Link2,
      label: t('Account Bindings'),
      short: t('Bindings'),
    },
    {
      value: 'security',
      icon: ShieldCheck,
      label: t('Account security'),
      short: t('Security'),
    },
    {
      value: 'settings',
      icon: Settings,
      label: t('Settings & Preferences'),
      short: t('Settings'),
    },
    ...(showIdentity
      ? [
          {
            value: 'identity',
            icon: Fingerprint,
            label: t('Real-name Verification'),
            short: t('Identity'),
          },
        ]
      : []),
  ]

  if (loading) return <Skeleton className='h-40 w-full' />

  return (
    <Tabs
      value={activeTab === 'identity' && !showIdentity ? 'bindings' : activeTab}
      onValueChange={(tab) => {
        if (profileSettingsTabs.some((value) => value === tab)) {
          onTabChange(tab as ProfileSettingsTab)
        }
      }}
      className='min-w-0 gap-4'
    >
      <TabsList
        variant='line'
        aria-label={t('Profile')}
        className='w-full flex-wrap justify-start gap-x-2 gap-y-1 border-b group-data-horizontal/tabs:h-auto sm:gap-x-4'
      >
        {tabs.map(({ value, icon: Icon, label, short }) => (
          <TabsTrigger
            key={value}
            value={value}
            aria-label={label}
            className='h-10 flex-none gap-2 px-2 after:bottom-0 sm:px-3'
          >
            <Icon />
            <span className='sm:hidden'>{short}</span>
            <span className='hidden sm:inline'>{label}</span>
          </TabsTrigger>
        ))}
      </TabsList>
      <TabsContent value='bindings'>
        <TitledCard title={t('Account Bindings')} disableHoverEffect>
          <AccountBindingsTab profile={profile} onUpdate={onProfileUpdate} />
        </TitledCard>
      </TabsContent>
      <TabsContent value='security' className='flex flex-col gap-4'>
        <ProfileSecurityCard profile={profile} loading={loading} />
        {passkeyEnabled && <PasskeyCard loading={loading} />}
        {profile && <SessionAccess key={profile.id} userId={profile.id} />}
      </TabsContent>
      <TabsContent value='settings' className='flex flex-col gap-4'>
        <LanguagePreferencesCard
          profile={profile}
          onProfileUpdate={onProfileUpdate}
        />
        <TitledCard title={t('Settings & Preferences')} disableHoverEffect>
          <NotificationTab profile={profile} onUpdate={onProfileUpdate} />
        </TitledCard>
        {canConfigureSidebar && <SidebarModulesCard />}
      </TabsContent>
      {showIdentity && (
        <TabsContent value='identity'>
          <TitledCard title={t('Real-name Verification')} disableHoverEffect>
            <IdentityVerificationTab />
          </TitledCard>
        </TabsContent>
      )}
    </Tabs>
  )
}
