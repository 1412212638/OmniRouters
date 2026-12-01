import { Navigate, createFileRoute, redirect } from '@tanstack/react-router'

import { InvoiceManagement } from '@/features/account-invoices/invoice-management'
import { isSidebarRouteVisible } from '@/hooks/use-sidebar-config'
import { systemStatusQueryOptions, useStatus } from '@/hooks/use-status'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

const path = '/invoice-management'

export const Route = createFileRoute('/_authenticated/invoice-management/')({
  beforeLoad: async ({ context }) => {
    const user = useAuthStore.getState().auth.user
    if (!user || user.role < ROLE.ADMIN) throw redirect({ to: '/403' })
    const status = await context.queryClient.fetchQuery(
      systemStatusQueryOptions()
    )
    if (
      !status?.account_invoicing_admin_enabled ||
      !isSidebarRouteVisible(path, status, user)
    ) {
      throw redirect({ to: '/dashboard', replace: true })
    }
  },
  component: InvoiceManagementRoute,
})

function InvoiceManagementRoute() {
  const { status } = useStatus()
  const user = useAuthStore((state) => state.auth.user)
  if (!user || user.role < ROLE.ADMIN) return <Navigate to='/403' replace />
  if (
    !status?.account_invoicing_admin_enabled ||
    !isSidebarRouteVisible(path, status, user)
  ) {
    return <Navigate to='/dashboard' replace />
  }
  return <InvoiceManagement key={user.id} />
}
