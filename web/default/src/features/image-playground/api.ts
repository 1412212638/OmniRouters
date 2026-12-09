import { api } from '@/lib/api'
import { STUDIO_KEY_HEADER } from '@/features/studio-key/constants'

export const IMAGE_PLAYGROUND_ENDPOINTS = {
  GENERATIONS: '/pg/images/generations',
  EDITS: '/pg/images/edits',
  SOURCE: '/pg/images/source',
  USER_MODELS: '/api/user/models',
  USER_GROUPS: '/api/user/self/groups',
  MODEL_CAPABILITIES: '/api/user/image-model-capabilities',
} as const

export type ImageRequestPayload = {
  model: string
  group?: string
  prompt: string
  [key: string]: unknown
}

export type ImageRequestMode = 'auto' | 'generations' | 'edits' | 'custom'
export type ImageRequestEndpoint = 'generations' | 'edits' | 'gemini'
export type ImageReferenceField = 'none' | 'image' | 'image_url' | 'input.image'

export type ImageRequestProfile = {
  mode: ImageRequestMode
  endpoint: ImageRequestEndpoint
  referenceField: ImageReferenceField
  customParameters: string
}

export type ImageGenerationRequest = ImageRequestPayload

export type ImageGenerationResponse = {
  data?: Array<{
    b64_json?: string
    url?: string
    revised_prompt?: string
    mime_type?: string
  }>
  created?: number
}

export type ImageEditRequest = ImageRequestPayload & {
  image: string
}

function isSameOriginImage(image: string): boolean {
  if (image.startsWith('data:') || image.startsWith('blob:')) return true
  if (typeof window === 'undefined') return false
  try {
    return (
      new URL(image, window.location.href).origin === window.location.origin
    )
  } catch {
    return false
  }
}

async function resolveImageSource(
  image: string,
  signal?: AbortSignal
): Promise<string> {
  if (isSameOriginImage(image)) return image

  const response = await api.post(
    IMAGE_PLAYGROUND_ENDPOINTS.SOURCE,
    { url: image },
    {
      signal,
      skipErrorHandler: true,
    } as Record<string, unknown>
  )
  const dataURL = response.data?.data?.data_url
  if (typeof dataURL !== 'string' || !dataURL.startsWith('data:image/')) {
    throw new Error('Unable to read the reference image')
  }
  return dataURL
}

async function imageBlob(image: string, signal?: AbortSignal): Promise<Blob> {
  const source = await resolveImageSource(image, signal)
  const response = await fetch(source, { signal })
  if (!response.ok) {
    throw new Error('Unable to read the reference image')
  }
  return response.blob()
}

export type ImageParameterCapability = {
  key: string
  request_key: string
  type: 'integer' | 'number' | 'boolean' | 'enum' | 'string'
  default?: unknown
  min?: number
  max?: number
  step?: number
  options?: string[]
  enabled_by_default: boolean
  operations: string[]
}

export type ImageModelCapabilities = {
  model: string
  operation: 'generation' | 'edit'
  parameters: ImageParameterCapability[]
}

export type ImageModelOption = { label: string; value: string }
export type ImageGroupOption = {
  label: string
  value: string
  ratio?: number
  desc?: string
}

export async function generateImages(
  payload: ImageGenerationRequest,
  tokenId: number,
  signal?: AbortSignal,
  endpoint = IMAGE_PLAYGROUND_ENDPOINTS.GENERATIONS
): Promise<ImageGenerationResponse> {
  const response = await api.post(endpoint, payload, {
    signal,
    headers: { [STUDIO_KEY_HEADER]: String(tokenId) },
    skipErrorHandler: true,
  } as Record<string, unknown>)
  return response.data
}

export async function editImage(
  payload: ImageEditRequest,
  tokenId: number,
  signal?: AbortSignal,
  endpoint = IMAGE_PLAYGROUND_ENDPOINTS.EDITS
): Promise<ImageGenerationResponse> {
  const formData = new FormData()
  formData.append('model', payload.model)
  formData.append('prompt', payload.prompt)
  Object.entries(payload).forEach(([key, value]) => {
    if (
      key === 'model' ||
      key === 'prompt' ||
      key === 'group' ||
      key === 'image'
    ) {
      return
    }
    if (value === undefined || value === null) {
      return
    }
    if (
      typeof value === 'string' ||
      typeof value === 'number' ||
      typeof value === 'boolean'
    ) {
      formData.append(key, String(value))
      return
    }
    formData.append(key, JSON.stringify(value))
  })
  if (payload.group) formData.append('group', payload.group)

  const referenceBlob = await imageBlob(payload.image, signal)
  const extension = referenceBlob.type.split('/')[1] || 'png'
  formData.append('image', referenceBlob, `reference.${extension}`)

  const response = await api.post(endpoint, formData, {
    signal,
    headers: { [STUDIO_KEY_HEADER]: String(tokenId) },
    skipErrorHandler: true,
  } as Record<string, unknown>)
  return response.data
}

export async function editGeminiImage(
  payload: ImageEditRequest,
  tokenId: number,
  signal?: AbortSignal,
  endpoint = IMAGE_PLAYGROUND_ENDPOINTS.EDITS
): Promise<ImageGenerationResponse> {
  const referenceBlob = await imageBlob(payload.image, signal)
  const imageData = await new Promise<string>((resolve, reject) => {
    const reader = new FileReader()
    reader.addEventListener('load', () => {
      if (typeof reader.result === 'string') resolve(reader.result)
      else reject(new Error('Unable to encode the reference image'))
    })
    reader.addEventListener('error', () =>
      reject(new Error('Unable to encode the reference image'))
    )
    reader.readAsDataURL(referenceBlob)
  })
  const response = await api.post(endpoint, { ...payload, image: imageData }, {
    signal,
    headers: { [STUDIO_KEY_HEADER]: String(tokenId) },
    skipErrorHandler: true,
  } as Record<string, unknown>)
  return response.data
}

export async function getImageModels(
  group: string
): Promise<ImageModelOption[]> {
  const response = await api.get(IMAGE_PLAYGROUND_ENDPOINTS.USER_MODELS, {
    params: { endpoint_type: 'image-generation', group },
  })
  const data = response.data?.data
  return Array.isArray(data)
    ? data.map((model: string) => ({ label: model, value: model }))
    : []
}

export async function getImageGroups(): Promise<ImageGroupOption[]> {
  const response = await api.get(IMAGE_PLAYGROUND_ENDPOINTS.USER_GROUPS)
  const data = response.data?.data
  if (!data || typeof data !== 'object') return []
  return Object.entries(
    data as Record<string, { desc?: string; ratio?: number }>
  ).map(([value, info]) => ({
    label: value,
    value,
    desc: info?.desc,
    ratio: info?.ratio,
  }))
}

export async function getImageModelCapabilities(
  group: string,
  model: string,
  operation: 'generation' | 'edit'
): Promise<ImageModelCapabilities> {
  const response = await api.get(
    IMAGE_PLAYGROUND_ENDPOINTS.MODEL_CAPABILITIES,
    {
      params: { group, model, operation },
      // Capability discovery is best-effort. A model can become unavailable
      // while groups are refreshing, so do not show a global error toast for
      // this probe; the caller falls back to an empty parameter set.
      skipErrorHandler: true,
    }
  )
  const data = response.data?.data
  return {
    model,
    operation,
    parameters: Array.isArray(data?.parameters) ? data.parameters : [],
  }
}
