import { useQuery } from '@tanstack/react-query'
import { useId, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Field, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from '@/components/ui/table'
import { useAuthStore } from '@/stores/auth-store'

import { getOrganizationPricing } from './api'
import { QueryState } from './list-controls'
import type { Organization } from './types'

export function OrganizationGroupField({
  org,
  value,
  change,
}: {
  org: Organization
  value: string
  change: (value: string) => void
}) {
  const { t } = useTranslation()
  const id = useId()
  const groups = [org.group, ...(org.extra_groups ?? [])]
  return (
    <Field>
      <FieldLabel htmlFor={id}>{t('Group')}</FieldLabel>
      <NativeSelect
        id={id}
        value={value || org.group}
        onChange={(e) => change(e.target.value)}
      >
        {value && !groups.includes(value) && (
          <NativeSelectOption disabled value={value}>
            {value} · {t('Unavailable')}
          </NativeSelectOption>
        )}
        {groups.map((g) => (
          <NativeSelectOption key={g} value={g}>
            {g}
            {g === org.group ? ` · ${t('Default')}` : ''}
          </NativeSelectOption>
        ))}
      </NativeSelect>
    </Field>
  )
}

export function OrganizationPricing({ id }: { id: number }) {
  const { t } = useTranslation()
  const user = useAuthStore((s) => s.auth.user?.id)
  const query = useQuery({
    queryKey: ['organization-pricing', user, id],
    queryFn: () => getOrganizationPricing(id),
  })
  const [selected, setSelected] = useState('')
  const [search, setSearch] = useState('')
  const group = query.data?.find((g) => g.name === selected) ?? query.data?.[0]
  const models =
    group?.models.filter((m) =>
      m.name.toLowerCase().includes(search.trim().toLowerCase())
    ) ?? []
  const [limit, setLimit] = useState(50)
  return (
    <Card>
      <CardHeader>
        <CardTitle>{t('Groups and pricing')}</CardTitle>
      </CardHeader>
      <CardContent className='grid gap-4'>
        <QueryState query={query} />
        {group && (
          <>
            <div className='org-filter flex flex-wrap items-center gap-3'>
              <NativeSelect
                aria-label={t('Group')}
                value={group.name}
                onChange={(e) => {
                  setSelected(e.target.value)
                  setLimit(50)
                }}
              >
                {query.data?.map((g, i) => (
                  <NativeSelectOption key={g.name} value={g.name}>
                    {g.name}
                    {i === 0 ? ` · ${t('Default')}` : ''}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
              <Badge variant='outline'>
                {t('Group Ratio')} ×{group.ratio}
              </Badge>
              <Input
                aria-label={t('Search models')}
                placeholder={t('Search models')}
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value)
                  setLimit(50)
                }}
                className='w-full sm:ml-auto sm:max-w-64'
              />
            </div>
            {models.length ? (
              <Table>
                <TableHeader>
                  <TableRow>
                    {[
                      'Model',
                      'Model pricing multiplier',
                      'Discount',
                      'Effective ratio',
                    ].map((k) => (
                      <TableHead key={k}>{t(k)}</TableHead>
                    ))}
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {models.slice(0, limit).map((m) => (
                    <TableRow key={m.name}>
                      <TableCell className='wrap-anywhere whitespace-normal'>
                        {m.name}{' '}
                        {m.exclusive && (
                          <Badge variant='secondary'>
                            {t('Organization rate')}
                          </Badge>
                        )}
                      </TableCell>
                      <TableCell>×{m.factor}</TableCell>
                      <TableCell>
                        {m.factor < 1 ? (
                          <Badge
                            variant='outline'
                            className='border-teal-600/25 bg-teal-500/10 text-teal-800 dark:text-teal-300'
                          >
                            {m.factor === 0
                              ? t('Free pricing')
                              : t('Model discount badge', {
                                  percent: Number(
                                    ((1 - m.factor) * 100).toFixed(2)
                                  ),
                                  fold: Number((m.factor * 10).toFixed(2)),
                                })}
                          </Badge>
                        ) : (
                          '—'
                        )}
                      </TableCell>
                      <TableCell>
                        ×{Number((group.ratio * m.factor).toPrecision(12))}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            ) : (
              <p className='text-muted-foreground text-sm'>
                {t('No models found')}
              </p>
            )}
            {limit < models.length && (
              <Button variant='outline' onClick={() => setLimit((v) => v + 50)}>
                {t('Show more')}
              </Button>
            )}
          </>
        )}
      </CardContent>
    </Card>
  )
}
