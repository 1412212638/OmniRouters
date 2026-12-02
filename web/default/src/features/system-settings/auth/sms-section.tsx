import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'

import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useUpdateOption } from '../hooks/use-update-option'

const templates = {
  register: 'Registration template ID',
  login: 'Login template ID',
  reset: 'Password reset template ID',
  bind: 'New number template ID',
  old: 'Original number template ID',
} as const
const defaults = {
  enabled: false,
  region: 'ap-guangzhou',
  sign: '',
  app_id: '',
  daily_limit: 500,
  templates: { register: '', login: '', reset: '', bind: '', old: '' },
}
function loadConfig(raw: string): typeof defaults {
  try {
    const cfg = JSON.parse(raw)
    return {
      ...defaults,
      ...cfg,
      templates: { ...defaults.templates, ...cfg.templates },
    }
  } catch {
    return defaults
  }
}
export function SMSSection({
  raw,
  configured = false,
}: {
  raw: string
  configured?: boolean
}) {
  const { t } = useTranslation()
  const [config, set] = useState(() => loadConfig(raw))
  const [secretId, setSecretId] = useState('')
  const [secretKey, setSecretKey] = useState('')
  const update = useUpdateOption()
  return (
    <SettingsSection title={t('Tencent Cloud SMS')}>
      <SettingsPageFormActions
        onSave={() =>
          update.mutate(
            {
              key: 'TencentSMSConfig',
              value: JSON.stringify(config),
              ...(secretId &&
                secretKey && {
                  sms_secret_id: secretId,
                  sms_secret_key: secretKey,
                }),
            },
            {
              onSuccess: (result) => {
                if (result.success) {
                  setSecretId('')
                  setSecretKey('')
                }
              },
            }
          )
        }
        isSaving={update.isPending}
        isSaveDisabled={
          Boolean(secretId) !== Boolean(secretKey) ||
          (config.enabled && !configured && !secretId)
        }
      />
      <div className='space-y-5'>
        <div className='flex items-center gap-3'>
          <Switch
            id='sms-enabled'
            checked={config.enabled}
            onCheckedChange={(enabled) => set({ ...config, enabled })}
          />
          <Label htmlFor='sms-enabled'>
            {t('Enable mobile account access')}
          </Label>
        </div>
        <p className='text-muted-foreground text-sm'>
          {t(
            configured
              ? 'SMS credentials are configured. Enter both values to replace them.'
              : 'Enter your Tencent Cloud SecretId and SecretKey to enable SMS.'
          )}
        </p>
        <div className='grid gap-4 sm:grid-cols-2'>
          <div className='space-y-2'>
            <Label htmlFor='sms-secret-id'>SecretId</Label>
            <Input
              id='sms-secret-id'
              type='password'
              autoComplete='new-password'
              value={secretId}
              onChange={(e) => setSecretId(e.target.value.trim())}
            />
          </div>
          <div className='space-y-2'>
            <Label htmlFor='sms-secret-key'>SecretKey</Label>
            <Input
              id='sms-secret-key'
              type='password'
              autoComplete='new-password'
              value={secretKey}
              onChange={(e) => setSecretKey(e.target.value.trim())}
            />
          </div>
          {(
            [
              ['app_id', 'SDK App ID'],
              ['region', 'Region'],
              ['sign', 'Approved SMS signature'],
            ] as const
          ).map(([key, label]) => (
            <div key={key} className='space-y-2'>
              <Label htmlFor={`sms-${key}`}>{t(label)}</Label>
              <Input
                id={`sms-${key}`}
                value={config[key]}
                onChange={(e) =>
                  set({ ...config, [key]: e.target.value.trim() })
                }
              />
            </div>
          ))}
          <div className='space-y-2'>
            <Label htmlFor='sms-budget'>{t('Site daily SMS limit')}</Label>
            <Input
              id='sms-budget'
              type='number'
              min={1}
              max={1000000}
              value={config.daily_limit}
              onChange={(e) =>
                set({ ...config, daily_limit: Number(e.target.value) })
              }
            />
          </div>
          {Object.entries(templates).map(([key, label]) => (
            <div key={key} className='space-y-2'>
              <Label htmlFor={`template-${key}`}>{t(label)}</Label>
              <Input
                id={`template-${key}`}
                inputMode='numeric'
                value={config.templates[key as keyof typeof templates]}
                onChange={(e) =>
                  set({
                    ...config,
                    templates: {
                      ...config.templates,
                      [key]: e.target.value.trim(),
                    },
                  })
                }
              />
            </div>
          ))}
        </div>
      </div>
    </SettingsSection>
  )
}
