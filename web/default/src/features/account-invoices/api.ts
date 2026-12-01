import { isAxiosError } from 'axios'

import { api } from '@/lib/api'

import type {
  HistoricalInvoice,
  HistoricalPayment,
  InvoiceDetail,
  InvoiceEmailDelivery,
  InvoicePage,
  InvoiceRecord,
  InvoiceRedLetter,
  InvoiceSearch,
  InvoiceRefund,
  InvoiceStatus,
  InvoiceSummary,
  InvoiceUpdate,
} from './types'

export const personalInvoicePath = '/api/user/self/account-invoices'
export const adminInvoicePath = '/api/account-invoices/admin'
export const requestConfig = {
  skipOrganizationWorkspace: true,
  skipBusinessError: true,
  skipErrorHandler: true,
}

export const accountInvoiceQueryKey = ['account-invoices'] as const

export interface InvoiceResponse<T> {
  success: boolean
  data: T
  message?: string
  code?: string
}

export function invoiceData<T>(response: { data: InvoiceResponse<T> }) {
  if (!response.data.success) {
    throw new Error(response.data.code || response.data.message)
  }
  return response.data.data
}

export function invoiceErrorKey(error: unknown, fallback: string) {
  let code: string | undefined
  if (isAxiosError<InvoiceResponse<unknown>>(error)) {
    code = error.response?.data?.code || error.response?.data?.message
  } else if (error instanceof Error) {
    code = error.message
  }
  switch (code) {
    case 'invoice_insufficient':
    case 'insufficient_invoiceable_amount':
    case 'insufficient invoiceable amount':
      return 'The amount exceeds your current invoiceable balance.'
    case 'invoice_state_changed':
    case 'account invoice state has changed':
      return 'This application has changed. Refresh and try again.'
    case 'identity_required':
    case 'real_name_required':
      return 'Complete identity verification before applying for an invoice.'
    case 'email_required':
      return 'Bind an email address before applying for an invoice.'
    case 'invoice_refund_conflict':
    case 'refund affects the funds reserved by this application':
      return 'This refund affects funds already allocated to an invoice.'
    case 'invoice_payment_mismatch':
      return 'The paid amount does not match the original checkout amount.'
    case 'invoice_conflict':
    case 'account invoice reference conflicts with an existing record':
      return 'This reference is already in use.'
    case 'invoice_busy':
    case 'account invoice data is busy, retry with the same request key':
      return 'Another invoice operation is in progress. Try again shortly.'
    default:
      return fallback
  }
}

export async function getInvoiceSummary() {
  return invoiceData(
    await api.get<InvoiceResponse<InvoiceSummary>>(
      `${personalInvoicePath}/summary`,
      requestConfig
    )
  )
}

export async function listInvoices({
  page,
  pageSize,
  filters,
  status,
  admin = false,
}: {
  page: number
  pageSize: number
  filters?: InvoiceSearch
  status?: InvoiceStatus
  admin?: boolean
}) {
  return invoiceData(
    await api.get<InvoiceResponse<InvoicePage>>(
      admin ? adminInvoicePath : personalInvoicePath,
      {
        ...requestConfig,
        params: { p: page, page_size: pageSize, status, ...filters },
      }
    )
  )
}

export async function applyForInvoice(amountFen: number, requestKey: string) {
  return invoiceData(
    await api.post<InvoiceResponse<InvoiceRecord>>(
      personalInvoicePath,
      { amount_fen: amountFen, request_key: requestKey },
      requestConfig
    )
  )
}

export async function updatePersonalInvoice(id: number, change: InvoiceUpdate) {
  return invoiceData(
    await api.post<InvoiceResponse<InvoiceRecord>>(
      `${personalInvoicePath}/${id}/actions`,
      change,
      requestConfig
    )
  )
}

export async function getAdminInvoice(id: number) {
  return invoiceData(
    await api.get<InvoiceResponse<InvoiceDetail>>(
      `${adminInvoicePath}/${id}`,
      requestConfig
    )
  )
}

export async function retryInvoiceEmail(id: number, expectedAttempts: number) {
  return invoiceData(
    await api.post<InvoiceResponse<InvoiceEmailDelivery>>(
      `${adminInvoicePath}/${id}/email/retry`,
      { expected_attempts: expectedAttempts },
      requestConfig
    )
  )
}

export async function updateAdminInvoice(
  id: number,
  change: InvoiceUpdate,
  pdf?: File
) {
  let body: InvoiceUpdate | FormData = change
  if (pdf) {
    const form = new FormData()
    Object.entries(change).forEach(([key, value]) => {
      if (value !== undefined) form.append(key, String(value))
    })
    form.append('document', pdf)
    body = form
  }
  return invoiceData(
    await api.post<InvoiceResponse<InvoiceRecord>>(
      `${adminInvoicePath}/${id}/actions`,
      body,
      requestConfig
    )
  )
}

export async function verifyHistoricalInvoicePayment(
  userId: number,
  input: HistoricalPayment
) {
  return invoiceData(
    await api.post<InvoiceResponse<unknown>>(
      `${adminInvoicePath}/payments/verify`,
      { ...input, user_id: userId },
      requestConfig
    )
  )
}

export async function recordInvoiceRefund(
  userId: number,
  input: InvoiceRefund
) {
  return invoiceData(
    await api.post<InvoiceResponse<unknown>>(
      `${adminInvoicePath}/payments/refund`,
      { ...input, user_id: userId },
      requestConfig
    )
  )
}

export async function registerHistoricalInvoice(
  userId: number,
  input: HistoricalInvoice
) {
  return invoiceData(
    await api.post<InvoiceResponse<InvoiceRecord>>(
      `${adminInvoicePath}/historical`,
      { ...input, user_id: userId },
      requestConfig
    )
  )
}

export async function recordInvoiceRedLetter(
  id: number,
  input: InvoiceRedLetter
) {
  return invoiceData(
    await api.post<InvoiceResponse<InvoiceRecord>>(
      `${adminInvoicePath}/${id}/red-letter`,
      input,
      requestConfig
    )
  )
}

export async function downloadInvoice(invoiceId: number, admin = false) {
  const response = await api.get<Blob>(
    `${admin ? adminInvoicePath : personalInvoicePath}/${invoiceId}/document`,
    { ...requestConfig, responseType: 'blob' }
  )
  if (response.data.type !== 'application/pdf') {
    throw new Error('Invalid invoice document')
  }
  const url = URL.createObjectURL(response.data)
  const link = document.createElement('a')
  link.href = url
  link.download = `invoice-${invoiceId}.pdf`
  document.body.append(link)
  link.click()
  link.remove()
  window.setTimeout(() => URL.revokeObjectURL(url), 1000)
}
