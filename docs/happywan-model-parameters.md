# HappyWan 视频生成 API · 原生格式

用一套接口完成文生视频、首尾帧生成、多素材参考、视频编辑和续写。支持 `happywan` 与 `happywan-prime`。保存创建响应中的 `output.task_id`，查询 `output.task_status`，成功后读取 **`output.video_url`**。

## 1. 接口与鉴权

进入 OmniRouters **控制台 → API 信息**，选择节点并复制完整 URL。已开通专属节点的客户，请使用分配给您的专属节点 URL。

下文用 `BASE_URL` 表示节点地址。在 Apifox 中，将节点地址设为当前环境的**前置 URL**，去掉末尾的 `/`。下表路径已包含版本号，直接填写即可。

| 操作 | 方法 | 路径 |
| --- | --- | --- |
| 创建任务 | POST | `/api/v1/services/aigc/video-generation/video-synthesis` |
| 查询任务 | GET | `/api/v1/tasks/{task_id}` |

| 请求头 | 值 | 适用请求 |
| --- | --- | --- |
| `Authorization` | `Bearer <API_KEY>`，用 OmniRouters API Key 替换占位符 | 创建和查询 |
| `Content-Type` | `application/json` | 创建 |

## 2. 快速开始

以下命令使用 Bash 和 cURL。将环境变量 `OMNIROUTERS_API_KEY` 设为自己的密钥，把 `<节点 URL>` 替换为完整地址（含 `https://`）。在同一终端依次执行。每次提交 POST 都会创建新任务，查询进度只需重复 GET。示例中的任务 ID、时间、素材和用量均为示意值。

### 创建任务

```bash
BASE_URL='<节点 URL>'
curl -sS "${BASE_URL%/}/api/v1/services/aigc/video-generation/video-synthesis" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY" \
  -H 'Content-Type: application/json' \
  --data-binary @- <<'JSON'
{
  "model": "happywan",
  "input": {
    "prompt": "晨光穿过竹林，镜头贴着地面向前移动，露珠从竹叶滑落。只保留自然风声。"
  },
  "parameters": {
    "resolution": "480P",
    "ratio": "16:9",
    "duration": 4,
    "audio": true,
    "return_last_frame": true,
    "output_format": "mp4"
  }
}
JSON
```

任务受理后返回 `PENDING`。用 `output.task_id` 查询，`request_id` 用于排查本次请求。

```json
{
  "request_id": "req_example_01",
  "output": {
    "task_id": "task_0123456789abcdefghijklmnopqrstuv",
    "task_status": "PENDING"
  }
}
```

### 查询进度

替换 `TASK_ID`，建议每隔 10–15 秒查询一次。若任务刚创建，首次查询可能只有 `output.task_id`，稍后重试即可。

```bash
TASK_ID='task_0123456789abcdefghijklmnopqrstuv'
curl -sS "${BASE_URL%/}/api/v1/tasks/$TASK_ID" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY"
```

### 下载视频和尾帧

当 `output.task_status` 为 `SUCCEEDED` 时，用返回的完整链接替换示例值，保留所有签名参数。视频和尾帧链接通常有效 24 小时，请及时转存。若未请求尾帧或响应中缺少尾帧链接，跳过第二条下载命令。

```bash
VIDEO_URL='https://media.example.com/out/bamboo.mp4?signature=EXAMPLE'
FRAME_URL='https://media.example.com/out/last.jpg?signature=EXAMPLE'
curl -fLsS "$VIDEO_URL" -o bamboo.mp4
curl -fLsS "$FRAME_URL" -o last.jpg
```

## 3. 模型、输入和生成参数

| `model` | 适用场景 | 输出 |
| --- | --- | --- |
| `happywan` | 日常创作、脚本试拍、短视频制作 | 480P、720P 或 1080P |
| `happywan-prime` | 希望缩短生成等待时间的创作任务 | 480P、720P 或 1080P |

两款模型共用下表。将素材和提示词放在 `input` 对象中，将视频规格放在 `parameters` 对象中。

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `model` | string | 是 | 填上表中的模型 ID |
| `input` | object | 是 | `prompt` 和 `media` 至少提供一项 |
| `input.prompt` | string | 条件 | 纯文字生成必填，支持中英文，最长 25,000 个字符。描述画面、动作、镜头、对白和声音 |
| `input.media` | array | 条件 | 使用素材时填写，数组中每项包含 `type` 和 `url` 两个字符串 |
| `parameters` | object | 否 | 省略时使用默认规格 |

| `parameters` 内字段 | 类型 | 默认值 | 取值与作用 |
| --- | --- | --- | --- |
| `resolution` | string | `1080P` | `480P`、`720P`、`1080P`，使用大写 P |
| `ratio` | string | `adaptive` | `16:9`、`9:16`、`1:1`、`4:3`、`3:4`、`21:9` 或 `adaptive`。自适应时纯文字通常为 16:9，带视觉素材时参考素材比例 |
| `duration` | integer | `-1` | `-1` 由模型决定时长，固定时长传 2–45 的整数秒。编辑时用 `-1` |
| `reference_task_type` | string | `auto` | `auto` 自动判断，`reference` 参考生成，`edit` 编辑，`extend` 续写 |
| `audio` | boolean | `true` | 生成配音、音效等，`false` 输出静音视频 |
| `watermark` | boolean | `false` | 是否添加可见水印 |
| `return_last_frame` | boolean | `false` | 为 `true` 时同时请求生成视频最后一帧的 JPEG 图片 |
| `output_format` | string | `mp4` | `mp4` 或 `mov`。MOV 文件通常更大，请按实际格式设置文件扩展名 |

### 素材类型和组合

| `input.media[].type` | 用途 | 数量限制 |
| --- | --- | --- |
| `first_frame` | 指定开场画面 | 1 张，可单独使用 |
| `last_frame` | 指定结束画面 | 1 张，可单独使用 |
| `reference_image` | 参考角色、物体、场景或风格 | 最多 50 张 |
| `reference_video` | 参考动作或镜头，也可用作编辑和续写的素材 | 最多 10 段，合计不超过 45 秒 |
| `reference_audio` | 参考音色、音乐或节奏 | 最多 10 段，合计不超过 45 秒 |

纯文字和首尾帧任务使用 `auto`。首尾帧可以一起使用，帧图片与 `reference_*` 素材互斥。混合参考时用 `图1`、`视频1`、`音频1` 按各类型的提交顺序指代素材，每种类型从 1 开始编号。

| 文件 | 格式与建议 |
| --- | --- |
| 图片 | JPEG、JPG、PNG、BMP、WebP、HEIC、HEIF、TIFF、GIF。建议使用不透明图片，GIF 用作首尾帧时取第一帧。宽、高各 240–8000 像素，每张最多 30 MB |
| 视频 | MP4、MOV，H.264 或 H.265，24–60 fps，宽、高各 240–4096 像素，每段 2–45 秒、最多 200 MB |
| 音频 | WAV、MP3，每段 2–45 秒、最多 15 MB |

图片和视频的长边与短边之比最多为 8:1。`url` 建议填写有效期充足、可匿名读取的公网 HTTPS 文件直链。小图片或短音频也可以使用 `data:image/jpeg;base64,<编码内容>` 或 `data:audio/mp3;base64,<编码内容>` 形式。

## 4. 按场景创建

以下 JSON 均提交到 `POST /api/v1/services/aigc/video-generation/video-synthesis`。在 Apifox 中选择 Body → JSON，先替换示例素材地址。纯文字示例见第 2 节。

### 首尾帧生成

保留两张图可以控制首尾构图。只保留 `first_frame` 时从指定画面开始，只保留 `last_frame` 时让画面收束到指定结尾。

```json
{
  "model": "happywan",
  "input": {
    "prompt": "镜头固定，窗外从明亮的黄昏过渡到蓝调夜景，街灯依次亮起。",
    "media": [
      {"type": "first_frame", "url": "https://media.example.com/dusk.jpg"},
      {"type": "last_frame", "url": "https://media.example.com/night.jpg"}
    ]
  },
  "parameters": {"resolution": "720P", "ratio": "adaptive", "duration": 6}
}
```

### 多素材参考

选择 `reference` 时至少提供一项参考素材。需要明确指定参考创作时，按下例填写。

```json
{
  "model": "happywan-prime",
  "input": {
    "prompt": "图1中的木制小船在湖面前行，运镜参考视频1，配乐参考音频1，节奏舒缓。",
    "media": [
      {"type": "reference_image", "url": "https://media.example.com/boat.jpg"},
      {"type": "reference_video", "url": "https://media.example.com/motion.mp4"},
      {"type": "reference_audio", "url": "https://media.example.com/music.mp3"}
    ]
  },
  "parameters": {
    "reference_task_type": "reference",
    "ratio": "9:16",
    "resolution": "1080P",
    "duration": 8,
    "audio": true
  }
}
```

### 视频编辑

至少提供一段参考视频，用 `adaptive` 画幅和 `-1` 时长。写清修改范围及需要保留的细节。可用参考图指定替换后的物体。

```json
{
  "model": "happywan-prime",
  "input": {
    "prompt": "把视频1桌上的台灯替换成图1中的陶瓷灯，保持原来的位置、光线和镜头轨迹。",
    "media": [
      {"type": "reference_video", "url": "https://media.example.com/room.mp4"},
      {"type": "reference_image", "url": "https://media.example.com/lamp.jpg"}
    ]
  },
  "parameters": {
    "reference_task_type": "edit",
    "ratio": "adaptive",
    "duration": -1,
    "output_format": "mov"
  }
}
```

### 视频续写

选择 `extend` 时只传 `reference_video` 素材，画幅使用 `adaptive`。单向向前或向后延长时，`duration` 指定新增片段的时长，输出为新增片段。同时向两端延长时，`duration` 包含原视频时长，输出为完整片段。需要下一镜头的首帧时，可把返回的尾帧转存后作为新任务的 `first_frame`。

```json
{
  "model": "happywan",
  "input": {
    "prompt": "延长视频1，镜头继续向前，穿过石桥后出现开阔的湖面。",
    "media": [{"type": "reference_video", "url": "https://media.example.com/bridge.mp4"}]
  },
  "parameters": {
    "reference_task_type": "extend",
    "ratio": "adaptive",
    "resolution": "720P",
    "duration": 5,
    "return_last_frame": true
  }
}
```

## 5. 查询响应

| `output.task_status` | 含义 | 处理 |
| --- | --- | --- |
| `PENDING` | 排队 | 等待后继续查询 |
| `RUNNING` | 正在生成 | 等待后继续查询 |
| `SUCCEEDED` | 成功 | 停止轮询，保存结果 |
| `FAILED` | 失败 | 停止轮询，查看 `output.code`、`output.message` |
| `CANCELED` | 已取消 | 停止轮询 |
| `UNKNOWN` | 任务状态无法确认 | 停止自动轮询，核对任务记录和 ID |

### 正在生成

```json
{
  "request_id": "req_example_02",
  "output": {
    "task_id": "task_0123456789abcdefghijklmnopqrstuv",
    "task_status": "RUNNING",
    "submit_time": "2026-12-03 00:00:00.000",
    "scheduled_time": "2026-12-03 00:00:08.000"
  }
}
```

### 生成成功

```json
{
  "request_id": "req_example_03",
  "output": {
    "task_id": "task_0123456789abcdefghijklmnopqrstuv",
    "task_status": "SUCCEEDED",
    "submit_time": "2026-12-03 00:00:00.000",
    "scheduled_time": "2026-12-03 00:00:08.000",
    "end_time": "2026-12-03 00:01:12.000",
    "video_url": "https://media.example.com/out/bamboo.mp4?signature=EXAMPLE",
    "last_frame_url": "https://media.example.com/out/last.jpg?signature=EXAMPLE"
  },
  "usage": {
    "SR": "480P",
    "duration": 4,
    "input_video_duration": 0,
    "output_video_duration": 4,
    "video_count": 1
  }
}
```

| 字段 | 类型 | 含义 |
| --- | --- | --- |
| `request_id` | string | 单次请求标识，查询时可能变化 |
| `output.task_id` | string | 同一生成任务的标识 |
| `output.submit_time`、`scheduled_time`、`end_time` | string | 提交、开始处理、完成时间，按阶段提供 |
| `output.video_url` | string | 视频完整下载地址 |
| `output.last_frame_url` | string | 请求返回尾帧时提供的图片链接 |
| `usage.SR` | string | 分辨率档位，字段名大写 |
| `usage.video_count` | integer | 生成视频数量 |
| `usage.input_video_duration` | number | 参考视频输入秒数 |
| `usage.output_video_duration` | number | 本次生成的视频秒数 |
| `usage.duration` | number | 输入和生成的总秒数 |

### 生成失败

```json
{
  "request_id": "req_example_04",
  "output": {
    "task_id": "task_0123456789abcdefghijklmnopqrstuv",
    "task_status": "FAILED",
    "code": "InternalError",
    "message": "video generation failed"
  }
}
```

请求直接报错时，错误码和消息也可能出现在 JSON 顶层的 `code`、`message` 中。若素材读取失败，先用无登录状态测试直链，确认返回的是文件内容。

## 6. 用量与计费

按分辨率分别核算输入视频和输出视频秒数。例如使用 5 秒视频参考，生成 8 秒视频，`usage.duration` 为 13。核对费用时用 **5 × 输入秒价 + 8 × 输出秒价**，价格以账号适用的模型档位为准。

指定时长时按请求的输出秒数预估，智能时长先按 45 秒预估。带参考视频时，输入时长也先按 45 秒预估。任务成功后根据返回的有效用量调整，失败按任务退款规则处理。实际扣费和退补记录见控制台账单。

## 常见问题

| 现象 | 处理方法 |
| --- | --- |
| 创建时返回参数错误 | 检查 JSON 层级、字段类型和模型 ID，按响应中的错误信息修改后再提交 |
| HTTP 401 或 403 | 核对 Bearer 后的空格、API Key 有效性和模型权限 |
| 查询返回 HTTP 404 | 核对节点、查询路径和完整任务 ID，使用提交任务时的账号与密钥 |
| 查询限流或网络超时 | 保留任务 ID，延长间隔后重试 GET |
| 创建超时且未收到 ID | 先在控制台任务日志中核对是否已受理，避免重复生成和扣费 |

如需协助，请提供模型 ID、任务 ID（如有）、请求时间、HTTP 状态码及错误信息。分享日志前请遮盖密钥、私有素材和签名参数。
