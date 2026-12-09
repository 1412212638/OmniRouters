import { Select as SelectPrimitive } from '@base-ui/react/select'
import { UnfoldMoreIcon, Tick02Icon } from '@hugeicons/core-free-icons'
import { HugeiconsIcon } from '@hugeicons/react'
import * as React from 'react'

import { usePortalContainer } from '@/components/ui/portal-container'
import { cn } from '@/lib/utils'

type NativeSelectProps = Omit<React.ComponentProps<'select'>, 'size' | 'children'> & {
  size?: 'sm' | 'default'
  children: React.ReactNode
}

const NativeSelect = React.forwardRef<HTMLButtonElement, NativeSelectProps>(
  function NativeSelect(
    {
      className,
      size = 'default',
      children,
      value,
      defaultValue,
      onChange,
      onBlur,
      onFocus,
      onKeyDown,
      id,
      name,
      required,
      disabled,
      multiple,
      ...props
    },
    ref
  ) {
    const container = usePortalContainer()
    const selectedValue = value == null ? undefined : String(value)
    const initialValue = defaultValue == null ? undefined : String(defaultValue)

    return (
      <SelectPrimitive.Root
        value={selectedValue}
        defaultValue={initialValue}
        name={name}
        required={required}
        disabled={disabled}
        onValueChange={(nextValue) => {
          if (!onChange || nextValue == null) return

          const target = { value: nextValue, name: name ?? '' }
          onChange({ target, currentTarget: target } as React.ChangeEvent<HTMLSelectElement>)
        }}
      >
        <div
          className={cn(
            'group/native-select relative w-fit has-[[data-disabled]]:opacity-50',
            className
          )}
          data-slot='native-select-wrapper'
          data-size={size}
        >
          <SelectPrimitive.Trigger
            ref={ref}
            id={id}
            data-slot='native-select'
            data-size={size}
            className={cn(
              'border-input selection:bg-primary selection:text-primary-foreground placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-ring/50 aria-invalid:border-destructive aria-invalid:ring-destructive/20 dark:bg-input/30 dark:hover:bg-input/50 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40 flex h-8 w-full min-w-0 items-center justify-between gap-2 rounded-lg border bg-transparent py-1 pr-2.5 pl-2.5 text-left text-sm transition-colors outline-none select-none focus-visible:ring-3 disabled:pointer-events-none disabled:cursor-not-allowed aria-invalid:ring-3 data-[size=sm]:h-7 data-[size=sm]:rounded-md data-[size=sm]:py-0.5',
              props['aria-invalid'] &&
                'border-destructive ring-destructive/20 dark:border-destructive/50 dark:ring-destructive/40'
            )}
            onBlur={onBlur as unknown as React.FocusEventHandler<HTMLButtonElement>}
            onFocus={onFocus as unknown as React.FocusEventHandler<HTMLButtonElement>}
            onKeyDown={onKeyDown as unknown as React.KeyboardEventHandler<HTMLButtonElement>}
            aria-invalid={props['aria-invalid']}
            aria-label={props['aria-label']}
            aria-labelledby={props['aria-labelledby']}
            aria-describedby={props['aria-describedby']}
            aria-required={props['aria-required']}
            title={props.title}
          >
            <SelectPrimitive.Value className='min-w-0 flex-1 truncate' />
            <SelectPrimitive.Icon>
              <HugeiconsIcon
                icon={UnfoldMoreIcon}
                strokeWidth={2}
                className='text-muted-foreground size-4'
              />
            </SelectPrimitive.Icon>
          </SelectPrimitive.Trigger>
          <SelectPrimitive.Portal container={container}>
            <SelectPrimitive.Positioner side='bottom' sideOffset={4} className='isolate z-50'>
              <SelectPrimitive.Popup className='bg-popover text-popover-foreground ring-foreground/10 data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:zoom-out-95 relative z-50 max-h-(--available-height) min-w-(--anchor-width) origin-(--transform-origin) overflow-x-hidden overflow-y-auto rounded-lg p-1 shadow-md ring-1 duration-100'>
                <SelectPrimitive.List>{children}</SelectPrimitive.List>
              </SelectPrimitive.Popup>
            </SelectPrimitive.Positioner>
          </SelectPrimitive.Portal>
        </div>
      </SelectPrimitive.Root>
    )
  }
)

function NativeSelectOption({
  className,
  value,
  children,
  ...props
}: React.ComponentProps<'option'>) {
  if (value == null) return null

  return (
    <SelectPrimitive.Item
      data-slot='native-select-option'
      value={String(value)}
      disabled={props.disabled}
      className={cn(
        'focus:bg-accent focus:text-accent-foreground relative flex w-full cursor-default items-center rounded-md py-1.5 pr-8 pl-2 text-sm outline-hidden select-none data-disabled:pointer-events-none data-disabled:opacity-50',
        className
      )}
    >
      <SelectPrimitive.ItemText className='flex-1 truncate'>
        {children}
      </SelectPrimitive.ItemText>
      <SelectPrimitive.ItemIndicator className='pointer-events-none absolute right-2 flex size-4 items-center justify-center'>
        <HugeiconsIcon icon={Tick02Icon} strokeWidth={2} />
      </SelectPrimitive.ItemIndicator>
    </SelectPrimitive.Item>
  )
}

function NativeSelectOptGroup({ children }: React.ComponentProps<'optgroup'>) {
  return <SelectPrimitive.Group>{children}</SelectPrimitive.Group>
}

export { NativeSelect, NativeSelectOptGroup, NativeSelectOption }
