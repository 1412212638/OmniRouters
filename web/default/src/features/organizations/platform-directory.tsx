import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import {
  Activity,
  ArrowLeft,
  Ban,
  Building2,
  CalendarDays,
  ChartNoAxesColumn,
  ChevronRight,
  CircleCheck,
  Coins,
  History,
  KeyRound,
  ReceiptText,
  Search,
  ShieldCheck,
  UserRound,
  UsersRound,
  Wallet,
  X,
  type LucideIcon,
} from 'lucide-react'
import { useState, type ReactNode } from 'react'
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
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Tabs, TabsList, TabsTrigger, TabsContent } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import { API_KEY_STATUSES } from '@/features/keys/constants'
import { formatQuota, formatTimestampToDate } from '@/lib/format'

import { ActivityRow, Pager, QueryState } from './list-controls'
import {
  usePlatformPage,
  usePlatformData,
  setPlatformStatus,
  type PlatformOrganization,
  type PlatformKey,
} from './platform-api'
import { RoutingSettings } from './routing-settings'
import type {
  OrganizationMember,
  OrganizationWalletTransaction,
  OrganizationLogPage,
  OrganizationActivity,
} from './types'

const sections = {
  members: { label: 'Members', icon: UsersRound },
  keys: { label: 'Organization keys', icon: KeyRound },
  wallet: { label: 'Wallet transactions', icon: ReceiptText },
  logs: { label: 'Usage logs', icon: Activity },
  activity: { label: 'Activity', icon: History },
} as const
type Section = keyof typeof sections
type PlatformMember = Pick<
  OrganizationMember,
  'username' | 'user_id' | 'role' | 'monthly_quota_limit'
> & { created_at: number }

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
                <>
                  <div
                    aria-hidden
                    className='bg-muted/45 text-muted-foreground hidden items-center gap-4 border-b px-4 py-2.5 text-xs font-medium md:grid md:grid-cols-[minmax(9rem,1.3fr)_minmax(7rem,1fr)_minmax(7rem,0.8fr)_6rem_1rem]'
                  >
                    <span>{t('Organization')}</span>
                    <span>{t('Owner')}</span>
                    <span className='text-right'>{t('Balance')}</span>
                    <span className='text-right'>{t('Status')}</span>
                  </div>
                  <ul className='divide-y'>
                    {query.data.items.map((org) => (
                      <DirectoryRow key={org.id} org={org} />
                    ))}
                  </ul>
                </>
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
    <Badge
      variant={suspended ? 'destructive' : 'outline'}
      className={
        suspended
          ? undefined
          : 'border-emerald-600/20 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
      }
    >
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
        className='group hover:bg-muted/40 focus-visible:ring-ring grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-4 gap-y-3 px-4 py-4 outline-none focus-visible:ring-2 focus-visible:ring-inset md:grid-cols-[minmax(9rem,1.3fr)_minmax(7rem,1fr)_minmax(7rem,0.8fr)_6rem_1rem]'
      >
        <div className='flex min-w-0 items-center gap-3'>
          <span
            aria-hidden
            className='grid size-10 shrink-0 place-items-center rounded-xl bg-teal-500/10 text-teal-700 dark:text-teal-300'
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
          <span className='text-muted-foreground text-xs md:sr-only'>
            {t('Owner')}
          </span>
          <span className='truncate text-sm'>
            {org.owner_name}{' '}
            <span className='text-muted-foreground'>#{org.owner_user_id}</span>
          </span>
        </span>
        <span className='grid gap-0.5 text-right tabular-nums max-md:row-start-2'>
          <span className='text-muted-foreground text-xs md:sr-only'>
            {t('Balance')}
          </span>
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
  const [section, setSection] = useState<Section>('members')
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
          <section className='bg-card overflow-hidden rounded-2xl border shadow-sm'>
            <div className='flex flex-wrap items-center justify-between gap-4 border-b bg-linear-to-r from-teal-500/10 via-teal-500/3 to-transparent p-4 sm:p-6'>
              <div className='flex min-w-0 flex-1 basis-72 items-center gap-4'>
                <div className='grid size-12 shrink-0 place-items-center rounded-2xl bg-teal-800 text-teal-50 shadow-sm sm:size-14 dark:bg-teal-300 dark:text-teal-950'>
                  <Building2 className='size-6 sm:size-7' aria-hidden />
                </div>
                <div className='min-w-0'>
                  <div className='flex flex-wrap items-center gap-x-3 gap-y-1'>
                    <h2 className='text-xl font-semibold tracking-tight wrap-anywhere sm:text-2xl'>
                      {org.data.name}
                    </h2>
                    <StatusBadge suspended={org.data.suspended} />
                  </div>
                  <div className='text-muted-foreground mt-2 flex flex-wrap items-center gap-x-4 gap-y-1.5 text-xs'>
                    <span className='font-mono'>ID #{id}</span>
                    <span>
                      {t('Default routing group')} · {org.data.group}
                    </span>
                    <span className='inline-flex min-w-0 items-center gap-1.5 wrap-anywhere'>
                      <UserRound className='size-3.5 shrink-0' aria-hidden />
                      {t('Owner')} · {org.data.owner_name} #
                      {org.data.owner_user_id}
                    </span>
                    <span className='inline-flex items-center gap-1.5'>
                      <CalendarDays className='size-3.5' aria-hidden />
                      {t('Created at')} ·{' '}
                      {formatTimestampToDate(org.data.created_at)}
                    </span>
                  </div>
                </div>
              </div>
              <div className='flex flex-wrap gap-2'>
                <RoutingSettings org={org.data} />
                <Button
                  variant='outline'
                  size='sm'
                  className={
                    org.data.suspended
                      ? undefined
                      : 'text-destructive hover:text-destructive'
                  }
                  onClick={() => {
                    mutation.reset()
                    setReason('')
                    setTarget(!org.data?.suspended)
                  }}
                >
                  {org.data.suspended ? (
                    <CircleCheck aria-hidden />
                  ) : (
                    <Ban aria-hidden />
                  )}
                  {t(
                    org.data.suspended
                      ? 'Restore organization'
                      : 'Suspend organization'
                  )}
                </Button>
              </div>
            </div>
            <dl className='grid divide-y sm:grid-cols-3 sm:divide-x sm:divide-y-0'>
              <Metric
                icon={Wallet}
                label={t('Balance')}
                value={
                  org.data.quota == null ? '—' : formatQuota(org.data.quota)
                }
              />
              <Metric
                icon={Coins}
                label={t('Total Usage')}
                value={
                  org.data.used_quota == null
                    ? '—'
                    : formatQuota(org.data.used_quota)
                }
              />
              <Metric
                icon={ChartNoAxesColumn}
                label={t('Requests')}
                value={org.data.request_count?.toLocaleString() ?? '—'}
              />
            </dl>
          </section>
          <Tabs
            className='bg-card min-w-0 gap-0 overflow-hidden rounded-2xl border shadow-sm'
            value={section}
            onValueChange={(value) => {
              if (value in sections) setSection(value as Section)
            }}
          >
            <div className='overflow-x-auto border-b'>
              <TabsList
                variant='line'
                className='w-max min-w-full justify-start gap-0 px-2 py-0 group-data-horizontal/tabs:h-12 sm:px-4'
              >
                {Object.entries(sections).map(
                  ([value, { label, icon: Icon }]) => (
                    <TabsTrigger
                      value={value}
                      key={value}
                      className='flex-none gap-2 px-3 after:bg-teal-600 group-data-horizontal/tabs:after:bottom-0 data-active:text-teal-800 sm:px-4 dark:data-active:text-teal-300'
                    >
                      <Icon aria-hidden />
                      {t(label)}
                    </TabsTrigger>
                  )
                )}
              </TabsList>
            </div>
            <TabsContent value={section} className='min-w-0'>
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

function Metric({
  icon: Icon,
  label,
  value,
}: {
  icon: LucideIcon
  label: string
  value: string
}) {
  return (
    <div className='flex min-w-0 items-center justify-between gap-3 px-5 py-3 sm:block sm:p-5 lg:px-6'>
      <dt className='text-muted-foreground flex items-center gap-2 text-sm'>
        <Icon className='size-4' aria-hidden />
        {label}
      </dt>
      <dd className='text-lg font-semibold tracking-tight tabular-nums sm:mt-2 sm:text-2xl'>
        {value}
      </dd>
    </div>
  )
}

function Identity({
  name,
  id,
  icon: Icon,
}: {
  name: string
  id: number
  icon: LucideIcon
}) {
  return (
    <div className='flex items-center gap-3'>
      <span className='bg-muted text-muted-foreground grid size-9 shrink-0 place-items-center rounded-lg'>
        <Icon className='size-4' aria-hidden />
      </span>
      <div className='min-w-0'>
        <div className='font-medium wrap-anywhere'>{name || '—'}</div>
        <div className='text-muted-foreground font-mono text-xs!'>#{id}</div>
      </div>
    </div>
  )
}

function OrganizationRecords({
  id,
  section,
}: {
  id: number
  section: Section
}) {
  const { t } = useTranslation()
  const path = `/${id}/${section}`
  const heading = sections[section]
  switch (section) {
    case 'members':
      return (
        <Records<PlatformMember>
          path={path}
          heading={heading}
          columns={['Member', 'Role', 'Monthly limit', 'Joined']}
          render={(m) => (
            <TableRow
              key={m.user_id}
              className='max-sm:grid max-sm:grid-cols-[minmax(0,1fr)_auto] max-sm:px-4 max-sm:py-3 max-sm:[&_td]:p-0'
            >
              <TableCell>
                <Identity name={m.username} id={m.user_id} icon={UserRound} />
              </TableCell>
              <TableCell className='max-sm:self-center max-sm:justify-self-end'>
                <Badge variant={m.role === 'owner' ? 'secondary' : 'outline'}>
                  {m.role === 'owner' && <ShieldCheck aria-hidden />}
                  {t(m.role)}
                </Badge>
              </TableCell>
              <TableCell className='max-sm:col-span-2 max-sm:mt-3'>
                <span className='text-muted-foreground me-2 sm:hidden'>
                  {t('Monthly limit')}
                </span>
                {m.monthly_quota_limit === 0
                  ? t('Unlimited')
                  : formatQuota(m.monthly_quota_limit)}
              </TableCell>
              <TableCell className='text-muted-foreground max-sm:col-span-2 max-sm:mt-1'>
                <span className='me-2 sm:hidden'>{t('Joined')}</span>
                {formatTimestampToDate(m.created_at)}
              </TableCell>
            </TableRow>
          )}
        />
      )
    case 'keys':
      return (
        <Records<PlatformKey>
          path={path}
          heading={heading}
          columns={['Key name', 'Group', 'Status', 'Created by', 'Last used']}
          render={(k) => (
            <TableRow key={k.id}>
              <TableCell>
                <Identity name={k.name} id={k.id} icon={KeyRound} />
              </TableCell>
              <TableCell>{k.group || '—'}</TableCell>
              <TableCell>
                <div className='flex flex-wrap gap-1'>
                  {k.suspended && (
                    <Badge variant='destructive'>
                      {t('Organization suspended')}
                    </Badge>
                  )}
                  <Badge variant='outline'>
                    {t(API_KEY_STATUSES[k.status]?.label ?? 'Unknown')}
                  </Badge>
                </div>
              </TableCell>
              <TableCell>{k.creator_name || `#${k.user_id}`}</TableCell>
              <TableCell className='text-muted-foreground'>
                {k.accessed_time > 0
                  ? formatTimestampToDate(k.accessed_time)
                  : t('Never used')}
              </TableCell>
            </TableRow>
          )}
        />
      )
    case 'wallet':
      return (
        <Records<OrganizationWalletTransaction>
          path={path}
          heading={heading}
          columns={['Type', 'Username', 'Amount', 'Balance', 'Time']}
          render={(w) => (
            <TableRow key={w.id}>
              <TableCell>
                <Identity
                  name={t(
                    w.type === 'transfer_in' ? 'Transfer in' : 'Add funds'
                  )}
                  id={w.id}
                  icon={ReceiptText}
                />
              </TableCell>
              <TableCell>{w.user_name || `#${w.user_id}`}</TableCell>
              <TableCell className='font-medium'>
                {formatQuota(w.amount)}
              </TableCell>
              <TableCell>{formatQuota(w.balance_after)}</TableCell>
              <TableCell className='text-muted-foreground'>
                {formatTimestampToDate(w.created_at)}
              </TableCell>
            </TableRow>
          )}
        />
      )
    case 'logs':
      return (
        <Records<OrganizationLogPage['items'][number]>
          path={path}
          heading={heading}
          columns={['Model', 'Username', 'Key name', 'Cost', 'Time']}
          render={(l) => (
            <TableRow key={l.id}>
              <TableCell className='font-medium'>
                {l.model_name || '—'}
              </TableCell>
              <TableCell>{l.username || '—'}</TableCell>
              <TableCell>{l.token_name || '—'}</TableCell>
              <TableCell>{formatQuota(l.quota)}</TableCell>
              <TableCell className='text-muted-foreground'>
                {formatTimestampToDate(l.created_at)}
              </TableCell>
            </TableRow>
          )}
        />
      )
    case 'activity':
      return (
        <Records<OrganizationActivity>
          path={path}
          heading={heading}
          render={(a) => <ActivityRow key={a.id} row={a} />}
        />
      )
  }
}

function Records<T>({
  path,
  heading: { label, icon: Icon },
  columns,
  render,
}: {
  path: string
  heading: { label: string; icon: LucideIcon }
  columns?: string[]
  render: (item: T) => ReactNode
}) {
  const { t } = useTranslation()
  const [page, setPage] = useState(1)
  const query = usePlatformPage<T>(path, page)
  return (
    <section className='min-w-0 text-sm'>
      <div className='flex items-center gap-2.5 px-4 py-4 sm:px-6'>
        <h3 className='font-semibold'>{t(label)}</h3>
        {query.isSuccess && (
          <Badge variant='secondary' className='tabular-nums'>
            {query.data.total.toLocaleString()}
          </Badge>
        )}
      </div>
      {(query.isError || query.isPending) && (
        <div className='px-4 pb-5 sm:px-6'>
          <QueryState query={query} />
        </div>
      )}
      {query.isSuccess && query.data.items.length === 0 && (
        <Empty className='min-h-32 rounded-none border-t' role='status'>
          <EmptyHeader>
            <EmptyMedia variant='icon'>
              <Icon />
            </EmptyMedia>
            <EmptyTitle className='text-muted-foreground text-sm'>
              {t('No records found')}
            </EmptyTitle>
          </EmptyHeader>
        </Empty>
      )}
      {query.isSuccess &&
        query.data.items.length > 0 &&
        (columns ? (
          <Table
            aria-label={t(label)}
            className={`[&_td]:px-4 [&_td]:py-3 [&_td]:wrap-anywhere [&_td]:whitespace-normal sm:[&_td:first-child]:pl-6 [&_th]:px-4 sm:[&_th:first-child]:pl-6 ${label === sections.members.label ? 'max-sm:block max-sm:border-t max-sm:[&_tbody]:block max-sm:[&_thead]:sr-only' : 'min-w-[34rem]'}`}
          >
            <TableHeader className='bg-muted/45 border-t'>
              <TableRow>
                {columns.map((c) => (
                  <TableHead
                    key={c}
                    scope='col'
                    className='text-muted-foreground text-xs!'
                  >
                    {t(c)}
                  </TableHead>
                ))}
              </TableRow>
            </TableHeader>
            <TableBody>{query.data.items.map(render)}</TableBody>
          </Table>
        ) : (
          <div className='divide-y border-t px-4 sm:px-6'>
            {query.data.items.map(render)}
          </div>
        ))}
      {(page > 1 || (query.data?.total ?? 0) > 20) && (
        <div className='border-t px-4 py-3'>
          <Pager page={page} total={query.data?.total ?? 0} change={setPage} />
        </div>
      )}
    </section>
  )
}
