import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { Monitor, KeyRound, Plus, History } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ConfirmDialog } from '@/components/confirm-dialog'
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
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { TitledCard } from '@/components/ui/titled-card'
import { QueryState } from '@/features/organizations/list-controls'
import { useCopyToClipboard } from '@/hooks/use-copy-to-clipboard'
import { api, setDashboardAccessToken } from '@/lib/api'
import { useAuthStore } from '@/stores/auth-store'

type Device = {
  sid: string
  current: boolean
  user_agent: string
  ip: string
  login_method: string
  last_active_at: number
  expires_at: number
}
type PanelToken = {
  id: number
  name: string
  token_hint: string
  token_ref: string
  scopes: string[]
  expires_at: number
  last_used_at: number
}
type Tokens = { items: PanelToken[]; legacy_ref: string }
const scopeLabels: Record<string, string> = {
  'usage:read': 'Read personal usage',
  'keys:read': 'List personal API keys',
  'keys:write': 'Manage personal API keys',
  'keys:reveal': 'Reveal full API keys',
}
const timestamp = (seconds: number) => new Date(seconds * 1000).toLocaleString()
const browsers: [RegExp, string][] = [
  [/Edg\//, 'Edge'],
  [/Firefox\//, 'Firefox'],
  [/Chrome\//, 'Chrome'],
  [/Safari\//, 'Safari'],
]
const platforms: [RegExp, string][] = [
  [/Android/, 'Android'],
  [/iPhone|iPad/, 'iOS'],
  [/Windows/, 'Windows'],
  [/Mac OS/, 'macOS'],
  [/Linux/, 'Linux'],
]
function deviceName(ua: string) {
  const browser = browsers.find(([pattern]) => pattern.test(ua))?.[1]
  const os = platforms.find(([pattern]) => pattern.test(ua))?.[1]
  return [browser, os].filter(Boolean).join(' · ') || ua.slice(0, 80)
}
async function panelRequest<T>(
  method: string,
  url: string,
  body?: unknown
): Promise<T> {
  const { data } = await api.request<{
    success: boolean
    message?: string
    data: T
  }>({
    method,
    url: `/api/user/${url}`,
    data: body,
    skipOrganizationWorkspace: true,
    skipBusinessError: true,
  })
  if (!data.success) throw new Error(data.message || 'Request failed')
  return data.data
}

export function SessionAccess({ userId }: { userId: number }) {
  const { t } = useTranslation()
  const client = useQueryClient()
  const devices = useQuery({
    queryKey: ['profile-sessions', userId],
    queryFn: () => panelRequest<Device[]>('GET', 'sessions'),
  })
  const tokens = useQuery({
    queryKey: ['profile-panel-tokens', userId],
    queryFn: () => panelRequest<Tokens>('GET', 'access_tokens'),
  })
  const [editor, setEditor] = useState<PanelToken | 'new' | null>(null)
  const [secret, setSecret] = useState('')
  const { copyToClipboard } = useCopyToClipboard({ notify: true })
  const [confirm, setConfirm] = useState<{
    title: string
    desc: string
    method: string
    url: string
    current?: boolean
  } | null>(null)
  const invalidate = () =>
    Promise.all([
      client.invalidateQueries({ queryKey: ['profile-sessions', userId] }),
      client.invalidateQueries({ queryKey: ['profile-panel-tokens', userId] }),
      client.invalidateQueries({ queryKey: ['audit-logs', userId] }),
    ])
  const revoke = useMutation({
    mutationFn: async () => {
      if (!confirm) return
      await panelRequest(confirm.method, confirm.url)
      if (confirm.current) {
        setDashboardAccessToken()
        useAuthStore.getState().auth.reset()
        window.location.assign('/sign-in')
        return
      }
      setConfirm(null)
      await invalidate()
    },
    onError: (e) => toast.error(e.message),
  })
  const revokeToken = (id: number | 'legacy', name: string) =>
    setConfirm({
      title: t('Revoke access token'),
      desc: t('Scripts using {{name}} will lose access.', { name }),
      method: 'DELETE',
      url: `access_tokens/${id}`,
    })
  return (
    <section className='grid gap-4'>
      <div className='flex flex-wrap items-center justify-between gap-2'>
        <h2 className='font-semibold'>{t('Sessions and access')}</h2>
        <Link
          to='/my-audit'
          className='text-primary inline-flex items-center gap-1.5 text-sm'
        >
          <History size={16} />
          {t('Audit Logs')}
        </Link>
      </div>
      <TitledCard
        title={t('Login devices')}
        icon={<Monitor size={18} />}
        action={
          <Button
            variant='outline'
            size='sm'
            disabled={!devices.data?.some((d) => !d.current)}
            onClick={() =>
              setConfirm({
                title: t('Sign out other devices'),
                desc: t('Only this login session will remain active.'),
                method: 'POST',
                url: 'sessions/revoke-others',
              })
            }
          >
            {t('Sign out other devices')}
          </Button>
        }
      >
        <QueryState query={devices} empty={devices.data?.length === 0} />
        {devices.data?.map((d) => (
          <div
            key={d.sid}
            className='flex flex-wrap items-center justify-between gap-3 border-b py-3 last:border-0'
          >
            <div className='min-w-0 space-y-1 text-sm'>
              <div className='font-medium'>
                {deviceName(d.user_agent) || t('Unknown')}{' '}
                {d.current && (
                  <Badge variant='secondary'>{t('Current device')}</Badge>
                )}
              </div>
              <div className='text-muted-foreground'>
                {d.ip || '—'} ·{' '}
                {t(
                  (
                    {
                      password: 'Password',
                      sms: 'SMS',
                      wechat: 'WeChat',
                      '2fa': 'Two-factor authentication',
                      passkey: 'Passkey',
                      impersonation: 'Acting administrator',
                    } as Record<string, string>
                  )[d.login_method] || d.login_method
                )}
              </div>
              <div className='text-muted-foreground'>
                {t('Last active')} {timestamp(d.last_active_at)} ·{' '}
                {t('Expires')} {timestamp(d.expires_at)}
              </div>
            </div>
            <Button
              size='sm'
              variant='outline'
              onClick={() =>
                setConfirm({
                  title: t('Sign out device'),
                  desc: `${deviceName(d.user_agent)} · ${d.ip}`,
                  method: 'DELETE',
                  url: `sessions/${encodeURIComponent(d.sid)}`,
                  current: d.current,
                })
              }
            >
              {t('Sign out')}
            </Button>
          </div>
        ))}
      </TitledCard>
      <TitledCard
        title={t('Panel access tokens')}
        description={t('Authorize scripts to call selected dashboard APIs.')}
        icon={<KeyRound size={18} />}
        action={
          <Button size='sm' onClick={() => setEditor('new')}>
            <Plus size={16} />
            {t('Create access token')}
          </Button>
        }
      >
        <QueryState query={tokens} />
        {tokens.isSuccess &&
          !tokens.data.items.length &&
          !tokens.data.legacy_ref && (
            <p className='text-muted-foreground py-4 text-sm'>
              {t('No panel access tokens')}
            </p>
          )}
        {tokens.data?.items.map((item) => (
          <div key={item.id} className='space-y-2 border-b py-3 last:border-0'>
            <div className='flex flex-wrap items-center gap-2'>
              <strong className='text-sm'>{item.name}</strong>
              <code className='text-xs'>••••{item.token_hint}</code>
              {item.expires_at <= Date.now() / 1000 && (
                <Badge variant='outline'>{t('Expired')}</Badge>
              )}
            </div>
            <div className='flex flex-wrap gap-1'>
              {item.scopes.map((s) => (
                <Badge key={s} variant='secondary'>
                  {t(scopeLabels[s] ?? s)}
                </Badge>
              ))}
            </div>
            <p className='text-muted-foreground text-xs'>
              {t('Expires')} {timestamp(item.expires_at)} · {t('Last used')}{' '}
              {item.last_used_at
                ? timestamp(item.last_used_at)
                : t('Never used')}
            </p>
            <div className='flex flex-wrap items-center gap-2'>
              <Button
                size='sm'
                variant='outline'
                onClick={() => setEditor(item)}
              >
                {t('Edit')}
              </Button>
              <Button
                size='sm'
                variant='outline'
                onClick={() => revokeToken(item.id, item.name)}
              >
                {t('Revoke')}
              </Button>
              <Link
                to='/my-audit'
                search={{ token: item.token_ref }}
                className='text-primary text-sm'
              >
                {t('Token activity')}
              </Link>
            </div>
          </div>
        ))}
        {tokens.data?.legacy_ref && (
          <div className='flex flex-wrap items-center gap-2 py-3'>
            <Badge variant='outline'>{t('Legacy access token')}</Badge>
            <Button
              variant='outline'
              size='sm'
              onClick={() => revokeToken('legacy', t('Legacy access token'))}
            >
              {t('Revoke')}
            </Button>
            <Link
              className='text-primary text-sm'
              to='/my-audit'
              search={{ token: tokens.data.legacy_ref }}
            >
              {t('Token activity')}
            </Link>
          </div>
        )}
      </TitledCard>
      {editor && (
        <TokenEditor
          item={editor === 'new' ? null : editor}
          close={() => setEditor(null)}
          saved={async (raw) => {
            setEditor(null)
            if (raw) setSecret(raw)
            await invalidate()
          }}
        />
      )}
      <Dialog
        open={!!secret}
        onOpenChange={(v) => {
          if (!v) setSecret('')
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t('Access token created')}</DialogTitle>
            <DialogDescription>
              {t('Copy this token now. It is shown only once.')}
            </DialogDescription>
          </DialogHeader>
          <Input aria-label={t('Panel access token')} readOnly value={secret} />
          <DialogFooter>
            <Button variant='outline' onClick={() => setSecret('')}>
              {t('Close')}
            </Button>
            <Button onClick={() => copyToClipboard(secret)}>{t('Copy')}</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
      {confirm && (
        <ConfirmDialog
          open
          onOpenChange={(v) => {
            if (!v && !revoke.isPending) setConfirm(null)
          }}
          title={confirm.title}
          desc={confirm.desc}
          destructive
          confirmText={t('Confirm')}
          isLoading={revoke.isPending}
          handleConfirm={() => revoke.mutate()}
        />
      )}
    </section>
  )
}

function TokenEditor({
  item,
  close,
  saved,
}: {
  item: PanelToken | null
  close: () => void
  saved: (raw?: string) => Promise<void>
}) {
  const { t } = useTranslation()
  const [name, setName] = useState(item?.name ?? '')
  const [scopes, setScopes] = useState<string[]>(item?.scopes ?? [])
  const [days, setDays] = useState('30')
  const mutation = useMutation({
    mutationFn: async () => {
      if (item) {
        await panelRequest('PATCH', `access_tokens/${item.id}`, {
          name: name.trim(),
          scopes,
        })
        await saved()
      } else {
        const data = await panelRequest<{ token: string }>(
          'POST',
          'access_tokens',
          {
            name: name.trim(),
            scopes,
            expires_at: Math.floor(Date.now() / 1000) + Number(days) * 86400,
          }
        )
        await saved(data.token)
      }
    },
  })
  return (
    <Dialog
      open
      onOpenChange={(v) => {
        if (!v && !mutation.isPending) close()
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>
            {t(item ? 'Edit access token' : 'Create access token')}
          </DialogTitle>
          <DialogDescription>
            {t('Choose the permissions this script needs.')}
          </DialogDescription>
        </DialogHeader>
        <form
          className='grid gap-4'
          onSubmit={(e) => {
            e.preventDefault()
            mutation.mutate()
          }}
        >
          <label className='grid gap-1 text-sm'>
            {t('Name')}
            <Input
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
              maxLength={64}
            />
          </label>
          {!item && (
            <label className='grid gap-1 text-sm'>
              {t('Validity')}
              <NativeSelect
                value={days}
                onChange={(e) => setDays(e.target.value)}
              >
                {[7, 30, 90, 365].map((d) => (
                  <NativeSelectOption key={d} value={d}>
                    {t('{{count}} days', { count: d })}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
            </label>
          )}
          <fieldset className='grid gap-2'>
            <legend className='mb-2 text-sm font-medium'>
              {t('Permissions')}
            </legend>
            {Object.entries(scopeLabels).map(([s, label]) => (
              <label className='flex items-center gap-2 text-sm' key={s}>
                <input
                  type='checkbox'
                  checked={scopes.includes(s)}
                  onChange={(e) =>
                    setScopes(
                      e.target.checked
                        ? [...scopes, s]
                        : scopes.filter((v) => v !== s)
                    )
                  }
                />
                {t(label)}
              </label>
            ))}
          </fieldset>
          {mutation.isError && (
            <p role='alert' className='text-destructive text-sm'>
              {mutation.error.message}
            </p>
          )}
          <DialogFooter>
            <Button
              variant='outline'
              type='button'
              onClick={close}
              disabled={mutation.isPending}
            >
              {t('Cancel')}
            </Button>
            <Button
              type='submit'
              disabled={!name.trim() || !scopes.length || mutation.isPending}
            >
              {t('Save')}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
