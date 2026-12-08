import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { ArrowLeft, Building2, ChevronRight, Search, X } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { SectionPageLayout } from '@/components/layout'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from '@/components/ui/dialog'
import {
  Empty,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'
import { Field, FieldLabel } from '@/components/ui/field'
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from '@/components/ui/input-group'
import { Tabs, TabsList, TabsTrigger, TabsContent } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import { formatQuota, formatTimestampToDate } from '@/lib/format'

import { ActivityRow, Pager, QueryState } from './list-controls'
import {
  usePlatformPage,
  usePlatformData,
  setPlatformStatus,
  type PlatformOrganization,
  type PlatformKey,
} from './platform-api'
import { KeyRow } from './platform-user'
import type {
  OrganizationMember,
  OrganizationWalletTransaction,
  OrganizationLogPage,
  OrganizationActivity,
} from './types'

export function PlatformOrganizations({
  organization,
}: {
  organization?: number
}) {
  const { t } = useTranslation()
  const [draft, setDraft] = useState('')
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const query = usePlatformPage<PlatformOrganization>(
    `?search=${encodeURIComponent(search)}`,
    page,
    !organization
  )
  function clearSearch() {
    setDraft('')
    setSearch('')
    setPage(1)
  }
  return (
    <SectionPageLayout>
      <SectionPageLayout.Title>
        {t('Organization directory')}
      </SectionPageLayout.Title>
      <SectionPageLayout.Content>
        {organization ? (
          <OrganizationDetail key={organization} id={organization} />
        ) : (
          <section className='bg-card overflow-hidden rounded-xl border'>
            <div className='flex flex-col gap-3 border-b p-4 sm:flex-row sm:items-center sm:justify-between'>
              <div className='flex items-center gap-2'>
                <Building2
                  aria-hidden
                  className='text-muted-foreground size-4'
                />
                <h3 className='text-sm font-semibold'>
                  {t(search ? 'Search results' : 'Organizations')}
                </h3>
                {query.isSuccess && (
                  <Badge variant='secondary'>
                    {query.data.total.toLocaleString()}
                  </Badge>
                )}
              </div>
              <form
                className='flex min-w-0 items-center gap-2 sm:w-96'
                onSubmit={(event) => {
                  event.preventDefault()
                  setSearch(draft.trim())
                  setPage(1)
                }}
              >
                <InputGroup>
                  <InputGroupAddon>
                    <Search aria-hidden />
                  </InputGroupAddon>
                  <InputGroupInput
                    aria-label={t('Organization, username or ID')}
                    placeholder={t('Organization, username or ID')}
                    value={draft}
                    onChange={(event) => setDraft(event.target.value)}
                  />
                  {(draft || search) && (
                    <InputGroupAddon align='inline-end'>
                      <InputGroupButton
                        size='icon-xs'
                        aria-label={t('Clear search')}
                        onClick={clearSearch}
                      >
                        <X />
                      </InputGroupButton>
                    </InputGroupAddon>
                  )}
                </InputGroup>
                <Button type='submit' variant='outline'>
                  {t('Search')}
                </Button>
              </form>
            </div>
            {(query.isPending || query.isError) && (
              <div className='p-6'>
                <QueryState query={query} />
              </div>
            )}
            {query.isSuccess &&
              (query.data.items.length ? (
                <ul className='divide-y'>
                  {query.data.items.map((org) => (
                    <DirectoryRow key={org.id} org={org} />
                  ))}
                </ul>
              ) : (
                <Empty className='min-h-52' role='status'>
                  <EmptyHeader>
                    <EmptyMedia variant='icon'>
                      {search ? <Search /> : <Building2 />}
                    </EmptyMedia>
                    <EmptyTitle>
                      {t(
                        search
                          ? 'No organizations match your search.'
                          : 'No organizations yet'
                      )}
                    </EmptyTitle>
                  </EmptyHeader>
                  {search && (
                    <Button variant='outline' size='sm' onClick={clearSearch}>
                      {t('Clear search')}
                    </Button>
                  )}
                </Empty>
              ))}
            {query.data && (page > 1 || query.data.total > 20) && (
              <div className='border-t p-3'>
                <Pager page={page} total={query.data.total} change={setPage} />
              </div>
            )}
          </section>
        )}
      </SectionPageLayout.Content>
    </SectionPageLayout>
  )
}

function StatusBadge({ suspended }: { suspended?: boolean }) {
  const { t } = useTranslation()
  return (
    <Badge variant={suspended ? 'destructive' : 'secondary'}>
      <span aria-hidden className='size-1.5 rounded-full bg-current' />
      {t(suspended ? 'Suspended' : 'Enabled')}
    </Badge>
  )
}

function DirectoryRow({ org }: { org: PlatformOrganization }) {
  const { t } = useTranslation()
  return (
    <li>
      <Link
        to='/admin-organizations'
        search={{ organization: org.id }}
        className='group hover:bg-muted/40 focus-visible:ring-ring grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-4 gap-y-3 px-4 py-4 outline-none focus-visible:ring-2 focus-visible:ring-inset md:grid-cols-[minmax(9rem,1.3fr)_minmax(7rem,1fr)_minmax(7rem,0.8fr)_auto_auto]'
      >
        <div className='flex min-w-0 items-center gap-3'>
          <span
            aria-hidden
            className='bg-muted text-muted-foreground grid size-9 shrink-0 place-items-center rounded-lg'
          >
            <Building2 className='size-4' />
          </span>
          <span className='grid min-w-0 gap-0.5'>
            <strong className='truncate text-sm'>{org.name}</strong>
            <span className='text-muted-foreground font-mono text-xs'>
              #{org.id}
            </span>
          </span>
        </div>
        <span className='grid min-w-0 gap-0.5 max-md:row-start-2'>
          <span className='text-muted-foreground text-xs'>{t('Owner')}</span>
          <span className='truncate text-sm'>
            {org.owner_name}{' '}
            <span className='text-muted-foreground'>#{org.owner_user_id}</span>
          </span>
        </span>
        <span className='grid gap-0.5 text-right tabular-nums max-md:row-start-2'>
          <span className='text-muted-foreground text-xs'>{t('Balance')}</span>
          <span className='text-sm font-medium'>
            {org.quota == null ? '—' : formatQuota(org.quota)}
          </span>
        </span>
        <span className='justify-self-end max-md:col-start-2 max-md:row-start-1'>
          <StatusBadge suspended={org.suspended} />
        </span>
        <ChevronRight
          className='text-muted-foreground size-4 max-md:hidden'
          aria-hidden
        />
      </Link>
    </li>
  )
}

function OrganizationDetail({ id }: { id: number }) {
  const { t } = useTranslation()
  const org = usePlatformData<PlatformOrganization>(`/${id}`)
  const [section, setSection] = useState('members')
  const [target, setTarget] = useState<boolean | null>(null)
  const [reason, setReason] = useState('')
  const client = useQueryClient()
  const mutation = useMutation({
    mutationFn: (suspended: boolean) =>
      setPlatformStatus(id, suspended, reason.trim()),
    onSuccess: async () => {
      setTarget(null)
      setReason('')
      toast.success(t('Saved'))
      await Promise.all([
        client.invalidateQueries({ queryKey: ['platform-organizations'] }),
        client.invalidateQueries({ queryKey: ['organizations'] }),
      ])
    },
  })
  const titles: Record<string, string> = {
    members: t('Members'),
    keys: t('Organization keys'),
    wallet: t('Wallet transactions'),
    logs: t('Usage logs'),
    activity: t('Activity'),
  }
  return (
    <div className='flex flex-col gap-4'>
      <Link
        className='text-muted-foreground hover:text-foreground inline-flex w-fit items-center gap-1 text-sm'
        to='/admin-organizations'
      >
        <ArrowLeft aria-hidden className='size-4' />
        {t('Back to list')}
      </Link>
      <QueryState query={org} />
      {org.data && (
        <>
          <section className='bg-card overflow-hidden rounded-xl border'>
            <div className='flex flex-wrap items-center justify-between gap-3 p-4'>
              <div className='grid gap-1'>
                <h2 className='flex flex-wrap items-center gap-2 text-lg font-semibold'>
                  <span className='break-all'>{org.data.name}</span>
                  <StatusBadge suspended={org.data.suspended} />
                </h2>
                <div className='text-muted-foreground flex flex-wrap items-center gap-x-3 text-xs'>
                  <span className='font-mono'>#{id}</span>
                  <span>
                    {t('Owner')} · {org.data.owner_name} #
                    {org.data.owner_user_id}
                  </span>
                </div>
              </div>
              <Button
                variant={org.data.suspended ? 'outline' : 'destructive'}
                onClick={() => {
                  mutation.reset()
                  setReason('')
                  setTarget(!org.data?.suspended)
                }}
              >
                {t(
                  org.data.suspended
                    ? 'Restore organization'
                    : 'Suspend organization'
                )}
              </Button>
            </div>
            <dl className='bg-muted/25 grid grid-cols-2 gap-4 border-t p-4 sm:grid-cols-4'>
              {[
                [
                  t('Balance'),
                  org.data.quota == null ? '—' : formatQuota(org.data.quota),
                ],
                [
                  t('Total Usage'),
                  org.data.used_quota == null
                    ? '—'
                    : formatQuota(org.data.used_quota),
                ],
                [
                  t('Requests'),
                  org.data.request_count?.toLocaleString() ?? '—',
                ],
                [
                  t('Created at'),
                  org.data.created_at
                    ? formatTimestampToDate(org.data.created_at)
                    : '—',
                ],
              ].map(([label, value]) => (
                <div key={label} className='grid content-start gap-1'>
                  <dt className='text-muted-foreground text-xs'>{label}</dt>
                  <dd className='text-sm font-semibold tabular-nums'>
                    {value}
                  </dd>
                </div>
              ))}
            </dl>
          </section>
          <Tabs
            className='bg-card rounded-xl border p-3 sm:p-4'
            value={section}
            onValueChange={setSection}
          >
            <TabsList className='h-auto max-w-full flex-wrap justify-start'>
              {Object.entries(titles).map(([value, label]) => (
                <TabsTrigger value={value} key={value}>
                  {label}
                </TabsTrigger>
              ))}
            </TabsList>
            <TabsContent value={section}>
              <OrganizationRecords key={section} section={section} id={id} />
            </TabsContent>
          </Tabs>
          <Dialog
            open={target !== null}
            onOpenChange={(v) => {
              if (!v && !mutation.isPending) setTarget(null)
            }}
          >
            <DialogContent>
              <DialogHeader>
                <DialogTitle>
                  {t(target ? 'Suspend organization' : 'Restore organization')}{' '}
                  · {org.data.name}
                </DialogTitle>
                <DialogDescription>
                  {t(
                    !target
                      ? 'Enabled organization keys can make requests again.'
                      : 'Organization keys will stop accepting new requests. Existing usage will still settle.'
                  )}
                </DialogDescription>
              </DialogHeader>
              <form
                className='grid gap-4'
                onSubmit={(e) => {
                  e.preventDefault()
                  if (target !== null && reason.trim()) mutation.mutate(target)
                }}
              >
                <Field>
                  <FieldLabel htmlFor='moderation-reason'>
                    {t('Reason')}
                  </FieldLabel>
                  <Textarea
                    id='moderation-reason'
                    required
                    maxLength={300}
                    value={reason}
                    onChange={(e) => setReason(e.target.value)}
                  />
                </Field>
                {mutation.isError && (
                  <p role='alert'>{mutation.error.message}</p>
                )}
                <DialogFooter>
                  <Button
                    type='button'
                    variant='outline'
                    disabled={mutation.isPending}
                    onClick={() => setTarget(null)}
                  >
                    {t('Cancel')}
                  </Button>
                  <Button
                    type='submit'
                    variant={target ? 'destructive' : 'default'}
                    disabled={!reason.trim() || mutation.isPending}
                  >
                    {t('Confirm')}
                  </Button>
                </DialogFooter>
              </form>
            </DialogContent>
          </Dialog>
        </>
      )}
    </div>
  )
}

function OrganizationRecords({ id, section }: { id: number; section: string }) {
  const { t } = useTranslation()
  const path = `/${id}/${section}`
  switch (section) {
    case 'keys':
      return (
        <Records<PlatformKey>
          path={path}
          render={(k) => <KeyRow key={k.id} item={k} />}
        />
      )
    case 'activity':
      return (
        <Records<OrganizationActivity>
          path={path}
          render={(a) => <ActivityRow key={a.id} row={a} />}
        />
      )
    case 'members':
      return (
        <Records<OrganizationMember>
          path={path}
          render={(m) => (
            <div key={m.user_id} className='flex justify-between border-b py-2'>
              <span>
                {m.username} #{m.user_id}
              </span>
              <Badge variant='secondary'>{t(m.role)}</Badge>
            </div>
          )}
        />
      )
    case 'wallet':
      return (
        <Records<OrganizationWalletTransaction>
          path={path}
          render={(w) => (
            <div
              key={w.id}
              className='flex flex-wrap justify-between gap-2 border-b py-2'
            >
              <span>
                {formatTimestampToDate(w.created_at)} ·{' '}
                {w.user_name || `#${w.user_id}`} ·{' '}
                {t(w.type === 'transfer_in' ? 'Transfer in' : 'Add funds')}
              </span>
              <span>
                {formatQuota(w.amount)} · {t('Balance')}{' '}
                {formatQuota(w.balance_after)}
              </span>
            </div>
          )}
        />
      )
    case 'logs':
      return (
        <Records<OrganizationLogPage['items'][number]>
          path={path}
          render={(l) => (
            <div
              key={l.id}
              className='flex flex-wrap justify-between gap-2 border-b py-2'
            >
              <span>
                {formatTimestampToDate(l.created_at)} · {l.username} ·{' '}
                {l.token_name}
              </span>
              <span>
                {l.model_name} · {formatQuota(l.quota)}
              </span>
            </div>
          )}
        />
      )
    default:
      return null
  }
}

function Records<T>({
  path,
  render,
}: {
  path: string
  render: (item: T) => React.ReactNode
}) {
  const [page, setPage] = useState(1)
  const query = usePlatformPage<T>(path, page)
  return (
    <div className='grid gap-2 text-sm'>
      <QueryState query={query} empty={query.data?.total === 0} />
      {query.data?.items.map(render)}
      <Pager page={page} total={query.data?.total ?? 0} change={setPage} />
    </div>
  )
}
