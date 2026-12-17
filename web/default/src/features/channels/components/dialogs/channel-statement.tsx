import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { z } from 'zod'

import { Button } from '@/components/ui/button'
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import {
  ADMIN_PERMISSION_ACTIONS,
  ADMIN_PERMISSION_RESOURCES,
  hasPermission,
} from '@/lib/admin-permissions'
import { useAuthStore } from '@/stores/auth-store'

import { saveStatement, type Statement } from '../../lib/channel-finance'

const amount = z
  .string()
  .regex(/^\d+(\.\d{1,8})?$/)
  .refine((x) => Number(x) <= 1e12)
const schema = z
  .object({
    amount: z.union([amount, z.literal('')]),
    refund: amount,
    note: z.string().max(1000),
    status: z.enum(['pending', 'matched', 'difference']),
  })
  .refine(
    (v) => v.amount !== '' || (v.status === 'pending' && Number(v.refund) === 0)
  )

export function StatementEditor(props: {
  id: number
  month: string
  bill?: Statement
  currency: string
}) {
  const { t } = useTranslation()
  const client = useQueryClient()
  const user = useAuthStore((s) => s.auth.user)
  const editable = hasPermission(
    user,
    ADMIN_PERMISSION_RESOURCES.CHANNEL,
    ADMIN_PERMISSION_ACTIONS.WRITE
  )
  const bill = props.bill
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: {
      amount: bill?.amount ?? '',
      refund: bill?.refund ?? '0',
      note: bill?.note ?? '',
      status: bill?.status ?? 'pending',
    },
  })
  const revision = bill?.revision ?? 0
  const mutation = useMutation({
    mutationFn: (values: z.infer<typeof schema>) =>
      saveStatement(props.id, props.month, {
        ...values,
        revision,
        amount: values.amount || null,
      }),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ['channel-finance'] })
      toast.success(t('Statement saved'))
    },
  })
  return (
    <form onSubmit={form.handleSubmit((v) => mutation.mutate(v))}>
      <fieldset disabled={!editable || mutation.isPending}>
        <FieldGroup className='grid gap-3 sm:grid-cols-3'>
          <Field>
            <FieldLabel htmlFor='supplier-amount'>
              {t('Supplier bill before refunds')} ({props.currency})
            </FieldLabel>
            <Input
              id='supplier-amount'
              inputMode='decimal'
              {...form.register('amount')}
            />
          </Field>
          <Field>
            <FieldLabel htmlFor='supplier-refund'>
              {t('Supplier refunds')}
            </FieldLabel>
            <Input
              id='supplier-refund'
              inputMode='decimal'
              {...form.register('refund')}
            />
          </Field>
          <Field>
            <FieldLabel htmlFor='supplier-status'>
              {t('Reconciliation')}
            </FieldLabel>
            <NativeSelect
              id='supplier-status'
              value={form.watch('status')}
              onChange={(e) =>
                form.setValue('status', e.target.value as Statement['status'], {
                  shouldDirty: true,
                })
              }
            >
              <NativeSelectOption value='pending'>
                {t('Pending reconciliation')}
              </NativeSelectOption>
              <NativeSelectOption value='matched'>
                {t('Reconciled')}
              </NativeSelectOption>
              <NativeSelectOption value='difference'>
                {t('Discrepancy')}
              </NativeSelectOption>
            </NativeSelect>
          </Field>
          <Field className='sm:col-span-2'>
            <Input
              aria-label={t('Notes')}
              placeholder={t('Notes')}
              {...form.register('note')}
            />
          </Field>
          {editable && (
            <Button type='submit' disabled={!form.formState.isDirty}>
              {t('Save statement')}
            </Button>
          )}
        </FieldGroup>
      </fieldset>
      {Object.keys(form.formState.errors).length > 0 && (
        <p role='alert' className='text-destructive'>
          {t('Enter a valid supplier bill and refund to reconcile.')}
        </p>
      )}
      {mutation.isError && (
        <p role='alert' className='text-destructive'>
          {mutation.error.message}
        </p>
      )}
    </form>
  )
}
