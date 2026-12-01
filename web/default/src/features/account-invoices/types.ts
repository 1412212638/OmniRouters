export const invoiceStatuses = [
  'pending',
  'needs_info',
  'processing',
  'issued',
  'rejected',
  'canceled',
] as const

export type InvoiceStatus = (typeof invoiceStatuses)[number]

export const invoiceStatusLabelKeys: Record<InvoiceStatus, string> = {
  pending: 'Pending review',
  needs_info: 'More information needed',
  processing: 'Issuing',
  issued: 'Issued',
  rejected: 'Rejected',
  canceled: 'Canceled',
}

export type InvoiceBalance = {
  verified_paid_fen: number
  refunded_fen: number
  reserved_fen: number
  issued_fen: number
  available_fen: number
  adjustment_fen?: number
}

export type InvoiceProfile = {
  type: 'personal' | 'enterprise'
  name: string
  tax_number?: string
}

export type InvoiceSummary = {
  balance: InvoiceBalance
  can_apply: boolean
  has_bound_email: boolean
  delivery_email?: string
  profile?: InvoiceProfile
}

export type InvoiceRecord = {
  id: number
  user_id: number
  status: InvoiceStatus
  amount_fen: number
  invoice_number?: string
  issued_at?: number
  historical: boolean
  red_lettered_fen: number
  version: number
  customer_note?: string
  created_at: number
  updated_at: number
  has_document: boolean
}

export type InvoiceAllocation = {
  funding_id: number
  topup_id: number
  trade_no?: string
  amount_fen: number
  paid_fen: number
  refunded_fen: number
  paid_at: number
  red_lettered_fen: number
}

export type InvoiceActionLog = {
  id: number
  user_id: number
  actor_id: number
  actor_name?: string
  actor_current_username?: string
  actor_kind?: 'self' | 'admin' | 'delegated' | 'system' | 'account' | 'unknown'
  actor_display_name?: string
  actor_role?: number
  email_attempt?: number
  email_error_code?: string
  action: string
  amount_fen?: number
  note?: string
  reference?: string
  created_at: number
}

export const deliveryErrorKeys: Readonly<Record<string, string>> = {
  email_missing: 'The user has no bound email address.',
  site_url_invalid: 'Set a valid site URL in system settings.',
  transport_failed: 'The email provider could not send the notification.',
  delivery_uncertain: 'Check the email provider’s logs to confirm the outcome.',
}

export type InvoiceEmailDelivery = {
  status: 'pending' | 'sending' | 'sent' | 'failed' | 'uncertain'
  attempts: number
  sent_at?: number
  error_code?: string
}

export type InvoiceDetail = InvoiceRecord & {
  profile?: InvoiceProfile
  email_delivery?: InvoiceEmailDelivery
  allocations?: InvoiceAllocation[]
  actions?: InvoiceActionLog[]
}

export type InvoiceSearch = {
  user_id?: number
  invoice_id?: number
  invoice_number?: string
  trade_no?: string
  start_time?: number
  end_time?: number
  status?: InvoiceStatus
}

export type InvoicePage = {
  items: InvoiceRecord[]
  total: number
}

export type InvoiceAction =
  | 'start_processing'
  | 'request_info'
  | 'reject'
  | 'issue'
  | 'cancel'
  | 'resubmit'

export type InvoiceUpdate = {
  expected_status: InvoiceStatus
  expected_version: number
  note?: string
  invoice_number?: string
} & (
  | { action: Exclude<InvoiceAction, 'resubmit'> }
  | { action: 'resubmit'; request_key: string }
)

export type HistoricalPayment = {
  topup_id: number
  paid_fen: number
  paid_at: number
  evidence_reference: string
  note: string
}

export type InvoiceRefund = {
  topup_id: number
  amount_fen: number
  evidence_reference: string
  note: string
}

export type HistoricalInvoice = {
  request_key: string
  amount_fen: number
  issued_at: number
  invoice_number: string
  note: string
}

export type InvoiceRedLetter = {
  amount_fen: number
  evidence_reference: string
  note: string
}
