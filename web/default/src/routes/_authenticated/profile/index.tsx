import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { Profile } from '@/features/profile'
import { profileSettingsTabs } from '@/features/profile/constants'

const profileSearch = z.object({
  tab: z.enum(profileSettingsTabs).optional().catch(undefined),
})

export const Route = createFileRoute('/_authenticated/profile/')({
  validateSearch: profileSearch,
  component: ProfileRoute,
})

function ProfileRoute() {
  const { tab } = Route.useSearch()
  const navigate = Route.useNavigate()

  return (
    <Profile
      settingsTab={tab ?? 'bindings'}
      onSettingsTabChange={(settingsTab) => {
        void navigate({
          search: { tab: settingsTab === 'bindings' ? undefined : settingsTab },
          replace: true,
        })
      }}
    />
  )
}
