// ----------------------------------------------------------------------------
// Pricing Types
// ----------------------------------------------------------------------------

export type PricingVendor = {
  id: number
  name: string
  icon?: string
  description?: string
}

export type PricingRateLimit = {
  rpm?: number
  tpm?: number
  rpd?: number
}

export type PricingToolPrice = {
  name: string
  label: string
  price_per_1k: number
}

export type PricingUsableGroupValue =
  | string
  | {
      desc?: string
      ratio?: number
    }

export type PricingUsableGroup = Record<string, PricingUsableGroupValue>

export type SoraResolutionTier = {
  value: string
  multiplier: number
}

export type SoraPerRequestPricing = {
  enabled?: boolean
  resolution_tiers?: SoraResolutionTier[]
  audio_generation_surcharge?: number
}

export type PricingModel = {
  billing_plugin_variants?: BillingPluginVariant[]
  id: number
  model_name: string
  description?: string
  icon?: string
  vendor_id?: number
  vendor_name?: string
  vendor_icon?: string
  vendor_description?: string
  developer_id?: number
  developer_name?: string
  developer_icon?: string
  available_vendors?: PricingVendor[]
  rate_limits?: Record<string, PricingRateLimit>
  tool_prices?: PricingToolPrice[]
  created_time?: number
  quota_type: number
  model_ratio: number
  completion_ratio: number
  model_price?: number
  cache_ratio?: number | null
  create_cache_ratio?: number | null
  image_ratio?: number | null
  audio_ratio?: number | null
  audio_completion_ratio?: number | null
  enable_groups: string[]
  tags?: string
  supported_endpoint_types?: string[]
  key?: string
  group_ratio?: Record<string, number>
  modelFactorsByGroup?: Record<string, number>
  model_group_ratio?: Record<string, number>
  /** Billing mode (e.g. "tiered_expr") used to flag dynamic pricing */
  billing_mode?: string
  /** Raw expression describing dynamic / tiered billing */
  billing_expr?: string
  billing_usage_schema?: BillingUsageSchema
  billing_usage_examples?: BillingUsageExample[]
  /** Optional Sora-specific per-request pricing configuration */
  sora_per_request_pricing?: SoraPerRequestPricing
  /** Pricing version returned by backend, useful for cache busting */
  pricing_version?: string
  /**
   * Optional model metadata fields reserved for backend-provided catalog data.
   * Keep them data-driven; do not synthesize display values on the client.
   */
  context_length?: number
  context_length_display?: string
  max_output_tokens_display?: string
  usage_tokens?: number
  max_output_tokens?: number
  knowledge_cutoff?: string
  release_date?: string
  parameter_count?: string
  input_modalities?: Modality[]
  output_modalities?: Modality[]
  capabilities?: ModelCapability[]
}

/** Input/output modalities supported by a model. */
export type Modality =
  | '3d'
  | 'text'
  | 'image'
  | 'audio'
  | 'video'
  | 'file'
  | 'embedding'
  | 'rerank'
  | 'speech'
  | 'transcription'
  | 'decisions'

/** Functional capabilities a model exposes. */
export type ModelCapability =
  | 'function_calling'
  | 'streaming'
  | 'vision'
  | 'json_mode'
  | 'structured_output'
  | 'reasoning'
  | 'tools'
  | 'system_prompt'
  | 'web_search'
  | 'code_interpreter'
  | 'caching'
  | 'embeddings'

export type PricingData = {
  success: boolean
  message?: string
  data: PricingModel[]
  vendors: PricingVendor[]
  group_ratio: Record<string, number>
  group_model_ratio: Record<string, Record<string, number>>
  group_model_ratio_expiry: Record<string, Record<string, number>>
  usable_group: PricingUsableGroup
  supported_endpoint: Record<string, { path?: string; method?: string }>
  auto_groups: string[]
}

export type TokenUnit = 'M' | 'K'
export type PriceType =
  | 'input'
  | 'output'
  | 'cache'
  | 'create_cache'
  | 'image'
  | 'audio_input'
  | 'audio_output'
export type QuotaType = 0 | 1 // 0: token-based, 1: per-request

export type BillingUsageUnit = 'second' | 'count' | 'token' | 'credit'

export type BillingUsageFieldSchema = {
  type?: 'number' | 'boolean'
  unit?: BillingUsageUnit
  unitLabel?: string | Record<string, string>
  pricingDisplay?: 'input_output_video_seconds' | 'per_video_second' | 'audit'
  pricingOptionsByResolution?: Record<string, string[]>
  /** Suggested free quantity for count fields when creating new task pricing. */
  freeQuantity?: number
  enum?: string[]
  enumLabels?: Record<string, string | Record<string, string>>
  description?: string | Record<string, string>
}

export type BillingUsageSchema = Record<string, BillingUsageFieldSchema>

export type BillingUsageExample = {
  label: string
  facts: Record<string, string | number | boolean>
}

export type BillingPluginVariant = {
  plugin_key: string
  plugin_name: string
  icon?: string
  billing_expr: string
  billing_mode?: 'ratio' | 'tiered_expr'
  billing_usage_schema: BillingUsageSchema
  billing_usage_examples?: BillingUsageExample[]
}
