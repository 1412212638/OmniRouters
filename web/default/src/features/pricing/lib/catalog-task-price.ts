import type { PricingModel } from '../types'
import {
  getTaskImageOutputPriceEntries,
  getTaskVideoPriceEntry,
  type DynamicPriceEntry,
} from './dynamic-price'
import {
  isTaskCharacterField,
  TASK_CHARACTER_PRICE_UNIT,
} from './task-character-pricing'
import { taskPriceLabel, taskUsageUnitLabel } from './task-price-display'

export type CatalogTaskPriceRows = {
  inputLabel?: string
  inputValue: string
  inputUnit: string
  inputFreeQuantity?: number
  inputFreeQuantityMax?: number
  referenceImageLabel?: string
  referenceImageValue?: string
  referenceImageUnit?: string
  referenceImageFreeQuantity?: number
  referenceImageFreeQuantityMax?: number
  referenceVideoLabel?: string
  referenceVideoValue?: string
  referenceVideoUnit?: string
  outputLabel?: string
  outputValue: string
  outputUnit: string
  textOutputValue?: string
  textOutputUnit?: string
  textOutputLabel?: string
}

export function getCatalogTokenModalityRows(
  entries: DynamicPriceEntry[],
  tokenUnit: string,
  textLabel: string,
  videoLabel: string
): CatalogTaskPriceRows | null {
  const text = entries.find((entry) => entry.field === 'text_output_tokens')
  const video = entries.find((entry) => entry.field === 'video_output_tokens')
  if (!text && !video) return null
  const input = entries.find((entry) => entry.field === 'input_tokens')
  return {
    inputValue: input ? formatCardPriceRange(input.formatted) : '-',
    inputUnit: input ? tokenUnit : '',
    textOutputLabel: textLabel,
    textOutputValue: text ? formatCardPriceRange(text.formatted) : '-',
    textOutputUnit: text ? tokenUnit : '',
    outputLabel: videoLabel,
    outputValue: video ? formatCardPriceRange(video.formatted) : '-',
    outputUnit: video ? tokenUnit : '',
  }
}

function formatCardPriceRange(value: string): string {
  const separator = value.indexOf('-')
  if (separator < 0) return value
  const minimum = value.slice(0, separator)
  const maximum = value.slice(separator + 1)
  return minimum === maximum ? minimum : `${minimum}–${maximum}`
}

export function hasSingleDurationPrice(
  model: PricingModel,
  entries: DynamicPriceEntry[]
): boolean {
  const schema = model.billing_usage_schema
  return (
    schema?.seconds?.unit === 'second' &&
    !schema.seconds.pricingDisplay &&
    Object.keys(schema).length === 1 &&
    entries.length === 1 &&
    entries[0].field === 'seconds'
  )
}

export function getCatalogTaskPriceRows(
  model: PricingModel,
  entries: DynamicPriceEntry[],
  language: string,
  countFallback: string,
  secondUnit: string,
  referenceVideoLabel = 'Reference video input',
  generatedVideoLabel = 'Generated video output',
  referenceImageLabel = 'Reference image input'
): CatalogTaskPriceRows | null {
  if (hasSingleDurationPrice(model, entries)) {
    return {
      inputValue: '',
      inputUnit: '',
      outputLabel: taskPriceLabel(
        model.billing_usage_schema?.seconds.description,
        generatedVideoLabel,
        language
      ),
      outputValue: formatCardPriceRange(entries[0].formatted),
      outputUnit: secondUnit,
    }
  }
  const characters = entries.find((entry) =>
    isTaskCharacterField(entry.field, model.billing_usage_schema?.[entry.field])
  )
  if (characters) {
    return {
      inputValue: '-',
      inputUnit: '',
      outputValue: formatCardPriceRange(characters.formatted),
      outputUnit: taskPriceLabel(
        TASK_CHARACTER_PRICE_UNIT,
        'characters',
        language
      ),
    }
  }
  const outputImagePrices = getTaskImageOutputPriceEntries(model, entries)
  if (outputImagePrices.length > 0) {
    const schema = model.billing_usage_schema || {}
    const input = entries.find((entry) =>
      ['input_images', 'input_image_count'].includes(entry.field)
    )
    const inputDefinition = input ? schema[input.field] : undefined
    const outputDefinition = schema[outputImagePrices[0].field]
    const lowest = outputImagePrices[0]
    const highest = outputImagePrices.at(-1) || lowest
    const lowestFormatted = formatCardPriceRange(lowest.formatted)
    const highestFormatted = formatCardPriceRange(highest.formatted)
    let outputValue = lowestFormatted
    if (
      lowest !== highest &&
      (lowest.value !== highest.value || lowestFormatted !== highestFormatted)
    ) {
      outputValue = `${lowestFormatted}–${highestFormatted}`
    }
    const outputUnit = taskUsageUnitLabel(
      outputDefinition,
      language,
      countFallback
    )

    return {
      ...(input && {
        inputLabel: taskPriceLabel(
          inputDefinition?.description,
          input.field,
          language
        ),
      }),
      inputValue: input ? formatCardPriceRange(input.formatted) : '-',
      inputUnit: input
        ? taskUsageUnitLabel(inputDefinition, language, outputUnit)
        : '',
      ...(input?.freeQuantity != null && {
        inputFreeQuantity: input.freeQuantity,
        ...(input.freeQuantityMax != null && {
          inputFreeQuantityMax: input.freeQuantityMax,
        }),
      }),
      outputValue,
      outputUnit,
    }
  }

  const videoPrice = getTaskVideoPriceEntry(model, entries)
  if (!videoPrice) return null
  const schema = model.billing_usage_schema || {}
  const inputImage = entries.find((entry) =>
    ['input_images', 'input_image_count'].includes(entry.field)
  )
  const inputImageDefinition = inputImage ? schema[inputImage.field] : undefined
  const inputVideo = entries.find((entry) => {
    if (entry.field === videoPrice.field) return false
    const definition = schema[entry.field]
    if (definition?.unit !== 'second') return false
    return /input.*video|video.*input/i.test(entry.field)
  })
  const inputVideoDefinition = inputVideo ? schema[inputVideo.field] : undefined
  const pricingDisplay = schema[videoPrice.field]?.pricingDisplay
  const referenceVideo =
    inputVideo || pricingDisplay === 'input_output_video_seconds'
      ? inputVideo || videoPrice
      : undefined
  const referenceVideoDefinition =
    inputVideoDefinition || schema[videoPrice.field]

  if (inputImage || referenceVideo) {
    return {
      inputValue: '',
      inputUnit: '',
      ...(inputImage && {
        referenceImageLabel,
        referenceImageValue: formatCardPriceRange(inputImage.formatted),
        referenceImageUnit: taskUsageUnitLabel(
          inputImageDefinition,
          language,
          countFallback
        ),
        ...(inputImage.freeQuantity != null && {
          referenceImageFreeQuantity: inputImage.freeQuantity,
          ...(inputImage.freeQuantityMax != null && {
            referenceImageFreeQuantityMax: inputImage.freeQuantityMax,
          }),
        }),
      }),
      ...(referenceVideo && {
        referenceVideoLabel,
        referenceVideoValue: formatCardPriceRange(referenceVideo.formatted),
        referenceVideoUnit: taskUsageUnitLabel(
          referenceVideoDefinition,
          language,
          secondUnit
        ),
      }),
      outputLabel: generatedVideoLabel,
      outputValue: formatCardPriceRange(videoPrice.formatted),
      outputUnit: secondUnit,
    }
  }
  const composition = entries.find((entry) => entry.field === 'compose_count')
  const compositionField = schema.compose_count
  return {
    ...(composition && { inputLabel: taskPriceLabel(compositionField?.description, 'Composition', language) }),
    inputValue: composition?.formatted ?? '-',
    inputUnit: composition ? taskUsageUnitLabel(compositionField, language, countFallback) : '',
    outputValue: formatCardPriceRange(videoPrice.formatted),
    outputUnit: secondUnit,
  }
}
