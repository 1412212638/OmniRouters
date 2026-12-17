# Google Gemini Omni 视频生成 API · 原生格式

使用 `gemini-omni-1.2-flash` 创建文生视频、图生视频、多素材参考和视频编辑任务。支持同步返回和异步查询。生成完成后，从 **`steps` 中的 `model_output`** 提取视频 Base64 数据，解码后保存为文件。

## 1. 接口与鉴权

进入 OmniRouters **控制台 → API 信息**，选择节点并复制完整 URL。已开通专属节点的客户，请使用分配给您的专属节点 URL。

下文用 `BASE_URL` 表示节点地址。在 Apifox 中，将节点地址设为当前环境的**前置 URL**，去掉末尾的 `/`。下表路径已包含版本号，直接填写即可。

| 操作 | 方法 | 路径 |
| --- | --- | --- |
| 创建任务 | POST | `/v1beta/models/interactions` |
| 查询任务 | GET | `/v1beta/models/interactions/{id}` |

| 请求头 | 值 | 适用请求 |
| --- | --- | --- |
| `Authorization` | `Bearer <API_KEY>`，用 OmniRouters API Key 替换占位符 | 创建和查询 |
| `Content-Type` | `application/json` | 创建 |

## 2. 快速开始

以下命令使用 Bash 和 cURL。将环境变量 `OMNIROUTERS_API_KEY` 设为自己的密钥，把 `<节点 URL>` 替换为完整地址（含 `https://`）。在同一终端依次执行。每次提交 POST 都会创建新任务，查询进度只需重复 GET。示例中的任务 ID、时间、素材和用量均为示意值。

### 创建任务

```bash
BASE_URL='<节点 URL>'
curl -sS "${BASE_URL%/}/v1beta/models/interactions" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY" \
  -H 'Content-Type: application/json' \
  --data-binary @- <<'JSON'
{
  "model": "gemini-omni-1.2-flash",
  "input": "生成一段海边灯塔的写实短片。镜头从海面升起，灯塔的光束扫过薄雾，伴随轻柔的海浪声。",
  "generation_config": {
    "video_config": {"task": "text_to_video"}
  },
  "response_format": {"type": "video", "aspect_ratio": "16:9"},
  "background": true
}
JSON
```

### 保存任务 ID

当 `background` 为 `true` 时，创建接口通常先返回任务 ID 和状态。保存完整的 `id`。如果已返回 `completed`，可以直接保存这次响应并执行第 5 节。

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "model": "gemini-omni-1.2-flash",
  "status": "in_progress"
}
```

### 查询并保存完整响应

将 `TASK_ID` 换成创建响应的 `id`。建议每隔 10–15 秒查询一次。以下命令使用 Node.js 读取状态，完整响应保存在 `result.json`，避免将整段视频编码打印到终端。

```bash
TASK_ID='task_0123456789abcdefghijklmnopqrstuv'
curl -fsS "${BASE_URL%/}/v1beta/models/interactions/$TASK_ID" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY" \
  -o result.json && node -p "require('./result.json').status"
```

| `status` | 说明 | 下一步 |
| --- | --- | --- |
| `queued` | 排队 | 继续查询 |
| `in_progress`、`processing` | 正在生成 | 继续查询 |
| `completed` | 已完成 | 停止轮询，提取第 5 节中的视频数据 |
| `failed` | 失败 | 停止轮询，查看 `error.message` |

## 3. 请求字段

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `model` | string | 是 | 填 `gemini-omni-1.2-flash` |
| `input` | string 或 array | 是 | 非空提示词、由文字和素材组成的内容数组，或带历史步骤的多轮请求 |
| `generation_config` | object | 是 | 生成配置 |
| `generation_config.video_config` | object | 是 | 视频任务配置 |
| `generation_config.video_config.task` | string | 是 | 按下表选择四种任务之一 |
| `response_format` | object | 否 | 设置输出类型和画幅 |
| `response_format.type` | string | 条件 | 使用 `response_format` 时必填 `video` |
| `response_format.aspect_ratio` | string | 否 | 横屏 `16:9` 或竖屏 `9:16` |
| `background` | boolean | 否 | `true` 异步处理，`false` 或省略时以同步方式请求。建议长任务开启异步 |

### 如何选择任务

| `task` | 适用场景 | 推荐输入 |
| --- | --- | --- |
| `text_to_video` | 从零创作短片 | 一段文字，描述主体、景别、运镜、动作和声音 |
| `image_to_video` | 让静态画面产生运动 | 一张图片和动作指令 |
| `reference_to_video` | 参考多份素材的主体、风格和镜头 | 文字和参考素材，按顺序说明用途 |
| `edit` | 修改一段已有视频 | 原视频与编辑指令，说明要修改和保留的部分 |

### 输入素材结构

| `input[]` 内字段 | 类型 | 说明 |
| --- | --- | --- |
| `type` | string | 内容项使用 `text`、`image` 或 `video` |
| `text` | string | 文字项的提示词 |
| `mime_type` | string | 图片或视频必填，按实际文件类型填写，例如 `image/jpeg`、`image/png`、`video/mp4` |
| `data` | string | 图片或视频必填。仅填原始 Base64 字符串，去掉 Data URI 前缀、空格和换行 |

每次请求的 `input` 最多包含 **10 张图片、3 段视频**，其中媒体 Base64 字符串总长度最多 **48 MiB**。多轮输入中的历史媒体也计入。节点还可能限制整个 JSON 请求的大小。Base64 编码通常会增加约三分之一体积，建议先缩短或压缩大文件。

以下命令将本地图片编码到文本文件，视频同理。把文件中的完整内容替换到示例的 `data` 字段。素材占位符仅用于展示结构。

```bash
node -e "process.stdout.write(require('node:fs').readFileSync('source.jpg').toString('base64'))" > image.txt
node -e "process.stdout.write(require('node:fs').readFileSync('source.mp4').toString('base64'))" > video.txt
```

## 4. 创建请求示例

统一提交至 `POST /v1beta/models/interactions`。使用 Apifox 时选择 Body → JSON。首次测试可直接用第 2 节纯文字请求。

### 单图生成竖屏视频

```json
{
  "model": "gemini-omni-1.2-flash",
  "input": [
    {"type": "image", "mime_type": "image/jpeg", "data": "<图片的原始Base64>"},
    {"type": "text", "text": "让照片中的小帆船缓慢驶向远方，保持水彩笔触，镜头静止。"}
  ],
  "generation_config": {"video_config": {"task": "image_to_video"}},
  "response_format": {"type": "video", "aspect_ratio": "9:16"},
  "background": true
}
```

### 多图参考

```json
{
  "model": "gemini-omni-1.2-flash",
  "input": [
    {"type": "image", "mime_type": "image/png", "data": "<商品图的原始Base64>"},
    {"type": "image", "mime_type": "image/jpeg", "data": "<场景图的原始Base64>"},
    {"type": "text", "text": "将第一张图的咖啡壶放在第二张图的木桌上。保留壶身的形状和颜色，镜头缓慢环绕半圈。"}
  ],
  "generation_config": {"video_config": {"task": "reference_to_video"}},
  "response_format": {"type": "video", "aspect_ratio": "16:9"},
  "background": true
}
```

### 编辑已有视频

```json
{
  "model": "gemini-omni-1.2-flash",
  "input": [
    {"type": "video", "mime_type": "video/mp4", "data": "<视频的原始Base64>"},
    {"type": "text", "text": "把窗外换成雪夜，保留室内的灯光、桌上的物品和原有运镜。"}
  ],
  "generation_config": {"video_config": {"task": "edit"}},
  "response_format": {"type": "video", "aspect_ratio": "16:9"},
  "background": true
}
```

### 同步请求

需要在一次请求中等待结果时，将 `background` 设为 `false`。客户端应为视频生成预留足够的超时时间。读取创建响应的 `status`，若已完成，可将整个响应保存为 `result.json`，直接执行下一节。若仍在处理中，保存 `id` 并按第 2 节查询。

```json
{
  "model": "gemini-omni-1.2-flash",
  "input": "一只纸鹤从书本上起飞，飞出打开的窗户。",
  "generation_config": {"video_config": {"task": "text_to_video"}},
  "response_format": {"type": "video", "aspect_ratio": "16:9"},
  "background": false
}
```

## 5. 成功响应与视频保存

### 响应示例

下例省略了视频编码正文。实际响应可能同时包含文字和视频，也可能包含多个步骤。按类型定位输出，避免使用固定数组下标。

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "model": "gemini-omni-1.2-flash",
  "status": "completed",
  "steps": [
    {
      "type": "model_output",
      "content": [
        {"type": "text", "text": "灯塔与海雾"},
        {"type": "video", "mime_type": "video/mp4", "data": "<完整视频Base64>"}
      ]
    }
  ],
  "usage": {
    "total_input_tokens": 19,
    "total_output_tokens": 57930,
    "total_thought_tokens": 346,
    "total_tokens": 58295,
    "output_tokens_by_modality": [
      {"modality": "text", "tokens": 10},
      {"modality": "video", "tokens": 57920}
    ]
  }
}
```

| 字段 | 类型 | 含义 |
| --- | --- | --- |
| `id`、`model` | string | 任务 ID 与模型 ID |
| `status` | string | 任务当前状态，详见第 2 节 |
| `steps` | array | 交互步骤，可能含输入、签名或多轮生成结果 |
| `steps[].type` | string | `model_output` 表示模型输出，`user_input` 表示用户输入 |
| `steps[].content` | array | 该步骤的内容列表 |
| `content[].type` | string | `text` 读取 `text`，`video` 读取 `mime_type` 和 `data` |
| `content[].data` | string | 视频文件的原始 Base64 内容，解码后得到文件字节 |

### 用 Node.js 保存 MP4

在 `result.json` 所在目录执行下列命令。从后往前寻找包含视频的模型输出步骤，跳过文字和用户上传的原视频。示例处理 `video/mp4`，其他格式请根据 `mime_type` 选择文件扩展名。

```bash
node <<'JS'
const fs = require('node:fs')
const result = JSON.parse(fs.readFileSync('result.json', 'utf8'))
if (result.status !== 'completed') {
  throw new Error(result.error?.message || '任务尚未成功')
}
const video = [...(result.steps || [])].reverse()
  .filter(step => step.type === 'model_output')
  .flatMap(step => step.content || [])
  .find(item => item.type === 'video' && item.data)
if (!video) throw new Error('响应中缺少视频内容')
if (video.mime_type !== 'video/mp4') throw new Error('请核对视频类型')
fs.writeFileSync('result.mp4', Buffer.from(video.data, 'base64'))
JS
```

## 6. 多轮修改

需要沿用上一轮上下文时，将上次成功响应的 `steps` 按原顺序放入新请求的 `input`，末尾追加一项 `user_input`。已有的 `thought.signature` 和媒体数据应完整保留。以下 Node.js 示例从上一节保存的真实响应构造请求，输出 `edit.json`。

```bash
node <<'JS'
const fs = require('node:fs')
const previous = JSON.parse(fs.readFileSync('result.json', 'utf8'))
if (previous.status !== 'completed' || !previous.steps?.length) {
  throw new Error('需要上一轮已完成的完整响应')
}
const request = {
  model: 'gemini-omni-1.2-flash',
  input: [
    ...previous.steps,
    {type: 'user_input', content: [{type: 'text', text: '保留灯塔和运镜，将薄雾改为细雨。'}]}
  ],
  generation_config: {video_config: {task: 'edit'}},
  response_format: {type: 'video', aspect_ratio: '16:9'},
  background: true
}
fs.writeFileSync('edit.json', JSON.stringify(request))
JS
```

确认历史媒体仍在大小限制内，再执行以下命令。每次编辑都会创建独立任务，请使用新返回的 `id` 查询。

```bash
curl -sS "${BASE_URL%/}/v1beta/models/interactions" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY" \
  -H 'Content-Type: application/json' \
  --data-binary @edit.json
```

## 7. 用量与计费

| `usage` 内字段 | 含义 |
| --- | --- |
| `total_input_tokens` | 输入 Token 总数，含随请求提交的历史内容 |
| `total_output_tokens` | 输出 Token 总数，供核对输出分项 |
| `output_tokens_by_modality[]` | 每项的 `modality` 区分 `text` 和 `video`，`tokens` 为该项用量 |
| `total_thought_tokens` | 存在时表示思考用量 |
| `total_tokens` | 本次任务总用量统计 |

按模型广场的每百万 Token 单价核算。上例中，费用为 **（19 × 输入单价 + 10 × 文本输出单价 + 57,920 × 视频输出单价）÷ 1,000,000**。总计字段用于核对。任务创建时先预扣，成功后按有效分项调整，失败按任务退款规则处理。若用量明细缺失或分项合计异常，保留预扣待核对。实际扣费见控制台账单。

## 8. 失败响应

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "model": "gemini-omni-1.2-flash",
  "status": "failed",
  "error": {
    "code": "video_generation_failed",
    "message": "video generation failed"
  }
}
```

记录 `error.code` 和 `error.message`。若创建阶段提示 `media data must be raw Base64`，检查是否残留文件路径、URL、Data URI 前缀或换行符。遇到 HTTP 413 时，缩小素材、减少历史媒体后重试。

## 常见问题

| 现象 | 处理方法 |
| --- | --- |
| 创建时返回参数错误 | 检查 JSON 层级、字段类型和模型 ID，按响应中的错误信息修改后再提交 |
| HTTP 401 或 403 | 核对 Bearer 后的空格、API Key 有效性和模型权限 |
| 查询返回 HTTP 404 | 核对节点、查询路径和完整任务 ID，使用提交任务时的账号与密钥 |
| 查询限流或网络超时 | 保留任务 ID，延长间隔后重试 GET |
| 创建超时且未收到 ID | 先在控制台任务日志中核对是否已受理，避免重复生成和扣费 |

如需协助，请提供模型 ID、任务 ID（如有）、请求时间、HTTP 状态码及错误信息。分享日志前请遮盖密钥、私有素材和签名参数。
