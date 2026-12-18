import assert from 'node:assert/strict'
import { test } from 'node:test'

import { channelSchema } from '../../types'
import {
  channelFormSchema,
  transformChannelToFormDefaults,
  transformFormDataToCreatePayload,
  transformFormDataToUpdatePayload,
} from '../channel-form'

test('channel polling concurrency round-trips independently of the delay', () => {
  const channel = channelSchema.parse({
    id: 1,
    type: 1,
    name: 'Polling',
    key: '',
    status: 1,
    response_time: 0,
    created_time: 0,
    test_time: 0,
    balance_updated_time: 0,
    models: 'example',
    settings: JSON.stringify({ disable_task_polling_sleep: true }),
  })
  const form = transformChannelToFormDefaults(channel)
  assert.equal(form.task_polling_concurrency, 1)
  form.task_polling_concurrency = 8
  const created = transformFormDataToCreatePayload(form).channel
  const edited = transformChannelToFormDefaults({
    ...channel,
    settings: created.settings ?? '{}',
  })
  assert.equal(edited.task_polling_concurrency, 8)
  assert.equal(edited.disable_task_polling_sleep, true)
  const saved = transformFormDataToUpdatePayload(
    { ...edited, task_polling_concurrency: 1 },
    channel.id
  )
  const reset = transformChannelToFormDefaults({
    ...channel,
    settings: saved.settings ?? '{}',
  })
  assert.equal(reset.task_polling_concurrency, 1)
  assert.equal(reset.disable_task_polling_sleep, true)
  for (const n of [0, 1.5, 33]) {
    const result = channelFormSchema.safeParse({
      ...edited,
      task_polling_concurrency: n,
    })
    assert.ok(
      result.error?.issues.some((e) => e.path[0] === 'task_polling_concurrency')
    )
  }
})
