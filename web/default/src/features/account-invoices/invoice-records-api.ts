import { api } from '@/lib/api'

import {
  adminInvoicePath,
  invoiceData,
  personalInvoicePath,
  requestConfig,
  type InvoiceResponse,
} from './api'
import type {
  InvoiceFundingDetail,
  InvoiceFundingFilter,
  InvoiceFundingRow,
  PersonalInvoiceDetailsData,
} from './invoice-records-types'

export async function getPersonalInvoiceDetail(id: number) {
  return invoiceData(
    await api.get<InvoiceResponse<PersonalInvoiceDetailsData>>(
      `${personalInvoicePath}/${id}`,
      requestConfig
    )
  )
}

function fundingPath(admin: boolean) {
  return `${admin ? adminInvoicePath : personalInvoicePath}/funding`
}

export async function listInvoiceFunding(
  admin: boolean,
  filter: InvoiceFundingFilter,
  page: number,
  pageSize: number
) {
  return invoiceData(
    await api.get<
      InvoiceResponse<{ items: InvoiceFundingRow[]; total: number }>
    >(fundingPath(admin), {
      ...requestConfig,
      params: { ...filter, p: page, page_size: pageSize },
    })
  )
}

export async function getInvoiceFundingDetail(admin: boolean, topupId: number) {
  return invoiceData(
    await api.get<InvoiceResponse<InvoiceFundingDetail>>(
      `${fundingPath(admin)}/${topupId}`,
      requestConfig
    )
  )
}

export async function exportInvoiceFunding(
  admin: boolean,
  filter: InvoiceFundingFilter
) {
  const response = await api.get<Blob>(`${fundingPath(admin)}/export`, {
    ...requestConfig,
    params: filter,
    responseType: 'blob',
  })
  if (!response.data.type.startsWith('text/csv')) {
    throw new Error('Invalid invoice funding export')
  }
  const url = URL.createObjectURL(response.data)
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = 'invoice-funding.csv'
  document.body.append(anchor)
  anchor.click()
  anchor.remove()
  window.setTimeout(() => URL.revokeObjectURL(url), 1000)
}
