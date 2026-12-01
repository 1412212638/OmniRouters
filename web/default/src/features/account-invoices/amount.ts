import { toIntlLocale } from '@/i18n/languages'

const fenPerYuan = 100

export function formatInvoiceAmount(amountFen: number, language: string) {
  return new Intl.NumberFormat(toIntlLocale(language), {
    style: 'currency',
    currency: 'CNY',
    currencyDisplay: 'symbol',
  }).format(amountFen / fenPerYuan)
}

export function invoiceAmountInput(amountFen: number) {
  return (amountFen / fenPerYuan).toFixed(2)
}

export function parseInvoiceAmount(input: string): number | undefined {
  const amount = /^(\d+)(?:[.,](\d{1,2}))?$/.exec(input.trim())
  if (!amount) return undefined
  const fen =
    Number(amount[1]) * fenPerYuan + Number((amount[2] ?? '').padEnd(2, '0'))
  return Number.isSafeInteger(fen) && fen > 0 ? fen : undefined
}

export function parsePositiveId(input: string): number | undefined {
  if (!/^\d+$/.test(input.trim())) return undefined
  const id = Number(input)
  return Number.isSafeInteger(id) && id > 0 ? id : undefined
}
