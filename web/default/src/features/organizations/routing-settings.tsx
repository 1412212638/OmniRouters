import { useMutation, useQueryClient } from '@tanstack/react-query'
import { SlidersHorizontal, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  Field,
  FieldGroup,
  FieldLabel,
  FieldSet,
  FieldLegend,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { api } from '@/lib/api'

import { QueryState } from './list-controls'
import { usePlatformData, type PlatformOrganization } from './platform-api'

export function RoutingSettings({ org }: { org: PlatformOrganization }) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  return (
    <>
      <Button variant='outline' size='sm' onClick={() => setOpen(true)}>
        <SlidersHorizontal />
        {t('Groups and pricing')}
      </Button>
      {open && <RoutingEditor org={org} close={() => setOpen(false)} />}
    </>
  )
}

type Rule = { id: number; group: string; model: string; factor: string }

function RoutingEditor({
  org,
  close,
}: {
  org: PlatformOrganization
  close: () => void
}) {
  const { t } = useTranslation()
  const client = useQueryClient()
  const opts = usePlatformData<{
    groups: string[]
    models: Record<string, string[]>
  }>(`/${org.id}/routing-options`)
  const [revision] = useState(org.routing_revision ?? 0)
  const [group, setGroup] = useState(org.group)
  const [extra, setExtra] = useState<string[]>(org.extra_groups ?? [])
  const [rules, setRules] = useState<Rule[]>(() => {
    const rows: Rule[] = []
    for (const [g, models] of Object.entries(org.model_ratios ?? {})) {
      for (const [model, factor] of Object.entries(models)) {
        rows.push({ id: rows.length, group: g, model, factor: String(factor) })
      }
    }
    return rows
  })
  const allowed = [group, ...extra.filter((g) => g !== group)]
  const validGroups = opts.data?.groups ?? []
  function change(id: number, fields: Partial<Rule>) {
    setRules((rows) => rows.map((r) => (r.id === id ? { ...r, ...fields } : r)))
  }
  const save = useMutation({
    mutationFn: async () => {
      const modelRatios: Record<string, Record<string, number>> = Object.create(
        null
      )
      for (const rule of rules) {
        const name = rule.model.trim()
        const factor = Number(rule.factor)
        if (
          !allowed.includes(rule.group) ||
          !name ||
          !rule.factor.trim() ||
          !Number.isFinite(factor) ||
          factor < 0
        ) {
          throw new Error(
            t('Check the group, model and multiplier for each rule.')
          )
        }
        modelRatios[rule.group] ??= Object.create(null)
        if (Object.hasOwn(modelRatios[rule.group], name)) {
          throw new Error(
            t('Each model can have one organization rate per group.')
          )
        }
        modelRatios[rule.group][name] = factor
      }
      const { data } = await api.patch(
        `/api/admin/organizations/${org.id}/routing`,
        {
          group,
          extra_groups: allowed.slice(1),
          model_ratios: modelRatios,
          routing_revision: revision,
        }
      )
      if (!data.success) throw new Error(data.message || t('Request failed'))
    },
    onSuccess: async () => {
      await client.invalidateQueries({
        predicate: (q) => {
          const root = String(q.queryKey[0])
          return (
            root === 'platform-organizations' ||
            root.startsWith('organization') ||
            ['user-groups', 'user-models', 'keys', 'pricing'].includes(root)
          )
        },
      })
      toast.success(t('Saved'))
      close()
    },
  })
  return (
    <Dialog
      open
      onOpenChange={(v) => {
        if (!v && !save.isPending) close()
      }}
    >
      <DialogContent className='max-h-[90dvh] overflow-y-auto sm:max-w-2xl'>
        <DialogHeader>
          <DialogTitle>
            {t('Groups and pricing')} · {org.name}
          </DialogTitle>
          <DialogDescription>
            {t(
              'Keys on the previous default move to the new default. Removing an extra group blocks keys that use it.'
            )}
          </DialogDescription>
        </DialogHeader>
        <QueryState query={opts} />
        {opts.isSuccess && (
          <form
            className='grid gap-5'
            onSubmit={(e) => {
              e.preventDefault()
              save.mutate()
            }}
          >
            <FieldGroup>
              <Field>
                <FieldLabel htmlFor='org-default-group'>
                  {t('Default routing group')}
                </FieldLabel>
                <NativeSelect
                  id='org-default-group'
                  value={group}
                  onChange={(e) => {
                    setGroup(e.target.value)
                    setExtra(extra.filter((g) => g !== e.target.value))
                  }}
                >
                  {!validGroups.includes(group) && (
                    <NativeSelectOption disabled value={group}>
                      {group}
                    </NativeSelectOption>
                  )}
                  {validGroups.map((g) => (
                    <NativeSelectOption key={g} value={g}>
                      {g}
                    </NativeSelectOption>
                  ))}
                </NativeSelect>
              </Field>
              <FieldSet>
                <FieldLegend>{t('Extra usable groups')}</FieldLegend>
                <div className='flex flex-wrap gap-x-4 gap-y-2'>
                  {[...new Set([...validGroups, ...extra])]
                    .filter((g) => g !== group)
                    .map((g) => (
                      <label
                        key={g}
                        className='inline-flex items-center gap-2 text-sm'
                      >
                        <Checkbox
                          checked={extra.includes(g)}
                          onCheckedChange={(on) =>
                            setExtra((cur) =>
                              on ? [...cur, g] : cur.filter((x) => x !== g)
                            )
                          }
                        />
                        {g}
                      </label>
                    ))}
                </div>
              </FieldSet>
            </FieldGroup>
            <FieldSet>
              <FieldLegend>{t('Organization model rates')}</FieldLegend>
              <p className='text-muted-foreground text-sm'>
                {t(
                  'An organization rate replaces the general model multiplier in this group.'
                )}
              </p>
              {rules.map((rule) => (
                <div
                  key={rule.id}
                  className='grid items-end gap-2 sm:grid-cols-[minmax(6rem,1fr)_minmax(9rem,2fr)_6rem_auto]'
                >
                  <Field>
                    <FieldLabel htmlFor={`org-rule-group-${rule.id}`}>
                      {t('Group')}
                    </FieldLabel>
                    <NativeSelect
                      id={`org-rule-group-${rule.id}`}
                      value={rule.group}
                      onChange={(e) =>
                        change(rule.id, { group: e.target.value })
                      }
                    >
                      {!allowed.includes(rule.group) && (
                        <NativeSelectOption disabled value={rule.group}>
                          {rule.group} · {t('Unavailable')}
                        </NativeSelectOption>
                      )}
                      {allowed.map((g) => (
                        <NativeSelectOption key={g} value={g}>
                          {g}
                        </NativeSelectOption>
                      ))}
                    </NativeSelect>
                  </Field>
                  <Field>
                    <FieldLabel htmlFor={`org-model-${rule.id}`}>
                      {t('Model')}
                    </FieldLabel>
                    <Input
                      required
                      id={`org-model-${rule.id}`}
                      list={`org-model-list-${rule.id}`}
                      maxLength={255}
                      value={rule.model}
                      onChange={(e) =>
                        change(rule.id, { model: e.target.value })
                      }
                    />
                    <datalist id={`org-model-list-${rule.id}`}>
                      {(opts.data.models[rule.group] ?? []).map((m) => (
                        <option key={m} value={m} />
                      ))}
                    </datalist>
                  </Field>
                  <Field>
                    <FieldLabel htmlFor={`org-factor-${rule.id}`}>
                      {t('Multiplier')}
                    </FieldLabel>
                    <Input
                      required
                      id={`org-factor-${rule.id}`}
                      type='number'
                      min={0}
                      step='any'
                      value={rule.factor}
                      onChange={(e) =>
                        change(rule.id, { factor: e.target.value })
                      }
                    />
                  </Field>
                  <Button
                    type='button'
                    variant='ghost'
                    size='icon'
                    aria-label={t('Delete')}
                    onClick={() =>
                      setRules((rows) => rows.filter((r) => r.id !== rule.id))
                    }
                  >
                    <Trash2 />
                  </Button>
                </div>
              ))}
              <Button
                className='w-fit'
                type='button'
                variant='outline'
                size='sm'
                onClick={() =>
                  setRules((rows) => [
                    ...rows,
                    {
                      id: (rows.at(-1)?.id ?? -1) + 1,
                      group,
                      model: '',
                      factor: '1',
                    },
                  ])
                }
              >
                {t('Add rule')}
              </Button>
            </FieldSet>
            {save.isError && (
              <p role='alert' className='text-destructive text-sm'>
                {save.error.message}
              </p>
            )}
            <DialogFooter>
              <Button
                type='button'
                variant='outline'
                disabled={save.isPending}
                onClick={close}
              >
                {t('Cancel')}
              </Button>
              <Button
                type='submit'
                disabled={save.isPending || !validGroups.includes(group)}
              >
                {t('Save changes')}
              </Button>
            </DialogFooter>
          </form>
        )}
      </DialogContent>
    </Dialog>
  )
}
