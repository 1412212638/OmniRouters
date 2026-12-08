import { createFileRoute, redirect } from '@tanstack/react-router'
import z from 'zod'

import { PlatformOrganizations } from '@/features/organizations/platform-directory'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

export const Route = createFileRoute('/_authenticated/admin-organizations/')({
  beforeLoad: () => {
    if ((useAuthStore.getState().auth.user?.role ?? 0) < ROLE.SUPER_ADMIN) {
      throw redirect({ to: '/403' })
    }
  },
  validateSearch: z.object({
    organization: z.number().int().positive().optional().catch(undefined),
  }),
  component: Page,
})
function Page() {
  const { organization } = Route.useSearch()
  return <PlatformOrganizations organization={organization} />
}
