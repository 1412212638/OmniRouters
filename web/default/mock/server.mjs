/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import http from 'node:http'
import { meta as vidu } from '../../../plugins/tasks/vidu/plugin.js'

const port = Number(process.env.MOCK_API_PORT || 3000)

const vendors = [
  { id: 10, name: 'Vidu', icon: 'Vidu.Color', description: 'Video generation' },
  {
    id: 1,
    name: 'OpenAI',
    icon: 'openai',
    description: 'Flagship reasoning, multimodal, and realtime models.',
  },
  {
    id: 2,
    name: 'Anthropic',
    icon: 'anthropic',
    description: 'Claude models for long-context writing and analysis.',
  },
  {
    id: 3,
    name: 'Google',
    icon: 'google',
    description: 'Gemini models for multimodal and high-context workloads.',
  },
  {
    id: 4,
    name: 'DeepSeek',
    icon: 'deepseek',
    description: 'Reasoning and coding focused open models.',
  },
  {
    id: 5,
    name: 'ByteDance',
    icon: 'bytedance',
    description: 'Video and creative generation models.',
  },
  {
    id: 6,
    name: 'Alibaba Cloud',
    icon: 'alibabacloud',
    description: 'Regional inference and cloud-hosted foundation models.',
  },
  {
    id: 7,
    name: 'Tencent Cloud',
    icon: 'tencentcloud',
    description: 'Hosted language and multimodal inference.',
  },
  {
    id: 8,
    name: 'SiliconFlow',
    icon: 'siliconcloud',
    description:
      'Open model inference across text, image, and embedding tasks.',
  },
  {
    id: 9,
    name: 'OpenRouter',
    icon: 'openrouter',
    description: 'Multi-provider model routing and inference.',
  },
]

const groupRatio = {
  default: 1,
  premium: 0.85,
  research: 0.6,
}

const usableGroup = {
  default: { desc: 'Default', ratio: 1 },
  premium: { desc: 'Premium', ratio: 0.85 },
  research: { desc: 'Research', ratio: 0.6 },
}
const demoAutoGroups = ['default']

// Local-only credentials used by `bun run dev:mock` previews.
const demoUser = {
  id: 1,
  username: 'demo',
  display_name: 'Demo User',
  email: 'demo@example.com',
  role: 1,
  status: 1,
  group: 'default',
  quota: 500000,
  used_quota: 0,
  request_count: 0,
}
const demoAccessToken = 'local-preview-token'
const demoTokenRecords = [
  { id: 1, organization_id: 0, name: 'Studio · Default', group: 'default', status: 1, remain_quota: 100000, used_quota: 12800 },
  { id: 3, organization_id: 0, name: 'Production · Premium', group: 'premium', status: 1, remain_quota: 420000, used_quota: 80600 },
  { id: 5, organization_id: 0, name: 'Legacy integration', group: 'default', status: 2, remain_quota: 0, used_quota: 240000 },
  { id: 2, organization_id: 1, name: 'Organization · Studio', group: 'default', status: 1, remain_quota: 300000, used_quota: 52700 },
  { id: 4, organization_id: 1, name: 'Organization · Batch jobs', group: 'research', status: 1, remain_quota: 800000, used_quota: 110000 },
]
let nextDemoTokenId = 6

function demoTokenView(token) {
  return {
    unlimited_quota: false,
    expired_time: -1,
    created_time: Math.floor(Date.now() / 1000),
    accessed_time: 0,
    model_limits_enabled: false,
    model_limits: '',
    allow_ips: '',
    ...token,
    key: 'sk-local-preview-••••••••',
    effective_status: token.status === 1 ? 'active' : 'disabled',
  }
}

const demoBillingExports = [
  {
    task_id: 'systask_demo_billing_export',
    start_month: '2026-10',
    end_month: '2026-10',
    created_at: Math.floor(new Date('2026-11-01T10:15:00+08:00').getTime() / 1000),
    expires_at: Math.floor(new Date('2026-11-08T10:15:00+08:00').getTime() / 1000),
    status: 'succeeded',
  },
  {
    task_id: 'systask_demo_billing_export_running',
    start_month: '2026-11',
    end_month: '2026-11',
    created_at: Math.floor(new Date('2026-11-25T09:30:00+08:00').getTime() / 1000),
    expires_at: Math.floor(new Date('2026-12-02T09:30:00+08:00').getTime() / 1000),
    status: 'succeeded',
  },
].reverse().map((row) => ({ ...row, organization_id: 0, language: 'en', as_of: row.created_at }))

// Local preview fixtures only. Statement calculations and localized files live in the Go backend.
const demoUsage = {
  unit: 'Credits', charges: '1.25', refunds: '0', net_usage: '1.25', requests: 3, unconfirmed_usage: 0,
}
const demoModelUsage = { ...demoUsage, model: 'gpt-5.2', day: '' }
const demoRequests = [
  { day: '2026-10-27', amount: '0.5', quota: 250000, input: 1300, output: 350, cached: 200 },
  { day: '2026-10-14', amount: '0.4', quota: 200000, input: 1220, output: 300, cached: 180 },
  { day: '2026-10-05', amount: '0.35', quota: 175000, input: 1200, output: 300, cached: 100 },
]
const demoDays = demoRequests.map(({ day, amount }) => ({
  ...demoUsage, day, model: '', charges: amount, net_usage: amount, requests: 1,
}))
const demoUsageLogs = demoRequests.map((row, index) => ({
  id: index + 1, user_id: demoUser.id, organization_id: 0, username: demoUser.username, content: '',
  created_at: Date.parse(`${row.day}T12:00:00+08:00`) / 1000, type: 2, model_name: demoModelUsage.model,
  group: demoUser.group, token_name: 'Demo API key', token_id: 1, quota: row.quota,
  prompt_tokens: row.input, completion_tokens: row.output, is_stream: true, use_time: 2,
  request_id: `demo-billing-${index + 1}`, upstream_request_id: `demo-provider-${index + 1}`,
  other: JSON.stringify({ billing_source: 'wallet', cache_tokens: row.cached }),
}))
const demoBillingSnapshots = new Map()
let nextBillingId = 1

function hasDemoUsage(report) {
  return !report.organization_id && report.start_month <= '2026-10' && report.end_month >= '2026-10'
}

function demoOrganization(id, name) {
  const now = Math.floor(Date.now() / 1000)
  return {
    organization: {
      id,
      name,
      owner_user_id: demoUser.id,
      group: demoUser.group,
      quota: 0,
      used_quota: 0,
      request_count: 0,
      created_at: now,
      updated_at: now,
    },
    membership: {
      organization_id: id,
      user_id: demoUser.id,
      role: 'owner',
      status: 'active',
      monthly_quota_limit: 0,
    },
    monthly_used_quota: 0,
    period: new Date().toISOString().slice(0, 7),
    member_count: 1,
  }
}

// Preview data only; the initial organization is recreated on mock restart.
const demoOrganizations = [demoOrganization(1, '测试组织')]

const demoPlans = [
  {
    id: 1,
    title: 'Starter Credits',
    subtitle: 'For trying the model catalog',
    price_amount: 5,
    currency: 'USD',
    duration_unit: 'month',
    duration_value: 1,
    quota_reset_period: 'never',
    enabled: true,
    sort_order: 1,
    allow_balance_pay: true,
    max_purchase_per_user: 0,
    total_amount: 500000,
    billing_mode: 'quota',
    allowed_models: [],
    allowed_groups: [],
  },
  {
    id: 2,
    title: 'Growth Credits',
    subtitle: 'More room for regular projects',
    price_amount: 15,
    currency: 'USD',
    duration_unit: 'month',
    duration_value: 1,
    quota_reset_period: 'monthly',
    enabled: true,
    sort_order: 2,
    allow_balance_pay: true,
    max_purchase_per_user: 3,
    total_amount: 2000000,
    billing_mode: 'quota',
    allowed_models: [],
    allowed_groups: [],
  },
  {
    id: 3,
    title: 'Team Credits',
    subtitle: 'A larger shared allowance',
    price_amount: 40,
    currency: 'USD',
    duration_unit: 'month',
    duration_value: 3,
    quota_reset_period: 'never',
    enabled: true,
    sort_order: 3,
    allow_balance_pay: true,
    max_purchase_per_user: 0,
    total_amount: 8000000,
    billing_mode: 'quota',
    allowed_models: [],
    allowed_groups: ['default', 'premium'],
  },
  {
    id: 4,
    title: 'GPT-4.1 专属套餐',
    subtitle: '仅限 GPT-4.1，每月重置词元数量',
    price_amount: 12,
    currency: 'USD',
    duration_unit: 'month',
    duration_value: 1,
    quota_reset_period: 'monthly',
    enabled: true,
    sort_order: 4,
    allow_balance_pay: true,
    max_purchase_per_user: 0,
    total_amount: 1000000,
    billing_mode: 'token',
    allowed_models: ['gpt-4.1'],
    allowed_groups: [],
  },
  {
    id: 5,
    title: '双模型词元套餐',
    subtitle: 'GPT-4.1 与 Claude Sonnet 共享词元数量',
    price_amount: 30,
    currency: 'USD',
    duration_unit: 'month',
    duration_value: 1,
    quota_reset_period: 'never',
    enabled: true,
    sort_order: 5,
    allow_balance_pay: true,
    max_purchase_per_user: 2,
    total_amount: 5000000,
    billing_mode: 'token',
    allowed_models: ['gpt-4.1', 'claude-4-sonnet'],
    allowed_groups: ['premium'],
  },
  {
    id: 6,
    title: '多模型不限词元套餐',
    subtitle: '不限词元数量，仍仅可使用指定模型',
    price_amount: 60,
    currency: 'USD',
    duration_unit: 'month',
    duration_value: 1,
    quota_reset_period: 'never',
    enabled: true,
    sort_order: 6,
    allow_balance_pay: true,
    max_purchase_per_user: 0,
    total_amount: 0,
    billing_mode: 'token',
    allowed_models: ['gpt-4.1', 'claude-4-sonnet', 'gemini-2.5-pro'],
    allowed_groups: [],
  },
]

const supportedEndpoint = {
  openai: { path: '/v1/chat/completions', method: 'POST' },
  'openai-response': { path: '/v1/responses', method: 'POST' },
  anthropic: { path: '/v1/messages', method: 'POST' },
  gemini: { path: '/v1beta/models/{model}:generateContent', method: 'POST' },
  embeddings: { path: '/v1/embeddings', method: 'POST' },
  'image-generation': { path: '/v1/images/generations', method: 'POST' },
  'openai-video': { path: '/v1/videos', method: 'POST' },
}

const availableVendorsByModel = {
  'gpt-4.1': [1, 9],
  'gpt-4.1-mini': [1, 9],
  o3: [1, 9],
  'claude-4-sonnet': [2, 9],
  'claude-4-opus': [2, 9],
  'gemini-2.5-pro': [3, 6, 7, 9],
  'gemini-2.5-flash': [3, 6, 7, 9],
  'deepseek-r1': [4, 6, 7, 8, 9],
  'deepseek-v4-flash': [4, 6, 7, 8, 9],
  'text-embedding-3-large': [1, 8, 9],
  'sora-2': [1, 9],
  'seedream-4.0': [5, 6, 9],
  'type-safe-demo': [6, 7, 9],
  'jev-1.14': [6, 7, 9],
}

const modelMetadata = {
  'gpt-4.1': {
    context_length: 1047576,
    max_output_tokens: 32768,
    knowledge_cutoff: '2024-06',
    release_date: '2025-04',
    parameter_count: 'Proprietary',
    capabilities: [
      'function_calling',
      'streaming',
      'vision',
      'json_mode',
      'structured_output',
      'tools',
      'web_search',
      'code_interpreter',
      'caching',
    ],
  },
  'gpt-4.1-mini': {
    context_length: 1047576,
    max_output_tokens: 32768,
    knowledge_cutoff: '2024-06',
    release_date: '2025-04',
    parameter_count: 'Proprietary',
    capabilities: [
      'function_calling',
      'streaming',
      'vision',
      'json_mode',
      'structured_output',
      'tools',
      'caching',
    ],
  },
  o3: {
    context_length: 200000,
    max_output_tokens: 100000,
    knowledge_cutoff: '2024-06',
    release_date: '2025-04',
    parameter_count: 'Proprietary',
    capabilities: [
      'reasoning',
      'function_calling',
      'streaming',
      'vision',
      'structured_output',
      'tools',
      'web_search',
      'code_interpreter',
    ],
  },
  'claude-4-sonnet': {
    context_length: 200000,
    max_output_tokens: 64000,
    knowledge_cutoff: '2025-03',
    release_date: '2025-05',
    parameter_count: 'Proprietary',
    capabilities: [
      'reasoning',
      'function_calling',
      'streaming',
      'vision',
      'tools',
      'caching',
    ],
  },
  'claude-4-opus': {
    context_length: 200000,
    max_output_tokens: 32000,
    knowledge_cutoff: '2025-03',
    release_date: '2025-05',
    parameter_count: 'Proprietary',
    capabilities: [
      'reasoning',
      'function_calling',
      'streaming',
      'vision',
      'tools',
      'caching',
    ],
  },
  'gemini-2.5-pro': {
    context_length: 1048576,
    max_output_tokens: 65536,
    knowledge_cutoff: '2025-01',
    release_date: '2025-03',
    parameter_count: 'Proprietary',
    capabilities: [
      'reasoning',
      'function_calling',
      'streaming',
      'vision',
      'json_mode',
      'structured_output',
      'tools',
      'caching',
    ],
  },
  'gemini-2.5-flash': {
    context_length: 1048576,
    max_output_tokens: 65536,
    knowledge_cutoff: '2025-01',
    release_date: '2025-04',
    parameter_count: 'Proprietary',
    capabilities: [
      'reasoning',
      'function_calling',
      'streaming',
      'vision',
      'json_mode',
      'structured_output',
      'tools',
      'caching',
    ],
  },
  'deepseek-r1': {
    context_length: 128000,
    max_output_tokens: 65536,
    knowledge_cutoff: '2024-07',
    release_date: '2025-01',
    parameter_count: '671B total / 37B active',
    capabilities: ['reasoning', 'streaming', 'json_mode', 'caching'],
  },
  'deepseek-v4-flash': {
    context_length: 131072,
    max_output_tokens: 32768,
    knowledge_cutoff: '2025-06',
    release_date: '2026-06',
    parameter_count: 'Open weights',
    capabilities: ['reasoning', 'streaming', 'json_mode', 'caching'],
  },
  'text-embedding-3-large': {
    context_length: 8191,
    max_output_tokens: 3072,
    release_date: '2024-01',
    parameter_count: 'Proprietary',
    capabilities: ['embeddings'],
  },
  'sora-2': {
    context_length: 100000,
    max_output_tokens: 10000,
    release_date: '2025-09',
    parameter_count: 'Proprietary',
    capabilities: ['streaming', 'vision'],
  },
  'seedream-4.0': {
    context_length: 12000,
    max_output_tokens: 1,
    release_date: '2025-09',
    parameter_count: 'Proprietary',
    capabilities: ['vision'],
  },
  'type-safe-demo': {
    context_length: 32768,
    max_output_tokens: 8192,
    knowledge_cutoff: '2025-12',
    release_date: '2026-06',
    parameter_count: 'Plugin-backed',
    capabilities: ['function_calling', 'streaming', 'structured_output'],
  },
  'jev-1.14': {
    context_length: 131072,
    max_output_tokens: 32768,
    knowledge_cutoff: '2025-12',
    release_date: '2026-09',
    parameter_count: 'Plugin-backed',
    capabilities: ['function_calling', 'streaming', 'structured_output'],
  },
}

const models = [
  {
    id: 1,
    model_name: 'gpt-4.1',
    description:
      'General purpose flagship model with strong coding and tool use.',
    vendor_id: 1,
    quota_type: 0,
    model_ratio: 2,
    completion_ratio: 8,
    cache_ratio: 0.5,
    enable_groups: ['default', 'premium'],
    tags: 'chat,tools,vision,reasoning',
    supported_endpoint_types: ['openai', 'openai-response'],
    tool_prices: [
      {
        name: 'web_search_preview',
        label: 'Web Search Preview',
        price_per_1k: 25,
      },
      { name: 'file_search', label: 'File Search', price_per_1k: 2.5 },
      {
        name: 'image_generation',
        label: 'Image Generation',
        price_per_1k: 150,
      },
    ],
  },
  {
    id: 2,
    model_name: 'gpt-4.1-mini',
    description: 'Fast and economical model for everyday product traffic.',
    vendor_id: 1,
    quota_type: 0,
    model_ratio: 0.4,
    completion_ratio: 1.6,
    cache_ratio: 0.1,
    enable_groups: ['default', 'premium', 'research'],
    tags: 'chat,fast,tools',
    supported_endpoint_types: ['openai', 'openai-response'],
    tool_prices: [
      {
        name: 'web_search_preview',
        label: 'Web Search Preview',
        price_per_1k: 25,
      },
      { name: 'file_search', label: 'File Search', price_per_1k: 2.5 },
    ],
  },
  {
    id: 3,
    model_name: 'o3',
    description: 'Reasoning model for complex analysis and multi-step tasks.',
    vendor_id: 1,
    quota_type: 0,
    model_ratio: 10,
    completion_ratio: 40,
    enable_groups: ['premium', 'research'],
    tags: 'reasoning,coding,math',
    supported_endpoint_types: ['openai-response'],
    billing_mode: 'tiered_expr',
    billing_expr:
      'tier(p, 0, 100000, 10) + tier(c, 0, 100000, 40) * if(reasoning_tokens > 0, 1.2, 1)',
    pricing_version: 'mock-2026-06',
    tool_prices: [
      {
        name: 'web_search_preview',
        label: 'Web Search Preview',
        price_per_1k: 10,
      },
      { name: 'file_search', label: 'File Search', price_per_1k: 2.5 },
    ],
  },
  {
    id: 4,
    model_name: 'claude-4-sonnet',
    description:
      'Balanced Claude model for coding, agents, and long documents.',
    vendor_id: 2,
    quota_type: 0,
    model_ratio: 3,
    completion_ratio: 15,
    cache_ratio: 0.3,
    create_cache_ratio: 3.75,
    enable_groups: ['default', 'premium'],
    tags: 'chat,coding,long-context,tools',
    supported_endpoint_types: ['anthropic'],
    tool_prices: [
      { name: 'web_search', label: 'Web Search', price_per_1k: 10 },
    ],
  },
  {
    id: 5,
    model_name: 'claude-4-opus',
    description:
      'High-capability Claude model for deep reasoning and difficult code.',
    vendor_id: 2,
    quota_type: 0,
    model_ratio: 15,
    completion_ratio: 75,
    cache_ratio: 1.5,
    create_cache_ratio: 18.75,
    enable_groups: ['default', 'premium'],
    tags: 'reasoning,coding,long-context',
    supported_endpoint_types: ['anthropic'],
    tool_prices: [
      { name: 'web_search', label: 'Web Search', price_per_1k: 10 },
    ],
  },
  {
    id: 6,
    model_name: 'gemini-2.5-pro',
    description: 'Large-context multimodal model for research and analysis.',
    vendor_id: 3,
    quota_type: 0,
    model_ratio: 1.25,
    completion_ratio: 10,
    cache_ratio: 0.31,
    enable_groups: ['default', 'premium', 'research'],
    tags: 'chat,vision,long-context,reasoning',
    supported_endpoint_types: ['gemini'],
    tool_prices: [
      { name: 'google_search', label: 'Google Search', price_per_1k: 0 },
      {
        name: 'google_search_grounded_prompt',
        label: 'Google Search Grounded Prompt',
        price_per_1k: 35,
      },
    ],
  },
  {
    id: 7,
    model_name: 'gemini-2.5-flash',
    description:
      'Low-latency Gemini model for high-volume application traffic.',
    vendor_id: 3,
    quota_type: 0,
    model_ratio: 0.3,
    completion_ratio: 2.5,
    cache_ratio: 0.075,
    enable_groups: ['default', 'premium', 'research'],
    tags: 'chat,fast,vision',
    supported_endpoint_types: ['gemini'],
    tool_prices: [
      { name: 'google_search', label: 'Google Search', price_per_1k: 0 },
      {
        name: 'google_search_grounded_prompt',
        label: 'Google Search Grounded Prompt',
        price_per_1k: 35,
      },
    ],
  },
  {
    id: 8,
    model_name: 'deepseek-r1',
    description:
      'Reasoning model tuned for math, coding, and structured answers.',
    vendor_id: 4,
    quota_type: 0,
    model_ratio: 0.55,
    completion_ratio: 2.19,
    cache_ratio: 0.14,
    enable_groups: ['default', 'research'],
    tags: 'reasoning,coding,math',
    supported_endpoint_types: ['openai'],
    tool_prices: [
      { name: 'deepseek_search', label: 'DeepSeek Search', price_per_1k: 0.75 },
      { name: 'deepseek_fetch', label: 'DeepSeek Fetch', price_per_1k: 0.75 },
    ],
  },
  {
    id: 12,
    model_name: 'deepseek-v4-flash',
    description:
      'Reasoning model with scheduled peak pricing for production traffic.',
    vendor_id: 4,
    quota_type: 0,
    model_ratio: 0.15,
    completion_ratio: 0.6,
    cache_ratio: 0.003,
    enable_groups: ['default', 'premium', 'research'],
    tags: 'reasoning,coding,peak-hours',
    supported_endpoint_types: ['openai'],
    billing_mode: 'tiered_expr',
    billing_expr:
      '(tier("base", p * 0.15 + c * 0.6 + cr * 0.003)) * (weekday("Asia/Shanghai") >= 1 && weekday("Asia/Shanghai") < 6 && hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 12 ? 2 : 1) * (weekday("Asia/Shanghai") >= 1 && weekday("Asia/Shanghai") < 6 && hour("Asia/Shanghai") >= 14 && hour("Asia/Shanghai") < 18 ? 2 : 1)',
    pricing_version: 'mock-2026-06',
    tool_prices: [
      { name: 'deepseek_search', label: 'DeepSeek Search', price_per_1k: 0.75 },
      { name: 'deepseek_fetch', label: 'DeepSeek Fetch', price_per_1k: 0.75 },
    ],
  },
  {
    id: 9,
    model_name: 'text-embedding-3-large',
    description: 'Embedding model for semantic search and retrieval pipelines.',
    vendor_id: 1,
    quota_type: 0,
    model_ratio: 0.13,
    completion_ratio: 0,
    enable_groups: ['default', 'premium', 'research'],
    tags: 'embedding,retrieval',
    supported_endpoint_types: ['embeddings'],
  },
  {
    id: 10,
    model_name: 'sora-2',
    description: 'Video generation model with per-request resolution pricing.',
    vendor_id: 1,
    quota_type: 1,
    model_ratio: 0,
    completion_ratio: 0,
    model_price: 0.12,
    enable_groups: ['premium'],
    tags: 'video,creative',
    supported_endpoint_types: ['openai-video'],
    sora_per_request_pricing: {
      enabled: true,
      resolution_tiers: [
        { value: '720p', multiplier: 1 },
        { value: '1080p', multiplier: 1.8 },
      ],
      audio_generation_surcharge: 0.03,
    },
  },
  {
    id: 11,
    model_name: 'seedream-4.0',
    description: 'Image generation model for marketing and product visuals.',
    vendor_id: 5,
    quota_type: 1,
    model_ratio: 0,
    completion_ratio: 0,
    model_price: 0.018,
    image_ratio: 1,
    enable_groups: ['default', 'premium'],
    tags: 'image,creative',
    supported_endpoint_types: ['image-generation'],
    billing_mode: 'tiered_expr',
    billing_expr:
      'param("resolution") == "1K" ? tier("1K", 68000) : param("resolution") == "2K" ? tier("2K", 75000) : param("resolution") == "4K" ? tier("4K", 80000) : tier("default", 80000)',
    pricing_version: 'mock-2026-06',
  },
  {
    id: 13,
    model_name: 'type-safe-demo',
    description:
      'Task billing demo with TypeSafe and Quality Check plugin pricing.',
    vendor_id: 6,
    quota_type: 1,
    model_ratio: 0,
    completion_ratio: 0,
    model_price: 0.02,
    enable_groups: ['default', 'premium'],
    tags: 'task,plugin,structured-output',
    supported_endpoint_types: ['openai'],
    billing_plugin_variants: [
      {
        plugin_key: 'type-safe',
        plugin_name: 'TypeSafe',
        billing_mode: 'tiered_expr',
        billing_expr:
          'tier("default", u("input_tokens") * 10 / 1000000 + u("output_tokens") * 20 / 1000000)',
        billing_usage_schema: {
          input_tokens: {
            type: 'number',
            unit: 'token',
            description: 'Input tokens',
          },
          output_tokens: {
            type: 'number',
            unit: 'token',
            description: 'Output tokens',
          },
        },
        billing_usage_examples: [
          {
            label: 'Standard validation',
            facts: { input_tokens: 1000, output_tokens: 500 },
          },
        ],
      },
      {
        plugin_key: 'quality-check',
        plugin_name: 'Quality Check',
        billing_mode: 'tiered_expr',
        billing_expr:
          'tier("default", u("input_tokens") * 6 / 1000000 + u("output_tokens") * 12 / 1000000)',
        billing_usage_schema: {
          input_tokens: {
            type: 'number',
            unit: 'token',
            description: 'Input tokens',
          },
          output_tokens: {
            type: 'number',
            unit: 'token',
            description: 'Output tokens',
          },
        },
        billing_usage_examples: [
          {
            label: 'Quality scan',
            facts: { input_tokens: 1000, output_tokens: 300 },
          },
        ],
      },
    ],
  },
  {
    id: 14,
    model_name: 'jev-1.14',
    description:
      'JEV 1.14 model with TypeSafe structured-output validation pricing.',
    vendor_id: 6,
    quota_type: 1,
    model_ratio: 0,
    completion_ratio: 0,
    model_price: 0.02,
    enable_groups: ['default', 'premium'],
    tags: 'task,plugin,structured-output,jev',
    supported_endpoint_types: ['openai'],
    billing_mode: 'tiered_expr',
    billing_expr: 'tier("base", u("input_tokens") * 0.042 / 1000000)',
    billing_usage_schema: {
      input_tokens: {
        type: 'number',
        unit: 'token',
        description: 'Input tokens',
      },
    },
    billing_plugin_variants: [
      {
        plugin_key: 'type-safe',
        plugin_name: 'TypeSafe',
        billing_mode: 'tiered_expr',
        billing_expr:
          'tier("default", u("input_tokens") * 10 / 1000000 + u("output_tokens") * 20 / 1000000)',
        billing_usage_schema: {
          input_tokens: {
            type: 'number',
            unit: 'token',
            description: 'Input tokens',
          },
          output_tokens: {
            type: 'number',
            unit: 'token',
            description: 'Output tokens',
          },
        },
        billing_usage_examples: [
          {
            label: 'JEV validation',
            facts: { input_tokens: 1200, output_tokens: 450 },
          },
        ],
      },
    ],
  },
  {
    id: 15,
    model_name: 'agent-mv-1.0',
    description:
      'One-click music video generation with optional lip sync and resolution-based pricing.',
    vendor_id: 5,
    quota_type: 1,
    model_ratio: 0,
    completion_ratio: 0,
    model_price: 0.1875,
    enable_groups: ['default', 'premium'],
    tags: 'video,music-video,creative',
    supported_endpoint_types: ['openai-video'],
    billing_mode: 'tiered_expr',
    billing_expr:
      'u("resolution") == "540p" ? tier("540p", u("audio_seconds") * 0.1875) : u("resolution") == "720p" && u("lip_sync") == false ? tier("720p", u("audio_seconds") * 0.25) : u("resolution") == "720p" && u("lip_sync") == true ? tier("720p_lip_sync", u("audio_seconds") * 0.375) : u("resolution") == "1080p" && u("lip_sync") == false ? tier("1080p", u("audio_seconds") * 0.3125) : tier("1080p_lip_sync", u("audio_seconds") * 0.4375)',
    billing_usage_schema: {
      audio_seconds: {
        type: 'number',
        unit: 'second',
        description: { en: 'Audio duration', zh: '音频时长' },
      },
      resolution: {
        enum: ['540p', '720p', '1080p'],
        description: { en: 'Output resolution', zh: '输出分辨率' },
      },
      lip_sync: {
        type: 'boolean',
        description: { en: 'Lip sync', zh: '对口型' },
      },
    },
    billing_usage_examples: [
      { label: '540p · 60s', facts: { audio_seconds: 60, resolution: '540p', lip_sync: false } },
      { label: '720p · 60s · lip sync', facts: { audio_seconds: 60, resolution: '720p', lip_sync: true } },
    ],
  },
  {
    id: 16,
    model_name: 'agent-mv-2.0',
    description:
      'Premium music video generation with performance, singing, and dance modes.',
    vendor_id: 5,
    quota_type: 1,
    model_ratio: 0,
    completion_ratio: 0,
    model_price: 0.65625,
    enable_groups: ['default', 'premium'],
    tags: 'video,music-video,creative,premium',
    supported_endpoint_types: ['openai-video'],
    billing_mode: 'tiered_expr',
    billing_expr:
      'u("mode") == "perform" && u("resolution") == "720p" ? tier("perform_720p", u("audio_seconds") * 0.65625) : u("mode") == "perform" && u("resolution") == "1080p" ? tier("perform_1080p", u("audio_seconds") * 0.78125) : u("mode") == "sing" && u("resolution") == "720p" ? tier("sing_720p", u("audio_seconds") * 0.75) : u("mode") == "sing" && u("resolution") == "1080p" ? tier("sing_1080p", u("audio_seconds") * 0.875) : u("mode") == "sing_perform" && u("resolution") == "720p" ? tier("sing_perform_720p", u("audio_seconds") * 0.75) : u("mode") == "sing_perform" && u("resolution") == "1080p" ? tier("sing_perform_1080p", u("audio_seconds") * 0.875) : u("mode") == "dance" && u("resolution") == "720p" ? tier("dance_720p", u("audio_seconds") * 0.75) : tier("dance_1080p", u("audio_seconds") * 0.875)',
    billing_usage_schema: {
      audio_seconds: {
        type: 'number',
        unit: 'second',
        description: { en: 'Audio duration', zh: '音频时长' },
      },
      resolution: {
        enum: ['720p', '1080p'],
        description: { en: 'Output resolution', zh: '输出分辨率' },
      },
      mode: {
        enum: ['perform', 'sing', 'sing_perform', 'dance'],
        enumLabels: {
          perform: { en: 'Performance', zh: '演绎' },
          sing: { en: 'Singing', zh: '演唱' },
          sing_perform: { en: 'Sing + performance', zh: '演唱 + 演绎' },
          dance: { en: 'Dance', zh: '舞蹈' },
        },
        description: { en: 'Generation mode', zh: '生成模式' },
      },
    },
    billing_usage_examples: [
      { label: 'Performance · 720p · 60s', facts: { audio_seconds: 60, resolution: '720p', mode: 'perform' } },
      { label: 'Singing · 1080p · 60s', facts: { audio_seconds: 60, resolution: '1080p', mode: 'sing' } },
    ],
  },
]

for (const [index, [name, price, expression]] of [
  ['agent-ecommerce-ad-1.0', 1.25, 'tier("1080p", u("billable_seconds") * 1.25)'],
  ['agent-drama-ad-1.0', 0.65625, 'u("ad_tier") == "720p_standard" ? tier("720p_standard", u("billable_seconds") * 1.0625) : u("ad_tier") == "720p_fast" ? tier("720p_fast", u("billable_seconds") * 0.65625) : tier("1080p_standard", u("billable_seconds") * 2.65625)'],
].entries()) {
  const profile = vidu.usageProfiles.find(profile => profile.models.includes(name))
  models.push({
    id: 17 + index, model_name: name, vendor_id: 10, quota_type: 1,
    model_ratio: 0, completion_ratio: 0, model_price: price, enable_groups: ['default', 'premium'],
    tags: 'video,advertising', supported_endpoint_types: ['openai-video', 'openai-response'],
    billing_mode: 'tiered_expr', billing_expr: expression,
    billing_usage_schema: profile.schema, billing_usage_examples: profile.examples,
  })
}

const mockVariants = Array.from({ length: 24 }, (_, index) => {
  const source = models[index % models.length]
  const sequence = String(index + 1).padStart(2, '0')
  return {
    ...source,
    id: 100 + index,
    model_name: `${source.model_name}-mock-${sequence}`,
    description: `${source.description} Mock catalog variant ${sequence}.`,
  }
})

models.push(...mockVariants)

const baseCreatedTime = Math.floor(
  new Date('2026-06-16T09:00:00+08:00').getTime() / 1000
)

for (const [index, model] of models.entries()) {
  const endpoints = model.supported_endpoint_types || []
  const tags = String(model.tags || '').split(/[,;|\s]+/)
  const baseModelName = model.model_name.replace(/-mock-\d+$/, '')
  const metadata = modelMetadata[baseModelName] || {}
  const listedVendors = availableVendorsByModel[baseModelName] || [
    model.vendor_id,
  ]

  model.created_time = baseCreatedTime - index * 60 * 60
  model.context_length = metadata.context_length ?? 128000
  model.context_length_display = model.context_length.toLocaleString()
  model.max_output_tokens = metadata.max_output_tokens ?? 16384
  model.max_output_tokens_display = model.max_output_tokens.toLocaleString()
  model.knowledge_cutoff = metadata.knowledge_cutoff ?? '2025-01'
  model.release_date = metadata.release_date ?? '2025-06'
  model.parameter_count = metadata.parameter_count ?? 'Open weights'
  model.capabilities = metadata.capabilities ?? [
    'streaming',
    'function_calling',
  ]
  model.available_vendors = listedVendors
    .filter(
      (vendorId) => vendorId && vendors.some((vendor) => vendor.id === vendorId)
    )
    .map((vendorId) => vendors.find((vendor) => vendor.id === vendorId))
  model.rate_limits = {
    default: { rpm: 60, tpm: 120000, rpd: 10000 },
    premium: { rpm: 120, tpm: 300000, rpd: 30000 },
    research: { rpm: 30, tpm: 60000, rpd: 3000 },
  }
  model.model_group_ratio = {
    default: 1,
    premium:
      model.model_name.includes('mini') || model.model_name.includes('flash')
        ? 0.85
        : 1.1,
    research: 0.7,
  }

  if (endpoints.includes('embeddings')) {
    model.input_modalities = ['text']
    model.output_modalities = ['embedding']
  } else if (endpoints.includes('image-generation')) {
    model.input_modalities = ['text', 'image']
    model.output_modalities = ['image']
  } else if (endpoints.includes('openai-video')) {
    model.input_modalities = ['text', 'image']
    model.output_modalities = ['video']
  } else {
    model.input_modalities = tags.includes('vision')
      ? ['text', 'image']
      : ['text']
    model.output_modalities = ['text']
  }
}

function statusResponse() {
  return {
    success: true,
    data: {
      system_name: 'OmniRouters Mock',
      model_square_theme: 'catalog',
      logo: '/logo.png',
      footer_html: '',
      demo_site_enabled: true,
      display_token_stat_enabled: true,
      display_in_currency: true,
      quota_display_type: 'CNY',
      default_use_auto_group: true,
      quota_per_unit: 500000,
      price: 1,
      usd_exchange_rate: 1,
      custom_currency_symbol: '¥',
      custom_currency_exchange_rate: 1,
      HeaderNavModules: JSON.stringify({
        home: true,
        console: true,
        pricing: { enabled: true, requireAuth: false },
        playground: { enabled: true, requireAuth: false },
        rankings: { enabled: true, requireAuth: false },
        docs: true,
        about: true,
      }),
    },
  }
}

function pricingResponse() {
  return {
    success: true,
    data: models,
    vendors,
    group_ratio: groupRatio,
    usable_group: usableGroup,
    supported_endpoint: supportedEndpoint,
    auto_groups: demoAutoGroups,
    group_model_ratio: Object.fromEntries(
      Object.entries(usableGroup).map(([group]) => [
        group,
        Object.fromEntries(
          models.map((model) => [
            model.model_name,
            model.model_group_ratio?.[group] ?? 1,
          ])
        ),
      ])
    ),
    group_model_ratio_expiry: {},
  }
}

function perfSummaryResponse() {
  return {
    success: true,
    data: {
      models: models.map((model, index) => ({
        model_name: model.model_name,
        avg_latency_ms: 850 + index * 85,
        success_rate: Math.max(0.94, 0.995 - index * 0.004),
        avg_tps: Math.max(18, 75 - index * 4),
        request_count: 12000 + index * 3100,
      })),
    },
  }
}

function perfMetricsResponse(url) {
  const modelName = url.searchParams.get('model') || 'gpt-4.1'
  const now = Date.now()
  const series = Array.from({ length: 24 }, (_, index) => ({
    ts: now - (23 - index) * 60 * 60 * 1000,
    avg_ttft_ms: 180 + index * 4,
    avg_latency_ms: 900 + index * 20,
    success_rate: 0.985 - (index % 5) * 0.003,
    avg_tps: 62 - (index % 7),
  }))

  return {
    success: true,
    data: {
      model_name: modelName,
      series_schema: 'hourly',
      groups: Object.keys(usableGroup).map((group, index) => ({
        group,
        avg_ttft_ms: 190 + index * 25,
        avg_latency_ms: 960 + index * 120,
        success_rate: 0.99 - index * 0.012,
        avg_tps: 64 - index * 8,
        series,
      })),
    },
  }
}

function json(res, status, payload) {
  const body = JSON.stringify(payload, null, 2)
  res.writeHead(status, {
    'content-type': 'application/json; charset=utf-8',
    'cache-control': 'no-store',
    'access-control-allow-origin': 'http://localhost:8080',
    'access-control-allow-credentials': 'true',
  })
  res.end(body)
}

function isDemoAuthenticated(req) {
  const authorization = req.headers.authorization || ''
  return authorization === `Bearer ${demoAccessToken}`
}

function readJson(req) {
  return new Promise((resolve) => {
    let body = ''
    req.on('data', (chunk) => {
      body += chunk
    })
    req.on('end', () => {
      try {
        resolve(body ? JSON.parse(body) : {})
      } catch {
        resolve({})
      }
    })
  })
}

function authRequired(res) {
  json(res, 401, { success: false, message: 'Please sign in' })
}

function notFound(res, pathname) {
  json(res, 404, {
    success: false,
    message: `No mock route for ${pathname}`,
  })
}

function crc32(input) {
  let crc = 0xffffffff
  for (const byte of input) {
    crc ^= byte
    for (let bit = 0; bit < 8; bit += 1) {
      crc = (crc >>> 1) ^ (crc & 1 ? 0xedb88320 : 0)
    }
  }
  return (crc ^ 0xffffffff) >>> 0
}

function uint32(value) {
  const result = Buffer.alloc(4)
  result.writeUInt32LE(value >>> 0)
  return result
}

function uint16(value) {
  const result = Buffer.alloc(2)
  result.writeUInt16LE(value)
  return result
}

function storeZip(entries) {
  const localParts = []
  const centralParts = []
  let offset = 0
  for (const [name, value] of entries) {
    const nameBytes = Buffer.from(name)
    const data = Buffer.isBuffer(value) ? value : Buffer.from(value)
    const checksum = crc32(data)
    const local = Buffer.concat([
      Buffer.from('PK\x03\x04', 'binary'),
      uint16(20),
      uint16(0),
      uint16(0),
      uint16(0),
      uint16(0),
      uint32(checksum),
      uint32(data.length),
      uint32(data.length),
      uint16(nameBytes.length),
      uint16(0),
      nameBytes,
      data,
    ])
    localParts.push(local)
    centralParts.push(Buffer.concat([
      Buffer.from('PK\x01\x02', 'binary'),
      uint16(20),
      uint16(20),
      uint16(0),
      uint16(0),
      uint16(0),
      uint16(0),
      uint32(checksum),
      uint32(data.length),
      uint32(data.length),
      uint16(nameBytes.length),
      uint16(0),
      uint16(0),
      uint16(0),
      uint16(0),
      uint32(0),
      uint32(offset),
      nameBytes,
    ]))
    offset += local.length
  }
  const local = Buffer.concat(localParts)
  const central = Buffer.concat(centralParts)
  return Buffer.concat([
    local,
    central,
    Buffer.concat([
      Buffer.from('PK\x05\x06', 'binary'),
      uint16(0),
      uint16(0),
      uint16(entries.length),
      uint16(entries.length),
      uint32(central.length),
      uint32(local.length),
      uint16(0),
    ]),
  ])
}

function localWorkbook(hasUsage) {
  const contentTypes = '<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>'
  const relationships = '<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>'
  const workbook = '<?xml version="1.0" encoding="UTF-8" standalone="yes"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Overview" sheetId="1" r:id="rId1"/></sheets></workbook>'
  const workbookRelationships = '<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>'
  const modelRow = hasUsage ? '<row r="2"><c r="A2" t="inlineStr"><is><t>gpt-5.2</t></is></c><c r="B2"><v>1.25</v></c></row>' : ''
  const sheet = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>Model</t></is></c><c r="B1" t="inlineStr"><is><t>Charges</t></is></c></row>${modelRow}</sheetData></worksheet>`
  return storeZip([
    ['[Content_Types].xml', contentTypes],
    ['_rels/.rels', relationships],
    ['xl/workbook.xml', workbook],
    ['xl/_rels/workbook.xml.rels', workbookRelationships],
    ['xl/worksheets/sheet1.xml', sheet],
  ])
}

function localPdf(period, account, hasUsage) {
  const escapePdfText = (value) =>
    value.replaceAll('\\', '\\\\').replaceAll('(', '\\(').replaceAll(')', '\\)')
  const content = [
    `BT /F1 18 Tf 48 780 Td (${escapePdfText('OmniRouters Billing statement')}) Tj`,
    `0 -28 Td /F1 10 Tf (${escapePdfText(`${period} | ${account} | UTC+08:00`)}) Tj`,
    `0 -24 Td (${escapePdfText(`Charges: ${hasUsage ? 1.25 : 0} Credits`)}) Tj`,
    `0 -18 Td (${escapePdfText(`Requests: ${hasUsage ? 3 : 0}`)}) Tj ET`,
  ].join('\n')
  const objects = [
    '<< /Type /Catalog /Pages 2 0 R >>',
    '<< /Type /Pages /Kids [3 0 R] /Count 1 >>',
    '<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>',
    '<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>',
    `<< /Length ${Buffer.byteLength(content)} >>\nstream\n${content}\nendstream`,
  ]
  const output = ['%PDF-1.4\n% OmniRouters local billing statement preview\n']
  const offsets = [0]
  for (let index = 0; index < objects.length; index += 1) {
    offsets.push(Buffer.byteLength(output.join('')))
    output.push(`${index + 1} 0 obj\n${objects[index]}\nendobj\n`)
  }
  const xrefOffset = Buffer.byteLength(output.join(''))
  output.push(`xref\n0 ${objects.length + 1}\n`)
  output.push('0000000000 65535 f \n')
  for (const offset of offsets.slice(1)) {
    output.push(`${String(offset).padStart(10, '0')} 00000 n \n`)
  }
  output.push(
    `trailer\n<< /Size ${objects.length + 1} /Root 1 0 R >>\nstartxref\n${xrefOffset}\n%%EOF\n`,
  )
  return Buffer.from(output.join(''))
}

function localModelBillingDetails(period, hasUsage) {
  const rows = [
    [
      'Billing period',
      'Account',
      'Model',
      'Unit',
      'Requests',
      'Charges',
      'Task precharge',
      'Additional charge',
      'Refunds',
      'Net usage',
      'Recorded savings',
      'Unconfirmed usage (count)',
      'Input tokens',
      'Output tokens',
      'Cache read tokens',
      'Cache write tokens',
    ],
    [
      period,
      'Demo account',
      'gpt-5.2',
      'Credits',
      3,
      1.25,
      '',
      '',
      0,
      1.25,
      '',
      0,
      3720,
      950,
      480,
      '',
    ],
  ].slice(0, hasUsage ? 2 : 1)
  return Buffer.from(`\ufeff${rows.map((row) => row.join(',')).join('\n')}\n`)
}

function billingExportDownload(res, level, report) {
  const hasUsage = hasDemoUsage(report)
  const period = report.start_month === report.end_month ? report.start_month : `${report.start_month} - ${report.end_month}`
  const account = report.organization_id ? `Organization #${report.organization_id}` : 'Demo account'
  const pdf = localPdf(period, account, hasUsage)
  const xlsx = localWorkbook(hasUsage)
  const modelRow = hasUsage ? 'gpt-5.2,wallet,Credits,1.25\n' : ''
  const l2 = Buffer.from(`\ufeffModel,Billing source,Unit,Charges\n${modelRow}`)
  const l3 = localModelBillingDetails(period, hasUsage)
  const zip = storeZip([
    ['L0-statement.pdf', pdf],
    ['L1-summary.xlsx', xlsx],
    ['L2-resources.csv', l2],
    ['L3-details.csv', l3],
  ])
  const files = {
    zip: ['application/zip', zip],
    l0: ['application/pdf', pdf],
    l1: ['application/vnd.openxmlformats-officedocument.spreadsheetml.sheet', xlsx],
    l2: ['text/csv; charset=utf-8', l2],
    l3: ['text/csv; charset=utf-8', l3],
  }
  const [contentType, body] = files[level] || files.zip
  res.writeHead(200, {
    'content-type': contentType,
    'content-disposition': `attachment; filename="OmniRouters-billing-${level}"`,
    'cache-control': 'private, no-store',
  })
  res.end(body)
}

function demoBillingError(message, status = 400) {
  throw Object.assign(new Error(message), { status })
}

function demoBillingPage(rows, page = 1, size = 20) {
  if (!Number.isSafeInteger(page * size) || !Number.isSafeInteger(size) || !Number.isSafeInteger(page) ||
      page < 1 || size < 1 || size > 100) demoBillingError('invalid_page')
  return { page, page_size: size, total: rows.length, items: rows.slice((page - 1) * size, page * size) }
}

function demoBillingPeriod(org, input, now) {
  const { start_month: start, end_month: end } = input
  const month = /^\d{4}-(0[1-9]|1[0-2])$/
  const monthNumber = (value) => Number(value.slice(0, 4)) * 12 + Number(value.slice(5))
  if (!month.test(start) || !month.test(end) || start < '2000-01' || end < start ||
      monthNumber(end) - monthNumber(start) > 11 || Date.parse(`${end}-01T00:00:00+08:00`) / 1000 > now) {
    demoBillingError('invalid_period')
  }
  const scope = `${org}/${start}/${end}`
  if (input.as_of || input.snapshot) {
    const saved = demoBillingSnapshots.get(input.snapshot)
    if (!saved || saved.scope !== scope || saved.as_of !== Number(input.as_of)) demoBillingError('invalid_snapshot')
    return { start_month: start, end_month: end, as_of: saved.as_of, snapshot: input.snapshot }
  }
  const snapshot = `preview/${scope}/${now}`
  demoBillingSnapshots.set(snapshot, { scope, as_of: now })
  if (demoBillingSnapshots.size > 100) demoBillingSnapshots.delete(demoBillingSnapshots.keys().next().value)
  return { start_month: start, end_month: end, as_of: now, snapshot }
}

async function serveDemoBilling(req, res, url) {
  if (!isDemoAuthenticated(req)) return authRequired(res)
  const path = url.pathname.slice('/api/billing-exports'.length).replaceAll(/^\/|\/$/g, '')
  const params = Object.fromEntries(url.searchParams)
  const body = req.method === 'POST' && !path ? await readJson(req) : {}
  if (!body || typeof body !== 'object' || Array.isArray(body)) demoBillingError('invalid_period')
  for (const id of [params.user_id, body.user_id || undefined]) {
    if (id === undefined) continue
    if (!Number.isSafeInteger(Number(id)) || Number(id) < 1) demoBillingError('invalid_user')
    if (Number(id) !== demoUser.id) demoBillingError('admin_required', 403)
  }
  const queryOrg = Number(params.organization_id || 0)
  const org = Number(body.organization_id || queryOrg)
  const conflicting = queryOrg > 0 && org !== queryOrg
  if (!Number.isSafeInteger(org) || org < 0 || (params.organization_id && queryOrg <= 0) || conflicting) {
    demoBillingError('invalid_scope')
  }
  if (org && !demoOrganizations.some((row) => row.organization.id === org)) demoBillingError('manager_required', 403)
  const ok = (data) => json(res, 200, { success: true, data })
  const page = (rows, name = 'p', size = 20) => demoBillingPage(rows, Number(params[name] ?? 1), Number(params.page_size ?? size))
  const reports = demoBillingExports.filter((row) => row.organization_id === org)
  const now = Math.floor(Date.now() / 1000)
  if (!path && req.method === 'GET') {
    const items = reports.map((row) => ({ ...row, expired: row.expires_at <= now }))
    return ok(params.p === undefined && params.page_size === undefined ? items.slice(0, 30) : page(items))
  }
  if (path === 'overview' && req.method === 'GET') {
    const period = demoBillingPeriod(org, params, now)
    const sample = hasDemoUsage({ ...period, organization_id: org })
    const days = page(sample ? demoDays : [], 'day_page', 10)
    const models = page(sample ? [demoModelUsage] : [], 'model_page', 10)
    const orders = page([], 'order_page', 10)
    return ok({ ...period, display_unit: 'Credits', currency_symbol: '', exchange_rate: '',
      totals: sample ? [{ ...demoUsage, payments: '0', payment_refunds: '0', funding: '0', adjustments: '0',
        wallet_purchases: '0', unverified_payments: 0, unverified_purchases: 0 }] : [],
      orders: orders.items, order_total: 0, models: models.items, model_total: models.total, days: days.items, day_total: days.total,
    })
  }
  if (path === 'usage-logs' && req.method === 'GET') {
    const start = Number(params.start_timestamp)
    const end = Number(params.end_timestamp)
    const type = Number(params.type || 0)
    if (!Number.isSafeInteger(start) || !Number.isSafeInteger(end) || start <= 0 || end < start ||
        end - start >= 366 * 86400 || ![0, 2, 6].includes(type)) demoBillingError('invalid_period')
    const keys = ['model_name', 'group', 'token_name', 'request_id', 'upstream_request_id']
    const rows = org ? [] : demoUsageLogs.filter((row) => row.created_at >= start && row.created_at <= end &&
      (!type || row.type === type) && (params.empty_model !== 'true' || Boolean(params.model_name)) &&
      keys.every((key) => !params[key] || params[key] === row[key]))
    return ok(page(rows))
  }
  const match = path.match(/^([^/]+)\/(regenerate|zip|l[0-3])$/)
  const action = match?.[2]
  const source = reports.find((row) => row.task_id === match?.[1])
  if (req.method === 'POST' && (!path || (source && action === 'regenerate'))) {
    const period = source || demoBillingPeriod(org, body, now)
    const language = source?.language || body.language || 'en'
    if (!['zh', 'en'].includes(language)) demoBillingError('invalid_language')
    if (demoBillingExports.some((row) => row.status === 'running')) demoBillingError('already_queued', 409)
    const task = { task_id: `systask_demo_billing_export_${nextBillingId++}`, organization_id: org,
      start_month: period.start_month, end_month: period.end_month, as_of: period.as_of, language,
      created_at: now, expires_at: now + 7 * 86400, status: 'running' }
    demoBillingExports.unshift(task)
    setTimeout(() => { task.status = 'succeeded' }, 350).unref()
    return ok(null)
  }
  if (req.method === 'GET' && source?.status === 'succeeded' && source.expires_at > now && action !== 'regenerate') {
    return billingExportDownload(res, action, source)
  }
  return notFound(res, url.pathname)
}

const server = http.createServer((req, res) => {
  const url = new URL(req.url || '/', `http://localhost:${port}`)

  if (req.method === 'OPTIONS') {
    res.writeHead(204, {
      'access-control-allow-origin': 'http://localhost:8080',
      'access-control-allow-credentials': 'true',
      'access-control-allow-methods': 'GET,POST,OPTIONS',
      'access-control-allow-headers':
        'content-type,authorization,new-api-user,new-api-organization',
    })
    res.end()
    return
  }

  if (url.pathname === '/') {
    res.writeHead(200, { 'content-type': 'text/plain; charset=utf-8' })
    res.end(
      [
        'OmniRouters mock API is running.',
        'Start the frontend separately, then open /pricing on the frontend port.',
      ].join('\n')
    )
    return
  }

  if (url.pathname === '/api/status') return json(res, 200, statusResponse())
  if (url.pathname === '/api/setup') {
    return json(res, 200, { success: true, data: { status: true } })
  }
  if (url.pathname === '/api/home_page_content') {
    return json(res, 200, { success: true, data: '' })
  }
  if (url.pathname === '/api/pricing') return json(res, 200, pricingResponse())
  if (url.pathname === '/api/notice') {
    return json(res, 200, { success: true, data: '' })
  }
  if (url.pathname === '/api/user/login' && req.method === 'POST') {
    return readJson(req).then((body) => {
      const username = String(body.username || '')
        .trim()
        .toLowerCase()
      const password = String(body.password || '')
      if (
        (username === 'demo' || username === demoUser.email) &&
        password === 'demo123456'
      ) {
        return json(res, 200, {
          success: true,
          message: 'Login successful',
          data: {
            id: demoUser.id,
            user: demoUser,
            access_token: demoAccessToken,
            token_type: 'Bearer',
          },
        })
      }
      return json(res, 401, {
        success: false,
        message: 'Invalid demo credentials',
      })
    })
  }
  if (url.pathname === '/api/user/self' && req.method === 'GET') {
    return isDemoAuthenticated(req)
      ? json(res, 200, { success: true, data: demoUser })
      : authRequired(res)
  }
  if (url.pathname === '/api/token/' && req.method === 'GET') {
    if (!isDemoAuthenticated(req)) return authRequired(res)
    const organizationId = Number(req.headers['new-api-organization'] || 0)
    const page = Math.max(1, Number(url.searchParams.get('p') || 1))
    const pageSize = Math.max(1, Number(url.searchParams.get('size') || 10))
    const tokens = demoTokenRecords
      .filter((token) => token.organization_id === organizationId)
      .map(demoTokenView)
    return json(res, 200, {
      success: true,
      data: {
        items: tokens.slice((page - 1) * pageSize, page * pageSize),
        total: tokens.length,
        page,
        page_size: pageSize,
      },
    })
  }
  if (url.pathname === '/api/token/' && req.method === 'PUT') {
    if (!isDemoAuthenticated(req)) return authRequired(res)
    return readJson(req).then((body) => {
      const organizationId = Number(req.headers['new-api-organization'] || 0)
      const token = demoTokenRecords.find(
        (item) =>
          item.id === Number(body.id) && item.organization_id === organizationId
      )
      if (!token) return json(res, 404, { success: false, message: 'API key not found' })
      if (url.searchParams.get('status_only') === 'true') {
        token.status = Number(body.status) === 1 ? 1 : 2
      } else {
        Object.assign(token, {
          name: String(body.name || token.name),
          group: String(body.group || token.group),
          remain_quota: Number(body.remain_quota ?? token.remain_quota),
          unlimited_quota: Boolean(body.unlimited_quota),
          expired_time: Number(body.expired_time ?? -1),
          model_limits_enabled: Boolean(body.model_limits_enabled),
          model_limits: String(body.model_limits || ''),
          allow_ips: String(body.allow_ips || ''),
        })
      }
      return json(res, 200, { success: true, data: demoTokenView(token) })
    })
  }
  if (url.pathname === '/api/token/' && req.method === 'POST') {
    if (!isDemoAuthenticated(req)) return authRequired(res)
    return readJson(req).then((body) => {
      const token = {
        id: nextDemoTokenId++,
        organization_id: Number(req.headers['new-api-organization'] || 0),
        name: String(body.name || 'New API key'),
        group: String(body.group || 'default'),
        status: 1,
        remain_quota: Number(body.remain_quota || 0),
        used_quota: 0,
      }
      demoTokenRecords.push(token)
      return json(res, 200, { success: true, data: demoTokenView(token) })
    })
  }
  const tokenPath = url.pathname.match(/^\/api\/token\/(\d+)\/?$/)
  if (tokenPath && (req.method === 'GET' || req.method === 'DELETE')) {
    if (!isDemoAuthenticated(req)) return authRequired(res)
    const tokenId = Number(tokenPath[1])
    const organizationId = Number(req.headers['new-api-organization'] || 0)
    const tokenIndex = demoTokenRecords.findIndex(
      (item) => item.id === tokenId && item.organization_id === organizationId
    )
    if (tokenIndex < 0) return json(res, 404, { success: false, message: 'API key not found' })
    if (req.method === 'GET') {
      return json(res, 200, { success: true, data: demoTokenView(demoTokenRecords[tokenIndex]) })
    }
    demoTokenRecords.splice(tokenIndex, 1)
    return json(res, 200, { success: true, data: null })
  }
  if (url.pathname === '/api/token/auto-groups' && req.method === 'GET') {
    if (!isDemoAuthenticated(req)) return authRequired(res)
    const organizationId = Number(req.headers['new-api-organization'] || 0)
    return json(res, 200, {
      success: true,
      data: { groups: organizationId ? [] : demoAutoGroups, max_count: 5 },
    })
  }
  if (url.pathname === '/api/user/self/groups' && req.method === 'GET') {
    if (!isDemoAuthenticated(req)) return authRequired(res)
    const organizationId = Number(req.headers['new-api-organization'] || 0)
    return json(res, 200, {
      success: true,
      data: {
        ...(!organizationId && { auto: { desc: 'Automatic routing', ratio: 'auto' } }),
        ...usableGroup,
      },
    })
  }
  if (url.pathname === '/api/user/models' && req.method === 'GET') {
    if (!isDemoAuthenticated(req)) return authRequired(res)
    const requestedGroup = url.searchParams.get('group')
    const modelGroups = requestedGroup === 'auto'
      ? demoAutoGroups
      : requestedGroup
        ? [requestedGroup]
        : Object.keys(usableGroup)
    return json(res, 200, {
      success: true,
      data: models
        .filter((model) =>
          model.enable_groups.includes('all') ||
          modelGroups.some((group) => model.enable_groups.includes(group))
        )
        .map((model) => model.model_name),
    })
  }
  if (url.pathname === '/api/user/auth/refresh' && req.method === 'POST') {
    return isDemoAuthenticated(req)
      ? json(res, 200, {
          success: true,
          data: {
            user: demoUser,
            access_token: demoAccessToken,
            token_type: 'Bearer',
          },
        })
      : authRequired(res)
  }
  if (url.pathname === '/api/billing-exports' || url.pathname.startsWith('/api/billing-exports/')) {
    return serveDemoBilling(req, res, url).catch((error) => {
      json(res, error.status || 500, { success: false, message: error.status ? error.message : 'mock_error' })
    })
  }
  if (
    url.pathname === '/api/organizations' ||
    url.pathname.startsWith('/api/organizations/')
  ) {
    if (!isDemoAuthenticated(req)) return authRequired(res)
    if (url.pathname === '/api/organizations') {
      if (req.method === 'GET') {
        return json(res, 200, { success: true, data: demoOrganizations })
      }
      if (req.method === 'POST') {
        return readJson(req).then((body) => {
          const name = typeof body.name === 'string' ? body.name.trim() : ''
          if (!name || Buffer.byteLength(name, 'utf8') > 128) {
            return json(res, 400, {
              success: false,
              message: 'Organization name must be between 1 and 128 bytes',
            })
          }
          if (demoOrganizations.length >= 20) {
            return json(res, 400, {
              success: false,
              message: 'Organization limit reached',
            })
          }
          const workspace = demoOrganization(demoOrganizations.length + 1, name)
          demoOrganizations.push(workspace)
          return json(res, 200, { success: true, data: workspace })
        })
      }
    }
    if (req.method === 'GET') {
      if (url.pathname === '/api/organizations/invitations') {
        return json(res, 200, { success: true, data: [] })
      }
      const match = url.pathname.match(
        /^\/api\/organizations\/(\d+)(?:\/(.+))?$/
      )
      const workspace = demoOrganizations.find(
        (entry) => entry.organization.id === Number(match?.[1])
      )
      if (!workspace) return notFound(res, url.pathname)
      const section = match[2]
      if (!section) return json(res, 200, { success: true, data: workspace })
      if (section === 'members') {
        return json(res, 200, {
          success: true,
          data: [
            { ...workspace.membership, ...demoUser, active_keys:0, monthly_used_quota: 0 },
          ],
        })
      }
      if (section === 'usage') {
        return json(res, 200, {
          success: true,
          data: {
            used_quota: 0,
            request_count: 0,
            monthly_used_quota: 0,
            total_tokens: 0,
          },
        })
      }
      if (section === 'logs' || section === 'activity' || (['tokens','wallet/transactions'].includes(section) && url.searchParams.has('p'))) {
        return json(res, 200, { success: true, data: { items: [], total: 0 } })
      }
      if (['invitations', 'tokens', 'wallet/transactions'].includes(section)) {
        return json(res, 200, { success: true, data: [] })
      }
    }
    return notFound(res, url.pathname)
  }
  if (url.pathname === '/api/subscription/plans' && req.method === 'GET') {
    return json(res, 200, {
      success: true,
      data: demoPlans.map((plan) => ({ plan })),
    })
  }
  if (url.pathname === '/api/subscription/self' && req.method === 'GET') {
    return isDemoAuthenticated(req)
      ? json(res, 200, {
          success: true,
          data: {
            subscriptions: [],
            all_subscriptions: [],
          },
        })
      : authRequired(res)
  }
  if (url.pathname === '/api/perf-metrics/summary') {
    return json(res, 200, perfSummaryResponse())
  }
  if (url.pathname === '/api/perf-metrics') {
    return json(res, 200, perfMetricsResponse(url))
  }

  notFound(res, url.pathname)
})

server.listen(port, () => {
  console.log(`Mock API listening on http://localhost:${port}`)
})
