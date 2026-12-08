import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { AuditLogs } from '@/features/audit-logs'

export const Route = createFileRoute('/_authenticated/my-audit/')({
  validateSearch: z.object({
    token: z
      .string()
      .regex(/^[a-f0-9]{64}$/)
      .optional()
      .catch(undefined),
  }),
  component: PersonalAudit,
})
function PersonalAudit() {
  const { token } = Route.useSearch()
  return <AuditLogs key={token ?? 'self'} personal tokenRef={token} />
}
