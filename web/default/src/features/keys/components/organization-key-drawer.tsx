import { useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import {
  Field,
  FieldDescription,
  FieldGroup,
  FieldLabel,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import {
  Sheet,
  SheetClose,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { getOrganization } from '@/features/organizations/api'
import { QueryState } from '@/features/organizations/list-controls'
import { OrganizationGroupField } from '@/features/organizations/organization-pricing'
import { useActiveOrganizationId } from '@/features/organizations/workspace-store'
import { useAuthStore } from '@/stores/auth-store'

import { createApiKey, updateApiKey } from '../api'
import type { ApiKey, ApiKeyFormData } from '../types'
import { useApiKeys } from './api-keys-provider'

export function OrganizationKeyDrawer({
  open,
  onOpenChange,
  currentRow,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  currentRow?: ApiKey
}) {
  const { t } = useTranslation()
  const { triggerRefresh } = useApiKeys()
  const [name, setName] = useState('')
  const orgId = useActiveOrganizationId()
  const user = useAuthStore((s) => s.auth.user?.id)
  const org = useQuery({
    queryKey: ['organization', user, orgId],
    queryFn: () => getOrganization(orgId as number),
    enabled: open && !!orgId,
  })
  const [group, setGroup] = useState('')
  const [saving, setSaving] = useState(false)
  useEffect(() => {
    if (open) {
      setName(currentRow?.name ?? '')
      setGroup(currentRow?.group ?? '')
    }
  }, [open, currentRow?.id, currentRow?.name, currentRow?.group])

  const save = async () => {
    const value = name.trim()
    if (!value || saving || !org.data) return
    setSaving(true)
    try {
      const payload = {
        name: value,
        group: group || org.data.organization.group,
      } as ApiKeyFormData
      const response = currentRow
        ? await updateApiKey({ ...payload, id: currentRow.id })
        : await createApiKey(payload)
      if (!response.success) {
        throw new Error(response.message || t('Request failed'))
      }
      toast.success(t(currentRow ? 'Key updated' : 'Organization key created'))
      triggerRefresh()
      onOpenChange(false)
    } catch (error) {
      toast.error(error instanceof Error ? error.message : t('Request failed'))
    } finally {
      setSaving(false)
    }
  }

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>
            {t(currentRow ? 'Update API Key' : 'Create API Key')}
          </SheetTitle>
          <SheetDescription>
            {t('Keys created here charge the organization balance.')}
          </SheetDescription>
        </SheetHeader>
        <FieldGroup className='p-4'>
          <Field>
            <FieldLabel htmlFor='organization-key-name'>
              {t('Key name')}
            </FieldLabel>
            <Input
              id='organization-key-name'
              value={name}
              maxLength={50}
              onChange={(event) => setName(event.target.value)}
              onKeyDown={(event) => {
                if (event.key === 'Enter') {
                  event.preventDefault()
                  void save()
                }
              }}
            />
            <FieldDescription>
              {t(
                'Members share the organization balance according to their role and monthly limit.'
              )}
            </FieldDescription>
          </Field>
          <QueryState query={org} />
          {org.data && (
            <OrganizationGroupField
              org={org.data.organization}
              value={group}
              change={setGroup}
            />
          )}
        </FieldGroup>
        <SheetFooter>
          <SheetClose render={<Button variant='outline' />}>
            {t('Close')}
          </SheetClose>
          <Button
            onClick={() => void save()}
            disabled={!name.trim() || saving || !org.data}
          >
            {saving ? t('Saving...') : t('Save changes')}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}
