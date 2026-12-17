import { api } from '@/lib/api'

export type Statement = {
  amount: string | null
  refund: string
  status: 'pending' | 'matched' | 'difference'
  note: string
  revision: number
}
export type Summary = {
  label: string
  partial: boolean
  covered_sales: string
  sales: string
  cost: string | null
  profit: string | null
  margin: string | null
  missing: number
  pending: number
  historical: number
  statement?: Statement
  actual: string | null
  actual_profit: string | null
  actual_margin: string | null
  difference: string | null
  difference_rate: string | null
}
export type Report = {
  total: Summary
  rows: Summary[]
  currency: string
  through: number
}

export async function financeReport(
  id: number,
  month: string,
  dimension: string
) {
  const { data } = await api.get<{
    success: boolean
    message: string
    data: Report
  }>(`/api/channel/${id}/finance`, { params: { month, dimension } })
  if (!data.success) throw new Error(data.message)
  return data.data
}

type FinanceIssue = {
  id: string
  channel_id: number
  model: string
  day: string
  customer: string
  group: string
  task_id?: string
  request_id?: string
  reason: string
  count: number
}

export async function financeIssues(
  id: number,
  month: string,
  dimension: string,
  label: string | undefined,
  offset: number
) {
  const { data } = await api.get<{
    success: boolean
    message: string
    data: { rows: FinanceIssue[]; more: boolean }
  }>(`/api/channel/${id}/finance`, {
    params: { month, dimension, label, issues: 1, offset },
  })
  if (!data.success) throw new Error(data.message)
  return data.data
}

export async function saveStatement(
  id: number,
  month: string,
  bill: Statement
) {
  const { data } = await api.put<{ success: boolean; message: string }>(
    `/api/channel/${id}/statement`,
    bill,
    { params: { month } }
  )
  if (!data.success) throw new Error(data.message)
}

export function exportReport(
  filename: string,
  rows: (string | number | null | undefined)[][]
) {
  const csv = rows
    .map((row) =>
      row
        .map((value) => {
          let cell = String(value ?? '')
          if (/^\s*[=+@-]/.test(cell) && !/^-[0-9]+(\.[0-9]+)?$/.test(cell)) {
            cell = `'${cell}`
          }
          return `"${cell.replaceAll('"', '""')}"`
        })
        .join(',')
    )
    .join('\r\n')
  const url = URL.createObjectURL(
    new Blob(['\ufeff', csv], { type: 'text/csv;charset=utf-8' })
  )
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
