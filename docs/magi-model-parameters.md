# MAGI-2 视频生成 API

MAGI-2 支持用文字生成视频、混合参考图片与音视频、指定首帧，以及指定首尾帧。模型 ID 为 `magi-2`，输出分辨率为 `1080p`。可指定 **4–30 秒**的整数时长，也可由模型决定时长。

生成任务异步执行。创建成功后，保存响应中的 `id` 和创建接口路径。查询时在该路径末尾追加 `/{id}`，直到 `status` 为 `succeeded` 或其他终态。成功后下载视频。

## 1. 选择接口

| 想生成的内容 | 推荐入口 | 请求体写法 |
| --- | --- | --- |
| 根据提示词生成视频 | 原生 | `parts` 中放一项 `text` |
| 参考图片、视频或声音生成视频 | 原生 | 一项 `text` 加一个或多个 `reference_*` 素材 |
| 让指定图片成为第一帧 | Ark | `content` 中放 `first_frame` 图片 |
| 让镜头从指定画面过渡到另一画面 | Ark | 同时放 `first_frame` 和 `last_frame` |
| 在同一套接口完成以上四种生成 | Ark | 使用 `content` 和 `ratio`，按下文填写素材角色 |

### 选择 API 节点

登录 OmniRouters，进入 **控制台 → API 信息**，选择一个节点并复制完整的节点 URL。已开通**专属节点**的客户，请使用分配给您的专属节点 URL。

下文用 `BASE_URL` 表示节点地址。在 Apifox 中，将它设为当前环境的**前置 URL**，去掉末尾的 `/`。接口路径按下表原样填写，路径中已包含版本号，无需额外添加 `/v1`。

下表中的 `{id}` 请替换为创建响应里的完整任务 ID，包括 `task_` 前缀。

| 操作 | 方法 | 路径 |
| --- | --- | --- |
| 原生创建 | POST | `/v2/generations` |
| 原生查询 | GET | `/v2/generations/{id}` |
| Ark 创建 | POST | `/compatible/ark/api/v3/contents/generations/tasks` |
| Ark 查询 | GET | `/compatible/ark/api/v3/contents/generations/tasks/{id}` |
| 下载视频 | GET | `/v1/tasks/{id}/artifacts/video/content` |
| 获取可直接播放的链接 | GET | `/v1/tasks/{id}/artifacts` |

**创建和查询必须使用同一种协议**。即使同为文生视频，使用 Ark 创建的任务也要通过 Ark 查询。

### 鉴权与请求头

| 请求头 | 何时填写 | 值 |
| --- | --- | --- |
| `Authorization` | 上表所有接口 | `Bearer <API_KEY>`，使用 OmniRouters API Key |
| `Content-Type` | 两个 POST 接口 | `application/json` |
| `Idempotency-Key` | 创建时可选 | 标识一次创建操作，建议使用唯一的 UUID。重试同一操作时复用原值 |

## 2. 快速开始 · 生成一段 4 秒视频

以下示例使用 Bash 和 cURL。先将环境变量 `OMNIROUTERS_API_KEY` 设为自己的密钥，再将 `<节点 URL>` 替换为上面获取的完整地址（含 `https://`）。在同一终端依次执行命令。

### 创建任务

```bash
BASE_URL='<节点 URL>'
TASK_PATH='/v2/generations'

curl -sS "${BASE_URL%/}$TASK_PATH" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY" \
  -H 'Content-Type: application/json' \
  --data-binary @- <<'JSON'
{
  "model": "magi-2",
  "parts": [
    {"type": "text", "text": "雨后清晨，镜头贴近一片荷叶，一颗露珠滚向叶尖，落入池水，泛起涟漪。"}
  ],
  "duration": 4,
  "aspectRatio": "16:9"
}
JSON
```

两个创建接口成功时均返回 HTTP 200。此时任务已受理，生成结果通过查询接口获取。下文任务 ID 和媒体地址均为示例。

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv"
}
```

### 查询进度

将 `TASK_ID` 换成上一步返回的值。建议每隔 15 秒查询一次，多任务错开查询。排队和生成期间重复执行下面的 GET 请求即可。

```bash
TASK_ID='task_0123456789abcdefghijklmnopqrstuv'
curl -sS "${BASE_URL%/}$TASK_PATH/$TASK_ID" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY"
```

### 下载成片

当 `status` 为 `succeeded` 时，原生响应中的 `output.videoUrl` 指向以下路径。执行后将视频保存为 `result.mp4`。

```bash
curl -fsS "${BASE_URL%/}/v1/tasks/$TASK_ID/artifacts/video/content" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY" \
  -o result.mp4
```

## 3. 创建参数

参数放在 JSON 请求体顶层。原生使用 `parts` 和 `aspectRatio`，Ark 使用 `content` 和 `ratio`。请按所选协议填写字段名，保留大小写和下划线。时长和种子传 JSON 整数，布尔值传 `true` 或 `false`。使用默认设置时可省略对应的可选字段。

| 原生字段 | Ark 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- | --- |
| `model` | `model` | 字符串 | 是 | 固定为 `magi-2` |
| `parts` | `content` | 数组 | 是 | 1–21 项。每项包含一段文本或一份素材，结构见第 4、5 节 |
| `duration` | `duration` | 整数 | 是 | 4–30 秒，含两端。传 `-1` 启用自动时长，预扣规则见第 8 节 |
| `aspectRatio` | `ratio` | 字符串 | 是 | 预设值为 `21:9`、`16:9`、`4:3`、`1:1`、`3:4`、`9:16`。两种协议均支持 `adaptive` |
| `resolution` | `resolution` | 字符串 | 否 | 仅支持 `1080p`，省略时使用该值 |
| `generateAudio` | `generate_audio` | 布尔值 | 否 | 默认 `true`。传 `false` 生成无声视频。参考音频用于引导生成，输出音轨由此字段控制 |
| `seed` | `seed` | 整数 | 否 | 省略或传 `-1` 随机选择。指定种子可传 `0` 至 `4294967295` |
| `enhancePrompt` | `enhance_prompt` | 布尔值 | 否 | 控制提示词增强，省略时使用模型默认设置 |
| `watermark` | `watermark` | 布尔值 | 否 | 传 `true` 添加显式水印，默认 `false` |
| `safetyIdentifier` | `safety_identifier` | 字符串 | 否 | 终端用户或业务标识，1–64 个可打印 ASCII 字符，不能含空白。建议使用用户标识摘要，查询时可回显 |
| — | `omni_reference_task_type` | 字符串 | 否 | 可选值为 `auto` |

**自定义画幅**仅适用于原生的 `aspectRatio`。按「宽:高」填写，两侧各为 1–5 位正整数，不能以 0 开头。实际可用比例还取决于模型对素材、时长和分辨率组合的支持。Ark 的 `ratio` 可选择表中六种预设画幅或 `adaptive`。

### 素材要求

| 素材 | 每个任务的用量限制 | 输入方式 |
| --- | --- | --- |
| 提示词 | 最多 1 项，提供时须含非空白字符，最多 15,000 个 Unicode 码点 | 字符串 |
| 普通参考图 | 最多 10 张 | HTTPS，Ark 另支持 Base64 |
| 参考视频 | 最多 5 段，每段 2–30 秒，累计不超过 30 秒 | HTTPS |
| 参考音频 | 最多 5 段，累计不超过 30 秒 | HTTPS，Ark 另支持 Base64 |
| 首帧、尾帧 | 各最多 1 张，尾帧须配合首帧使用 | Ark 的 HTTPS 图片或 Base64 图片 |

- **HTTPS 直链**最长 8,192 个字符。可使用带签名参数的地址，确保生成期间可以从公网直接读取，无需登录、Cookie 或额外请求头。请将示例中的 `media.example.com` 地址替换为真实素材直链。
- **Ark 内联素材**写在 `image_url.url` 或 `audio_url.url`，格式为 `data:<MIME>;base64,<数据>`。例如在 `data:image/png;base64,` 后紧接完整的 PNG Base64 字符串。请求体大小受接口限制，大文件建议使用 HTTPS。
- 图片 MIME 支持 `image/jpeg`、`image/jpg`、`image/png`、`image/webp`、`image/gif`、`image/bmp`、`image/tiff`、`image/heic`、`image/heif`。音频支持 `audio/mpeg`、`audio/mp3`、`audio/wav`、`audio/x-wav`。
- 当前接口通过上述地址提交素材。请省略 `assetId`、`asset://` 引用及参数表之外的字段。素材实际时长、格式及可访问性会在读取时校验。

## 4. 原生接口 · 文生视频与多素材参考

`POST /v2/generations`

`parts` 中必须有且仅有一项非空文本。只传文本即为文生视频，完整示例见第 2 节。加入普通参考素材后，模型可以同时参考画面、动作、节奏和声音。

| `parts[].type` | 对应字段 | 用途 |
| --- | --- | --- |
| `text` | `text` | 描述画面、动作、运镜和声音 |
| `reference_image` | `image.url` | 参考主体外观、构图或色调 |
| `reference_video` | `video.url` | 参考动作、镜头运动或节奏 |
| `reference_audio` | `audio.url` | 参考声音或节奏 |

### 多素材参考

```json
{
  "model": "magi-2",
  "parts": [
    {"type": "text", "text": "沿用参考图中的白色帆船和晨雾色调，按参考视频的节奏缓慢环绕船身，配合参考音频中的浪声。"},
    {"type": "reference_image", "image": {"url": "https://media.example.com/boat.jpg"}},
    {"type": "reference_video", "video": {"url": "https://media.example.com/orbit.mp4"}},
    {"type": "reference_audio", "audio": {"url": "https://media.example.com/waves.mp3"}}
  ],
  "duration": 8,
  "aspectRatio": "16:9",
  "resolution": "1080p",
  "generateAudio": true,
  "seed": 0
}
```

### 自动时长与自适应画幅

`duration` 和 `aspectRatio` 可以独立设置。例如，只想让模型决定画幅，可将下例的 `duration` 改为 `6`。

```json
{
  "model": "magi-2",
  "parts": [
    {"type": "text", "text": "一只白鹭从浅滩起飞，镜头跟随它掠过水面，最后停在远处的芦苇荡。"}
  ],
  "duration": -1,
  "aspectRatio": "adaptive",
  "enhancePrompt": true,
  "watermark": false,
  "safetyIdentifier": "viewer_7d312b"
}
```

## 5. Ark 兼容接口 · 四种生成方式

`POST /compatible/ark/api/v3/contents/generations/tasks`

Ark 使用 `content` 数组。纯文本生成时提供一项非空文本。有素材时可提供一项文本，也可以只传素材。省略提示词时请移除整个文本项。

| `content[].type` | `role` | 数据字段 | 含义 |
| --- | --- | --- | --- |
| `text` | 省略 | `text` | 提示词 |
| `image_url` | `first_frame` | `image_url.url` | 指定第一帧 |
| `image_url` | `last_frame` | `image_url.url` | 指定最后一帧，须同时提供首帧 |
| `image_url` | `reference_image` | `image_url.url` | 普通参考图 |
| `video_url` | `reference_video` | `video_url.url` | 参考视频 |
| `audio_url` | `reference_audio` | `audio_url.url` | 参考音频 |

**图片角色决定生成方式**。想让第一帧与图片一致，填 `first_frame`。只想参考风格或主体，填 `reference_image`。首帧、尾帧与普通参考图、参考视频、参考音频互斥。当唯一的非文本素材是一张图片时，省略 `role` 会按首帧处理。多份素材必须明确各自的角色。

### 仅首帧

```json
{
  "model": "magi-2",
  "content": [
    {"type": "text", "text": "保持首帧构图，窗帘被风轻轻吹起，光斑沿木地板缓慢移动。"},
    {"type": "image_url", "role": "first_frame", "image_url": {"url": "https://media.example.com/room.jpg"}}
  ],
  "duration": 4,
  "ratio": "16:9",
  "generate_audio": false
}
```

### 首尾帧

```json
{
  "model": "magi-2",
  "content": [
    {"type": "text", "text": "固定机位，从清晨平滑过渡到日落，云层加速流动，路灯依次亮起。"},
    {"type": "image_url", "role": "first_frame", "image_url": {"url": "https://media.example.com/morning.jpg"}},
    {"type": "image_url", "role": "last_frame", "image_url": {"url": "https://media.example.com/sunset.jpg"}}
  ],
  "duration": 6,
  "ratio": "16:9",
  "resolution": "1080p",
  "generate_audio": true
}
```

### 文生视频

```json
{
  "model": "magi-2",
  "content": [
    {"type": "text", "text": "竖屏近景，一只纸船顺着雨后的小溪漂过石桥，镜头贴着水面跟随。"}
  ],
  "duration": 4,
  "ratio": "9:16",
  "seed": 0,
  "enhance_prompt": false,
  "generate_audio": true
}
```

### 多素材参考

```json
{
  "model": "magi-2",
  "content": [
    {"type": "text", "text": "保留参考图中的列车外观，参考视频中的跟拍速度，配合铁轨声穿过雪原。"},
    {"type": "image_url", "role": "reference_image", "image_url": {"url": "https://media.example.com/train.jpg"}},
    {"type": "video_url", "role": "reference_video", "video_url": {"url": "https://media.example.com/tracking.mp4"}},
    {"type": "audio_url", "role": "reference_audio", "audio_url": {"url": "https://media.example.com/rail.wav"}}
  ],
  "duration": -1,
  "ratio": "adaptive",
  "omni_reference_task_type": "auto",
  "generate_audio": true
}
```

## 6. 查询任务与解析响应

查询返回 HTTP 200 表示已读取任务记录。**请通过 `status` 判断生成结果**，仅在 `succeeded` 时读取成片路径。

| 阶段 | 原生 `status` | Ark `status` | 客户端处理 |
| --- | --- | --- | --- |
| 排队中 | `queued` | `queued` | 等待后再查 |
| 生成中 | `processing` | `running` | 等待后再查 |
| 生成成功 | `succeeded` | `succeeded` | 停止轮询，下载视频 |
| 生成失败 | `failed` | `failed` | 停止轮询，记录 `error.code` 和 `error.message` |
| 已取消 | `canceled` | `cancelled` | 停止轮询 |
| 已过期 | — | `expired` | 停止轮询，读取错误信息 |

### 原生查询

`GET /v2/generations/{id}`

**生成中**时，`output` 为 `null`。`createdAt` 为 ISO 8601 格式的 UTC 时间。

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "status": "processing",
  "output": null,
  "error": null,
  "createdAt": "2026-12-01T12:00:00.000Z"
}
```

**生成成功**后读取 `output.videoUrl`。以下是第 2 节中 4 秒任务的一种返回结果。

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "status": "succeeded",
  "output": {
    "videoUrl": "/v1/tasks/task_0123456789abcdefghijklmnopqrstuv/artifacts/video/content",
    "urlExpiresAt": null,
    "duration": 4,
    "aspectRatio": "16:9",
    "resolution": "1080p",
    "width": 1920,
    "height": 1080,
    "seed": 123456
  },
  "error": null,
  "createdAt": "2026-12-01T12:00:00.000Z"
}
```

`urlExpiresAt: null` 表示响应未提供过期时间，建议及时保存成片。部分任务的 `output` 只含下载路径和过期时间字段。时长、画幅、宽高、分辨率、种子和 `mediaDuration` 均按实际结果返回。请求中的 `safetyIdentifier` 可在响应顶层回显。

### Ark 查询

`GET /compatible/ark/api/v3/contents/generations/tasks/{id}`

```bash
TASK_PATH='/compatible/ark/api/v3/contents/generations/tasks'
TASK_ID='task_abcdefghijklmnopqrstuvwxyz012345'
curl -sS "${BASE_URL%/}$TASK_PATH/$TASK_ID" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY"
```

**生成中**时，响应可省略 `content`。`created_at` 和 `updated_at` 是以秒为单位的 Unix 时间戳。

```json
{
  "id": "task_abcdefghijklmnopqrstuvwxyz012345",
  "model": "magi-2",
  "status": "running",
  "created_at": 1796227200,
  "updated_at": 1796227215,
  "service_tier": "default",
  "draft": false
}
```

**生成成功**后读取 `content.video_url`。以下示例对应 6 秒首尾帧任务。

```json
{
  "id": "task_abcdefghijklmnopqrstuvwxyz012345",
  "model": "magi-2",
  "status": "succeeded",
  "created_at": 1796227200,
  "updated_at": 1796227300,
  "service_tier": "default",
  "draft": false,
  "content": {
    "video_url": "/v1/tasks/task_abcdefghijklmnopqrstuvwxyz012345/artifacts/video/content"
  },
  "duration": 6,
  "ratio": "16:9",
  "resolution": "1080p",
  "generate_audio": true,
  "framespersecond": 24,
  "seed": 123456
}
```

Ark 的 `duration`、`ratio`、`resolution`、`generate_audio`、`framespersecond`（帧率）、`seed` 和 `safety_identifier` 是可选的**顶层字段**。解析时允许缺失。

### 任务失败示例

任务创建成功后，仍可能在素材读取或生成阶段失败。以下为原生任务失败示例，错误码和消息以实际响应为准。Ark 任务同样从 `error` 对象读取失败信息。

```json
{
  "id": "task_456789abcdefghijklmnopqrstuvwxyz",
  "status": "failed",
  "output": null,
  "error": {
    "code": "task_failed",
    "message": "video generation failed"
  },
  "createdAt": "2026-12-01T12:00:00.000Z"
}
```

## 7. 下载视频与直接播放

### 方式一 · 服务端携带 API Key 下载

原生的 `output.videoUrl` 和 Ark 的 `content.video_url` 都是以 `/v1/tasks/` 开头的相对路径。将返回值赋给 `VIDEO_PATH`，拼接到创建任务时使用的节点地址 `BASE_URL` 后，保留路径开头的斜杠。下载请求返回视频二进制数据。

```bash
VIDEO_PATH='/v1/tasks/task_0123456789abcdefghijklmnopqrstuv/artifacts/video/content'
curl -fsS "${BASE_URL%/}$VIDEO_PATH" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY" \
  -o result.mp4
```

### 方式二 · 为浏览器或播放器获取完整链接

如果播放器无法添加鉴权请求头，由业务服务端先取媒体列表。

```bash
TASK_ID='task_0123456789abcdefghijklmnopqrstuv'
curl -sS "${BASE_URL%/}/v1/tasks/$TASK_ID/artifacts" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY"
```

```json
{
  "task_id": "task_0123456789abcdefghijklmnopqrstuv",
  "artifacts": [
    {
      "key": "video",
      "type": "video",
      "content_url": "https://media.example.com/v1/tasks/task_0123456789abcdefghijklmnopqrstuv/artifacts/video/content?access=EXAMPLE_SIGNATURE"
    }
  ]
}
```

在 `artifacts` 数组中找到 `key` 为 `video` 的条目，将实际返回的完整 `content_url` 交给播放器，保留查询参数。持有该签名链接即可读取对应视频，请仅向有权查看视频的用户提供。API Key 保存在服务端。

## 8. 时长与计费

按秒计费时，单价和生效倍率以控制台为准。

| 请求 | 提交时预扣 | 成功后结算 |
| --- | --- | --- |
| 固定时长，如 `"duration": 4` | 4 秒 | 按请求的 4 秒结算 |
| 自动时长 `"duration": -1` | 30 秒 | 按返回的有效整数时长结算，退回差额 |

自动时长任务读取原生的 `output.duration` 或 Ark 顶层的 `duration`。例如，预扣 30 秒，成功时返回 7 秒，最终计费 7 秒，退回 23 秒对应的金额。若该字段缺失或超出 4–30 整数秒范围，保留预扣金额。任务生成失败时退回预扣。

## 9. 重复提交与错误排查

### 创建超时后如何处理

1. 建议首次创建时发送一个 `Idempotency-Key` 请求头，值为 1–256 字节的非空字符串。每个新任务使用新值。
2. 已收到任务 ID 时，直接查询原任务。创建超时且未收到 ID 时，先核对控制台任务记录。首次请求带了幂等键的，可使用原协议、原键和相同请求体重试。
3. 在同一用户、同一工作区内，原任务已创建时，重放返回原任务 ID。同一键提交不同请求体返回 HTTP 400。
4. 收到 HTTP 409 时，原请求仍在处理或结果暂时无法确认。保留原键、请求编号和提交时间，核实原任务后再决定是否新建，避免重复计费。

### 原生参数错误 · HTTP 400

例如，传入 `"duration": 3` 时可通过 `details.duration` 定位问题。

```json
{
  "code": "invalid_parameter",
  "message": "duration must be an integer from 4 to 30 or -1",
  "details": {
    "duration": "duration must be an integer from 4 to 30 or -1"
  }
}
```

### Ark 参数错误 · HTTP 400

例如，只提供尾帧时，需要补充首帧。

```json
{
  "error": {
    "code": "InvalidParameter",
    "message": "first_frame is required",
    "request_id": "example_request_id"
  }
}
```

### 常见问题

| 现象 | 处理方式 |
| --- | --- |
| 创建返回 400 | 检查协议字段名、整数时长、画幅、素材数量和角色。原生检查 `parts` 中的文本，Ark 检查首尾帧与普通参考是否混用 |
| 请求返回 401 或 403 | 核对 Bearer 鉴权、密钥状态及模型访问权限 |
| 查询返回 404 | 检查任务 ID、账户和工作区。按创建协议选查询路径，特别注意 Ark 文生也要用 Ark 查询 |
| 下载返回 404 | 先查任务是否成功，核对返回的相对路径、任务 ID 和媒体键 `video` |
| 返回 429 | 降低请求频率，延长查询间隔后重试 |
| 创建遇到超时或 5xx | 按本节的幂等流程核实原提交。查询或下载暂时失败时，可对原任务重试 GET |

需要协助时，请提供任务 ID、请求时间、接口路径、HTTP 状态码及响应中的请求编号（如有）。请在分享的日志中遮盖 API Key 和签名下载链接。
