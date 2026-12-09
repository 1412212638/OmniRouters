import {
  Camera,
  Download,
  ImageIcon,
  LoaderCircle,
  MoreHorizontal,
  Palette,
  PaperclipIcon,
  Pencil,
  RefreshCw,
  SendIcon,
  Sparkles,
  Trash2,
  Trash2Icon,
  WandSparkles,
  X,
} from 'lucide-react'
import { nanoid } from 'nanoid'
import { type CSSProperties, useEffect, useMemo, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import {
  Conversation,
  ConversationContent,
} from '@/components/ai-elements/conversation'
import {
  PromptInput,
  PromptInputActionAddAttachments,
  PromptInputAttachments,
  PromptInputAttachment,
  PromptInputButton,
  PromptInputFooter,
  PromptInputHeader,
  PromptInputTextarea,
  PromptInputTools,
  usePromptInputAttachments,
} from '@/components/ai-elements/prompt-input'
import { ModelGroupSelector } from '@/components/model-group-selector'
import { Button } from '@/components/ui/button'
import { useActiveOrganizationId } from '@/features/organizations/workspace-store'
import { StudioKeySelector } from '@/features/studio-key/studio-key-selector'
import { useStudioKey } from '@/features/studio-key/use-studio-key'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import { cn } from '@/lib/utils'

import {
  generateImages,
  editGeminiImage,
  editImage,
  IMAGE_PLAYGROUND_ENDPOINTS,
  getImageGroups,
  getImageModelCapabilities,
  getImageModels,
  type ImageGroupOption,
  type ImageModelCapabilities,
  type ImageModelOption,
  type ImageRequestProfile,
} from './api'
import { ImageParameterSettings } from './image-parameter-settings'
import {
  buildImageRequest,
  DEFAULT_IMAGE_REQUEST_PROFILE,
  resolveImageRequestEndpoint,
  validateImageCustomParameters,
  type ImageParameterEnabled,
  type ImageParameterValues,
} from './image-request-builder'
import { ImageRequestPreview } from './image-request-preview'
import { ImageRequestSettings } from './image-request-settings'
import {
  clearImagePlaygroundState,
  loadImagePlaygroundState,
  saveImagePlaygroundState,
  type GeneratedImage,
  type ImageGenerationEntry,
  type ImageGenerationMetadata,
} from './storage'

type ImageSource = {
  src: string
  mimeType?: string
}

const FALLBACK_GROUP: ImageGroupOption = {
  label: 'default',
  value: 'default',
}

const imageStarterPrompts = [
  {
    icon: Camera,
    title: 'Cinematic portrait',
    prompt:
      'A cinematic portrait of a thoughtful traveler in soft window light, rich natural colors, shallow depth of field, editorial photography',
  },
  {
    icon: Palette,
    title: 'Product campaign',
    prompt:
      'A premium product campaign image for a modern wireless speaker, sculptural composition, warm studio light, clean editorial art direction',
  },
  {
    icon: WandSparkles,
    title: 'Illustrated world',
    prompt:
      'A whimsical illustrated night market in the clouds, tiny lanterns, expressive characters, layered details, storybook atmosphere',
  },
  {
    icon: Sparkles,
    title: 'Surprise me',
    prompt:
      'An unexpected visual concept that feels fresh and imaginative, with a clear subject, memorable composition, and polished art direction',
  },
] as const

function imageSrc(item: {
  b64_json?: string
  url?: string
  mime_type?: string
}): ImageSource | null {
  if (item.url) return { src: item.url, mimeType: item.mime_type }
  if (item.b64_json) {
    const mimeType = item.mime_type || 'image/png'
    return {
      src: `data:${mimeType};base64,${item.b64_json}`,
      mimeType,
    }
  }
  return null
}

function downloadImage(src: string, index: number, mimeType?: string) {
  const anchor = document.createElement('a')
  anchor.href = src
  const extension = mimeType?.split('/')[1]?.split(';')[0] || 'png'
  anchor.download = `omnirouters-image-${index + 1}.${extension}`
  anchor.target = '_blank'
  anchor.rel = 'noreferrer'
  anchor.click()
}

function requestErrorMessage(error: unknown, fallback: string): string {
  if (error && typeof error === 'object') {
    const requestError = error as {
      message?: string
      response?: {
        data?: {
          error?: { message?: string }
          message?: string
        }
      }
    }
    return (
      requestError.response?.data?.error?.message ||
      requestError.response?.data?.message ||
      requestError.message ||
      fallback
    )
  }
  return fallback
}

function requestMetadata(
  request: Record<string, unknown>
): ImageGenerationMetadata | undefined {
  const parameters =
    request.parameters && typeof request.parameters === 'object'
      ? (request.parameters as Record<string, unknown>)
      : undefined
  const read = (key: string) => request[key] ?? parameters?.[key]
  const size = read('size')
  const aspectRatio = read('aspect_ratio') ?? read('aspectRatio')
  const quality = read('quality')
  const count = read('n')
  const metadata: ImageGenerationMetadata = {}
  if (typeof size === 'string') metadata.size = size
  if (typeof aspectRatio === 'string') metadata.aspectRatio = aspectRatio
  if (typeof quality === 'string') metadata.quality = quality
  if (typeof count === 'number' && Number.isFinite(count)) {
    metadata.count = count
  }
  return Object.keys(metadata).length ? metadata : undefined
}

function metadataLabel(
  entry: ImageGenerationEntry,
  t: (key: string, options?: { count: number }) => string
) {
  const metadata = entry.metadata
  const details = [entry.model || entry.group]
  if (metadata?.size) details.push(metadata.size)
  if (metadata?.aspectRatio) details.push(metadata.aspectRatio)
  if (metadata?.quality) details.push(metadata.quality)
  if (metadata?.count) {
    details.push(t('{{count}} outputs', { count: metadata.count }))
  }
  return details.filter(Boolean).join(' · ')
}

function aspectRatioStyle(value?: string): CSSProperties | undefined {
  if (!value || !/^\s*\d+\s*[:/xX]\s*\d+\s*$/.test(value)) {
    return undefined
  }
  return { aspectRatio: value.trim().replace(/\s*[:/xX]\s*/, ' / ') }
}

function ImagePromptInputHeader({
  referenceImage,
  onClearReference,
}: {
  referenceImage: GeneratedImage | null
  onClearReference: () => void
}) {
  const { t } = useTranslation()
  const { files } = usePromptInputAttachments()

  if (!referenceImage && files.length === 0) return null

  return (
    <PromptInputHeader className='border-border/60 bg-muted/20 flex-wrap px-3 py-2'>
      {referenceImage && (
        <div className='flex items-center gap-2'>
          <img
            src={referenceImage.src}
            alt={t('Reference image')}
            className='size-10 rounded-md border object-cover'
          />
          <span className='text-muted-foreground text-xs'>
            {t('Editing image')}
          </span>
          <PromptInputButton
            aria-label={t('Remove reference image')}
            className='text-muted-foreground hover:text-foreground'
            onClick={onClearReference}
          >
            <X className='size-4' />
          </PromptInputButton>
        </div>
      )}
      <PromptInputAttachments>
        {(attachment) => <PromptInputAttachment data={attachment} />}
      </PromptInputAttachments>
    </PromptInputHeader>
  )
}

export function ImagePlayground() {
  const { t } = useTranslation()
  const organizationId = useActiveOrganizationId()
  const studioKey = useStudioKey()
  const [prompt, setPrompt] = useState('')
  const [model, setModel] = useState('')
  const [group, setGroup] = useState('')
  const [parameterValuesByModel, setParameterValuesByModel] = useState<
    Record<string, ImageParameterValues>
  >({})
  const [parameterEnabledByModel, setParameterEnabledByModel] = useState<
    Record<string, ImageParameterEnabled>
  >({})
  const [requestProfilesByModel, setRequestProfilesByModel] = useState<
    Record<string, ImageRequestProfile>
  >({})
  const [capabilities, setCapabilities] =
    useState<ImageModelCapabilities | null>(null)
  const [models, setModels] = useState<ImageModelOption[]>([])
  const [groups, setGroups] = useState<ImageGroupOption[]>([FALLBACK_GROUP])
  const [images, setImages] = useState<GeneratedImage[]>([])
  const [entries, setEntries] = useState<ImageGenerationEntry[]>([])
  const [referenceImageKey, setReferenceImageKey] = useState<string | null>(
    null
  )
  const [isLoadingOptions, setIsLoadingOptions] = useState(true)
  const [isGenerating, setIsGenerating] = useState(false)
  const [isRestoring, setIsRestoring] = useState(true)
  const promptInputRef = useRef<HTMLTextAreaElement>(null)

  useEffect(() => {
    let cancelled = false
    void loadImagePlaygroundState().then((saved) => {
      if (cancelled) return
      if (saved) {
        setImages(saved.images)
        setEntries(saved.entries)
        setReferenceImageKey(saved.referenceImageKey)
        setPrompt(saved.prompt)
        setModel(saved.model)
        setGroup(saved.group)
        setParameterValuesByModel(saved.parameterValues)
        setParameterEnabledByModel(saved.parameterEnabled)
        setRequestProfilesByModel(saved.requestProfiles ?? {})
      }
      setIsRestoring(false)
    })
    return () => {
      cancelled = true
    }
  }, [])

  useEffect(() => {
    if (isRestoring) return
    void saveImagePlaygroundState({
      images,
      entries,
      referenceImageKey,
      prompt,
      model,
      group,
      parameterValues: parameterValuesByModel,
      parameterEnabled: parameterEnabledByModel,
      requestProfiles: requestProfilesByModel,
    })
  }, [
    group,
    entries,
    images,
    isRestoring,
    model,
    prompt,
    parameterEnabledByModel,
    parameterValuesByModel,
    referenceImageKey,
    requestProfilesByModel,
  ])

  const selectedModel = useMemo(
    () => model || models[0]?.value || '',
    [model, models]
  )
  const selectedGroup = useMemo(
    () => group || groups[0]?.value || '',
    [group, groups]
  )
  const referenceImage = useMemo(
    () => images.find((image) => image.key === referenceImageKey) ?? null,
    [images, referenceImageKey]
  )
  const operation = referenceImage ? 'edit' : 'generation'
  const selectedKey = studioKey.selectedKey
  let availableGroups = groups
  if (selectedKey?.group && selectedKey.group !== 'auto') {
    availableGroups = groups.filter((option) => option.value === selectedKey.group)
  } else if (selectedKey?.auto_groups?.length) {
    availableGroups = groups.filter((option) =>
      selectedKey.auto_groups?.includes(option.value)
    )
  }
  const parameterScope = `${selectedGroup}::${selectedModel}::${operation}`
  const parameterValues = parameterValuesByModel[parameterScope] ?? {}
  const parameterEnabled = parameterEnabledByModel[parameterScope] ?? {}
  const requestProfileScope = `${selectedGroup}::${selectedModel}`
  const requestProfile =
    requestProfilesByModel[requestProfileScope] ?? DEFAULT_IMAGE_REQUEST_PROFILE

  useEffect(() => {
    const keyGroup = studioKey.selectedKey?.group
    if (keyGroup && keyGroup !== 'auto' && group !== keyGroup) {
      setGroup(keyGroup)
      return
    }
    if (
      availableGroups.length > 0 &&
      !availableGroups.some((option) => option.value === group)
    ) {
      setGroup(availableGroups[0].value)
    }
  }, [availableGroups, group, studioKey.selectedKey?.group])

  useEffect(() => {
    let cancelled = false
    void getImageGroups()
      .then((loadedGroups) => {
        if (cancelled) return
        if (loadedGroups.length) {
          setGroups(loadedGroups)
          setGroup((current) => current || loadedGroups[0].value)
        }
      })
      .catch(() => {
        toast.error(t('Failed to load image groups'))
      })
      .finally(() => {
        if (!cancelled) setIsLoadingOptions(false)
      })
    return () => {
      cancelled = true
    }
  }, [organizationId, t])

  useEffect(() => {
    if (!selectedGroup) return
    let cancelled = false
    void getImageModels(selectedGroup)
      .then((loadedModels) => {
        if (cancelled) return
        setModels(loadedModels)
        setModel((current) =>
          loadedModels.some((item) => item.value === current)
            ? current
            : (loadedModels[0]?.value ?? '')
        )
      })
      .catch(() => {
        if (!cancelled) {
          setModels([])
          setModel('')
          toast.error(t('Failed to load image models'))
        }
      })
      .finally(() => {
        if (!cancelled) setIsLoadingOptions(false)
      })
    return () => {
      cancelled = true
    }
  }, [organizationId, selectedGroup, t])

  useEffect(() => {
    const modelIsLoadedForGroup = models.some(
      (item) => item.value === selectedModel
    )
    if (!selectedGroup || !selectedModel || isRestoring) return
    if (!modelIsLoadedForGroup) {
      setCapabilities(null)
      return
    }
    let cancelled = false
    setCapabilities(null)
    void getImageModelCapabilities(selectedGroup, selectedModel, operation)
      .then((loaded) => {
        if (cancelled) return
        setCapabilities(loaded)
        const defaults: ImageParameterValues = {}
        const defaultEnabled: ImageParameterEnabled = {}
        loaded.parameters.forEach((parameter) => {
          defaults[parameter.key] = parameter.default
          defaultEnabled[parameter.key] = parameter.enabled_by_default
        })
        setParameterValuesByModel((current) => ({
          ...current,
          [parameterScope]: { ...defaults, ...current[parameterScope] },
        }))
        setParameterEnabledByModel((current) => ({
          ...current,
          [parameterScope]: {
            ...defaultEnabled,
            ...current[parameterScope],
          },
        }))
      })
      .catch(() => {
        if (!cancelled) {
          setCapabilities({ model: selectedModel, operation, parameters: [] })
        }
      })
    return () => {
      cancelled = true
    }
  }, [
    isRestoring,
    models,
    operation,
    parameterScope,
    selectedGroup,
    selectedModel,
  ])

  const updateParameterValue = (key: string, value: unknown) => {
    setParameterValuesByModel((current) => ({
      ...current,
      [parameterScope]: { ...current[parameterScope], [key]: value },
    }))
  }
  const updateParameterEnabled = (key: string, value: boolean) => {
    setParameterEnabledByModel((current) => ({
      ...current,
      [parameterScope]: { ...current[parameterScope], [key]: value },
    }))
  }

  const updateRequestProfile = (profile: ImageRequestProfile) => {
    setRequestProfilesByModel((current) => ({
      ...current,
      [requestProfileScope]: profile,
    }))
  }

  const isGeminiImageModel =
    selectedModel.toLowerCase().startsWith('gemini-') ||
    selectedModel.toLowerCase().startsWith('nano-banana')
  const effectiveEndpoint = resolveImageRequestEndpoint(
    selectedModel,
    Boolean(referenceImage),
    requestProfile
  )
  const buildRequest = (image?: string) =>
    buildImageRequest({
      model: selectedModel,
      group: selectedGroup || undefined,
      prompt: prompt.trim(),
      capabilities,
      parameterValues,
      parameterEnabled,
      image: image || referenceImage?.src,
      profile: requestProfile,
    })

  const handleGenerate = async (
    promptValue = prompt,
    attachedImage?: string
  ) => {
    const tokenId = studioKey.selectedKeyId
    if (!tokenId) {
      toast.error(t('Select an API key to use Studio'))
      return
    }
    const trimmedPrompt = promptValue.trim()
    if (!trimmedPrompt) {
      toast.error(t('Prompt is required'))
      return
    }
    if (!selectedModel) {
      toast.error(t('Select a model'))
      return
    }
    const customParametersError = validateImageCustomParameters(
      requestProfile.customParameters
    )
    if (customParametersError) {
      toast.error(t(customParametersError))
      return
    }
    if (
      requestProfile.mode === 'custom' &&
      requestProfile.endpoint === 'gemini' &&
      !isGeminiImageModel
    ) {
      toast.error(
        t('The Gemini endpoint is only available for Gemini image models')
      )
      return
    }
    if (
      effectiveEndpoint === 'edits' &&
      requestProfile.referenceField !== 'image'
    ) {
      toast.error(t('The edits endpoint requires the image reference field'))
      return
    }
    const request = buildImageRequest({
      model: selectedModel,
      group: selectedGroup || undefined,
      prompt: trimmedPrompt,
      capabilities,
      parameterValues,
      parameterEnabled,
      image: attachedImage || referenceImage?.src,
      profile: requestProfile,
    })
    const entryKey = nanoid()
    const pendingEntry: ImageGenerationEntry = {
      key: entryKey,
      prompt: trimmedPrompt,
      model: selectedModel,
      group: selectedGroup,
      status: 'loading',
      images: [],
      metadata: requestMetadata(request),
    }
    setEntries((current) => [...current, pendingEntry])
    setIsGenerating(true)
    try {
      const referenceSource = attachedImage || referenceImage?.src
      let response
      if (effectiveEndpoint === 'edits') {
        if (!referenceSource) {
          throw new Error(
            t('A reference image is required for the edits endpoint')
          )
        }
        response = await editImage(
          request as typeof request & { image: string },
          tokenId,
          undefined,
          IMAGE_PLAYGROUND_ENDPOINTS.EDITS
        )
      } else if (effectiveEndpoint === 'gemini' && referenceSource) {
        response = await editGeminiImage(
          request as typeof request & { image: string },
          tokenId,
          undefined,
          IMAGE_PLAYGROUND_ENDPOINTS.EDITS
        )
      } else {
        response = await generateImages(
          request,
          tokenId,
          undefined,
          IMAGE_PLAYGROUND_ENDPOINTS.GENERATIONS
        )
      }
      const generated = (response.data ?? [])
        .map((item) => {
          const image = imageSrc(item)
          if (!image) return null
          const generatedImage: GeneratedImage = {
            key: nanoid(),
            src: image.src,
            prompt: trimmedPrompt,
          }
          if (image.mimeType) generatedImage.mimeType = image.mimeType
          if (item.revised_prompt) {
            generatedImage.revisedPrompt = item.revised_prompt
          }
          return generatedImage
        })
        .filter((item): item is GeneratedImage => item !== null)
      if (!generated.length) throw new Error(t('No images were returned'))
      setImages((current) => [...current, ...generated])
      setEntries((current) =>
        current.map((entry) =>
          entry.key === entryKey
            ? { ...entry, status: 'complete', images: generated }
            : entry
        )
      )
    } catch (error) {
      const message = requestErrorMessage(error, t('Request failed'))
      setEntries((current) =>
        current.map((entry) =>
          entry.key === entryKey
            ? { ...entry, status: 'error', error: message }
            : entry
        )
      )
      toast.error(message)
    } finally {
      setIsGenerating(false)
    }
  }

  const handleModelChange = (value: string) => {
    setModel(value)
  }

  const handleGroupChange = (value: string) => {
    setIsLoadingOptions(true)
    setModels([])
    setModel('')
    setCapabilities(null)
    setGroup(value)
  }

  let submitLabel = referenceImage ? t('Edit image') : t('Generate image')
  if (effectiveEndpoint === 'generations') submitLabel = t('Generate image')
  if (effectiveEndpoint === 'edits') submitLabel = t('Edit image')
  if (isGenerating) submitLabel = t('Generating...')
  const canSubmit =
    prompt.trim().length > 0 &&
    Boolean(selectedModel) &&
    Boolean(studioKey.selectedKeyId) &&
    !studioKey.isLoading &&
    !studioKey.isError &&
    !isGenerating &&
    !isRestoring &&
    !isLoadingOptions

  return (
    <div className='relative flex size-full min-h-0 flex-col overflow-hidden'>
      <div className='flex min-h-0 flex-1 flex-col overflow-hidden'>
        <Conversation>
          <ConversationContent className='p-0'>
            <div className='mx-auto w-full max-w-4xl px-4 py-4'>
              {entries.length === 0 ? (
                <div className='flex min-h-[min(520px,calc(100svh-18rem))] items-center justify-center px-1 py-8 md:py-12'>
                  <div className='grid w-full max-w-2xl gap-5 text-center'>
                    <div className='bg-muted/50 text-muted-foreground mx-auto flex size-11 items-center justify-center rounded-xl border'>
                      <ImageIcon className='size-5' aria-hidden='true' />
                    </div>
                    <div className='grid gap-2'>
                      <h2 className='text-xl font-semibold tracking-tight text-balance md:text-2xl'>
                        {t('Create an image')}
                      </h2>
                      <p className='text-muted-foreground mx-auto max-w-lg text-sm leading-6 text-balance'>
                        {t(
                          'Choose a visual direction to get started, or write your own prompt below.'
                        )}
                      </p>
                    </div>

                    <div className='grid gap-2 text-left sm:grid-cols-2'>
                      {imageStarterPrompts.map(
                        ({ icon: Icon, title, prompt: promptKey }) => {
                          const promptText = t(promptKey)

                          return (
                            <Button
                              className='h-auto min-h-16 items-start justify-start gap-3 px-3 py-3 text-left whitespace-normal'
                              key={title}
                              onClick={() => {
                                setPrompt(promptText)
                                requestAnimationFrame(() =>
                                  promptInputRef.current?.focus()
                                )
                              }}
                              variant='outline'
                            >
                              <Icon className='text-muted-foreground mt-0.5 size-4 shrink-0' />
                              <span className='grid gap-1'>
                                <span className='font-medium'>{t(title)}</span>
                                <span className='text-muted-foreground line-clamp-2 text-xs leading-5'>
                                  {promptText}
                                </span>
                              </span>
                            </Button>
                          )
                        }
                      )}
                    </div>
                  </div>
                </div>
              ) : (
                <div className='mx-auto w-full max-w-3xl space-y-10 px-4 py-6 md:px-8'>
                  {entries.map((entry) => (
                    <article key={entry.key} className='space-y-3'>
                      <div className='space-y-1'>
                        <p className='text-sm leading-6 whitespace-pre-wrap'>
                          {entry.prompt}
                        </p>
                        <p className='text-muted-foreground text-xs'>
                          {metadataLabel(entry, t)}
                        </p>
                      </div>

                      {entry.status === 'loading' && (
                        <div
                          className='border-border/70 bg-muted/30 flex min-h-48 w-full max-w-[478px] items-center justify-center rounded-xl border'
                          style={aspectRatioStyle(
                            entry.metadata?.aspectRatio || entry.metadata?.size
                          )}
                        >
                          <div className='text-muted-foreground flex items-center gap-2 text-sm'>
                            <LoaderCircle className='size-4 animate-spin' />
                            {t('Generating...')}
                          </div>
                        </div>
                      )}
                      {entry.status === 'error' && (
                        <div className='border-destructive/30 bg-destructive/5 text-destructive flex min-h-24 w-full max-w-[478px] items-center justify-between gap-4 rounded-xl border px-4 py-3 text-sm'>
                          <span>{entry.error || t('Request failed')}</span>
                          <Button
                            size='sm'
                            variant='outline'
                            onClick={() => {
                              setPrompt(entry.prompt)
                              void handleGenerate(entry.prompt)
                            }}
                          >
                            <RefreshCw className='size-3.5' />
                            {t('Retry')}
                          </Button>
                        </div>
                      )}
                      {entry.status === 'complete' &&
                        entry.images.map((image, index) => (
                          <figure
                            key={image.key}
                            className='group w-full max-w-[478px]'
                          >
                            <img
                              src={image.src}
                              alt={image.revisedPrompt || image.prompt}
                              className='bg-muted border-border/70 block h-auto w-full rounded-xl border object-contain shadow-[0_18px_55px_-30px_rgba(15,23,42,0.5)]'
                              style={aspectRatioStyle(
                                entry.metadata?.aspectRatio ||
                                  entry.metadata?.size
                              )}
                            />
                            <figcaption className='flex items-center gap-2 px-0 pt-3'>
                              <div className='flex flex-wrap items-center gap-2'>
                                <Button
                                  size='sm'
                                  variant='outline'
                                  aria-label={t('Download')}
                                  onClick={() =>
                                    downloadImage(
                                      image.src,
                                      index,
                                      image.mimeType
                                    )
                                  }
                                >
                                  <Download className='size-3.5' />
                                  {t('Download')}
                                </Button>
                                <Button
                                  size='sm'
                                  variant={
                                    referenceImageKey === image.key
                                      ? 'secondary'
                                      : 'outline'
                                  }
                                  onClick={() =>
                                    setReferenceImageKey(image.key)
                                  }
                                >
                                  <Pencil className='size-3.5' />
                                  {t('Edit image')}
                                </Button>
                                <Button
                                  size='sm'
                                  variant='outline'
                                  onClick={() =>
                                    void handleGenerate(entry.prompt)
                                  }
                                >
                                  <RefreshCw className='size-3.5' />
                                  {t('Regenerate')}
                                </Button>
                                <DropdownMenu>
                                  <DropdownMenuTrigger
                                    render={
                                      <Button
                                        size='icon-sm'
                                        variant='ghost'
                                        aria-label={t('More')}
                                      />
                                    }
                                  >
                                    <MoreHorizontal className='size-4' />
                                  </DropdownMenuTrigger>
                                  <DropdownMenuContent align='end'>
                                    <DropdownMenuItem
                                      onClick={() => setPrompt(entry.prompt)}
                                    >
                                      <Pencil className='size-3.5' />
                                      {t('Edit prompt')}
                                    </DropdownMenuItem>
                                    <DropdownMenuItem
                                      variant='destructive'
                                      onClick={() => {
                                        setEntries((current) =>
                                          current.filter(
                                            (item) => item.key !== entry.key
                                          )
                                        )
                                        setImages((current) =>
                                          current.filter(
                                            (item) =>
                                              !entry.images.some(
                                                (entryImage) =>
                                                  entryImage.key === item.key
                                              )
                                          )
                                        )
                                        if (
                                          entry.images.some(
                                            (entryImage) =>
                                              entryImage.key ===
                                              referenceImageKey
                                          )
                                        ) {
                                          setReferenceImageKey(null)
                                        }
                                      }}
                                    >
                                      <Trash2 className='size-3.5' />
                                      {t('Delete')}
                                    </DropdownMenuItem>
                                  </DropdownMenuContent>
                                </DropdownMenu>
                              </div>
                            </figcaption>
                          </figure>
                        ))}
                    </article>
                  ))}
                </div>
              )}
            </div>
          </ConversationContent>
        </Conversation>
      </div>

      <div className='mx-auto w-full max-w-4xl'>
        <PromptInput
          accept='image/*'
          className='relative px-1 md:pb-4'
          groupClassName={cn(
            'bg-background/95 dark:bg-background/80 border-border/70 shadow-[0_18px_60px_-32px_rgba(0,0,0,0.65)] ring-1 ring-foreground/5 rounded-xl overflow-hidden transition-all duration-200 focus-within:border-primary/45 focus-within:ring-primary/15 focus-within:shadow-[0_22px_70px_-34px_rgba(0,0,0,0.75)]',
            prompt.trim() && 'border-primary/45 ring-primary/15'
          )}
          multiple={false}
          onSubmit={({ text, files }) =>
            handleGenerate(text || '', files?.at(0)?.url)
          }
        >
          <ImagePromptInputHeader
            referenceImage={referenceImage}
            onClearReference={() => setReferenceImageKey(null)}
          />
          <PromptInputTextarea
            autoComplete='off'
            autoCorrect='off'
            autoCapitalize='off'
            spellCheck={false}
            className='text-foreground min-h-20 px-5 pt-4 pb-3 leading-7 md:min-h-24 md:text-base'
            disabled={
              isGenerating ||
              isRestoring ||
              !studioKey.selectedKeyId ||
              studioKey.isLoading
            }
            onChange={(event) => setPrompt(event.target.value)}
            placeholder={t('Enter prompt')}
            ref={promptInputRef}
            value={prompt}
          />
          <PromptInputFooter className='border-border/60 bg-muted/20 dark:bg-muted/10 border-t px-3 py-2.5 backdrop-blur'>
            <div className='flex w-full flex-col gap-2.5 md:flex-row md:items-center md:justify-between'>
              <div className='flex items-center justify-between gap-2 md:justify-start'>
                <PromptInputTools className='bg-background/70 border-border/60 rounded-lg border p-1 shadow-xs'>
                  <StudioKeySelector
                    keys={studioKey.keys}
                    selectedKeyId={studioKey.selectedKeyId}
                    onChange={studioKey.selectKey}
                    isLoading={studioKey.isLoading}
                    isError={studioKey.isError}
                    onRetry={() => void studioKey.refetch()}
                  />
                  <ImageParameterSettings
                    capabilities={capabilities}
                    modelValue={selectedModel}
                    disabled={isGenerating || isRestoring}
                    parameterValues={parameterValues}
                    parameterEnabled={parameterEnabled}
                    onParameterValueChange={updateParameterValue}
                    onParameterEnabledChange={updateParameterEnabled}
                  />

                  <ImageRequestSettings
                    disabled={isGenerating || isRestoring}
                    onChange={updateRequestProfile}
                    profile={requestProfile}
                  />

                  <ImageRequestPreview
                    buildRequest={buildRequest}
                    isEdit={effectiveEndpoint === 'edits'}
                    isGeminiEdit={effectiveEndpoint === 'gemini'}
                    profile={requestProfile}
                    disabled={isGenerating || isRestoring || !selectedModel}
                  />

                  <Tooltip>
                    <DropdownMenu>
                      <TooltipTrigger
                        render={
                          <DropdownMenuTrigger
                            render={
                              <PromptInputButton
                                aria-label={t('Attach')}
                                className='text-muted-foreground hover:bg-muted/70 hover:text-foreground font-medium'
                                disabled={isGenerating || isRestoring}
                                variant='ghost'
                              />
                            }
                          >
                            <PaperclipIcon size={16} />
                          </DropdownMenuTrigger>
                        }
                      />
                      <TooltipContent>
                        <p>{t('Attach')}</p>
                      </TooltipContent>
                      <DropdownMenuContent align='start'>
                        <PromptInputActionAddAttachments
                          label={t('Add photos or files')}
                        />
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </Tooltip>

                  <Tooltip>
                    <TooltipTrigger
                      render={
                        <PromptInputButton
                          aria-label={t('Clear chat history')}
                          className='text-muted-foreground hover:bg-destructive/10 hover:text-destructive font-medium'
                          disabled={
                            isGenerating || isRestoring || entries.length === 0
                          }
                          onClick={() => {
                            setImages([])
                            setEntries([])
                            setReferenceImageKey(null)
                            void clearImagePlaygroundState()
                          }}
                          variant='ghost'
                        >
                          <Trash2Icon size={16} />
                        </PromptInputButton>
                      }
                    />
                    <TooltipContent>
                      <p>{t('Clear chat history')}</p>
                    </TooltipContent>
                  </Tooltip>
                </PromptInputTools>
                <div className='flex items-center gap-1.5 md:hidden'>
                  <PromptInputButton
                    className='bg-primary text-primary-foreground hover:bg-primary/90 disabled:bg-muted disabled:text-muted-foreground h-8 px-3 font-medium shadow-sm'
                    disabled={!canSubmit}
                    type='submit'
                    variant='default'
                  >
                    {isGenerating ? (
                      <LoaderCircle className='size-4 animate-spin' />
                    ) : (
                      <SendIcon className='size-4' />
                    )}
                    <span className='sr-only'>{submitLabel}</span>
                  </PromptInputButton>
                </div>
              </div>

              <div className='hidden min-w-0 items-center gap-2 md:flex'>
                <ModelGroupSelector
                  selectedModel={selectedModel}
                  models={models}
                  onModelChange={handleModelChange}
                  selectedGroup={selectedGroup}
                  groups={availableGroups}
                  onGroupChange={handleGroupChange}
                  disabled={isGenerating || isRestoring || isLoadingOptions}
                />
                <PromptInputButton
                  className='bg-primary text-primary-foreground hover:bg-primary/90 disabled:bg-muted disabled:text-muted-foreground h-8 px-3 font-medium shadow-sm'
                  disabled={!canSubmit}
                  type='submit'
                  variant='default'
                >
                  {isGenerating ? (
                    <LoaderCircle className='size-4 animate-spin' />
                  ) : (
                    <SendIcon className='size-4' />
                  )}
                  <span className='hidden sm:inline'>{submitLabel}</span>
                </PromptInputButton>
              </div>

              <div className='flex min-w-0 items-center justify-between gap-1 md:hidden'>
                <ModelGroupSelector
                  className='min-w-0'
                  selectedModel={selectedModel}
                  models={models}
                  onModelChange={handleModelChange}
                  selectedGroup={selectedGroup}
                  groups={availableGroups}
                  onGroupChange={handleGroupChange}
                  disabled={isGenerating || isRestoring || isLoadingOptions}
                />
              </div>
            </div>
          </PromptInputFooter>
        </PromptInput>
      </div>
    </div>
  )
}
