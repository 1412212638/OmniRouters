# MAGI-2 视频生成接口

模型 ID 为 `magi-2`。已有 DMC 客户端可保留路径、JSON 字段名和轮询逻辑，将服务根地址和 API Key 换成 OmniRouters 提供的值。指定时长按请求秒数计量，自动时长按下文规则结算，具体单价与分组倍率见账户定价。

## 选择入口

| 生成方式 | 创建任务 POST | 查询任务 GET |
| --- | --- | --- |
| 文生视频、多素材参考 | `/miga/v2/generations` | `/miga/v2/generations/{id}` |
| 仅首帧、首尾帧 | `/miga/compatible/ark/api/v3/contents/generations/tasks` | `/miga/compatible/ark/api/v3/contents/generations/tasks/{id}` |

创建和查询使用同一行的路径。各接口都使用 `Authorization: Bearer <API_KEY>`。创建时发送 JSON，成功返回 HTTP 200，保存完整的字符串 `id`。下文为示例数据。

```bash
BASE_URL='https://你的网关域名'
API_KEY='替换为你的网关密钥'
NATIVE='/miga/v2/generations'
ARK='/miga/compatible/ark/api/v3/contents/generations/tasks'
```

### 两种渠道共用的参数

| 文生和多参 | 首帧和首尾帧 | 类型 | 必填 | 取值 |
| --- | --- | --- | --- | --- |
| `model` | `model` | 字符串 | 是 | `magi-2` |
| `duration` | `duration` | 整数 | 是 | 4–30 秒，含两端 |
| `aspectRatio` | `ratio` | 字符串 | 是 | `21:9`、`16:9`、`4:3`、`1:1`、`3:4`、`9:16` |
| `parts` | `content` | 数组 | 是 | 恰好一项非空文本，最多 15,000 个字符。各入口的素材结构见下文 |
| `resolution` | `resolution` | 字符串 | 否 | `1080p`，省略时使用该值 |
| `generateAudio` | `generate_audio` | 布尔值 | 否 | 默认 `true`，静音传 `false` |
| `seed` | 不支持 | 整数 | 否 | 省略或 `-1` 表示随机，指定时为 0–4294967295 |

素材须为可直接读取的 HTTPS 链接，每条最多 8192 个字符。链接在生成期间应保持可用，读取时无需额外请求头或登录。

## 文生视频和多素材参考

```bash
curl -sS "$BASE_URL$NATIVE" \
  -H "Authorization: Bearer $API_KEY" \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: coast-001' \
  --data-binary @- <<'JSON'
{
  "model": "magi-2",
  "parts": [{"type": "text", "text": "清晨的海岸，镜头沿着礁石向前移动。"}],
  "duration": 5,
  "aspectRatio": "16:9"
}
JSON
```

多素材参考使用相同入口，将请求体换成下面的 JSON。`parts` 共 1–21 项，允许同时传入最多 10 张图片、5 段视频和 5 段音频。每段参考视频应为 2–30 秒，生成服务读取素材后校验实际时长。

```json
{
  "model": "magi-2",
  "parts": [
    {"type": "text", "text": "沿用图片中的海岸，参考视频的运镜节奏，配上海浪声。"},
    {"type": "reference_image", "image": {"url": "https://media.example.com/coast.jpg"}},
    {"type": "reference_video", "video": {"url": "https://media.example.com/move.mp4"}},
    {"type": "reference_audio", "audio": {"url": "https://media.example.com/wave.mp3"}}
  ],
  "duration": 8,
  "aspectRatio": "16:9",
  "resolution": "1080p",
  "generateAudio": true,
  "seed": 0
}
```

## 首帧与首尾帧

`content` 必须包含文本和一张 `first_frame`。仅首帧生成时删去 `last_frame` 项。此入口只接受这两种图片角色。

```bash
curl -sS "$BASE_URL$ARK" \
  -H "Authorization: Bearer $API_KEY" \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: sunset-001' \
  --data-binary @- <<'JSON'
{
  "model": "magi-2",
  "content": [
    {"type": "text", "text": "从清晨平滑过渡到日落，保持镜头方向一致。"},
    {"type": "image_url", "role": "first_frame", "image_url": {"url": "https://media.example.com/start.jpg"}},
    {"type": "image_url", "role": "last_frame", "image_url": {"url": "https://media.example.com/end.jpg"}}
  ],
  "duration": 5,
  "ratio": "16:9",
  "generate_audio": false
}
JSON
```

## Sand AI 官方渠道扩展

分组开通官方渠道后，可以使用以下请求。创建、查询路径也可加上 `/miga` 前缀。网关按请求参数筛选可用渠道，路径前缀本身不会指定供应商。创建成功统一返回 HTTP 200 和网关任务 ID。

| 协议 | POST 创建 | GET 查询 |
| --- | --- | --- |
| 原生 | `/v2/generations` | `/v2/generations/{id}` |
| Ark | `/compatible/ark/api/v3/contents/generations/tasks` | `/compatible/ark/api/v3/contents/generations/tasks/{id}` |

| 原生字段 | Ark 字段 | 说明 |
| --- | --- | --- |
| `duration` | `duration` | 整数 4–30 或 `-1`。按秒定价时，`-1` 先预扣 30 秒，成功后按原生 `output.duration` 或 Ark `duration` 返回的有效整数秒结算。返回值缺失或越界时保留预扣，失败退回预扣 |
| `aspectRatio` | `ratio` | 两者均可用 `adaptive`。原生还可提交自定义宽高比，两边各为 1–5 位正整数，无前导零，实际支持范围依模型配置而定 |
| `enhancePrompt` | `enhance_prompt` | 可选布尔值，控制提示词增强，省略时使用模型默认值 |
| `watermark` | `watermark` | 可选布尔值，`true` 添加显式水印 |
| `safetyIdentifier` | `safety_identifier` | 业务标识，1–64 个无空白可打印 ASCII 字符，建议使用用户标识摘要 |
| `seed` | `seed` | 整数 `-1` 或 0–4294967295 |
| — | `omni_reference_task_type` | 可省略，指定时仅支持 `auto` |

原生接口仍使用 `parts`，文生和多素材参考要求恰好一项文本。以下示例使用自动时长和自动画幅。

```json
{
  "model": "magi-2",
  "parts": [{"type": "text", "text": "一只白鹭从浅水中起飞，镜头平稳跟随。"}],
  "duration": -1,
  "aspectRatio": "adaptive",
  "enhancePrompt": false,
  "watermark": true
}
```

Ark 接口可统一处理文生、多素材、首帧和首尾帧。使用 `content` 数组，最多 21 项。文生只传一项非空文本，有素材时可省略文本。普通参考图、视频、音频分别使用 `image_url`、`video_url`、`audio_url` 和对应的 `reference_*` 角色。只传一张图片且省略角色时按首帧处理。首尾帧与普通参考素材互斥。

```json
{
  "model": "magi-2",
  "content": [
    {"type": "text", "text": "沿用海岸色调与潮汐节奏。"},
    {"type": "image_url", "role": "reference_image", "image_url": {"url": "https://media.example.com/coast.jpg"}},
    {"type": "video_url", "role": "reference_video", "video_url": {"url": "https://media.example.com/move.mp4"}},
    {"type": "audio_url", "role": "reference_audio", "audio_url": {"url": "https://media.example.com/wave.mp3"}}
  ],
  "duration": 4,
  "ratio": "16:9",
  "seed": 0,
  "generate_audio": false,
  "enhance_prompt": true
}
```

参考视频累计最多 30 秒，音频累计最多 30 秒。Ark 图片和音频还可使用 `data:<MIME>;base64,<数据>`，受网关请求体大小限制。素材通过 HTTPS 或上述内联方式提交。参数使用顶层 JSON 字段。成功后可从原生 `output` 读取返回的宽高、时长和种子，Ark 可从顶层读取帧率、时长和音轨标志等。媒体下载使用下文的网关路径。

## 创建响应与重复提交

```json
{"id":"task_0123456789abcdefghijklmnopqrstuv"}
```

两个入口都可带 `Idempotency-Key`，使用 1–256 字节的非空字符串，每个新任务换一个键。同一用户在同一工作区使用相同键和相同请求体重放已成功的提交，会返回原任务 ID。更换请求体会收到 400。遇到超时或 5xx 时先核对任务记录。若原提交仍在处理或结果无法确认，重放返回 409，此时请保留原键和请求编号，核实后再决定是否重新创建。

## 查询进度

```bash
TASK_ID='替换为创建返回的 id'
TASKS_PATH="$NATIVE"  # 首帧、首尾帧任务改用 "$ARK"
curl -sS "$BASE_URL$TASKS_PATH/$TASK_ID" -H "Authorization: Bearer $API_KEY"
```

| 阶段 | 文生和多参 | 首帧和首尾帧 | 客户端操作 |
| --- | --- | --- | --- |
| 排队 | `queued` | `queued` | 继续查询 |
| 生成 | `processing` | `running` | 建议每 15 秒查询一次 |
| 完成 | `succeeded` | `succeeded` | 读取成片路径并下载 |
| 失败 | `failed` | `failed` | 停止查询，读取 `error.code` 和 `error.message` |
| 取消 | `canceled` | `cancelled` | 停止查询 |
| 过期 | — | `expired` | 停止查询 |

文生和多参的 `createdAt` 是 UTC 时间，生成中 `output` 为 `null`，成功后读取 `output.videoUrl`。

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "status": "succeeded",
  "output": {
    "videoUrl": "/v1/tasks/task_0123456789abcdefghijklmnopqrstuv/artifacts/video/content",
    "urlExpiresAt": null
  },
  "error": null,
  "createdAt": "2026-12-01T12:00:00.000Z"
}
```

首帧和首尾帧的时间戳单位为秒，成功后读取 `content.video_url`。

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "model": "magi-2",
  "status": "succeeded",
  "created_at": 1796227200,
  "updated_at": 1796227300,
  "service_tier": "default",
  "draft": false,
  "content": {"video_url": "/v1/tasks/task_0123456789abcdefghijklmnopqrstuv/artifacts/video/content"}
}
```

## 下载成片

将返回的相对路径拼接到网关根地址后，使用有权访问该任务的 API Key 下载。查询和下载沿用创建时的任务 ID。

```bash
curl -fsS -o result.mp4 -H "Authorization: Bearer $API_KEY" \
  "$BASE_URL/v1/tasks/$TASK_ID/artifacts/video/content"
```

播放器无法附加鉴权头时，先获取媒体列表，在 `artifacts` 中选择 `key` 为 `video` 的条目。其 `content_url` 是可直接访问的完整签名地址，持有该地址即可访问成片。

```bash
curl -sS -H "Authorization: Bearer $API_KEY" "$BASE_URL/v1/tasks/$TASK_ID/artifacts"
```

## 错误排查

文生和多参请求的 `duration` 超出范围时返回 HTTP 400。

```json
{
  "code": "invalid_parameter",
  "message": "duration must be an integer from 4 to 30 or -1",
  "details": {"duration": "duration must be an integer from 4 to 30 or -1"}
}
```

首帧和首尾帧入口的参数错误示例，排查时可提供 `request_id`。

```json
{"error":{"code":"InvalidParameter","message":"first_frame is required","request_id":"示例请求编号"}}
```

查询返回 404 时，检查任务 ID、密钥所属工作区和创建入口。下载返回 404 时，先确认任务已成功并且媒体路径与查询结果一致。
