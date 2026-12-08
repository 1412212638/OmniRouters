import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import {
  Activity,
  Building2,
  ChartNoAxesCombined,
  History,
  LayoutDashboard,
  Layers3,
  ListFilter,
  ReceiptText,
  Wallet,
  CalendarDays,
  Copy,
  KeyRound,
  MailPlus,
  Plus,
  Search,
  Users,
} from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Main } from '@/components/layout'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  getCurrencyDisplay,
  getCurrencyLabel,
  formatQuotaWithCurrency,
} from '@/lib/currency'
import {
  formatQuota,
  formatTimestampToDate,
  parseQuotaFromDollars,
  quotaUnitsToDollars,
} from '@/lib/format'
import { useAuthStore } from '@/stores/auth-store'

import {
  type OrganizationFilters,
  apiFilters,
  acceptOrganizationInvitation,
  createOrganization,
  createOrganizationToken,
  getMyOrganizationInvitations,
  getOrganization,
  getOrganizationInvitations,
  getOrganizationMembers,
  getOrganizationTokens,
  getOrganizationUsage,
  inviteOrganizationMember,
  getOrganizations,
  getOrganizationWalletTransactions,
  transferToOrganization,
  updateOrganizationMember,
  removeOrganizationMember,
  revokeOrganizationInvitation,
  revealOrganizationToken,
  updateOrganizationToken,
  deleteOrganizationToken,
  getOrganizationLogs,
  getOrganizationActivity,
  leaveOrganization,
  transferOrganizationOwnership,
} from './api'

import './workspace.css'
import { ActivityRow, ListFilters, Pager, QueryState } from './list-controls'
import {
  OrganizationPricing,
  OrganizationGroupField,
} from './organization-pricing'
import type { OrganizationMember } from './types'
import { useActiveOrganizationId, useWorkspaceStore } from './workspace-store'

function useBalanceUnit() {
  const { t } = useTranslation()
  return getCurrencyDisplay().meta.kind === 'tokens'
    ? t('Tokens')
    : getCurrencyLabel()
}

export function Organizations(props: { manageCurrent?: boolean }) {
  const userId = useAuthStore((state) => state.auth.user?.id)
  const activeId = useActiveOrganizationId()
  const selectOrganization = useWorkspaceStore(
    (state) => state.selectOrganization
  )
  const selectorEntry = useRef(false)
  useEffect(() => {
    if (props.manageCurrent) return
    if (selectorEntry.current) return
    selectorEntry.current = true
    if (userId && activeId !== null) selectOrganization(userId, null)
  }, [activeId, props.manageCurrent, selectOrganization, userId])
  return <OrganizationWorkspacePage key={`${userId}-${activeId}`} />
}
function OrganizationWorkspacePage() {
  const { t } = useTranslation()
  const unit = useBalanceUnit()
  const username = useAuthStore((state) => state.auth.user?.username)
  const [tab, setTab] = useState('overview')
  const [inviteRole, setInviteRole] = useState<'admin' | 'member'>('member')
  const [memberSearch, setMemberSearch] = useState('')
  const [sortUsage, setSortUsage] = useState(false)
  const [keyPage, setKeyPage] = useState(1)
  const [walletPage, setWalletPage] = useState(1)
  const [activityPage, setActivityPage] = useState(1)
  const [keyFilters, setKeyFilters] = useState<OrganizationFilters>({})
  const [walletFilters, setWalletFilters] = useState<OrganizationFilters>({})
  const [logFilters, setLogFilters] = useState<OrganizationFilters>({})
  const [renaming, setRenaming] = useState<{
    id: number
    name: string
    group: string
  } | null>(null)
  const [transferring, setTransferring] = useState(false)
  const transferLock = useRef(false)
  const requestKey = useRef('')

  const queryClient = useQueryClient()
  const userId = useAuthStore((state) => state.auth.user?.id)
  const activeId = useActiveOrganizationId()
  const selectOrganization = useWorkspaceStore(
    (state) => state.selectOrganization
  )

  const [organizationName, setOrganizationName] = useState('')
  const [organizationSearch, setOrganizationSearch] = useState('')
  const [createDialogOpen, setCreateDialogOpen] = useState(false)
  const [inviteEmail, setInviteEmail] = useState('')
  const [tokenName, setTokenName] = useState('')
  const [tokenGroup, setTokenGroup] = useState('')
  const [transferAmount, setTransferAmount] = useState('')
  const [logPage, setLogPage] = useState(1)
  const [confirmation, setConfirmation] = useState<{
    title: string
    description: string
    run: () => void
  } | null>(null)

  const organizations = useQuery({
    queryKey: ['organizations', userId],
    queryFn: getOrganizations,
    enabled: Boolean(userId) && activeId === null,
  })
  const selectedId = activeId
  const filteredOrganizations = useMemo(() => {
    const query = organizationSearch.trim().toLocaleLowerCase()
    if (!query) return organizations.data ?? []
    return (organizations.data ?? []).filter((entry) =>
      entry.organization.name.toLocaleLowerCase().includes(query)
    )
  }, [organizationSearch, organizations.data])
  const organization = useQuery({
    queryKey: ['organization', userId, selectedId],
    queryFn: () => getOrganization(selectedId as number),
    enabled: selectedId !== null,
  })
  const membershipRole = organization.isSuccess
    ? organization.data.membership.role
    : undefined
  const canManage = membershipRole === 'owner' || membershipRole === 'admin'
  const members = useQuery({
    queryKey: ['organization-members', userId, selectedId],
    queryFn: () => getOrganizationMembers(selectedId as number),
    enabled: selectedId !== null && canManage && tab === 'members',
  })
  const invitations = useQuery({
    queryKey: ['organization-invitations', userId, selectedId],
    queryFn: () => getOrganizationInvitations(selectedId as number),
    enabled: selectedId !== null && canManage && tab === 'members',
  })
  const pendingInvitations = useQuery({
    queryKey: ['organization-invitations-pending', userId],
    queryFn: getMyOrganizationInvitations,
    enabled: Boolean(userId) && activeId === null,
  })
  const tokens = useQuery({
    queryKey: [
      'organization-tokens',
      userId,
      selectedId,
      membershipRole,
      keyPage,
      keyFilters,
    ],
    queryFn: () =>
      getOrganizationTokens(selectedId as number, keyPage, keyFilters),
    enabled:
      selectedId !== null && membershipRole !== undefined && tab === 'keys',
  })
  const usage = useQuery({
    queryKey: ['organization-usage', userId, selectedId, membershipRole],
    queryFn: () => getOrganizationUsage(selectedId as number),
    enabled:
      selectedId !== null && membershipRole !== undefined && tab === 'overview',
  })
  const transactions = useQuery({
    queryKey: [
      'organization-wallet-transactions',
      userId,
      selectedId,
      walletPage,
      walletFilters,
    ],
    queryFn: () =>
      getOrganizationWalletTransactions(
        selectedId as number,
        walletPage,
        apiFilters(walletFilters)
      ),
    enabled: selectedId !== null && canManage && tab === 'wallet',
  })

  const logs = useQuery({
    queryKey: [
      'organization-logs',
      userId,
      selectedId,
      membershipRole,
      logPage,
      logFilters,
    ],
    queryFn: () =>
      getOrganizationLogs(
        selectedId as number,
        logPage,
        apiFilters(logFilters)
      ),
    enabled:
      selectedId !== null && membershipRole !== undefined && tab === 'logs',
  })
  const activity = useQuery({
    queryKey: ['organization-activity', userId, selectedId, activityPage],
    queryFn: () => getOrganizationActivity(selectedId as number, activityPage),
    enabled: !!selectedId && canManage && tab === 'activity',
  })
  const openLogs = (filter: OrganizationFilters) => {
    setLogFilters(filter)
    setLogPage(1)
    setTab('logs')
  }
  const visibleMembers = (members.data || []).filter((m) =>
    [m.username, m.display_name].some((name) =>
      name.toLocaleLowerCase().includes(memberSearch.trim().toLocaleLowerCase())
    )
  )
  if (sortUsage) {
    const share = (m: OrganizationMember) =>
      m.monthly_quota_limit ? m.monthly_used_quota / m.monthly_quota_limit : -1
    visibleMembers.sort((a, b) => share(b) - share(a))
  }
  const monthUsage =
    canManage && usage.data?.members
      ? usage.data.members.reduce((sum, member) => sum + member.used_quota, 0)
      : usage.data?.monthly_used_quota
  const formattedMonthUsage =
    typeof monthUsage === 'number' ? formatQuota(monthUsage) : '—'
  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ['organizations'] })
    void queryClient.invalidateQueries({ queryKey: ['organization'] })
    void queryClient.invalidateQueries({
      predicate: (query) =>
        String(query.queryKey[0]).startsWith('organization-'),
    })
  }
  const action = (run: () => Promise<unknown>, success: string) => {
    void run()
      .then(() => {
        toast.success(t(success))
        refresh()
      })
      .catch((error: unknown) =>
        toast.error(
          error instanceof Error ? error.message : t('Request failed')
        )
      )
  }
  const create = () => {
    if (!organizationName.trim()) return
    action(
      () => createOrganization(organizationName.trim()),
      'Organization created'
    )
    setOrganizationName('')
    setCreateDialogOpen(false)
  }
  const invite = () => {
    if (!selectedId || !inviteEmail.trim()) return
    action(
      () =>
        inviteOrganizationMember(
          selectedId,
          inviteEmail.trim(),
          membershipRole === 'owner' ? inviteRole : 'member'
        ),
      'Invitation sent'
    )
    setInviteEmail('')
  }
  const createToken = () => {
    if (!selectedId || !tokenName.trim()) return
    action(
      () => createOrganizationToken(selectedId, tokenName.trim(), tokenGroup),
      'Organization key created'
    )
    setTokenName('')
  }
  const transfer = () => {
    if (!selectedId) return
    const amount = Number(transferAmount)
    const quota = parseQuotaFromDollars(amount)
    if (
      !Number.isFinite(amount) ||
      amount <= 0 ||
      !Number.isSafeInteger(quota) ||
      quota <= 0
    ) {
      return
    }
    if (
      organization.data?.organization.quota === undefined ||
      transferLock.current
    ) {
      return
    }
    if (!requestKey.current) requestKey.current = crypto.randomUUID()
    setConfirmation({
      title: t('Confirm transfer'),
      description: t(
        'Transfer {{amount}} from {{account}} to {{organization}}. Estimated organization balance after transfer: {{balance}}.',
        {
          amount: formatQuotaWithCurrency(quota, {
            abbreviate: false,
            digitsSmall: 8,
            digitsLarge: 8,
          }),
          account: username || `#${userId}`,
          organization: organization.data.organization.name,
          balance: formatQuotaWithCurrency(
            organization.data.organization.quota + quota,
            { abbreviate: false, digitsSmall: 8, digitsLarge: 8 }
          ),
        }
      ),
      run: async () => {
        if (transferLock.current) return
        transferLock.current = true
        setTransferring(true)
        try {
          await transferToOrganization(selectedId, quota, requestKey.current)
          requestKey.current = ''
          setTransferAmount('')
          setWalletPage(1)
          refresh()
          toast.success(t('Organization balance updated'))
        } catch (error) {
          toast.error(
            error instanceof Error ? error.message : t('Request failed')
          )
        } finally {
          transferLock.current = false
          setTransferring(false)
        }
      },
    })
  }
  const copyKey = async (tokenId: number) => {
    if (!selectedId) return
    try {
      const result = await revealOrganizationToken(selectedId, tokenId)
      if (!result?.key) return
      const key = result.key.startsWith('sk-') ? result.key : `sk-${result.key}`
      await navigator.clipboard.writeText(key)
      toast.success(t('Copied'))
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t('Request failed'))
    }
  }

  return (
    <Main>
      <div className='min-h-0 flex-1 overflow-auto px-3 py-3 sm:px-4 sm:py-6'>
        <div className='org-workspace mx-auto flex w-full max-w-7xl min-w-0 flex-col gap-4 sm:gap-6'>
          <header className='org-masthead'>
            <div className='org-emblem'>
              <Building2 aria-hidden='true' />
            </div>
            <div className='min-w-0 flex-1'>
              <div className='text-muted-foreground mb-1 text-xs font-medium'>
                {activeId === null
                  ? t('Account management')
                  : t('Organization Management')}
              </div>
              <h1 className='text-xl font-semibold tracking-tight wrap-anywhere sm:text-2xl'>
                {organization.data?.organization.name ??
                  t('Organization Management')}
              </h1>
              {organization.isSuccess && selectedId ? (
                <div className='org-identity'>
                  <Badge variant='outline'>
                    {t(organization.data.membership.role)}
                  </Badge>
                  <span>ID #{selectedId}</span>
                  <span>
                    {t('Group')} · {organization.data.organization.group}
                  </span>
                </div>
              ) : (
                activeId === null && (
                  <p className='text-muted-foreground mt-1 text-sm'>
                    {t(
                      'Manage organization workspaces, members, and shared API keys.'
                    )}
                  </p>
                )
              )}
            </div>
            {activeId === null && (
              <Button onClick={() => setCreateDialogOpen(true)}>
                <Plus data-icon='inline-start' />
                {t('New organization')}
              </Button>
            )}
          </header>

          {activeId === null && (
            <div className='relative max-w-md'>
              <Search
                aria-hidden='true'
                className='text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2'
              />
              <Input
                aria-label={t('Search organizations')}
                value={organizationSearch}
                onChange={(event) => setOrganizationSearch(event.target.value)}
                placeholder={t('Search organizations')}
                className='pl-9'
              />
            </div>
          )}

          <Dialog open={createDialogOpen} onOpenChange={setCreateDialogOpen}>
            <DialogContent>
              <DialogHeader>
                <DialogTitle>{t('New organization')}</DialogTitle>
                <DialogDescription>
                  {t('Create a shared organization workspace.')}
                </DialogDescription>
              </DialogHeader>
              <form
                onSubmit={(event) => {
                  event.preventDefault()
                  create()
                }}
                className='space-y-4'
              >
                <Field>
                  <FieldLabel htmlFor='organizationName'>
                    {t('Organization name')}
                  </FieldLabel>
                  <Input
                    id='organizationName'
                    value={organizationName}
                    onChange={(event) =>
                      setOrganizationName(event.target.value)
                    }
                    placeholder={t('Organization name')}
                    autoFocus
                  />
                </Field>
                <DialogFooter>
                  <Button
                    type='button'
                    variant='outline'
                    onClick={() => setCreateDialogOpen(false)}
                  >
                    {t('Cancel')}
                  </Button>
                  <Button type='submit' disabled={!organizationName.trim()}>
                    {t('Create')}
                  </Button>
                </DialogFooter>
              </form>
            </DialogContent>
          </Dialog>

          {activeId === null &&
            pendingInvitations.data &&
            pendingInvitations.data.length > 0 && (
              <Card>
                <CardHeader>
                  <CardTitle>{t('Pending invitations')}</CardTitle>
                  <CardDescription>
                    {t('Accept an invitation to join an organization.')}
                  </CardDescription>
                </CardHeader>
                <CardContent className='flex flex-col gap-2'>
                  {pendingInvitations.data.map((invitation) => (
                    <div
                      key={invitation.id}
                      className='flex flex-wrap items-center justify-between gap-3 rounded-lg border p-3'
                    >
                      <span>
                        {invitation.organization_name || invitation.email}
                      </span>
                      <Button
                        size='sm'
                        onClick={() =>
                          action(
                            () => acceptOrganizationInvitation(invitation.id),
                            'Invitation accepted'
                          )
                        }
                      >
                        {t('Accept')}
                      </Button>
                    </div>
                  ))}
                </CardContent>
              </Card>
            )}

          {activeId === null &&
            organizations.data &&
            organizations.data.length > 0 &&
            (filteredOrganizations.length > 0 ? (
              <div className='grid gap-4 sm:grid-cols-2 xl:grid-cols-3'>
                {filteredOrganizations.map((entry) => (
                  <Card
                    key={entry.organization.id}
                    className='hover:border-primary/50 focus-visible:ring-ring min-h-45 cursor-pointer transition-[border-color,box-shadow,transform] hover:-translate-y-0.5 hover:shadow-md focus-visible:ring-2 focus-visible:outline-none'
                    role='button'
                    aria-disabled={entry.organization.suspended}
                    tabIndex={entry.organization.suspended ? -1 : 0}
                    onClick={() =>
                      userId &&
                      !entry.organization.suspended &&
                      selectOrganization(userId, entry.organization.id)
                    }
                    onKeyDown={(event) => {
                      if (event.key === 'Enter' || event.key === ' ') {
                        event.preventDefault()
                        if (userId && !entry.organization.suspended) {
                          selectOrganization(userId, entry.organization.id)
                        }
                      }
                    }}
                  >
                    <CardHeader className='flex-row items-start gap-3'>
                      <div className='flex size-10 shrink-0 items-center justify-center rounded-lg bg-teal-500/10 text-teal-700 dark:text-teal-300'>
                        <Building2 className='size-5' />
                      </div>
                      <CardTitle className='min-w-0 truncate pt-1'>
                        {entry.organization.name}{' '}
                        {entry.organization.suspended && (
                          <Badge variant='destructive'>{t('Suspended')}</Badge>
                        )}
                      </CardTitle>
                    </CardHeader>
                    <CardContent className='mt-auto space-y-3'>
                      <div className='text-muted-foreground flex items-center gap-2 text-sm'>
                        <Users className='size-4' />
                        <span>
                          {t('{{count}} members', {
                            count: entry.member_count ?? 0,
                          })}
                        </span>
                      </div>
                      <div className='text-muted-foreground flex items-center gap-2 border-t pt-3 text-xs'>
                        <CalendarDays className='size-4' />
                        <span>
                          {t('Created at')}:{' '}
                          {formatTimestampToDate(entry.organization.created_at)}
                        </span>
                      </div>
                    </CardContent>
                  </Card>
                ))}
              </div>
            ) : (
              <Card>
                <CardContent className='text-muted-foreground py-12 text-center text-sm'>
                  {t('No organizations match your search.')}
                </CardContent>
              </Card>
            ))}

          {activeId === null && (
            <>
              <QueryState query={organizations} />
              <QueryState query={pendingInvitations} />
            </>
          )}
          {selectedId && <QueryState query={organization} />}
          {selectedId && organization.isSuccess ? (
            <Tabs
              value={tab}
              onValueChange={(value) => setTab(value as string)}
              className='flex flex-col gap-4'
            >
              <TabsList
                variant='line'
                className='org-tabs'
                aria-label={t('Organization Management')}
              >
                {[
                  {
                    value: 'overview',
                    label: 'Overview',
                    icon: LayoutDashboard,
                  },
                  {
                    value: 'members',
                    label: 'Members',
                    icon: Users,
                    manager: true,
                  },
                  {
                    value: 'wallet',
                    label: 'Wallet',
                    icon: Wallet,
                    manager: true,
                  },
                  {
                    value: 'pricing',
                    label: 'Groups and pricing',
                    icon: Layers3,
                  },
                  {
                    value: 'keys',
                    label: 'Organization API Keys',
                    icon: KeyRound,
                  },
                  {
                    value: 'activity',
                    label: 'Activity log',
                    icon: History,
                    manager: true,
                  },
                  { value: 'logs', label: 'Usage Logs', icon: ReceiptText },
                ]
                  .filter((section) => !section.manager || canManage)
                  .map(({ value, label, icon: Icon }) => (
                    <TabsTrigger key={value} value={value}>
                      <Icon aria-hidden />
                      {t(label)}
                    </TabsTrigger>
                  ))}
              </TabsList>
              {organization.data?.membership.role !== 'owner' && (
                <div className='flex justify-end'>
                  <Button
                    variant='outline'
                    size='sm'
                    onClick={() =>
                      setConfirmation({
                        title: t('Leave organization'),
                        description: t(
                          'Your organization keys will be disabled. Historical usage stays with the organization.'
                        ),
                        run: () =>
                          action(async () => {
                            if (!selectedId) return
                            await leaveOrganization(selectedId)
                            if (userId) selectOrganization(userId, null)
                          }, 'Organization left'),
                      })
                    }
                  >
                    {t('Leave organization')}
                  </Button>
                </div>
              )}
              <TabsContent
                value='overview'
                className='grid gap-4 md:grid-cols-3'
              >
                {canManage && (
                  <Card className='org-metric org-balance'>
                    <CardHeader>
                      <CardTitle>
                        <Wallet aria-hidden />
                        {t('Organization balance')}
                      </CardTitle>
                    </CardHeader>
                    <CardContent className='mt-auto text-2xl font-semibold tracking-tight tabular-nums sm:text-3xl'>
                      {organization.data.organization.quota === undefined
                        ? '—'
                        : formatQuota(organization.data.organization.quota)}
                    </CardContent>
                  </Card>
                )}
                <Card className='org-metric'>
                  <CardHeader>
                    <CardTitle>
                      <ChartNoAxesCombined aria-hidden />
                      {canManage
                        ? t('Organization usage this month (UTC)')
                        : t('This month (UTC)')}
                    </CardTitle>
                    <CardDescription>
                      {t(
                        'Member quotas reset at 00:00 UTC on the first of each month.'
                      )}
                    </CardDescription>
                  </CardHeader>
                  <CardContent className='mt-auto text-2xl font-semibold tracking-tight tabular-nums sm:text-3xl'>
                    {usage.isSuccess ? (
                      formattedMonthUsage
                    ) : (
                      <QueryState query={usage} />
                    )}
                  </CardContent>
                </Card>
                {canManage && (
                  <Card className='org-metric'>
                    <CardHeader>
                      <CardTitle>
                        <Activity aria-hidden />
                        {t('Lifetime requests')}
                      </CardTitle>
                    </CardHeader>
                    <CardContent className='mt-auto text-2xl font-semibold tracking-tight tabular-nums sm:text-3xl'>
                      {organization.data.organization.request_count ?? '—'}
                    </CardContent>
                  </Card>
                )}
                {!canManage && (
                  <Card className='org-metric'>
                    <CardHeader>
                      <CardTitle>
                        <ListFilter aria-hidden />
                        {t('Monthly limit')}
                      </CardTitle>
                    </CardHeader>
                    <CardContent>
                      {organization.data?.membership.monthly_quota_limit
                        ? formatQuota(
                            organization.data.membership.monthly_quota_limit
                          )
                        : t('Unlimited')}
                    </CardContent>
                  </Card>
                )}
                {canManage && (
                  <div className='flex flex-wrap items-center gap-2 md:col-span-3'>
                    <Button
                      variant='outline'
                      render={<Link to='/billing-exports' />}
                    >
                      {t('Reconciliation Center')}
                    </Button>
                    <span className='text-muted-foreground text-sm'>
                      {t(
                        'Statements use calendar months in Beijing time (UTC+8).'
                      )}
                    </span>
                  </div>
                )}
                {canManage && (
                  <Card className='md:col-span-3'>
                    <CardHeader>
                      <CardTitle>{t('Invite members')}</CardTitle>
                      <CardDescription>
                        {t(
                          'Members share the organization balance according to their role and monthly limit.'
                        )}
                      </CardDescription>
                    </CardHeader>
                    <CardContent>
                      <FieldGroup className='sm:flex-row sm:items-end'>
                        <Field>
                          <FieldLabel htmlFor='inviteEmail'>
                            {t('Member email')}
                          </FieldLabel>
                          <Input
                            id='inviteEmail'
                            type='email'
                            value={inviteEmail}
                            onChange={(event) =>
                              setInviteEmail(event.target.value)
                            }
                          />
                        </Field>
                        {membershipRole === 'owner' && (
                          <NativeSelect
                            aria-label={t('Role')}
                            value={inviteRole}
                            onChange={(e) =>
                              setInviteRole(
                                e.target.value as 'member' | 'admin'
                              )
                            }
                          >
                            <NativeSelectOption value='member'>
                              {t('member')}
                            </NativeSelectOption>
                            <NativeSelectOption value='admin'>
                              {t('admin')}
                            </NativeSelectOption>
                          </NativeSelect>
                        )}
                        <Button onClick={invite} disabled={!inviteEmail.trim()}>
                          <MailPlus data-icon='inline-start' />
                          {t('Send invitation')}
                        </Button>
                      </FieldGroup>
                    </CardContent>
                  </Card>
                )}
              </TabsContent>
              {canManage && (
                <TabsContent value='members'>
                  <Card>
                    <CardHeader>
                      <CardTitle>{t('Members')}</CardTitle>
                    </CardHeader>
                    <CardContent className='flex flex-col gap-2'>
                      <div className='flex flex-wrap gap-2'>
                        <Input
                          className='max-w-xs'
                          aria-label={t('Search members')}
                          placeholder={t('Search members')}
                          value={memberSearch}
                          onChange={(e) => setMemberSearch(e.target.value)}
                        />
                        <Button
                          variant='outline'
                          aria-pressed={sortUsage}
                          onClick={() => setSortUsage(!sortUsage)}
                        >
                          {t('Sort by quota usage')}
                        </Button>
                      </div>
                      <QueryState
                        query={members}
                        empty={!visibleMembers.length}
                      />
                      {members.isSuccess &&
                        visibleMembers.map((member) => (
                          <div
                            key={member.user_id}
                            className='flex flex-wrap items-center justify-between gap-3 border-b py-4 last:border-0'
                          >
                            <div className='flex min-w-0 items-center gap-3'>
                              <span className='org-avatar' aria-hidden>
                                {
                                  [
                                    ...(member.display_name ||
                                      member.username ||
                                      '#'),
                                  ][0]
                                }
                              </span>
                              <div className='min-w-0 wrap-anywhere'>
                                <div className='font-medium'>
                                  {member.display_name || member.username}
                                </div>
                                <div className='text-muted-foreground text-xs'>
                                  #{member.user_id} · {member.email}
                                </div>
                              </div>
                            </div>
                            <div className='flex flex-wrap items-center gap-2'>
                              <Badge variant='outline'>{t(member.role)}</Badge>
                              <span className='text-muted-foreground text-xs'>
                                {formatQuota(member.monthly_used_quota)} /{' '}
                                {member.monthly_quota_limit
                                  ? formatQuota(member.monthly_quota_limit)
                                  : t('Unlimited')}
                                {member.monthly_quota_limit > 0 && (
                                  <>
                                    <progress
                                      className='block w-28'
                                      aria-label={t('Usage')}
                                      max={member.monthly_quota_limit}
                                      value={Math.min(
                                        member.monthly_used_quota,
                                        member.monthly_quota_limit
                                      )}
                                    />
                                    {t('Remaining')} ·{' '}
                                    {formatQuota(
                                      Math.max(
                                        0,
                                        member.monthly_quota_limit -
                                          member.monthly_used_quota
                                      )
                                    )}
                                  </>
                                )}
                              </span>
                              <Button
                                size='sm'
                                variant='ghost'
                                onClick={() =>
                                  openLogs({ user_id: String(member.user_id) })
                                }
                              >
                                {t('Usage Logs')}
                              </Button>
                              {member.role !== 'owner' &&
                                (organization.data?.membership.role ===
                                  'owner' ||
                                  member.role === 'member') && (
                                  <MemberControls
                                    key={`${member.user_id}-${member.monthly_quota_limit}-${member.role}`}
                                    member={member}
                                    owner={
                                      organization.data?.membership.role ===
                                      'owner'
                                    }
                                    onSave={(data) =>
                                      selectedId &&
                                      action(
                                        () =>
                                          updateOrganizationMember(
                                            selectedId,
                                            member.user_id,
                                            data
                                          ),
                                        'Member updated'
                                      )
                                    }
                                    onRemove={() =>
                                      setConfirmation({
                                        title: t('Remove member'),
                                        description: t(
                                          'Removing {{name}} will disable {{count}} active keys.',
                                          {
                                            name:
                                              member.display_name ||
                                              member.username,
                                            count: member.active_keys,
                                          }
                                        ),
                                        run: () =>
                                          selectedId &&
                                          action(
                                            () =>
                                              removeOrganizationMember(
                                                selectedId,
                                                member.user_id
                                              ),
                                            'Member removed'
                                          ),
                                      })
                                    }
                                    onTransfer={
                                      organization.data?.membership.role ===
                                      'owner'
                                        ? () =>
                                            setConfirmation({
                                              title: t('Transfer ownership'),
                                              description: t(
                                                'This member will become the owner. Your role will change to administrator.'
                                              ),
                                              run: () =>
                                                selectedId &&
                                                action(
                                                  () =>
                                                    transferOrganizationOwnership(
                                                      selectedId,
                                                      member.user_id
                                                    ),
                                                  'Ownership transferred'
                                                ),
                                            })
                                        : undefined
                                    }
                                  />
                                )}
                            </div>
                          </div>
                        ))}
                      <h3 className='mt-5 border-t pt-5 text-base font-semibold'>
                        {t('Invitations')}
                      </h3>
                      <QueryState
                        query={invitations}
                        empty={!invitations.data?.length}
                      />
                      {invitations.isSuccess &&
                        invitations.data.map((invitation) => (
                          <div
                            key={`invitation-${invitation.id}`}
                            className='text-muted-foreground flex flex-wrap items-center gap-2 border-b py-3 text-sm last:border-0'
                          >
                            <MailPlus className='size-4' />
                            {invitation.email}
                            <Badge variant='outline'>
                              {
                                (
                                  {
                                    pending: t('Pending'),
                                    revoked: t('Revoked'),
                                    accepted: t('Accepted'),
                                    expired: t('Expired'),
                                  } as Record<string, string>
                                )[invitation.status]
                              }
                            </Badge>
                            <span>
                              {t(invitation.role)} · {t('Invited by')}{' '}
                              {invitation.inviter ||
                                `#${invitation.invited_by}`}{' '}
                              · {t('Created at')}{' '}
                              {formatTimestampToDate(invitation.created_at)} ·{' '}
                              {t('Expires at')}{' '}
                              {formatTimestampToDate(invitation.expires_at)}
                            </span>
                            {invitation.status === 'expired' &&
                              (membershipRole === 'owner' ||
                                invitation.role === 'member') && (
                                <Button
                                  variant='outline'
                                  size='sm'
                                  onClick={() =>
                                    action(
                                      () =>
                                        inviteOrganizationMember(
                                          selectedId,
                                          invitation.email,
                                          invitation.role === 'admin'
                                            ? 'admin'
                                            : 'member'
                                        ),
                                      'Invitation sent'
                                    )
                                  }
                                >
                                  {t('Invite again')}
                                </Button>
                              )}
                            {invitation.status === 'pending' &&
                              (membershipRole === 'owner' ||
                                invitation.role === 'member') && (
                                <Button
                                  variant='ghost'
                                  size='sm'
                                  onClick={() =>
                                    selectedId &&
                                    action(
                                      () =>
                                        revokeOrganizationInvitation(
                                          selectedId,
                                          invitation.id
                                        ),
                                      'Invitation revoked'
                                    )
                                  }
                                >
                                  {t('Revoke')}
                                </Button>
                              )}
                          </div>
                        ))}
                    </CardContent>
                  </Card>
                </TabsContent>
              )}
              {canManage && (
                <TabsContent value='wallet' className='grid gap-4'>
                  <Card>
                    <CardHeader>
                      <CardTitle>{t('Organization wallet')}</CardTitle>
                      <CardDescription>
                        {t(
                          'Transfer from your personal balance to fund this organization.'
                        )}
                      </CardDescription>
                    </CardHeader>
                    <CardContent className='flex flex-col gap-4'>
                      <Button
                        className='self-start'
                        render={<Link to='/wallet' />}
                      >
                        {t('Add funds')}
                      </Button>
                      <FieldGroup className='sm:flex-row sm:items-end'>
                        <Field>
                          <FieldLabel htmlFor='transferAmount'>
                            {t('Transfer amount')} ({unit})
                          </FieldLabel>
                          <Input
                            id='transferAmount'
                            type='number'
                            min='0'
                            step='any'
                            value={transferAmount}
                            disabled={transferring}
                            onChange={(event) => {
                              requestKey.current = ''
                              setTransferAmount(event.target.value)
                            }}
                          />
                        </Field>
                        <Button
                          onClick={transfer}
                          disabled={
                            transferring || !(Number(transferAmount) > 0)
                          }
                        >
                          {t('Transfer to organization')}
                        </Button>
                      </FieldGroup>
                    </CardContent>
                  </Card>
                  <Card>
                    <CardHeader>
                      <CardTitle>{t('Wallet transactions')}</CardTitle>
                    </CardHeader>
                    <CardContent className='flex flex-col gap-2'>
                      <ListFilters
                        key={JSON.stringify(walletFilters)}
                        section='wallet'
                        manager={canManage}
                        initial={walletFilters}
                        apply={(f) => {
                          setWalletFilters(f)
                          setWalletPage(1)
                        }}
                      />
                      <QueryState
                        query={transactions}
                        empty={!transactions.data?.items.length}
                      />
                      <Pager
                        page={walletPage}
                        total={transactions.data?.total ?? 0}
                        change={setWalletPage}
                      />
                      {transactions.isSuccess &&
                        transactions.data.items.map((transaction) => (
                          <div
                            key={transaction.id}
                            className='flex items-center justify-between gap-3 border-b py-3 text-sm last:border-0'
                          >
                            <div className='min-w-0 flex-1'>
                              <div className='flex flex-wrap gap-x-3 gap-y-1'>
                                <span>
                                  {new Date(
                                    transaction.created_at * 1000
                                  ).toLocaleString()}
                                </span>
                                <span>
                                  #{transaction.id} ·{' '}
                                  {transaction.user_name || t('System')}
                                </span>
                                <span>
                                  {(
                                    {
                                      transfer_in: t('Transfer in'),
                                      topup: t('Add funds'),
                                    } as Record<string, string>
                                  )[transaction.type] ?? transaction.type}
                                </span>
                              </div>
                              {transaction.description && (
                                <div className='text-muted-foreground truncate text-xs'>
                                  {transaction.description ===
                                  'Personal wallet transfer'
                                    ? t('Transfer from personal balance')
                                    : transaction.description}
                                </div>
                              )}
                            </div>
                            <div className='shrink-0 text-right tabular-nums'>
                              <div className='font-semibold'>
                                {formatQuota(transaction.amount)}
                              </div>
                              <div className='text-muted-foreground text-xs'>
                                {t('Balance')}:{' '}
                                {formatQuota(transaction.balance_after)}
                              </div>
                            </div>
                          </div>
                        ))}
                    </CardContent>
                  </Card>
                </TabsContent>
              )}
              <TabsContent value='pricing'>
                {tab === 'pricing' && selectedId && (
                  <OrganizationPricing id={selectedId} />
                )}
              </TabsContent>
              <TabsContent value='keys'>
                <Card>
                  <CardHeader>
                    <CardTitle>{t('Organization API Keys')}</CardTitle>
                    <CardDescription>
                      {t('Keys created here charge the organization balance.')}
                    </CardDescription>
                  </CardHeader>
                  <CardContent className='flex flex-col gap-3'>
                    <FieldGroup className='sm:flex-row sm:items-end'>
                      <Field>
                        <FieldLabel htmlFor='tokenName'>
                          {t('Key name')}
                        </FieldLabel>
                        <Input
                          id='tokenName'
                          value={tokenName}
                          onChange={(event) => setTokenName(event.target.value)}
                        />
                      </Field>
                      {organization.data && (
                        <OrganizationGroupField
                          org={organization.data.organization}
                          value={tokenGroup}
                          change={setTokenGroup}
                        />
                      )}
                      <Button
                        onClick={createToken}
                        disabled={!tokenName.trim()}
                      >
                        <KeyRound data-icon='inline-start' />
                        {t('Create key')}
                      </Button>
                    </FieldGroup>
                    <ListFilters
                      section='keys'
                      manager={canManage}
                      initial={keyFilters}
                      apply={(f) => {
                        setKeyFilters(f)
                        setKeyPage(1)
                      }}
                    />
                    <QueryState
                      query={tokens}
                      empty={!tokens.data?.items.length}
                    />
                    <Pager
                      page={keyPage}
                      total={tokens.data?.total ?? 0}
                      change={setKeyPage}
                    />
                    {tokens.isSuccess &&
                      tokens.data.items.map((token) => (
                        <div
                          key={token.id}
                          className='flex flex-wrap items-center gap-2 rounded-xl border p-4'
                        >
                          <div className='mr-auto min-w-0 basis-full space-y-1 wrap-anywhere xl:basis-auto'>
                            <div className='flex flex-wrap items-center gap-2 font-semibold'>
                              <KeyRound
                                aria-hidden
                                className='size-4 text-teal-600 dark:text-teal-300'
                              />
                              {token.name}{' '}
                              <span className='text-muted-foreground text-xs'>
                                #{token.id}
                              </span>
                            </div>
                            <div className='mb-1 flex flex-wrap gap-1'>
                              <Badge variant='secondary'>
                                {t('Organization key')}
                              </Badge>
                              <Badge variant='outline'>
                                {token.group ||
                                  organization.data?.organization.group}
                              </Badge>
                              <Badge
                                variant={
                                  token.status === 1 ? 'default' : 'outline'
                                }
                              >
                                {token.status === 1
                                  ? t('Enabled')
                                  : t('Disabled')}
                              </Badge>
                            </div>
                            <div className='text-muted-foreground font-mono text-xs'>
                              {token.key}
                            </div>
                            <div className='text-muted-foreground text-xs'>
                              {t('Created by')}:{' '}
                              {token.creator_name || t('Unknown')} · #
                              {token.user_id}
                            </div>
                            <div className='text-muted-foreground text-xs'>
                              {organization.data?.organization.name} ·{' '}
                              {t('Last used')}:{' '}
                              {token.accessed_time > 0
                                ? new Date(
                                    token.accessed_time * 1000
                                  ).toLocaleString()
                                : t('Never used')}
                            </div>
                            <div className='text-muted-foreground text-xs'>
                              {t('Created at')}:{' '}
                              {new Date(
                                token.created_time * 1000
                              ).toLocaleString()}{' '}
                              ·{' '}
                              {token.expired_time <= 0
                                ? t('Never expires')
                                : new Date(
                                    token.expired_time * 1000
                                  ).toLocaleString()}
                            </div>
                          </div>
                          <Button
                            variant='ghost'
                            size='sm'
                            onClick={() =>
                              setRenaming({
                                id: token.id,
                                name: token.name,
                                group: token.group,
                              })
                            }
                          >
                            {t('Edit')}
                          </Button>
                          <Button
                            variant='ghost'
                            size='sm'
                            onClick={() =>
                              openLogs({ token_id: String(token.id) })
                            }
                          >
                            {t('Usage Logs')}
                          </Button>
                          <Button
                            variant='ghost'
                            size='icon'
                            aria-label={t('Copy')}
                            onClick={() => void copyKey(token.id)}
                          >
                            <Copy />
                          </Button>
                          <Button
                            variant='outline'
                            size='sm'
                            onClick={() =>
                              selectedId &&
                              action(
                                () =>
                                  updateOrganizationToken(
                                    selectedId,
                                    token.id,
                                    { status: token.status === 1 ? 2 : 1 }
                                  ),
                                'Key updated'
                              )
                            }
                          >
                            {token.status === 1 ? t('Disable') : t('Enable')}
                          </Button>
                          <Button
                            variant='ghost'
                            size='sm'
                            onClick={() =>
                              setConfirmation({
                                title: t('Delete key'),
                                description: t(
                                  'This key will stop working immediately.'
                                ),
                                run: () =>
                                  selectedId &&
                                  action(
                                    () =>
                                      deleteOrganizationToken(
                                        selectedId,
                                        token.id
                                      ),
                                    'Key deleted'
                                  ),
                              })
                            }
                          >
                            {t('Delete')}
                          </Button>
                        </div>
                      ))}
                  </CardContent>
                </Card>
              </TabsContent>
              {canManage && (
                <TabsContent value='activity'>
                  <Card>
                    <CardHeader>
                      <CardTitle>
                        {t('Activity log')}{' '}
                        {activity.isSuccess && (
                          <Badge variant='secondary'>
                            {activity.data.total}
                          </Badge>
                        )}
                      </CardTitle>
                    </CardHeader>
                    <CardContent>
                      <QueryState
                        query={activity}
                        empty={!activity.data?.items.length}
                      />
                      {activity.isSuccess &&
                        activity.data.items.map((row) => (
                          <ActivityRow
                            key={row.id}
                            row={row}
                            organizationName={
                              organization.data.organization.name
                            }
                            openTransfer={() => {
                              setWalletFilters({
                                transaction_id: String(row.target_id),
                              })
                              setWalletPage(1)
                              setTab('wallet')
                            }}
                          />
                        ))}
                      <Pager
                        page={activityPage}
                        total={activity.data?.total ?? 0}
                        change={setActivityPage}
                      />
                    </CardContent>
                  </Card>
                </TabsContent>
              )}
              <TabsContent value='logs'>
                <Card>
                  <CardHeader>
                    <CardTitle>{t('Usage Logs')}</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <ListFilters
                      key={JSON.stringify(logFilters)}
                      section='logs'
                      manager={canManage}
                      initial={logFilters}
                      apply={(f) => {
                        setLogFilters(f)
                        setLogPage(1)
                      }}
                    />
                    <QueryState query={logs} empty={!logs.data?.items.length} />
                    <Table>
                      <TableHeader>
                        <TableRow>
                          <TableHead>{t('Time')}</TableHead>
                          <TableHead>{t('Member')}</TableHead>
                          <TableHead>{t('Model')}</TableHead>
                          <TableHead>{t('API Key')}</TableHead>
                          <TableHead>{t('Tokens')}</TableHead>
                          <TableHead>{t('Cost')}</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {logs.isSuccess &&
                          logs.data.items.map((log) => (
                            <TableRow key={log.id}>
                              <TableCell>
                                {new Date(
                                  log.created_at * 1000
                                ).toLocaleString()}
                              </TableCell>
                              <TableCell>{log.username}</TableCell>
                              <TableCell>{log.model_name}</TableCell>
                              <TableCell>{log.token_name}</TableCell>
                              <TableCell>
                                {log.prompt_tokens + log.completion_tokens}
                              </TableCell>
                              <TableCell>{formatQuota(log.quota)}</TableCell>
                            </TableRow>
                          ))}
                      </TableBody>
                    </Table>
                    <Pager
                      page={logPage}
                      total={logs.data?.total ?? 0}
                      change={setLogPage}
                    />
                  </CardContent>
                </Card>
              </TabsContent>
            </Tabs>
          ) : null}
          {!selectedId &&
          organizations.isSuccess &&
          organizations.data.length === 0 ? (
            <Card>
              <CardContent className='text-muted-foreground py-12 text-center text-sm'>
                {t('Create or join an organization to get started.')}
              </CardContent>
            </Card>
          ) : null}
        </div>
      </div>
      <Dialog
        open={renaming !== null}
        onOpenChange={(open) => !open && setRenaming(null)}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t('Update API Key')}</DialogTitle>
            <DialogDescription>{t('Organization API Keys')}</DialogDescription>
          </DialogHeader>
          <form
            onSubmit={async (e) => {
              e.preventDefault()
              if (!selectedId || !renaming?.name.trim()) return
              try {
                await updateOrganizationToken(selectedId, renaming.id, {
                  name: renaming.name.trim(),
                  group: renaming.group,
                })
                refresh()
                setRenaming(null)
                toast.success(t('Key updated'))
              } catch (error) {
                toast.error(
                  error instanceof Error ? error.message : t('Request failed')
                )
              }
            }}
          >
            <Field>
              <FieldLabel htmlFor='editOrgKey'>{t('Key name')}</FieldLabel>
              <Input
                id='editOrgKey'
                maxLength={50}
                value={renaming?.name ?? ''}
                onChange={(e) =>
                  renaming && setRenaming({ ...renaming, name: e.target.value })
                }
              />
            </Field>
            {renaming && organization.data && (
              <OrganizationGroupField
                org={organization.data.organization}
                value={renaming.group}
                change={(group) => setRenaming({ ...renaming, group })}
              />
            )}
            <DialogFooter>
              <Button disabled={!renaming?.name.trim()}>{t('Save')}</Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
      <AlertDialog
        open={confirmation !== null}
        onOpenChange={(open) => !open && setConfirmation(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{confirmation?.title}</AlertDialogTitle>
            <AlertDialogDescription>
              {confirmation?.description}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('Cancel')}</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                confirmation?.run()
                setConfirmation(null)
              }}
            >
              {t('Confirm')}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Main>
  )
}

function MemberControls(props: {
  member: OrganizationMember
  owner: boolean
  onSave: (data: {
    role: 'admin' | 'member'
    monthly_quota_limit: number
  }) => void
  onRemove: () => void
  onTransfer?: () => void
}) {
  const { t } = useTranslation()
  const unit = useBalanceUnit()
  const [limited, setLimited] = useState(props.member.monthly_quota_limit > 0)
  const [role, setRole] = useState<'admin' | 'member'>(
    props.member.role === 'admin' ? 'admin' : 'member'
  )
  const [limit, setLimit] = useState(
    String(quotaUnitsToDollars(props.member.monthly_quota_limit))
  )
  return (
    <div className='flex flex-wrap items-center gap-2'>
      {props.owner && (
        <NativeSelect
          aria-label={t('Role')}
          value={role}
          onChange={(event) =>
            setRole(event.target.value as 'admin' | 'member')
          }
        >
          <NativeSelectOption value='member'>{t('member')}</NativeSelectOption>
          <NativeSelectOption value='admin'>{t('admin')}</NativeSelectOption>
        </NativeSelect>
      )}
      <NativeSelect
        aria-label={t('Monthly limit')}
        value={limited ? 'limit' : 'unlimited'}
        onChange={(e) => setLimited(e.target.value === 'limit')}
      >
        <NativeSelectOption value='unlimited'>
          {t('Unlimited')}
        </NativeSelectOption>
        <NativeSelectOption value='limit'>{t('Set amount')}</NativeSelectOption>
      </NativeSelect>
      {limited && (
        <label className='flex items-center gap-1'>
          {unit}
          <Input
            type='number'
            step='any'
            min='0'
            className='w-28'
            aria-label={t('Monthly limit')}
            value={limit}
            onChange={(event) => setLimit(event.target.value)}
          />
        </label>
      )}
      <Button
        variant='outline'
        size='sm'
        disabled={
          limited &&
          (!Number.isSafeInteger(parseQuotaFromDollars(Number(limit))) ||
            parseQuotaFromDollars(Number(limit)) <= 0)
        }
        onClick={() => {
          const quota = limited ? parseQuotaFromDollars(Number(limit)) : 0
          if (Number.isSafeInteger(quota) && quota >= 0) {
            props.onSave({ role, monthly_quota_limit: quota })
          }
        }}
      >
        {t('Save')}
      </Button>
      <Button variant='ghost' size='sm' onClick={props.onRemove}>
        {t('Remove')}
      </Button>
      {props.onTransfer && (
        <Button variant='ghost' size='sm' onClick={props.onTransfer}>
          {t('Transfer ownership')}
        </Button>
      )}
    </div>
  )
}
