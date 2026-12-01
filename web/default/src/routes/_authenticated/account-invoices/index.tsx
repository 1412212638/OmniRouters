import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Navigate, createFileRoute, redirect } from '@tanstack/react-router'
import { UserRound } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'

import { EmptyState } from '@/components/empty-state'
import { SectionPageLayout } from '@/components/layout'
import { Button } from '@/components/ui/button'
import { InvoiceIssuance } from '@/features/account-invoices/invoice-issuance'
import { clearWorkspaceQueries } from '@/features/organizations/workspace-queries'
import {
  useActiveOrganizationId,
  useWorkspaceStore,
} from '@/features/organizations/workspace-store'
import { systemStatusQueryOptions, useStatus } from '@/hooks/use-status'
import { useAuthStore } from '@/stores/auth-store'

export const Route = createFileRoute('/_authenticated/account-invoices/')({
  validateSearch: z.object({
    invoice: z
      .number()
      .int()
      .positive()
      .max(Number.MAX_SAFE_INTEGER)
      .optional()
      .catch(undefined),
  }),
  beforeLoad: async ({ context }) => {
    const user = useAuthStore.getState().auth.user
    const status = await context.queryClient.fetchQuery(
      systemStatusQueryOptions()
    )
    if (!user || status?.account_invoicing_enabled !== true) {
      throw redirect({ to: '/dashboard', replace: true })
    }
  },
  component: InvoiceIssuanceRoute,
})

function InvoiceIssuanceRoute() {
  const { t } = useTranslation()
  const { invoice } = Route.useSearch()
  const navigate = Route.useNavigate()
  const user = useAuthStore((state) => state.auth.user)
  const { status } = useStatus()
  const organizationId = useActiveOrganizationId()
  const queryClient = useQueryClient()
  const selectOrganization = useWorkspaceStore(
    (state) => state.selectOrganization
  )
  const switchToPersonalSpace = useMutation({
    networkMode: 'always',
    mutationFn: async (userId: number) => {
      await clearWorkspaceQueries(queryClient)
      selectOrganization(userId, null)
    },
  })

  if (!user || status?.account_invoicing_enabled !== true) {
    return <Navigate to='/dashboard' replace />
  }

  if (organizationId !== null) {
    return (
      <SectionPageLayout>
        <SectionPageLayout.Title>
          {t('Invoice issuance')}
        </SectionPageLayout.Title>
        <SectionPageLayout.Content>
          <EmptyState
            icon={UserRound}
            title={t('Recharge invoices are available in your personal space.')}
            action={
              <Button
                disabled={switchToPersonalSpace.isPending}
                aria-busy={switchToPersonalSpace.isPending}
                onClick={() => switchToPersonalSpace.mutate(user.id)}
              >
                {t('Switch to personal space')}
              </Button>
            }
          />
        </SectionPageLayout.Content>
      </SectionPageLayout>
    )
  }

  return (
    <InvoiceIssuance
      key={user.id}
      invoiceId={invoice}
      onOpenInvoice={(id) =>
        void navigate({ search: { invoice: id }, replace: true })
      }
      onCloseInvoice={() => void navigate({ search: {}, replace: true })}
    />
  )
}
