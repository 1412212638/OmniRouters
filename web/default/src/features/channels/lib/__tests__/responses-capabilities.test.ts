import assert from 'node:assert/strict'
import { test } from 'node:test'
import { channelSchema } from '../../types'
import { transformChannelToFormDefaults, transformFormDataToCreatePayload } from '../channel-form'

test('Responses capabilities distinguish automatic, generation only, and selected operations', () => {
  const channel = channelSchema.parse({id: 1, type: 1, name: 'A', key: '', status: 1, response_time: 0, created_time: 0, test_time: 0, balance_updated_time: 0})
  for (const type of [1, 3]) {
    for (const capabilities of [null, [], ['retrieve', 'background']]) {
      const form = transformChannelToFormDefaults({...channel, type, settings: JSON.stringify({responses_operations: capabilities})})
      assert.deepEqual(form.responses_operations, capabilities)
      const payload = transformFormDataToCreatePayload(form).channel
      assert.deepEqual(JSON.parse(payload.settings!).responses_operations, capabilities ?? undefined)
      const changed = transformFormDataToCreatePayload({...form, type: 14}).channel
      assert.equal(JSON.parse(changed.settings!).responses_operations, undefined)
    }
  }
})
