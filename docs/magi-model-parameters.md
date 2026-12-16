# MAGI-2 视频生成接口

模型 ID 为 `magi-2`。已有 DMC 客户端可保留路径、JSON 字段名和轮询逻辑，将服务根地址和 API Key 换成 OmniRouters 提供的值。网关按请求的成片秒数计量，具体单价与分组倍率见账户定价。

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

### 参数对照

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
  "message": "duration must be an integer from 4 to 30",
  "details": {"duration": "duration must be an integer from 4 to 30"}
}
```

首帧和首尾帧入口的参数错误示例，排查时可提供 `request_id`。

```json
{"error":{"code":"InvalidParameter","message":"first_frame is required","request_id":"示例请求编号"}}
```

查询返回 404 时，检查任务 ID、密钥所属工作区和创建入口。下载返回 404 时，先确认任务已成功并且媒体路径与查询结果一致。
