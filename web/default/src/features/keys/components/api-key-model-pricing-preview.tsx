import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Input } from '@/components/ui/input'
import { usePricingData } from '@/features/pricing/hooks/use-pricing-data'
import { cn } from '@/lib/utils'

type ApiKeyModelPricingPreviewProps = {
  open: boolean
  group: string
  groups: string[]
}

function multiplierLabel(value: number) {
  return `${Number(value.toFixed(4))}×`
}

export function ApiKeyModelPricingPreview({
  open,
  group,
  groups,
}: ApiKeyModelPricingPreviewProps) {
  const { t } = useTranslation()
  const [search, setSearch] = useState('')
  const { models, groupRatio, isLoading, error } = usePricingData({
    enabled: open && groups.length > 0,
  })

  const rows = useMemo(() => {
    const normalizedSearch = search.trim().toLowerCase()
    return models.flatMap((model) => {
      const matchingGroups = groups.filter(
        (candidate) =>
          model.enable_groups.includes('all') ||
          model.enable_groups.includes(candidate)
      )
      if (matchingGroups.length === 0) return []
      if (
        normalizedSearch &&
        !model.model_name.toLowerCase().includes(normalizedSearch)
      ) {
        return []
      }

      return matchingGroups.map((candidate) => {
        const groupMultiplier = groupRatio[candidate] ?? 1
        const effectiveRatio = model.group_ratio?.[candidate] ?? 1
        const modelMultiplier = model.modelFactorsByGroup?.[candidate] ?? 1

        return {
          key: `${candidate}:${model.model_name}`,
          model: model.model_name,
          group: candidate,
          groupMultiplier,
          effectiveRatio,
          modelMultiplier,
        }
      })
    })
  }, [groupRatio, groups, models, search])
  const visibleModelCount = new Set(rows.map((row) => row.model)).size

  if (!open || !group || groups.length === 0) return null

  let content
  if (isLoading) {
    content = (
      <div className='text-muted-foreground py-6 text-center text-sm'>
        {t('Loading...')}
      </div>
    )
  } else if (error) {
    content = (
      <div className='text-muted-foreground py-6 text-center text-sm'>
        {t('Model information could not be loaded')}
      </div>
    )
  } else if (rows.length === 0) {
    content = (
      <div className='text-muted-foreground py-6 text-center text-sm'>
        {t('No models available for this group')}
      </div>
    )
  } else {
    content = (
      <div className='bg-background max-h-64 overflow-auto rounded-md border'>
        <table
          className={cn(
            'w-full text-left text-xs',
            group === 'auto' && 'min-w-[560px]'
          )}
        >
          <thead className='text-muted-foreground'>
            <tr>
              <th className='bg-background sticky top-0 z-10 border-b px-2.5 py-2 font-medium'>
                {t('Model')}
              </th>
              {group === 'auto' && (
                <th className='bg-background sticky top-0 z-10 border-b px-2.5 py-2 font-medium'>
                  {t('Group')}
                </th>
              )}
              <th className='bg-background sticky top-0 z-10 border-b px-2.5 py-2 font-medium'>
                {t('Group multiplier')}
              </th>
              <th className='bg-background sticky top-0 z-10 border-b px-2.5 py-2 font-medium'>
                {t('Model multiplier')}
              </th>
              <th className='bg-background sticky top-0 z-10 border-b px-2.5 py-2 font-medium'>
                {t('Effective multiplier')}
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.map((row) => (
              <tr key={row.key} className='border-t'>
                <td
                  className='max-w-44 truncate px-2.5 py-2 font-medium'
                  title={row.model}
                >
                  {row.model}
                </td>
                {group === 'auto' && (
                  <td className='text-muted-foreground px-2.5 py-2'>
                    {row.group}
                  </td>
                )}
                <td className='px-2.5 py-2 tabular-nums'>
                  {multiplierLabel(row.groupMultiplier)}
                </td>
                <td className='px-2.5 py-2 tabular-nums'>
                  {multiplierLabel(row.modelMultiplier)}
                </td>
                <td className='px-2.5 py-2 tabular-nums'>
                  <span>{multiplierLabel(row.effectiveRatio)}</span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    )
  }

  return (
    <section className='bg-muted/20 overflow-hidden rounded-lg border'>
      <div className='flex flex-wrap items-center justify-between gap-2 border-b px-3 py-2.5'>
        <div className='min-w-0'>
          <div className='text-sm font-medium'>
            {t('Available models and multipliers')}
          </div>
          <div className='text-muted-foreground mt-0.5 text-xs'>
            {group === 'auto'
              ? t(
                  'Models and multipliers are listed for each Auto routing group'
                )
              : t(
                  'Models available to this key and their effective multipliers'
                )}
          </div>
        </div>
        <span className='text-muted-foreground text-xs tabular-nums'>
          {t('{{count}} models', { count: visibleModelCount })}
        </span>
      </div>

      <div className='p-3'>
        <Input
          value={search}
          onChange={(event) => setSearch(event.target.value)}
          placeholder={t('Search models')}
          className='bg-background mb-2 h-8 text-sm'
          aria-label={t('Search models')}
        />

        {content}
      </div>
    </section>
  )
}
