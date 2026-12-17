# MiniMax H3 视频生成 API · 原生格式

用文字描述镜头，指定第一帧或最后一帧，或上传多种参考素材来控制主体外观、动作和声音。创建后保存 `task_id`，查询 `task.status`，成功时从 **`task.content.url`** 下载视频。

## 1. 接口与鉴权

进入 OmniRouters **控制台 → API 信息**，选择节点并复制完整 URL。已开通专属节点的客户，请使用分配给您的专属节点 URL。

下文用 `BASE_URL` 表示节点地址。在 Apifox 中，将节点地址设为当前环境的**前置 URL**，去掉末尾的 `/`。下表路径已包含版本号，直接填写即可。

| 操作 | 方法 | 路径 |
| --- | --- | --- |
| 创建任务 | POST | `/v2/video_generation` |
| 查询任务 | GET | `/v2/query/video_generation/{task_id}` |

| 请求头 | 值 | 适用请求 |
| --- | --- | --- |
| `Authorization` | `Bearer <API_KEY>`，用 OmniRouters API Key 替换占位符 | 创建和查询 |
| `Content-Type` | `application/json` | 创建 |

## 2. 快速开始

以下命令使用 Bash 和 cURL。将环境变量 `OMNIROUTERS_API_KEY` 设为自己的密钥，把 `<节点 URL>` 替换为完整地址（含 `https://`）。在同一终端依次执行。每次提交 POST 都会创建新任务，查询进度只需重复 GET。示例中的任务 ID、时间、素材和用量均为示意值。

### 创建任务

```bash
BASE_URL='<节点 URL>'
curl -sS "${BASE_URL%/}/v2/video_generation" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY" \
  -H 'Content-Type: application/json' \
  --data-binary @- <<'JSON'
{
  "model": "minimax-h3",
  "content": [
    {"type": "text", "text": "清晨的旧书店里，微风翻动桌上的书页。镜头缓缓推近，停在夹着银杏叶的那一页。"}
  ],
  "duration": 4,
  "resolution": "768P",
  "ratio": "16:9",
  "generate_audio": false
}
JSON
```

创建成功后保存整个 `task_id` 字符串，包括 `task_` 前缀。

```json
{
  "task_id": "task_0123456789abcdefghijklmnopqrstuv"
}
```

### 查询进度

把 `TASK_ID` 换成创建返回的值。建议每隔 10–15 秒查询一次，直到任务进入终态。GET 请求体留空。

```bash
TASK_ID='task_0123456789abcdefghijklmnopqrstuv'
curl -sS "${BASE_URL%/}/v2/query/video_generation/$TASK_ID" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY"
```

### 保存视频

当 `task.status` 为 `succeeded` 时，把 `task.content.url` 的完整值赋给 `VIDEO_URL`。直接访问该临时链接，保留查询参数，尽快将成片转存。

```bash
VIDEO_URL='https://media.example.com/outputs/book.mp4?signature=EXAMPLE'
curl -fLsS "$VIDEO_URL" -o book.mp4
```

## 3. 模型与参数

### 选择模型

以下模型使用同一请求结构。模型 ID 按表中小写形式填写。可用模型及价格请查看账号的模型广场。首次接入可先用 `minimax-h3`、`768P`、5 秒。

| `model` | 生成时长（整数秒） | 分辨率选择 |
| --- | --- | --- |
| `minimax-h3` | 4–15 | `480P`、`768P`、`2K` |
| `minimax-h3-highspeed` | 4–15 | `480P`、`768P` |
| `minimax-h3-lite` | 4–15 | `480P`、`768P` |
| `minimax-h3-max` | 5–15 | `480P`、`768P`、`1080P` |
| `minimax-h3-fast` | 按账号开放规格 | 建议从 `768P`、5 秒开始 |
| `minimax-h3-mini` | 按账号开放规格 | 建议从 `768P`、5 秒开始 |

### 请求体顶层

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `model` | string | 是 | 模型 ID |
| `content` | array | 是 | 至少包含一项非空文字，图片、视频和音频作为独立元素追加 |
| `duration` | integer | 否 | 默认 5 秒，按上表选择，整体范围 4–15 秒 |
| `resolution` | string | 否 | 默认 `768P`，按模型选择档位 |
| `ratio` | string | 否 | `21:9`、`16:9`、`4:3`、`1:1`、`3:4`、`9:16` 或 `adaptive` |
| `generate_audio` | boolean | 否 | 默认 `true`，设为 `false` 生成静音视频 |
| `extra.prompt_expansion_mode` | string | 否 | Max 的提示词扩写选项。`disabled` 关闭，`balanced` 默认均衡，`quality` 优先质量 |
| `callback_url` | string | 否 | 接收任务状态通知的公网 HTTPS 地址，接收流程见第 6 节 |
| `response_format` | string | 否 | 建议省略，使用默认 `task` 结构，查询时从 `task` 对象读取结果 |

纯文字或仅配参考音频时使用具体画幅，省略时为 `16:9`。有图片或视频时默认 `adaptive`。首尾帧模式由图片决定画幅，建议两张图片尺寸一致。Lite 用参考素材生成时请显式选择具体画幅。

### `content[]` 的写法

| 内容 | `type` | `role` | 值所在字段 | 数量 |
| --- | --- | --- | --- | --- |
| 提示词 | `text` | 省略 | `text` | 写一段非空文字，建议控制在 7,000 字符内 |
| 首帧 | `image_url` | `first_frame` | `image_url.url` | 最多 1 张 |
| 尾帧 | `image_url` | `last_frame` | `image_url.url` | 最多 1 张 |
| 参考图 | `image_url` | `reference_image` | `image_url.url` | 最多 9 张 |
| 参考视频 | `video_url` | `reference_video` | `video_url.url` | 最多 3 段 |
| 参考音频 | `audio_url` | `reference_audio` | `audio_url.url` | 最多 3 段 |

**首尾帧与参考素材互斥**。单张图片省略 `role` 时按首帧处理。希望只参考外观时，明确填写 `reference_image`。混合参考时三类文件合计最多 12 份。文字中可按类型和顺序说明各素材的用途。

### 素材规格

优先使用可直接读取的公网 HTTPS 链接，确保排队期间链接有效。图片与视频的宽、高各为 256–5760 像素，宽高比为 0.4–2.5。

| 素材 | 格式 | 文件与时长 |
| --- | --- | --- |
| 图片 | JPEG、PNG、WebP、HEIC、HEIF、GIF（取首帧） | 每张最多 30 MB |
| 视频 | MP4、MOV，H.264 或 H.265，23.976–60 fps | 每段最多 50 MB、2–15 秒，视频合计最多 15 秒 |
| 音频 | WAV、MP3 | 每段最多 15 MB、2–15 秒，音频合计最多 15 秒 |

小文件也可在对应的 `url` 字段填写完整 Data URI，例如 `data:image/png;base64,<编码内容>`。编码后的整个请求体应控制在 64 MB 以内，同时遵守节点的请求大小限制。

## 4. 不同场景的创建请求

以下 JSON 均提交到 `POST /v2/video_generation`。在 Apifox 中选择 Body → JSON，替换素材直链后发送。纯文字示例见第 2 节。

### 单张首帧

```json
{
  "model": "minimax-h3-highspeed",
  "content": [
    {"type": "text", "text": "从这张静物照片开始，桌上的纸风车被风吹动，背景保持静止。"},
    {"type": "image_url", "role": "first_frame", "image_url": {"url": "https://media.example.com/pinwheel.jpg"}}
  ],
  "ratio": "adaptive",
  "duration": 5,
  "resolution": "768P"
}
```

### 首尾帧过渡

只指定结尾时，删除 `first_frame` 那一项，保留文字和 `last_frame`。

```json
{
  "model": "minimax-h3",
  "content": [
    {"type": "text", "text": "固定构图，花苞从闭合到完全绽放，结尾停留半秒。"},
    {"type": "image_url", "role": "first_frame", "image_url": {"url": "https://media.example.com/bud.jpg"}},
    {"type": "image_url", "role": "last_frame", "image_url": {"url": "https://media.example.com/bloom.jpg"}}
  ],
  "duration": 6,
  "resolution": "2K",
  "ratio": "adaptive"
}
```

### 图片、视频和音频组合参考

```json
{
  "model": "minimax-h3",
  "content": [
    {"type": "text", "text": "保留参考图 1 中陶杯的蓝色釉面和轮廓。按参考视频 1 的轨迹环绕拍摄，背景节奏参考音频 1。"},
    {"type": "image_url", "role": "reference_image", "image_url": {"url": "https://media.example.com/cup.jpg"}},
    {"type": "video_url", "role": "reference_video", "video_url": {"url": "https://media.example.com/orbit.mp4"}},
    {"type": "audio_url", "role": "reference_audio", "audio_url": {"url": "https://media.example.com/rhythm.mp3"}}
  ],
  "duration": 8,
  "ratio": "9:16",
  "resolution": "768P",
  "generate_audio": true
}
```

## 5. 查询响应与用量

| `task.status` | 含义 | 客户端处理 |
| --- | --- | --- |
| `queued` | 等待执行 | 继续查询 |
| `running` | 正在生成 | 继续查询 |
| `succeeded` | 已生成 | 停止查询，读取 `task.content.url` |
| `failed` | 失败 | 停止查询，读取 `task.error` |
| `cancelled` | 已取消 | 停止查询 |

### 生成中

```json
{
  "task": {
    "id": "task_0123456789abcdefghijklmnopqrstuv",
    "model": "minimax-h3",
    "status": "running",
    "created_at": 1796227200,
    "updated_at": 1796227215
  }
}
```

### 生成成功

```json
{
  "task": {
    "id": "task_0123456789abcdefghijklmnopqrstuv",
    "model": "minimax-h3",
    "status": "succeeded",
    "created_at": 1796227200,
    "updated_at": 1796227290,
    "task_type": "generation",
    "modality": "video",
    "content": {"url": "https://media.example.com/outputs/book.mp4?signature=EXAMPLE"},
    "resolution": "768P",
    "ratio": "16:9",
    "duration": 4,
    "usage": {
      "input_image_count": 0,
      "input_seconds": 0,
      "output_seconds": 4,
      "total_seconds": 4
    }
  }
}
```

| `task` 内字段 | 类型 | 含义 |
| --- | --- | --- |
| `id`、`model` | string | 创建时返回的任务 ID 和所用模型 |
| `created_at`、`updated_at` | integer | 创建、更新时间，Unix 时间戳，秒 |
| `content.url` | string | 成片完整链接。请求中的 `content` 为数组，查询结果中它是对象 |
| `duration`、`resolution`、`ratio` | number、string、string | 视频时长（秒）、分辨率和画幅 |
| `task_type`、`modality` | string | 任务类别与输出类型 |
| `usage.input_image_count` | integer | 输入图片数 |
| `usage.input_seconds` | number | 输入视频秒数 |
| `usage.output_seconds` | number | 输出视频秒数 |
| `usage.total_seconds` | number | 输入、输出视频总秒数 |
| `usage.input_audio_seconds` | number | 有返回时表示输入音频秒数 |

用量字段按结果提供，秒数可能带小数。按用量计价时，平台根据分辨率、输出时长和输入素材预估费用。有参考视频时先按 15 秒输入预估，完成后按有效分项结算。例如参考视频 3.2 秒、生成 6.5 秒，应分别核对两个价格项，成片时长看输出秒数。实际扣费见控制台账单。

### 生成失败

```json
{
  "task": {
    "id": "task_0123456789abcdefghijklmnopqrstuv",
    "model": "minimax-h3",
    "status": "failed",
    "created_at": 1796227200,
    "updated_at": 1796227220,
    "error": {"code": "task_failed", "message": "video generation failed"}
  }
}
```

保存 `task.error.code` 和 `task.error.message`。遇到素材读取错误时，先确认链接可以直接返回文件，再核对编码、时长和素材组合。

## 6. 可选回调

使用 `callback_url` 时，接收端需在 3 秒内将验证请求的 `challenge` 值以同名 JSON 字段原样返回。可为每次提交分配独立的回调路径，用来关联自己的业务单号。收到状态通知后，使用创建响应中的 `task_id` 调用第 2 节查询接口确认结果，避免将通知中的 ID 直接用作查询参数。

## 常见问题

| 现象 | 处理方法 |
| --- | --- |
| 创建时返回参数错误 | 检查 JSON 层级、字段类型和模型 ID，按响应中的错误信息修改后再提交 |
| HTTP 401 或 403 | 核对 Bearer 后的空格、API Key 有效性和模型权限 |
| 查询返回 HTTP 404 | 核对节点、查询路径和完整任务 ID，使用提交任务时的账号与密钥 |
| 查询限流或网络超时 | 保留任务 ID，延长间隔后重试 GET |
| 创建超时且未收到 ID | 先在控制台任务日志中核对是否已受理，避免重复生成和扣费 |

如需协助，请提供模型 ID、任务 ID（如有）、请求时间、HTTP 状态码及错误信息。分享日志前请遮盖密钥、私有素材和签名参数。
