# Q4 Preview 视频生成 API · 原生格式

用 `viduq4-preview` 根据文字生成视频、让照片动起来、指定首尾帧，或结合多张图片和音频控制人物外观、场景与声音。保存创建响应中的 `task_id`，查询 `state`，成功后从 **`creations[0].url`** 下载成片。

## 1. 接口与鉴权

进入 OmniRouters **控制台 → API 信息**，选择节点并复制完整 URL。已开通专属节点的客户，请使用分配给您的专属节点 URL。

下文用 `BASE_URL` 表示节点地址。在 Apifox 中，将节点地址设为当前环境的**前置 URL**，去掉末尾的 `/`。下表路径已包含版本号，直接填写即可。

| 操作 | 方法 | 路径 |
| --- | --- | --- |
| 创建文生视频任务 | POST | `/ent/v2/text2video` |
| 创建图生视频任务 | POST | `/ent/v2/img2video` |
| 创建首尾帧任务 | POST | `/ent/v2/start-end2video` |
| 创建参考生视频任务 | POST | `/ent/v2/reference2video` |
| 查询任务 | GET | `/ent/v2/tasks/{task_id}/creations` |

| 请求头 | 值 | 适用请求 |
| --- | --- | --- |
| `Authorization` | `Bearer <API_KEY>`，用 OmniRouters API Key 替换占位符 | 创建和查询 |
| `Content-Type` | `application/json` | 创建 |

已有客户端也可以使用 `Authorization: Token <API_KEY>`。两种写法均使用 OmniRouters API Key。

## 2. 快速开始

以下命令使用 Bash 和 cURL。将环境变量 `OMNIROUTERS_API_KEY` 设为自己的密钥，把 `<节点 URL>` 替换为完整地址（含 `https://`）。在同一终端依次执行。每次提交 POST 都会创建新任务，查询进度只需重复 GET。示例中的任务 ID、时间、素材和用量均为示意值。

### 创建任务

下面用文字生成一段 3 秒的 540p 静音视频。

```bash
BASE_URL='<节点 URL>'
curl -sS "${BASE_URL%/}/ent/v2/text2video" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY" \
  -H 'Content-Type: application/json' \
  --data-binary @- <<'JSON'
{
  "model": "viduq4-preview",
  "prompt": "晨光穿过竹林，镜头推近叶尖的露珠。",
  "duration": 3,
  "resolution": "540p",
  "aspect_ratio": "16:9",
  "audio": false,
  "payload": "order-001"
}
JSON
```

四种生成方式使用相同的创建响应结构。保存完整的 `task_id` 字符串，包括 `task_` 前缀。

```json
{
  "task_id": "task_0123456789abcdefghijklmnopqrstuv",
  "state": "created",
  "model": "viduq4-preview",
  "prompt": "晨光穿过竹林，镜头推近叶尖的露珠。",
  "duration": 3,
  "resolution": "540p",
  "seed": 123456,
  "payload": "order-001",
  "credits": 27,
  "created_at": "2026-12-01T08:00:00.000Z"
}
```

| 字段 | 类型 | 含义 |
| --- | --- | --- |
| `task_id` | string | 任务 ID，填入查询路径 |
| `state` | string | 当前状态，取值见第 5 节 |
| `model` | string | 本次调用的模型 ID |
| `created_at` | string | ISO 8601 格式的创建时间 |
| `credits` | integer | 可选，创建时返回的积分数。最终用量见成功查询响应 |
| `payload` | string | 提交时填写的业务标记 |

响应还可能包含 `prompt`、`images`、`sounds`、`duration`、`resolution`、`seed` 和 `watermark`，含义见第 3 节。

### 查询进度

把 `TASK_ID` 换成创建返回的值。使用创建任务时的账号和工作区，每隔 10–15 秒查询一次。GET 请求体留空。当 `state` 为 `success` 或 `failed` 时停止轮询。

```bash
TASK_ID='task_0123456789abcdefghijklmnopqrstuv'
curl -sS "${BASE_URL%/}/ent/v2/tasks/$TASK_ID/creations" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY"
```

### 保存视频

当 `state` 为 `success` 时，把 `creations[0].url` 的完整值赋给 `VIDEO_URL`。保留链接中的签名参数，直接下载。鉴权头只发送给 OmniRouters 节点。

```bash
VIDEO_URL='https://media.example.com/result.mp4?signature=EXAMPLE'
curl -fLsS "$VIDEO_URL" -o result.mp4
```

## 3. 模型与参数

### 选择生成方式

四种方式均使用 `viduq4-preview`。创建路径决定生成方式，所有参数直接写在 JSON 顶层，省略 `action` 和 `metadata`。

| 生成方式 | `prompt` | `images` | `sounds` | `aspect_ratio` |
| --- | --- | --- | --- | --- |
| 文生视频 | 必填 | 省略 | 省略 | 可选 |
| 图生视频 | 可选 | 1 张首帧 | 省略 | 由图片决定，省略 |
| 首尾帧 | 必填 | 2 张，依次为首帧、尾帧 | 省略 | 由图片决定，省略 |
| 参考生视频 | 必填 | 1–15 张参考图 | 可选，最多 3 段 | 可选 |

只有一张图片时，如果希望视频从这张图开始，选择图生视频。如果只想参考人物外观、物品或场景，选择参考生视频。

### 请求体顶层

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `model` | string | 是 | 固定为 `viduq4-preview` |
| `prompt` | string | 按模式 | 描述主体、动作、镜头运动、对白和环境声音，最多 20,000 个字符 |
| `images` | string[] | 按模式 | 按上表传入图片数组，单张图片也使用数组 |
| `sounds` | string[] | 否 | 仅参考生视频支持，按顺序传入音频数组 |
| `duration` | integer | 否 | 3–16 秒，默认 5 秒 |
| `resolution` | string | 否 | `540p`、`720p`、`1080p`、`2K`、`4K`，默认 `720p`，区分大小写 |
| `aspect_ratio` | string | 否 | 文生和参考生视频支持 `16:9`、`9:16`、`1:1`、`3:4`、`4:3`，默认 `16:9` |
| `audio` | boolean | 否 | 默认 `true` 生成声音，设为 `false` 输出静音视频 |
| `is_rec` | boolean | 否 | 仅图生视频支持，控制是否扩写提示词，默认 `true` |
| `seed` | integer | 否 | 随机种子，省略或传 0 时随机生成 |
| `watermark` | boolean | 否 | `true` 添加水印，`false` 关闭水印 |
| `wm_position` | integer | 否 | 水印位置，1 左上、2 右上、3 右下、4 左下，默认 3 |
| `wm_url` | string | 否 | 自定义水印图片的 HTTP(S) 直链 |
| `payload` | string | 否 | 业务标记，最多 1,048,576 个字符，可用于关联订单 |
| `meta_data` | string | 否 | JSON 编码的元数据字符串，例如 `"{\"Label\":\"demo\"}"` |
| `callback_url` | string | 否 | 接收状态通知的公网 HTTP(S) 地址，使用方法见第 6 节 |

### 素材规格

优先使用可直接读取的公网 HTTPS 链接，确保排队期间链接有效。

| 素材 | 格式 | 文件与时长 |
| --- | --- | --- |
| 图片 | PNG、JPEG、JPG、WebP | 每张最多 50 MB |
| 音频 | MP3 | 每段 3–12 秒，最多 50 MB |

小文件也可在数组中填写完整 Data URI，例如 `data:image/png;base64,<编码内容>` 或 `data:audio/mpeg;base64,<编码内容>`。编码后的整个 JSON 请求体须小于 20 MiB。

## 4. 不同场景的创建请求

在 Apifox 中选择对应的 POST 路径，将以下 JSON 粘贴到 Body → JSON，替换素材直链后发送。文生视频示例见第 2 节。

### 单张首帧

`POST /ent/v2/img2video`

```json
{
  "model": "viduq4-preview",
  "images": ["https://media.example.com/lantern.jpg"],
  "prompt": "灯笼随风轻摆，远处的灯光逐一亮起。",
  "duration": 5,
  "resolution": "720p",
  "is_rec": false,
  "audio": true,
  "seed": 0,
  "watermark": false
}
```

### 首尾帧过渡

`POST /ent/v2/start-end2video`

```json
{
  "model": "viduq4-preview",
  "images": ["https://media.example.com/dawn.jpg", "https://media.example.com/noon.jpg"],
  "prompt": "镜头固定，山谷从日出过渡到正午，云影缓缓移过。",
  "duration": 6,
  "resolution": "1080p"
}
```

### 图片和音频组合参考

`POST /ent/v2/reference2video`

在提示词中按数组顺序说明每张图和每段音频的用途。只参考图片时可省略 `sounds`。

```json
{
  "model": "viduq4-preview",
  "images": ["https://media.example.com/host.jpg", "https://media.example.com/studio.png"],
  "sounds": ["https://media.example.com/voice.mp3"],
  "prompt": "参考图1中的主持人在参考图2的展厅中，使用音频1的音色介绍陶器。",
  "aspect_ratio": "9:16",
  "audio": true,
  "duration": 8,
  "resolution": "2K"
}
```

## 5. 查询响应与用量

HTTP 200 表示查询成功。请根据 `state` 判断任务是否完成。

| `state` | 含义 | 客户端处理 |
| --- | --- | --- |
| `created` | 已创建 | 继续查询 |
| `queueing` | 排队中 | 继续查询 |
| `processing` | 正在生成 | 继续查询 |
| `success` | 已生成 | 停止查询，读取 `creations[0].url` |
| `failed` | 生成失败 | 停止查询，读取 `err_code` |

### 生成中

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "state": "processing",
  "err_code": "",
  "payload": "order-001",
  "creations": []
}
```

### 生成成功

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "state": "success",
  "err_code": "",
  "credits": 27,
  "payload": "order-001",
  "creations": [
    {
      "id": "clip_001",
      "url": "https://media.example.com/result.mp4?signature=EXAMPLE",
      "cover_url": "https://media.example.com/cover.jpg?signature=EXAMPLE",
      "watermarked_url": "https://media.example.com/watermarked.mp4?signature=EXAMPLE"
    }
  ]
}
```

| 字段 | 类型 | 含义 |
| --- | --- | --- |
| `id` | string | 对应创建返回的 `task_id` |
| `state` | string | 当前任务状态 |
| `err_code` | string | 失败时的错误码，成功时为空字符串 |
| `credits` | integer | 可选，任务消耗的积分数 |
| `payload` | string | 业务标记，未提供时为空字符串 |
| `creations` | array | 生成物列表，生成中或失败时为空数组 |
| `creations[].id` | string | 单个生成物的 ID |
| `creations[].url` | string | 成片下载链接 |
| `creations[].cover_url` | string | 封面图片链接，按结果提供 |
| `creations[].watermarked_url` | string | 带水印的视频链接，按结果提供 |

媒体链接通常有效 24 小时，请及时转存。

### 生成失败

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "state": "failed",
  "err_code": "invalid_image",
  "payload": "order-001",
  "creations": []
}
```

保存 `id` 和 `err_code`。遇到素材读取错误时，先检查链接能否直接返回文件，再核对第 3 节的素材规格。

### 用量与计费

提交时按请求时长和分辨率预扣。成功后按实际 `credits`、提交时的积分单价和生效倍率结算，多退少补。明确返回 0 时按零结算。缺少有效积分时保留预扣等待核账，任务失败时退回预扣。实际扣费见控制台账单。

## 6. 可选回调

需要接收状态通知时，在创建请求中填写 `callback_url`。该地址会随请求直接传递。建议同时将业务单号写入 `payload`，并保存业务单号与创建响应中 `task_id` 的对应关系。收到通知后，使用保存的 `task_id` 调用第 2 节的查询接口确认结果。

## 常见问题

| 现象 | 处理方法 |
| --- | --- |
| 创建返回 HTTP 400 | 按第 3 节核对路径、模型 ID、图片数量和必填字段。仅在图生视频中传入 `is_rec` |
| HTTP 401 或 403 | 核对鉴权前缀后的空格、API Key 有效性和模型权限 |
| 查询返回 HTTP 404 | 核对节点、账号、工作区和完整的 `task_id`，查询路径以 `/creations` 结尾 |
| 查询返回 HTTP 429 或网络超时 | 保存任务 ID，延长间隔后重试 GET |
| 创建超时且未收到 ID | 先在控制台任务日志中核对是否已受理，避免重复生成和扣费 |
| 只想参考人物外观，图片却成了第一帧 | 使用 `/ent/v2/reference2video`，即使只有一张图也按数组传入，并填写 `prompt` |

如需协助，请提供模型 ID、任务 ID（如有）、请求时间、HTTP 状态码及错误信息。分享日志前请遮盖密钥、私有素材和签名参数。
