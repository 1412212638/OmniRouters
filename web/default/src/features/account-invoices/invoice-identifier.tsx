import { useTranslation } from 'react-i18next'

import { CopyButton } from '@/components/copy-button'

export function InvoiceIdentifier({
  value,
  label,
}: {
  value: string
  label: string
}) {
  const { t } = useTranslation()
  const copy = t('Copy {{label}}', { label })
  return (
    <span className='inline-flex max-w-full min-w-0 items-center gap-1'>
      <span className='min-w-0 font-mono text-xs break-all'>{value}</span>
      <CopyButton
        value={value}
        tooltip={copy}
        className='size-6'
        iconClassName='size-3'
      />
    </span>
  )
}
