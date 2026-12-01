import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  buildImageRequest,
  DEFAULT_IMAGE_REQUEST_PROFILE,
} from './image-request-builder'

test('keeps the reference image when an older model has no request profile', () => {
  const options = {
    model: 'image-model',
    prompt: 'test',
    capabilities: null,
    parameterEnabled: {},
    parameterValues: {},
    image: 'reference',
  }
  assert.deepEqual(buildImageRequest(options), {
    model: 'image-model',
    prompt: 'test',
    image: 'reference',
  })
  const request = buildImageRequest({
    ...options,
    profile: { ...DEFAULT_IMAGE_REQUEST_PROFILE, referenceField: 'image_url' },
  })
  assert.equal(request.image_url, 'reference')
  assert.equal(request.image, undefined)
})
