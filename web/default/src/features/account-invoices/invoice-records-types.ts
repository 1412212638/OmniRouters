import type {
  InvoiceActionLog,
  InvoiceEmailDelivery,
  InvoiceProfile,
  InvoiceRecord,
  InvoiceStatus,
} from './types'

export type InvoiceFundingFilter = {
  trade_no?: string
  status?: 'pending' | 'verified'
  start_time?: number
  end_time?: number
}
export type InvoiceFundingRow = {
  topup_id: number
  user_id: number
  trade_no: string
  paid_at: number
  checkout_fen?: number
  paid_fen: number | null
  refunded_fen: number
  reserved_fen: number
  issued_fen: number
  available_fen: number
}

export type InvoiceFundingAllocation = {
  invoice_id: number
  invoice_number?: string
  status: InvoiceStatus
  amount_fen: number
  red_lettered_fen: number
}

export type InvoiceFundingDetail = InvoiceFundingRow & {
  allocations: InvoiceFundingAllocation[]
  actions?: InvoiceActionLog[]
}

export type PersonalInvoiceDetailsData = InvoiceRecord & {
  profile?: InvoiceProfile
  email_delivery?: Pick<InvoiceEmailDelivery, 'status' | 'sent_at'>
  allocations: {
    topup_id: number
    trade_no?: string
    paid_at: number
    amount_fen: number
    red_lettered_fen: number
  }[]
  actions: {
    id: number
    action: string
    created_at: number
    note?: string
    actor_kind: string
    amount_fen?: number
  }[]
}
