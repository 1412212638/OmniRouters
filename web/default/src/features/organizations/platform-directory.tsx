import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Main } from '@/components/layout'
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
import { Field, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import {
  Table,
  TableHeader,
  TableHead,
  TableBody,
  TableCell,
  TableRow,
} from '@/components/ui/table'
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
import { OrgLink, KeyRow } from './platform-user'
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
  return (
    <Main className='flex flex-col gap-5'>
      <h1 className='text-2xl font-semibold'>{t('Organization directory')}</h1>
      {organization ? (
        <OrganizationDetail key={organization} id={organization} />
      ) : (
        <>
          <form
            className='flex gap-2'
            onSubmit={(e) => {
              e.preventDefault()
              setSearch(draft.trim())
              setPage(1)
            }}
          >
            <Input
              className='max-w-sm'
              aria-label={t('Organization, username or ID')}
              placeholder={t('Organization, username or ID')}
              value={draft}
              onChange={(e) => setDraft(e.target.value)}
            />
            <Button type='submit' variant='outline'>
              {t('Search')}
            </Button>
          </form>
          <QueryState query={query} empty={query.data?.total === 0} />
          {!!query.data?.items.length && (
            <Table>
              <TableHeader>
                <TableRow>
                  {[
                    t('Organization'),
                    t('Owner'),
                    t('Balance'),
                    t('Status'),
                  ].map((s) => (
                    <TableHead key={s}>{s}</TableHead>
                  ))}
                </TableRow>
              </TableHeader>
              <TableBody>
                {query.data.items.map((org) => (
                  <TableRow key={org.id}>
                    <TableCell>
                      <OrgLink id={org.id} name={org.name} />{' '}
                      <small>#{org.id}</small>
                    </TableCell>
                    <TableCell>
                      {org.owner_name} #{org.owner_user_id}
                    </TableCell>
                    <TableCell>{formatQuota(org.quota ?? 0)}</TableCell>
                    <TableCell>
                      <Badge
                        variant={org.suspended ? 'destructive' : 'secondary'}
                      >
                        {t(org.suspended ? 'Suspended' : 'Active')}
                      </Badge>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
          <Pager page={page} total={query.data?.total ?? 0} change={setPage} />
        </>
      )}
    </Main>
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
    <>
      <Link className='text-primary text-sm' to='/admin-organizations'>
        {t('Back to list')}
      </Link>
      <QueryState query={org} />
      {org.data && (
        <>
          <div className='flex flex-wrap items-center justify-between gap-4'>
            <div className='grid gap-1'>
              <h2 className='text-xl font-semibold'>
                {org.data.name}{' '}
                <Badge
                  variant={org.data.suspended ? 'destructive' : 'secondary'}
                >
                  {t(org.data.suspended ? 'Suspended' : 'Active')}
                </Badge>
              </h2>
              <div className='text-muted-foreground text-sm'>
                #{id} · {t('Owner')} {org.data.owner_name} #
                {org.data.owner_user_id} · {t('Balance')}{' '}
                {formatQuota(org.data.quota ?? 0)}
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
          <Tabs value={section} onValueChange={setSection}>
            <TabsList className='h-auto flex-wrap'>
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
    </>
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
