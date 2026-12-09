import { Check, KeyRound } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { PromptInputButton } from '@/components/ai-elements/prompt-input'
import {
  Popover,
  PopoverContent,
  PopoverHeader,
  PopoverTitle,
  PopoverTrigger,
} from '@/components/ui/popover'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import type { ApiKey } from '@/features/keys/types'

type Props = {
  keys: ApiKey[]
  selectedKeyId: number | null
  onChange: (id: number | null) => void
  isLoading?: boolean
  isError?: boolean
  onRetry?: () => void
}

export function StudioKeySelector({
  keys,
  selectedKeyId,
  onChange,
  isLoading = false,
  isError = false,
  onRetry,
}: Props) {
  const { t } = useTranslation()
  const selectedKey = keys.find((key) => key.id === selectedKeyId)

  if (isError) {
    return (
      <PromptInputButton
        aria-label={t('Failed to load API keys')}
        className='text-destructive hover:bg-destructive/10'
        onClick={onRetry}
        title={t('Failed to load API keys')}
        variant='ghost'
      >
        <KeyRound size={16} />
      </PromptInputButton>
    )
  }

  if (isLoading || keys.length === 0) {
    const label = isLoading
      ? t('Loading API keys')
      : t('Create an enabled API key to use Studio')

    return (
      <PromptInputButton
        aria-label={label}
        className='text-muted-foreground'
        disabled
        title={label}
        variant='ghost'
      >
        <KeyRound size={16} />
      </PromptInputButton>
    )
  }

  return (
    <Popover>
      <Tooltip>
        <TooltipTrigger
          render={
            <PopoverTrigger
              render={
                <PromptInputButton
                  aria-label={t('API key for Studio')}
                  className='text-muted-foreground hover:text-foreground hover:bg-muted/70 font-medium'
                  title={selectedKey?.name ?? t('Select an API key')}
                  variant='ghost'
                />
              }
            />
          }
        >
          <KeyRound size={16} />
        </TooltipTrigger>
        <TooltipContent>
          <p>{selectedKey?.name ?? t('API key for Studio')}</p>
        </TooltipContent>
      </Tooltip>

      <PopoverContent align='start' className='w-[min(92vw,320px)] p-3'>
        <PopoverHeader className='gap-0.5 px-1'>
          <PopoverTitle>{t('API key for Studio')}</PopoverTitle>
          <p className='text-muted-foreground truncate text-xs'>
            {selectedKey?.name ?? t('Select an API key')}
          </p>
        </PopoverHeader>

        <div className='flex flex-col gap-1'>
          {keys.map((key) => (
            <button
              aria-pressed={key.id === selectedKeyId}
              className='hover:bg-accent focus-visible:bg-accent focus-visible:ring-ring flex min-w-0 items-center gap-3 rounded-md px-2.5 py-2 text-left outline-none focus-visible:ring-2'
              key={key.id}
              onClick={() => onChange(key.id)}
              type='button'
            >
              <span className='flex min-w-0 flex-1 flex-col gap-1'>
                <span className='truncate text-sm font-medium'>{key.name}</span>
                <span className='text-muted-foreground truncate text-xs'>
                  {key.group || t('Auto group')}
                </span>
              </span>
              {key.id === selectedKeyId && (
                <Check
                  aria-hidden='true'
                  className='text-primary size-4 shrink-0'
                />
              )}
            </button>
          ))}
        </div>
      </PopoverContent>
    </Popover>
  )
}
