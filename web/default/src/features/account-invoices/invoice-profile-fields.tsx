import { useTranslation } from 'react-i18next'

import type { InvoiceProfile } from './types'

export function InvoiceProfileFields({ profile }: { profile: InvoiceProfile }) {
  const { t } = useTranslation()
  return (
    <dl className='grid grid-cols-1 gap-3 text-sm sm:grid-cols-2'>
      <div>
        <dt className='text-muted-foreground'>{t('Invoice type')}</dt>
        <dd className='mt-0.5 font-medium'>
          {profile.type === 'enterprise'
            ? t('Business invoice')
            : t('Personal invoice')}
        </dd>
      </div>
      <div>
        <dt className='text-muted-foreground'>{t('Invoice title')}</dt>
        <dd className='mt-0.5 font-medium break-words'>{profile.name}</dd>
      </div>
      {profile.tax_number && (
        <div className='sm:col-span-2'>
          <dt className='text-muted-foreground'>
            {t('Tax identification number')}
          </dt>
          <dd className='mt-0.5 font-medium break-all'>{profile.tax_number}</dd>
        </div>
      )}
    </dl>
  )
}
