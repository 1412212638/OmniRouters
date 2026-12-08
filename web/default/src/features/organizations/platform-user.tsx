import { Link } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Badge } from '@/components/ui/badge'
import { API_KEY_STATUSES } from '@/features/keys/constants'
import { formatTimestampToDate } from '@/lib/format'

import { Pager, QueryState } from './list-controls'
import {
  usePlatformPage,
  useRootAccess,
  type PlatformKey,
  type PlatformOrganization,
} from './platform-api'

export function OrgLink(props: { id: number; name?: string }) {
  return (
    <Link
      className='text-primary hover:underline'
      to='/admin-organizations'
      search={{ organization: props.id }}
    >
      {props.name || `#${props.id}`}
    </Link>
  )
}
export function UserMemberships({ id }: { id: number }) {
  const root = useRootAccess()
  const [page, setPage] = useState(1)
  const q = usePlatformPage<PlatformOrganization>(`?user_id=${id}`, page)
  const { t } = useTranslation()
  if (!root) return null
  return (
    <section className='grid gap-2'>
      <h3 className='text-sm font-medium'>{t('Organizations')}</h3>
      <QueryState query={q} empty={q.data?.total === 0} />
      {q.data?.items.map((org) => (
        <div className='flex justify-between gap-2' key={org.id}>
          <OrgLink id={org.id} name={org.name} />
          <Badge variant='secondary'>{t(org.member_role || 'member')}</Badge>
        </div>
      ))}
      <Pager page={page} total={q.data?.total ?? 0} change={setPage} />
    </section>
  )
}
export function KeyRow({ item }: { item: PlatformKey }) {
  const { t } = useTranslation()
  return (
    <div className='grid gap-1 border-b py-2 text-sm'>
      <div className='flex justify-between gap-2'>
        <strong>
          {item.name} <span className='text-muted-foreground'>#{item.id}</span>
        </strong>
        <span>
          {item.suspended && (
            <Badge variant='destructive'>{t('Organization suspended')}</Badge>
          )}{' '}
          <Badge variant='outline'>
            {t(API_KEY_STATUSES[item.status]?.label ?? 'Unknown')}
          </Badge>
        </span>
      </div>
      <div>
        <OrgLink id={item.organization_id} name={item.organization_name} /> ·{' '}
        {item.creator_name || `#${item.user_id}`}
      </div>
      <span className='text-muted-foreground'>
        {t('Last used')} ·{' '}
        {item.accessed_time > 0
          ? formatTimestampToDate(item.accessed_time)
          : t('Never used')}
      </span>
    </div>
  )
}
