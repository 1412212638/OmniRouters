import { Link } from '@tanstack/react-router'
import { ChevronRight, Gauge, KeyRound, ScrollText, Zap } from 'lucide-react'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { BundledLanguage } from 'shiki/bundle/web'

import { CodeBlock } from '@/components/ai-elements/code-block'
import { CopyButton } from '@/components/copy-button'
import {
  StaticDataTable,
  staticDataTableClassNames as tableStyles,
} from '@/components/data-table'
import { Button } from '@/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useStatus } from '@/hooks/use-status'

import { replaceModelInPath } from '../lib/model-helpers'
import type { PricingModel } from '../types'

// ---------------------------------------------------------------------------
// Code-sample registry
// ---------------------------------------------------------------------------
//
// Each sample is keyed by language and endpoint type. The endpoint type comes
// from the model's `supported_endpoint_types`; we render samples only for the
// types the model actually supports. This keeps copy-pasted code accurate and
// provider-shaped (OpenAI vs Anthropic vs Gemini, etc.).

type Lang = 'curl' | 'python' | 'typescript' | 'javascript'

const LANG_LABELS: Record<Lang, string> = {
  curl: 'cURL',
  python: 'Python',
  typescript: 'TypeScript',
  javascript: 'JavaScript',
}

const LANG_HIGHLIGHT: Record<Lang, BundledLanguage> = {
  curl: 'bash',
  python: 'python',
  typescript: 'typescript',
  javascript: 'javascript',
}

type SampleContext = {
  baseUrl: string
  apiKeyEnv: string
  modelName: string
  endpointType: string
  endpointPath: string
  streaming: boolean
}

const QUERY_ENDPOINT_TEMPLATES: Record<
  string,
  { path: string; method: string }
> = {
  'video-generation-query': {
    path: '/v1/video/generations/{task_id}',
    method: 'GET',
  },
  'openai-video-query': {
    path: '/v1/videos/{video_id}',
    method: 'GET',
  },
}

function pythonLiteral(value: unknown): string {
  if (value === null) return 'None'
  if (typeof value === 'boolean') return value ? 'True' : 'False'
  if (typeof value === 'string') return JSON.stringify(value)
  if (typeof value === 'number') return String(value)
  if (Array.isArray(value)) {
    return `[${value.map(pythonLiteral).join(', ')}]`
  }
  if (typeof value === 'object') {
    const entries = Object.entries(value).map(
      ([key, item]) => `${JSON.stringify(key)}: ${pythonLiteral(item)}`
    )
    return `{${entries.join(', ')}}`
  }
  return 'None'
}

function buildChatSample(lang: Lang, ctx: SampleContext): string {
  const url = `${ctx.baseUrl}${ctx.endpointPath}`
  const isResponses = ctx.endpointType === 'openai-response'
  const isReasoning = /^o[1-4]|reasoning|thinking|deepseek-r/i.test(
    ctx.modelName
  )
  const userMessage = 'Explain quantum entanglement in one paragraph.'

  const bodyJson = isResponses
    ? JSON.stringify(
        {
          model: ctx.modelName,
          input: userMessage,
          ...(ctx.streaming ? { stream: true } : {}),
        },
        null,
        2
      )
    : JSON.stringify(
        {
          model: ctx.modelName,
          messages: [{ role: 'user', content: userMessage }],
          ...(isReasoning ? {} : { temperature: 0.7 }),
          ...(ctx.streaming ? { stream: true } : {}),
        },
        null,
        2
      )

  const fnCall = isResponses ? 'responses.create' : 'chat.completions.create'

  if (lang === 'curl') {
    return [
      `curl ${url} \\`,
      `  -H "Authorization: Bearer <YOUR_API_KEY>" \\`,
      `  -H "Content-Type: application/json" \\`,
      `  -d '${bodyJson.replace(/\n/g, '\n     ')}'`,
    ].join('\n')
  }

  if (lang === 'python') {
    return [
      'from openai import OpenAI',
      '',
      'client = OpenAI(',
      `    base_url="${ctx.baseUrl}/v1",`,
      `    api_key="<YOUR_API_KEY>",`,
      ')',
      '',
      isResponses
        ? `response = client.${fnCall}(\n    model="${ctx.modelName}",\n    input="${userMessage}",${ctx.streaming ? '\n    stream=True,' : ''}\n)\n\n${ctx.streaming ? 'for event in response:\n    print(event, end="", flush=True)' : 'print(response.output_text)'}`
        : `completion = client.${fnCall}(\n    model="${ctx.modelName}",\n    messages=[\n        {"role": "user", "content": "${userMessage}"}\n    ],${ctx.streaming ? '\n    stream=True,' : ''}\n)\n\n${ctx.streaming ? 'for chunk in completion:\n    content = chunk.choices[0].delta.content or ""\n    print(content, end="", flush=True)' : 'print(completion.choices[0].message.content)'}`,
    ].join('\n')
  }

  if (lang === 'typescript') {
    return [
      `import OpenAI from 'openai'`,
      '',
      `const client = new OpenAI({`,
      `  baseURL: '${ctx.baseUrl}/v1',`,
      `  apiKey: process.env.${ctx.apiKeyEnv},`,
      `})`,
      '',
      isResponses
        ? `const response = await client.${fnCall}({\n  model: '${ctx.modelName}',\n  input: '${userMessage}',${ctx.streaming ? '\n  stream: true,' : ''}\n})\n\n${ctx.streaming ? 'for await (const event of response) {\n  process.stdout.write(JSON.stringify(event))\n}' : 'console.log(response.output_text)'}`
        : `const completion = await client.${fnCall}({\n  model: '${ctx.modelName}',\n  messages: [{ role: 'user', content: '${userMessage}' }],${ctx.streaming ? '\n  stream: true,' : ''}\n})\n\n${ctx.streaming ? 'for await (const chunk of completion) {\n  process.stdout.write(chunk.choices[0]?.delta?.content ?? "")\n}' : 'console.log(completion.choices[0].message.content)'}`,
    ].join('\n')
  }

  return [
    `const response = await fetch('${url}', {`,
    `  method: 'POST',`,
    `  headers: {`,
    `    Authorization: \`Bearer \${process.env.${ctx.apiKeyEnv}}\`,`,
    `    'Content-Type': 'application/json',`,
    `  },`,
    `  body: JSON.stringify(${bodyJson}),`,
    `})`,
    '',
    ...(ctx.streaming
      ? [
          `const reader = response.body?.getReader()`,
          `const decoder = new TextDecoder()`,
          `while (reader) {`,
          `  const { value, done } = await reader.read()`,
          `  if (done) break`,
          `  process.stdout.write(decoder.decode(value, { stream: true }))`,
          `}`,
        ]
      : [`const data = await response.json()`, `console.log(data)`]),
  ].join('\n')
}

function buildAnthropicSample(lang: Lang, ctx: SampleContext): string {
  const url = `${ctx.baseUrl}${ctx.endpointPath}`
  const userMessage = 'Explain quantum entanglement in one paragraph.'

  if (lang === 'curl') {
    const body = JSON.stringify(
      {
        model: ctx.modelName,
        max_tokens: 1024,
        messages: [{ role: 'user', content: userMessage }],
        ...(ctx.streaming ? { stream: true } : {}),
      },
      null,
      2
    )
    return [
      `curl ${url} \\`,
      `  -H "x-api-key: <YOUR_API_KEY>" \\`,
      `  -H "anthropic-version: 2023-06-01" \\`,
      `  -H "Content-Type: application/json" \\`,
      `  -d '${body.replace(/\n/g, '\n     ')}'`,
    ].join('\n')
  }
  if (lang === 'python') {
    return [
      'import anthropic',
      '',
      'client = anthropic.Anthropic(',
      `    base_url="${ctx.baseUrl}",`,
      `    api_key="<YOUR_API_KEY>",`,
      ')',
      '',
      ...(ctx.streaming
        ? [
            `with client.messages.stream(`,
            `    model="${ctx.modelName}",`,
            `    max_tokens=1024,`,
            `    messages=[{"role": "user", "content": "${userMessage}"}],`,
            `) as stream:`,
            `    for text in stream.text_stream:`,
            `        print(text, end="", flush=True)`,
          ]
        : [
            `message = client.messages.create(`,
            `    model="${ctx.modelName}",`,
            `    max_tokens=1024,`,
            `    messages=[{"role": "user", "content": "${userMessage}"}],`,
            `)`,
            `print(message.content[0].text)`,
          ]),
    ].join('\n')
  }
  if (lang === 'typescript') {
    return [
      `import Anthropic from '@anthropic-ai/sdk'`,
      '',
      `const client = new Anthropic({`,
      `  baseURL: '${ctx.baseUrl}',`,
      `  apiKey: process.env.${ctx.apiKeyEnv},`,
      `})`,
      '',
      `const message = await client.messages.${ctx.streaming ? 'stream' : 'create'}({`,
      `  model: '${ctx.modelName}',`,
      `  max_tokens: 1024,`,
      `  messages: [{ role: 'user', content: '${userMessage}' }],`,
      `})`,
      '',
      ...(ctx.streaming
        ? [
            `for await (const event of message) {`,
            `  if (event.type === 'content_block_delta') process.stdout.write(event.delta.text)`,
            `}`,
          ]
        : [`console.log(message.content[0].text)`]),
    ].join('\n')
  }
  return [
    `const response = await fetch('${url}', {`,
    `  method: 'POST',`,
    `  headers: {`,
    `    'x-api-key': process.env.${ctx.apiKeyEnv},`,
    `    'anthropic-version': '2023-06-01',`,
    `    'Content-Type': 'application/json',`,
    `  },`,
    `  body: JSON.stringify({`,
    `    model: '${ctx.modelName}',`,
    `    max_tokens: 1024,`,
    `    messages: [{ role: 'user', content: '${userMessage}' }],`,
    ...(ctx.streaming ? [`    stream: true,`] : []),
    `  }),`,
    `})`,
    '',
    ...(ctx.streaming
      ? [
          `const reader = response.body?.getReader()`,
          `const decoder = new TextDecoder()`,
          `while (reader) {`,
          `  const { value, done } = await reader.read()`,
          `  if (done) break`,
          `  process.stdout.write(decoder.decode(value, { stream: true }))`,
          `}`,
        ]
      : [
          `const data = await response.json()`,
          `console.log(data.content[0].text)`,
        ]),
  ].join('\n')
}

function buildGeminiSample(lang: Lang, ctx: SampleContext): string {
  const url = `${ctx.baseUrl}${ctx.endpointPath}?key=<YOUR_API_KEY>`
  const userMessage = 'Explain quantum entanglement in one paragraph.'

  if (lang === 'curl') {
    const body = JSON.stringify(
      { contents: [{ parts: [{ text: userMessage }] }] },
      null,
      2
    )
    return [
      `curl '${url}' \\`,
      `  -H 'Content-Type: application/json' \\`,
      `  -d '${body.replace(/\n/g, '\n     ')}'`,
    ].join('\n')
  }
  if (lang === 'python') {
    return [
      'import google.generativeai as genai',
      '',
      `genai.configure(api_key="<YOUR_API_KEY>")`,
      '',
      `model = genai.GenerativeModel("${ctx.modelName}")`,
      `response = model.generate_content("${userMessage}")`,
      '',
      `print(response.text)`,
    ].join('\n')
  }
  if (lang === 'typescript') {
    return [
      `import { GoogleGenerativeAI } from '@google/generative-ai'`,
      '',
      `const genAI = new GoogleGenerativeAI(process.env.${ctx.apiKeyEnv}!)`,
      `const model = genAI.getGenerativeModel({ model: '${ctx.modelName}' })`,
      '',
      `const result = await model.generateContent('${userMessage}')`,
      `console.log(result.response.text())`,
    ].join('\n')
  }
  return [
    `const response = await fetch('${url}', {`,
    `  method: 'POST',`,
    `  headers: { 'Content-Type': 'application/json' },`,
    `  body: JSON.stringify({`,
    `    contents: [{ parts: [{ text: '${userMessage}' }] }],`,
    `  }),`,
    `})`,
    '',
    `const data = await response.json()`,
    `console.log(data.candidates[0].content.parts[0].text)`,
  ].join('\n')
}

function buildEmbeddingSample(lang: Lang, ctx: SampleContext): string {
  const url = `${ctx.baseUrl}${ctx.endpointPath}`
  const text = 'The food was delicious and the waiter…'

  if (lang === 'curl') {
    const body = JSON.stringify({ model: ctx.modelName, input: text }, null, 2)
    return [
      `curl ${url} \\`,
      `  -H "Authorization: Bearer <YOUR_API_KEY>" \\`,
      `  -H "Content-Type: application/json" \\`,
      `  -d '${body.replace(/\n/g, '\n     ')}'`,
    ].join('\n')
  }
  if (lang === 'python') {
    return [
      'from openai import OpenAI',
      '',
      `client = OpenAI(base_url="${ctx.baseUrl}/v1", api_key="<YOUR_API_KEY>")`,
      '',
      'response = client.embeddings.create(',
      `    model="${ctx.modelName}",`,
      `    input="${text}",`,
      ')',
      '',
      'print(response.data[0].embedding[:8])',
    ].join('\n')
  }
  if (lang === 'typescript') {
    return [
      `import OpenAI from 'openai'`,
      '',
      `const client = new OpenAI({`,
      `  baseURL: '${ctx.baseUrl}/v1',`,
      `  apiKey: process.env.${ctx.apiKeyEnv},`,
      `})`,
      '',
      `const response = await client.embeddings.create({`,
      `  model: '${ctx.modelName}',`,
      `  input: '${text}',`,
      `})`,
      '',
      `console.log(response.data[0].embedding.slice(0, 8))`,
    ].join('\n')
  }
  return [
    `const response = await fetch('${url}', {`,
    `  method: 'POST',`,
    `  headers: {`,
    `    Authorization: \`Bearer \${process.env.${ctx.apiKeyEnv}}\`,`,
    `    'Content-Type': 'application/json',`,
    `  },`,
    `  body: JSON.stringify({`,
    `    model: '${ctx.modelName}',`,
    `    input: '${text}',`,
    `  }),`,
    `})`,
    '',
    `const data = await response.json()`,
    `console.log(data.data[0].embedding.slice(0, 8))`,
  ].join('\n')
}

function buildImageSample(lang: Lang, ctx: SampleContext): string {
  const url = `${ctx.baseUrl}${ctx.endpointPath}`
  const prompt = 'A serene koi pond at sunset, ukiyo-e style.'

  if (lang === 'curl') {
    const body = JSON.stringify(
      { model: ctx.modelName, prompt, size: '1024x1024', n: 1 },
      null,
      2
    )
    return [
      `curl ${url} \\`,
      `  -H "Authorization: Bearer <YOUR_API_KEY>" \\`,
      `  -H "Content-Type: application/json" \\`,
      `  -d '${body.replace(/\n/g, '\n     ')}'`,
    ].join('\n')
  }
  if (lang === 'python') {
    return [
      'from openai import OpenAI',
      '',
      `client = OpenAI(base_url="${ctx.baseUrl}/v1", api_key="<YOUR_API_KEY>")`,
      '',
      'response = client.images.generate(',
      `    model="${ctx.modelName}",`,
      `    prompt="${prompt}",`,
      `    size="1024x1024",`,
      `    n=1,`,
      ')',
      '',
      'print(response.data[0].url)',
    ].join('\n')
  }
  if (lang === 'typescript') {
    return [
      `import OpenAI from 'openai'`,
      '',
      `const client = new OpenAI({`,
      `  baseURL: '${ctx.baseUrl}/v1',`,
      `  apiKey: process.env.${ctx.apiKeyEnv},`,
      `})`,
      '',
      `const response = await client.images.generate({`,
      `  model: '${ctx.modelName}',`,
      `  prompt: '${prompt}',`,
      `  size: '1024x1024',`,
      `  n: 1,`,
      `})`,
      '',
      `console.log(response.data[0].url)`,
    ].join('\n')
  }
  return [
    `const response = await fetch('${url}', {`,
    `  method: 'POST',`,
    `  headers: {`,
    `    Authorization: \`Bearer \${process.env.${ctx.apiKeyEnv}}\`,`,
    `    'Content-Type': 'application/json',`,
    `  },`,
    `  body: JSON.stringify({`,
    `    model: '${ctx.modelName}',`,
    `    prompt: '${prompt}',`,
    `    size: '1024x1024',`,
    `    n: 1,`,
    `  }),`,
    `})`,
    '',
    `const data = await response.json()`,
    `console.log(data.data[0].url)`,
  ].join('\n')
}

function buildDeepSeekToolsSample(lang: Lang, ctx: SampleContext): string {
  const url = `${ctx.baseUrl}${ctx.endpointPath}`
  const isSearch = ctx.endpointType === 'deepseek-tools-search'
  const body = isSearch
    ? { query: 'latest AI news', count: 5 }
    : { url: 'https://example.com/' }
  const bodyJson = JSON.stringify(body, null, 2)

  if (lang === 'curl') {
    return [
      `curl '${url}' \\`,
      `  -H 'Authorization: Bearer <YOUR_API_KEY>' \\`,
      `  -H 'Content-Type: application/json' \\`,
      `  -d '${bodyJson.replace(/\n/g, '\n     ')}'`,
    ].join('\n')
  }

  if (lang === 'python') {
    return [
      'import os',
      'import requests',
      '',
      `response = requests.post(`,
      `    "${url}",`,
      `    headers={"Authorization": f"Bearer {os.environ['${ctx.apiKeyEnv}']}"},`,
      `    json=${JSON.stringify(body)},`,
      ')',
      'response.raise_for_status()',
      'print(response.json())',
    ].join('\n')
  }

  if (lang === 'typescript') {
    return [
      `const response = await fetch('${url}', {`,
      `  method: 'POST',`,
      `  headers: {`,
      `    Authorization: \`Bearer \${process.env.${ctx.apiKeyEnv}}\`,`,
      `    'Content-Type': 'application/json',`,
      `  },`,
      `  body: JSON.stringify(${JSON.stringify(body)}),`,
      `})`,
      `if (!response.ok) throw new Error(await response.text())`,
      `console.log(await response.json())`,
    ].join('\n')
  }

  return [
    `const response = await fetch('${url}', {`,
    `  method: 'POST',`,
    `  headers: {`,
    `    Authorization: \`Bearer \${process.env.${ctx.apiKeyEnv}}\`,`,
    `    'Content-Type': 'application/json',`,
    `  },`,
    `  body: JSON.stringify(${JSON.stringify(body)}),`,
    `})`,
    `if (!response.ok) throw new Error(await response.text())`,
    `console.log(await response.json())`,
  ].join('\n')
}

function buildJsonPostSample(
  lang: Lang,
  ctx: SampleContext,
  body: Record<string, unknown>
): string {
  const url = `${ctx.baseUrl}${ctx.endpointPath}`
  const bodyJson = JSON.stringify(body, null, 2)

  if (lang === 'curl') {
    return [
      `curl '${url}' \\`,
      `  -H 'Authorization: Bearer <YOUR_API_KEY>' \\`,
      `  -H 'Content-Type: application/json' \\`,
      `  -d '${bodyJson.replace(/\n/g, '\n     ')}'`,
    ].join('\n')
  }

  if (lang === 'python') {
    return [
      'import requests',
      '',
      `response = requests.post(`,
      `    '${url}',`,
      `    headers={'Authorization': 'Bearer <YOUR_API_KEY>'},`,
      `    json=${JSON.stringify(body)},`,
      ')',
      'response.raise_for_status()',
      'print(response.json())',
    ].join('\n')
  }

  return [
    `const response = await fetch('${url}', {`,
    `  method: 'POST',`,
    `  headers: {`,
    `    Authorization: \`Bearer \${process.env.${ctx.apiKeyEnv}}\`,`,
    `    'Content-Type': 'application/json',`,
    `  },`,
    `  body: JSON.stringify(${JSON.stringify(body)}),`,
    `})`,
    `if (!response.ok) throw new Error(await response.text())`,
    `console.log(await response.json())`,
  ].join('\n')
}

function buildNativeVideoSample(lang: Lang, ctx: SampleContext): string {
  const isMiniMax = ctx.endpointType.startsWith('minimax-h3-')
  const isQuery =
    ctx.endpointType === 'doubao-video-query' ||
    ctx.endpointType === 'minimax-h3-query'
  const endpointPath = isQuery
    ? ctx.endpointPath.replace('{task_id}', '<TASK_ID>')
    : ctx.endpointPath
  const url = `${ctx.baseUrl}${endpointPath}`
  const body = {
    model: ctx.modelName,
    content: [
      {
        type: 'text',
        text: 'A cinematic sunrise over a futuristic city, slow camera movement.',
      },
    ],
    duration: 5,
    resolution: isMiniMax ? '768P' : '720p',
    ratio: '16:9',
    ...(!isMiniMax ? { generate_audio: true } : {}),
  }
  const bodyJson = JSON.stringify(body, null, 2)
  const requestMethod = isQuery ? 'GET' : 'POST'

  if (lang === 'curl') {
    if (isQuery) {
      return [
        `curl '${url}' \\`,
        `  -H 'Authorization: Bearer <YOUR_API_KEY>'`,
      ].join('\n')
    }
    return [
      `curl '${url}' \\`,
      `  -H 'Authorization: Bearer <YOUR_API_KEY>' \\`,
      `  -H 'Content-Type: application/json' \\`,
      `  -d '${bodyJson.replace(/\n/g, '\n     ')}'`,
    ].join('\n')
  }

  if (lang === 'python') {
    const requestCall = isQuery ? 'requests.get' : 'requests.post'
    const lines = [
      'import requests',
      '',
      `response = ${requestCall}(`,
      `    '${url}',`,
      `    headers={'Authorization': 'Bearer <YOUR_API_KEY>'},`,
    ]
    if (!isQuery) lines.push(`    json=${pythonLiteral(body)},`)
    lines.push(')', 'response.raise_for_status()', 'print(response.json())')
    return lines.join('\n')
  }

  const lines = [
    `const response = await fetch('${url}', {`,
    `  method: '${requestMethod}',`,
    `  headers: { Authorization: 'Bearer <YOUR_API_KEY>',`,
  ]
  if (!isQuery) {
    lines.push(`    'Content-Type': 'application/json',`)
    lines.push('  },', `  body: JSON.stringify(${JSON.stringify(body)}),`)
  } else {
    lines.push('  },')
  }
  lines.push('})', 'if (!response.ok) throw new Error(await response.text())')
  if (isQuery) {
    lines.push('console.log(await response.json())')
  } else {
    lines.push('const task = await response.json()', 'console.log(task)')
  }
  return lines.join('\n')
}

function buildOpenAIVideoSample(lang: Lang, ctx: SampleContext): string {
  const isQuery =
    ctx.endpointType === 'video-generation-query' ||
    ctx.endpointType === 'openai-video-query'
  const endpointPath = isQuery
    ? ctx.endpointPath
        .replace('{task_id}', '<TASK_ID>')
        .replace('{video_id}', '<VIDEO_ID>')
    : ctx.endpointPath
  const url = `${ctx.baseUrl}${endpointPath}`
  const body = {
    model: ctx.modelName,
    prompt: 'A cinematic sunrise over a futuristic city, slow camera movement.',
    seconds: 5,
    size: '1280x720',
  }
  const bodyJson = JSON.stringify(body, null, 2)

  if (lang === 'curl') {
    if (isQuery) {
      return [
        `curl '${url}' \\`,
        `  -H 'Authorization: Bearer <YOUR_API_KEY>'`,
      ].join('\n')
    }
    return [
      `curl '${url}' \\`,
      `  -H 'Authorization: Bearer <YOUR_API_KEY>' \\`,
      `  -H 'Content-Type: application/json' \\`,
      `  -d '${bodyJson.replace(/\n/g, '\n     ')}'`,
    ].join('\n')
  }

  if (lang === 'python') {
    if (isQuery) {
      return [
        'import requests',
        '',
        'response = requests.get(',
        `    '${url}',`,
        `    headers={'Authorization': 'Bearer <YOUR_API_KEY>'},`,
        ')',
        'response.raise_for_status()',
        'print(response.json())',
      ].join('\n')
    }
    return [
      'import requests',
      '',
      'response = requests.post(',
      `    '${url}',`,
      `    headers={'Authorization': 'Bearer <YOUR_API_KEY>'},`,
      `    json=${pythonLiteral(body)},`,
      ')',
      'response.raise_for_status()',
      'print(response.json())',
    ].join('\n')
  }

  if (isQuery) {
    return [
      `const response = await fetch('${url}', {`,
      `  method: 'GET',`,
      `  headers: { Authorization: 'Bearer <YOUR_API_KEY>' },`,
      `})`,
      `if (!response.ok) throw new Error(await response.text())`,
      `console.log(await response.json())`,
    ].join('\n')
  }

  return [
    `const response = await fetch('${url}', {`,
    `  method: 'POST',`,
    `  headers: {`,
    `    Authorization: 'Bearer <YOUR_API_KEY>',`,
    `    'Content-Type': 'application/json',`,
    `  },`,
    `  body: JSON.stringify(${JSON.stringify(body)}),`,
    `})`,
    `if (!response.ok) throw new Error(await response.text())`,
    `console.log(await response.json())`,
  ].join('\n')
}

function buildSample(
  lang: Lang,
  endpointType: string,
  ctx: SampleContext
): string {
  if (endpointType === 'decision') {
    return buildJsonPostSample(lang, ctx, {
      model: ctx.modelName,
      state: 'refund request',
      questions: { refund: { type: 'noul' } },
    })
  }
  if (endpointType === 'doubao-audio') {
    return buildJsonPostSample(lang, ctx, {
      model: ctx.modelName,
      content: [{ type: 'text', text: 'Gentle waves breaking on a quiet beach.' }],
    })
  }
  if (
    endpointType === 'video-generation' ||
    endpointType === 'video-generation-query' ||
    endpointType === 'openai-video' ||
    endpointType === 'openai-video-query'
  ) {
    return buildOpenAIVideoSample(lang, ctx)
  }
  if (
    endpointType === 'doubao-video-create' ||
    endpointType === 'doubao-video-query' ||
    endpointType === 'minimax-h3-create' ||
    endpointType === 'minimax-h3-query'
  ) {
    return buildNativeVideoSample(lang, ctx)
  }
  if (
    endpointType === 'deepseek-tools-search' ||
    endpointType === 'deepseek-tools-fetch'
  ) {
    return buildDeepSeekToolsSample(lang, ctx)
  }
  if (endpointType === 'anthropic') return buildAnthropicSample(lang, ctx)
  if (endpointType === 'gemini') return buildGeminiSample(lang, ctx)
  if (endpointType === 'embeddings' || endpointType === 'jina-rerank')
    return buildEmbeddingSample(lang, ctx)
  if (endpointType === 'image-generation') return buildImageSample(lang, ctx)
  return buildChatSample(lang, ctx)
}

// ---------------------------------------------------------------------------
// Code samples section
// ---------------------------------------------------------------------------

function CodeSamplesSection(props: {
  model: PricingModel
  endpointMap: Record<string, { path?: string; method?: string }>
}) {
  const { t } = useTranslation()
  const { status } = useStatus()

  const baseUrl = useMemo(() => {
    const candidate =
      (status as Record<string, unknown> | null)?.server_address ??
      (status as Record<string, unknown> | null)?.serverAddress ??
      (status?.data as Record<string, unknown> | undefined)?.server_address ??
      (status?.data as Record<string, unknown> | undefined)?.serverAddress
    if (candidate && typeof candidate === 'string') {
      return candidate.replace(/\/$/, '')
    }
    if (typeof window !== 'undefined') return window.location.origin
    return 'https://api.example.com'
  }, [status])

  const endpoints = useMemo(() => {
    const types = props.model.supported_endpoint_types || []
    const expandedTypes = [...types]
    if (types.includes('video-generation')) {
      expandedTypes.push('video-generation-query')
    }
    if (types.includes('openai-video')) {
      expandedTypes.push('openai-video-query')
    }
    return expandedTypes
      .filter((type, index, values) => values.indexOf(type) === index)
      .map((type) => {
        const info =
          props.endpointMap[type] || QUERY_ENDPOINT_TEMPLATES[type] || {}
        let path = info.path || ''
        if (path && path.includes('{model}')) {
          path = replaceModelInPath(path, props.model.model_name || '')
        }
        return { type, path, method: info.method || 'POST' }
      })
      .filter((e) => Boolean(e.path))
  }, [props.model, props.endpointMap])

  const [endpointType, setEndpointType] = useState<string>(
    endpoints[0]?.type ?? ''
  )
  const [lang, setLang] = useState<Lang>('curl')
  const [streaming, setStreaming] = useState(true)

  const activeEndpoint = useMemo(() => {
    return endpoints.find((e) => e.type === endpointType) ?? endpoints[0]
  }, [endpointType, endpoints])

  if (endpoints.length === 0 || !activeEndpoint) {
    return null
  }

  const code = buildSample(lang, activeEndpoint.type, {
    baseUrl,
    apiKeyEnv: 'NEW_API_KEY',
    modelName: props.model.model_name || '',
    endpointType: activeEndpoint.type,
    endpointPath: activeEndpoint.path,
    streaming,
  })

  const supportsStreaming = ['openai', 'openai-response', 'anthropic'].includes(
    activeEndpoint.type
  )
  const endpointLabels: Record<string, string> = {
    openai: 'OpenAI-Completions API',
    'openai-response': 'OpenAI-Responses API',
    anthropic: 'Anthropic-Messages API',
    gemini: 'Gemini API',
    embeddings: 'Embeddings API',
    'jina-rerank': 'Jina-Rerank API',
    'image-generation': 'Image Generation API',
    decision: 'Decision Model API',
    'deepseek-tools-search': 'Web Search API',
    'deepseek-tools-fetch': 'Web Fetch API',
    'video-generation': t('OpenAI Video Generation API'),
    'video-generation-query': t('OpenAI Video Generation Query API'),
    'openai-video': t('OpenAI Videos API'),
    'openai-video-query': t('OpenAI Videos Query API'),
    'doubao-audio': t('Doubao Audio Generation API'),
    'doubao-video-create': t('Doubao Video Create API'),
    'doubao-video-query': t('Doubao Video Query API'),
    'minimax-h3-create': t('MiniMax H3 Create API'),
    'minimax-h3-query': t('MiniMax H3 Query API'),
  }

  return (
    <section>
      <SectionTitle icon={ScrollText}>{t('Code samples')}</SectionTitle>

      <div className='border-border/70 overflow-hidden rounded-lg border'>
        {endpoints.length > 1 && (
          <div className='bg-background flex min-h-11 items-center border-b px-3'>
            <Tabs value={endpointType} onValueChange={setEndpointType}>
              <TabsList variant='line' className='h-11 gap-4 rounded-none p-0'>
                {endpoints.map((ep) => (
                  <TabsTrigger
                    key={ep.type}
                    value={ep.type}
                    className='h-11 rounded-none px-0 text-xs after:bottom-0 after:h-px'
                  >
                    {endpointLabels[ep.type] ?? ep.type}
                  </TabsTrigger>
                ))}
              </TabsList>
            </Tabs>
          </div>
        )}

        <div className='bg-background flex min-h-11 flex-wrap items-center gap-3 border-b px-3'>
          <Tabs value={lang} onValueChange={(v) => setLang(v as Lang)}>
            <TabsList variant='line' className='h-11 gap-4 rounded-none p-0'>
              {(Object.keys(LANG_LABELS) as Lang[]).map((l) => (
                <TabsTrigger
                  key={l}
                  value={l}
                  className='h-11 rounded-none px-0 text-xs after:bottom-0 after:h-px'
                >
                  {LANG_LABELS[l]}
                </TabsTrigger>
              ))}
            </TabsList>
          </Tabs>

          <div className='ml-auto flex items-center gap-1.5'>
            {supportsStreaming && (
              <Tabs
                value={streaming ? 'stream' : 'non-stream'}
                onValueChange={(value) => setStreaming(value === 'stream')}
              >
                <TabsList className='bg-muted/30 h-7 rounded-md border p-0.5'>
                  <TabsTrigger value='stream' className='h-6 px-2 text-[11px]'>
                    {t('Streaming')}
                  </TabsTrigger>
                  <TabsTrigger
                    value='non-stream'
                    className='h-6 px-2 text-[11px]'
                  >
                    {t('Non-stream')}
                  </TabsTrigger>
                </TabsList>
              </Tabs>
            )}
            <CopyButton
              value={code}
              className='h-7 gap-1.5 px-2 text-xs'
              size='sm'
              variant='outline'
              tooltip={t('Copy code')}
              successTooltip={t('Copied!')}
            >
              {t('Copy code')}
            </CopyButton>
          </div>
        </div>

        <CodeBlock
          code={code}
          language={LANG_HIGHLIGHT[lang]}
          className='bg-muted/30 my-0 rounded-none border-0 shadow-none'
          enableCollapse={false}
          showLineNumbers
        />
      </div>

      <p className='text-muted-foreground mt-2 text-xs'>
        {t('Replace')}{' '}
        <code className='bg-muted rounded px-1 py-0.5 font-mono text-[11px]'>
          {'<YOUR_API_KEY>'}
        </code>{' '}
        {t('with the API key from your token settings.')}
      </p>
    </section>
  )
}

// ---------------------------------------------------------------------------
// Rate-limits table
// ---------------------------------------------------------------------------

function RateLimitsSection(props: { model: PricingModel }) {
  const { t } = useTranslation()
  const limits = useMemo(
    () =>
      Object.entries(props.model.rate_limits ?? {}).map(([group, limit]) => ({
        group,
        rpm: limit.rpm ?? 0,
        tpm: limit.tpm ?? 0,
        rpd: limit.rpd ?? 0,
      })),
    [props.model.rate_limits]
  )

  if (limits.length === 0) return null

  return (
    <section>
      <SectionTitle icon={Gauge}>{t('Rate limits')}</SectionTitle>
      <StaticDataTable
        className={tableStyles.sectionContainer}
        headerRowClassName={tableStyles.mutedHeaderRow}
        data={limits}
        getRowKey={(limit) => limit.group}
        getRowClassName={() => 'hover:bg-muted/20'}
        columns={[
          {
            id: 'group',
            header: t('Group'),
            className: 'h-9',
            cellClassName: 'py-2 font-mono',
            cell: (limit) => limit.group,
          },
          {
            id: 'rpm',
            header: 'RPM',
            className: 'h-9 text-right',
            cellClassName: tableStyles.topNumericCell,
            cell: (limit) => formatPublicRateLimit(limit.rpm, t),
          },
          {
            id: 'tpm',
            header: 'TPM',
            className: 'h-9 text-right',
            cellClassName: tableStyles.topNumericCell,
            cell: (limit) => formatPublicRateLimit(limit.tpm, t),
          },
          {
            id: 'rpd',
            header: 'RPD',
            className: 'h-9 text-right',
            cellClassName: tableStyles.topNumericCell,
            cell: (limit) => formatPublicRateLimit(limit.rpd, t),
          },
        ]}
      />
      <p className='text-muted-foreground mt-2 text-[11px] leading-relaxed'>
        {t(
          'RPM = requests per minute, TPM = tokens per minute, RPD = requests per day. Limits apply per token group.'
        )}
      </p>
    </section>
  )
}

function formatPublicRateLimit(
  value: number,
  t: (key: string) => string
): string {
  return value > 0 ? value.toLocaleString() : t('Unlimited')
}

// ---------------------------------------------------------------------------
// Authentication preview
// ---------------------------------------------------------------------------

function AuthSection() {
  const { t } = useTranslation()
  return (
    <section>
      <SectionTitle icon={KeyRound}>{t('Authentication')}</SectionTitle>
      <div className='border-border/60 bg-muted/20 flex items-start gap-2 rounded-lg border p-3'>
        <ChevronRight className='text-muted-foreground mt-0.5 size-3.5 shrink-0' />
        <div className='space-y-1.5 text-xs leading-relaxed'>
          <p>
            {t('All requests must include')}{' '}
            <code className='bg-muted rounded px-1 py-0.5 font-mono text-[11px]'>
              Authorization: Bearer &lt;TOKEN&gt;
            </code>{' '}
            {t('header. Anthropic-formatted endpoints accept the')}{' '}
            <code className='bg-muted rounded px-1 py-0.5 font-mono text-[11px]'>
              x-api-key
            </code>{' '}
            {t('header instead.')}
          </p>
          <p className='text-muted-foreground'>
            {t(
              'Generate tokens from the Tokens page; you can scope them to specific models, groups, IPs, and rate-limits.'
            )}
          </p>
          <Button
            size='sm'
            variant='outline'
            className='w-fit min-w-[112px] shrink-0 gap-1.5 whitespace-nowrap'
            render={<Link to='/keys' search={{ create: true }} />}
          >
            <KeyRound className='size-3.5 shrink-0' />
            {t('Create API Key')}
          </Button>
        </div>
      </div>
    </section>
  )
}

// ---------------------------------------------------------------------------
// Composite API tab
// ---------------------------------------------------------------------------

export function ModelDetailsApi(props: {
  model: PricingModel
  endpointMap: Record<string, { path?: string; method?: string }>
}) {
  return (
    <div className='space-y-6'>
      <AuthSection />
      <CodeSamplesSection model={props.model} endpointMap={props.endpointMap} />
      <RateLimitsSection model={props.model} />
    </div>
  )
}

// ---------------------------------------------------------------------------
// Local UI helpers
// ---------------------------------------------------------------------------

function SectionTitle(props: {
  children: React.ReactNode
  icon: React.ComponentType<{ className?: string }>
}) {
  const Icon = props.icon
  return (
    <h3 className='text-foreground mb-3 flex items-center gap-1.5 text-sm font-semibold'>
      <Icon className='text-muted-foreground/70 size-3.5' />
      {props.children}
    </h3>
  )
}

// Re-export so the parent can keep its own SectionTitle if it wants:
export { Zap as ApiTabIcon }
