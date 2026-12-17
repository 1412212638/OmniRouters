// Offline checks for the Markdown sources listed in docs/api-index.md.
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { join } from 'node:path'

const docs = new URL('../docs/', import.meta.url)
const index = readFileSync(new URL('api-index.md', docs), 'utf8')
const gitBash = join(process.env.ProgramFiles || 'C:/Program Files', 'Git/bin/bash.exe')
const bash = process.platform === 'win32' && existsSync(gitBash) ? gitBash : 'bash'
const guides = readdirSync(docs).filter(name => /-(model-parameters|native-api)\.md$/.test(name))
const entries = [...index.matchAll(/\]\(([\w-]+\.md)\).*?\]\(\.\.\/plugins\/tasks\/([\w-]+)\/plugin\.js\)/g)]
assert.deepEqual(entries.map(match => match[1]).sort(), guides, 'Check the guide and plugin links in docs/api-index.md')
assert.ok(guides.length)

function publicPath(route) {
  return route.path.replace(/^\/(doubao|miga|ali)\//, '/').replace(/:(task_id|id)\b/g, '{id}')
}

function checkRequest(plugin, path, body) {
  const ctx = { path, method: 'POST', model: body.model, body: { kind: 'json', value: body } }
  let intent
  if (path === '/v1/videos') {
    intent = plugin.protocols.openai_video.decodeRequest(ctx)
  } else {
    const route = plugin.meta.routes.find(r => r.method === 'POST' && publicPath(r) === path)
    assert.ok(route, 'Missing plugin route for ' + path)
    if (route.models) assert.ok(route.models.includes(body.model), body.model)
    intent = plugin.native[route.decode](ctx)
  }
  assert.equal(intent.model, body.model)
  assert.ok(plugin.meta.models.includes(body.model), 'Unknown model ' + body.model)
  const request = plugin.buildSubmitRequest({
    ...intent, upstreamModel: intent.model, baseUrl: 'https://mock.example', apiKey: 'fixture',
    originTasks: intent.originTaskIds?.map(taskId => ({ taskId, upstreamTaskId: 'draft' })),
  })
  assert.equal(request.method, 'POST')
  assert.ok(request.body)
  if (body.model.startsWith('doubao-seed3d-')) {
    assert.deepEqual(request.body, { ...body, model: 'doubao-seed3d-3-0-261128' })
    assert.equal(request.url, 'https://mock.example' + path)
    const facts = plugin.extractUsage(intent)
    assert.equal(facts.geometry_tokens > 0, !body.content.some(item => item.type === 'file_url'))
    assert.equal(facts.texture_tokens > 0, body.texture !== false)
  }
}

// Use the public task identifiers and fixture data to exercise native renderers.
// The unified video envelope is assembled by the Go gateway.
const taskStates = {
  queued: 'QUEUED', pending: 'QUEUED', created: 'SUBMITTED', queueing: 'QUEUED',
  processing: 'IN_PROGRESS', in_progress: 'IN_PROGRESS', running: 'IN_PROGRESS',
  success: 'SUCCESS', completed: 'SUCCESS', succeeded: 'SUCCESS', failed: 'FAILURE',
}

function checkResponse(plugin, key, body, unified) {
  if (body.artifacts) {
    assert.ok(body.artifacts.some(item => item.key === 'video' && item.content_url.includes(body.task_id)))
    return
  }
  const data = body.task ?? body
  const id = data.id ?? data.task_id ?? data.output?.task_id
  if (!id && key === 'magi') {
    const path = body.error ? '/compatible/ark/api/v3/contents/generations/tasks' : '/v2/generations'
    const error = body.error ?? body
    assert.deepEqual(plugin.native.error({ path }, {
      httpStatus: 400, message: error.message, requestId: error.request_id,
    }), body)
    return
  }
  assert.match(id, /^task_.+/)
  const state = data.status ?? data.state ?? data.output?.task_status
  if (!state) assert.ok(['hailuo', 'magi', 'doubao'].includes(key), 'Missing task state')
  const status = state ? taskStates[state.toLowerCase()] : 'SUBMITTED'
  assert.ok(status, 'Unknown task state ' + state)
  const task = {
    task_id: id, status, model: data.model, data: body,
    created_at: data.created_at ?? Date.parse(data.createdAt) / 1000,
    updated_at: data.updated_at,
  }
  if (unified) {
    assert.ok(Number.isInteger(data.progress) && data.progress >= 0 && data.progress <= 100)
    assert.ok(plugin.meta.models.includes(data.model))
    const rendered = plugin.protocols.openai_video.render({}, { ...task, progress: data.progress })
    assert.equal(data.object, 'video')
    assert.equal(rendered.status, state)
    assert.equal(rendered.progress, data.progress)
    assert.ok(Number.isInteger(data.created_at))
    if (status === 'SUCCESS') assert.ok(data.metadata.proxy_url.endsWith('/v1/videos/' + id + '/content'))
    if (status === 'FAILURE') assert.ok(data.error.code && data.error.message)
    return
  }
  const created = !state || state === 'created' || state === 'PENDING'
  const render = {
    alibaba: created ? 'taskCreated' : 'taskStatus',
    astraflow: 'interaction',
    doubao: created ? 'taskCreated' : 'taskStatus',
    hailuo: created ? 'h3TaskCreated' : 'h3TaskStatus',
    magi: created ? 'created' : data.createdAt ? 'status' : 'arkStatus',
    vidu: created ? 'created' : 'status',
  }[key]
  assert.deepEqual(plugin.native[render]({ body: { value: {} } }, task), body)
  if (data.model?.startsWith('doubao-seed3d-')) {
    const result = plugin.parseTaskResult(task, data)
    assert.equal(result.status, status)
    if (status === 'SUCCESS') {
      assert.equal(result.url, data.content.file_url)
      assert.deepEqual(plugin.extractUsageOnComplete(task, result, body), data.usage.completion_tokens_details)
      assert.equal(result.completionTokens, data.usage.completion_tokens)
      const [archive] = plugin.listArtifacts(task)
      assert.equal(archive.mimeType, 'application/zip')
      const download = plugin.buildContentRequest({ ...task, artifactKey: archive.key, clientRequest: { method: 'GET' } })
      assert.deepEqual(download, { url: result.url, method: 'GET', credentialless: true })
    }
  }
  if (status === 'FAILURE') assert.ok(data.err_code || data.error?.code || data.output?.code)
  if (status === 'SUCCESS') {
    const media = data.creations?.[0]?.url ?? data.content?.url ?? data.content?.video_url ?? data.content?.file_url ??
      data.output?.videoUrl ?? data.output?.video_url ??
      data.steps?.find(step => step.type === 'model_output')?.content.find(item => item.type === 'video')?.data
    assert.ok(media, 'Missing result media')
  }
}

for (const [, file, key] of entries) {
  const plugin = await import('../plugins/tasks/' + key + '/plugin.js')
  const md = readFileSync(new URL(file, docs), 'utf8').replace(/\r/g, '')
  const paths = [...md.matchAll(/\| POST \| `([^`]+)`/g)].map(m => m[1])
  const unified = paths.includes('/v1/videos')
  const queries = [...md.matchAll(/\| GET \| `([^`]+)`/g)].map(m => m[1].replace('{task_id}', '{id}'))
  const tasks = queries.filter(path => !path.includes('/artifacts') && !path.endsWith('/content'))
  assert.ok(tasks.length, 'Missing query endpoint in ' + file)
  for (const path of tasks) {
    if (unified) assert.equal(path, '/v1/videos/{id}')
    else assert.ok(plugin.meta.routes.some(r => r.method === 'GET' && publicPath(r) === path), path)
  }
  const checked = new Set()
  let requests = 0
  let responses = 0
  let commands = 0
  const blocks = [...md.matchAll(/^```(bash|json)\n([\s\S]*?)^```$/gm)]
  assert.equal(blocks.length, md.match(/^```(bash|json)$/gm)?.length, 'Unclosed code block in ' + file)
  for (const block of blocks) {
    const line = md.slice(0, block.index).split('\n').length
    try {
      let raw = block[2]
      if (block[1] === 'bash') {
        const result = spawnSync(bash, ['-n'], { input: raw, encoding: 'utf8' })
        if (result.error) throw result.error
        assert.equal(result.status, 0, result.stderr)
        commands++
        raw = raw.match(/<<'JSON'\n([\s\S]+?)\nJSON$/m)?.[1]
        if (!raw) continue
      }
      // Replace only documented media placeholders, leaving malformed values for the plugin to reject.
      const body = JSON.parse(raw, (field, value) => {
        if (key === 'astraflow' && field === 'data' && /^<((图片|商品图|场景图|视频)的原始|完整视频)Base64>$/.test(value)) {
          return 'bW9jaw=='
        }
        return value
      })
      if (body.model && !body.id && !body.task_id) {
        let path = paths[0]
        if (key === 'magi' && body.content) path = paths.find(p => p.includes('/ark/'))
        if (key === 'vidu' && !unified) {
          const section = md.slice(md.lastIndexOf('\n### ', block.index), block.index) + block[2]
          path = paths.find(p => section.includes(p))
        }
        assert.ok(path, 'Missing POST path')
        checkRequest(plugin, path, body)
        checked.add(path)
        requests++
      } else {
        checkResponse(plugin, key, body, unified)
        responses++
      }
    } catch (error) {
      console.error(file + ':' + line)
      throw error
    }
  }
  assert.deepEqual([...checked].sort(), paths.sort(), 'Missing request example in ' + file)
  assert.ok(requests && responses, 'Missing request or response in ' + file)
  console.log(file, { requests, responses, commands })
}
