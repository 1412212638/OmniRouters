import { createFileRoute } from '@tanstack/react-router'
import { z } from 'zod'

import { TicketsPage } from '@/features/tickets'

export const Route = createFileRoute('/_authenticated/tickets/')({
  validateSearch: z.object({
    ticket: z
      .number()
      .int()
      .positive()
      .max(Number.MAX_SAFE_INTEGER)
      .optional()
      .catch(undefined),
  }),
  component: TicketRoute,
})

function TicketRoute() {
  const { ticket } = Route.useSearch()
  const navigate = Route.useNavigate()
  return (
    <TicketsPage
      ticketId={ticket}
      onSelectTicket={(id) =>
        void navigate({ search: { ticket: id }, replace: true })
      }
    />
  )
}
