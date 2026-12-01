export type BillingExportStatus = 'pending' | 'running' | 'succeeded' | 'failed'

export type BillingExportLanguage = 'zh' | 'en'

export type BillingExportLevel = 'zip' | 'l0' | 'l1' | 'l2' | 'l3'

export type BillingScope =
  | { userId: number; organizationId?: never }
  | { organizationId: number; userId?: never }

export type BillingPeriod = { startMonth: string; endMonth: string }

export type BillingSnapshot = { as_of: number; snapshot: string }

export type BillingExportFilters = BillingPeriod &
  BillingSnapshot & {
    scope: BillingScope
    language: BillingExportLanguage
  }

export type BillingExport = {
  task_id: string
  user_id?: number
  organization_id?: number
  start_month: string
  end_month: string
  language?: BillingExportLanguage
  created_at: number
  expires_at: number
  status: BillingExportStatus
  expired: boolean
  error?: string
}

export type BillingPage<T> = {
  page: number
  page_size: number
  total: number
  items: T[]
}

export type BillingResponse<T> = {
  success: boolean
  message?: string
  data: T
}

export type StatementTotal = {
  unit: string
  payments: string
  payment_refunds: string
  funding: string
  adjustments: string
  wallet_purchases: string
  charges: string
  refunds: string
  net_usage: string
  requests: number
  unconfirmed_usage: number
  unverified_payments: number
  unverified_purchases: number
}

export type StatementAmount = {
  unit: string
  amount: string | null
  posted_at: number
}

export type StatementOrder = {
  reference: string
  posted_at: number
  user_id: number
  kind: string
  source: string
  paid?: StatementAmount
  payment_refund?: StatementAmount
  funding?: StatementAmount
  adjustment?: StatementAmount
  wallet_purchase?: StatementAmount
}

export type StatementUsage = {
  model: string
  day: string
  unit: string
  charges: string
  refunds: string
  net_usage: string
  requests: number
  unconfirmed_usage: number
}

export type BillingOverview = BillingSnapshot & {
  start_month: string
  end_month: string
  display_unit: string
  currency_symbol: string
  exchange_rate: string
  totals: StatementTotal[]
  orders: StatementOrder[]
  models: StatementUsage[]
  days: StatementUsage[]
  order_total: number
  model_total: number
  day_total: number
}

export type BillingDetailTab = 'orders' | 'models' | 'days'
