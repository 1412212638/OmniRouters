# Seedance 视频生成 API · 原生格式

通过 OmniRouters 原生接口，可以用文字生成视频、让一张照片动起来、指定起止画面，也可以参考多张图片、视频和音频创作新片，或对已有视频进行编辑和延长。

每次创建返回一个任务 ID。保存 `id` 后，通过查询接口或回调获取生成状态。任务成功时，从 **`content.video_url`** 读取成片链接。

## 1. 接口与鉴权

### 选择 API 节点

登录 OmniRouters，进入 **控制台 → API 信息**，选择一个节点并复制完整的节点 URL。已开通**专属节点**的客户，请使用分配给您的专属节点 URL。

下文用 `BASE_URL` 表示节点地址。在 Apifox 中，将它设为当前环境的**前置 URL**，去掉末尾的 `/`。接口路径按下表原样填写，路径中已包含版本号，无需额外添加 `/v1`。

| 操作 | 方法 | 路径 |
| --- | --- | --- |
| 创建视频任务 | POST | `/api/v3/contents/generations/tasks` |
| 查询视频任务 | GET | `/api/v3/contents/generations/tasks/{id}` |

| 请求头 | 创建 | 查询 | 填写方式 |
| --- | --- | --- | --- |
| `Authorization` | 必填 | 必填 | `Bearer <API_KEY>`，将占位符替换为 OmniRouters API Key |
| `Content-Type` | 必填 | 可省略 | `application/json` |

## 2. 快速开始 · 生成 4 秒视频

以下示例使用 Bash 和 cURL。先将环境变量 `OMNIROUTERS_API_KEY` 设为自己的密钥，再将 `<节点 URL>` 替换为上面获取的完整地址（含 `https://`）。在同一终端依次执行命令。每次执行创建命令都会提交一个新任务。

### 第一步 · 创建任务

```bash
BASE_URL='<节点 URL>'
TASKS_URL="${BASE_URL%/}/api/v3/contents/generations/tasks"

curl -sS "$TASKS_URL" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY" \
  -H 'Content-Type: application/json' \
  --data-binary @- <<'JSON'
{
  "model": "doubao-seedance-2.0",
  "content": [
    {"type": "text", "text": "固定镜头，微距拍摄。一颗雨珠沿着青绿色的叶脉滑落，落入浅水，水面泛起一圈涟漪。"}
  ],
  "resolution": "480p",
  "ratio": "16:9",
  "duration": 4,
  "generate_audio": false,
  "watermark": false
}
JSON
```

创建成功返回 HTTP 200。保存完整的字符串 `id`，包括 `task_` 前缀。本文中的任务 ID、链接、时间戳和用量均为示例值。

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv"
}
```

### 第二步 · 查询任务

将 `TASK_ID` 替换为刚收到的 `id`。查询使用 GET，请求体留空。

```bash
TASK_ID='task_0123456789abcdefghijklmnopqrstuv'
curl -sS "$TASKS_URL/$TASK_ID" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY"
```

建议每个任务每隔 10–15 秒查询一次，批量任务请错开查询时间。若首次查询只返回 `id`，可等待几秒再查。收到 `succeeded`、`failed`、`cancelled` 或 `expired` 后停止轮询。第 7 节列出了各状态的响应示例。

查询返回最近一次同步的任务状态。后台会优先刷新等待时间较长的任务，批量生成时连续查询可能得到相同进度。

创建和查询任务均不占用控制台的 IP 请求额度。查询没有单独的次数上限，也不消耗创建额度。创建时适用账号或分组已配置的模型请求限额。

### 第三步 · 下载视频

成功后将 `content.video_url` 的完整值赋给 `VIDEO_URL`。视频链接和可选的尾帧链接 `content.last_frame_url` 都是完整 URL，直接发起 GET 即可，保留所有签名参数。鉴权头仅用于前面的创建和查询接口。

```bash
VIDEO_URL='https://media.example.com/outputs/rain.mp4?signature=EXAMPLE'
curl -fLsS "$VIDEO_URL" -o rain.mp4
```

视频和尾帧链接通常有效 **24 小时**。2.5 系列的视频链接最多下载 **100 次**。建议在任务成功后尽快转存到自己的存储空间，供后续播放和分发。

## 3. 选择模型

下列模型支持文生视频、指定首帧、指定首尾帧、多素材参考，以及有声或无声输出。表中的数量是已核对模型的普通参考素材上限，按图片、视频、音频分别计算。

| `model` | 输出分辨率 | 指定时长 | 参考图片 | 参考视频 | 参考音频 |
| --- | --- | --- | ---: | ---: | ---: |
| `doubao-seedance-2.0` | 480p、720p、1080p、4k | 4–15 秒 | 9 张 | 3 段 | 3 段 |
| `doubao-seedance-2.5` | 480p、720p、1080p、4k | 4–30 秒 | 30 张 | 10 段 | 10 段 |
| `doubao-seedance-2.6` | 720p、1080p、4k | 4–30 秒 | 30 张 | 10 段 | 10 段 |
| `doubao-seedance-2.6-flash` | 720p、1080p | 4–30 秒 | 具体限制未公布 | 具体限制未公布 | 具体限制未公布 |
| `doubao-seedance-2.0-mini` | 480p、720p | 4–15 秒 | 9 张 | 3 段 | 3 段 |
| `doubao-seedance-2.0-fast` | 480p、720p | 4–15 秒 | 9 张 | 3 段 | 3 段 |
| `doubao-seedance-2.5-flash` | 480p、720p | 4–30 秒 | 10 张 | 5 段 | 5 段 |

火山方舟的版本模型 ID 为 `doubao-seedance-2-6-261215`。网关同时接受上表中的 `doubao-seedance-2.6` 易用别名和该版本 ID，并会将请求转发到对应版本模型。

Seedance 2.6 Flash 的版本模型 ID 为 `doubao-seedance-2-6-flash-261215`。网关同时接受 `doubao-seedance-2.6-flash` 易用别名和该版本 ID。当前可查的模型介绍确认了 720p、1080p 和 4–30 秒，并列出文本、图片、视频、音频输入及首尾帧、编辑、延长等能力。火山方舟尚未提供完整的 API 参数说明，因此参考素材数量与时长限制、各模式的字段组合、画幅规则及可选参数是否适用于 Flash，仍待正式接入文档确认。

以下请求以 1080p、5 秒为例。需要参考素材时，将素材项加入 `content`，输入和轮询流程与其他 Seedance 模型一致。

```json
{
  "model": "doubao-seedance-2.6-flash",
  "content": [
    {"type": "text", "text": "固定镜头，清晨的海面泛起微光，一艘白色帆船缓慢驶过。"}
  ],
  "resolution": "1080p",
  "ratio": "16:9",
  "duration": 5,
  "generate_audio": true,
  "watermark": false
}
```

2.6 的 Token 单价按输出分辨率和是否输入参考视频区分。720p 为 70/42、1080p 为 77/46、4K 为 31/19 元/百万 Token，前者为不含输入视频，后者为含输入视频。其他参考素材不属于该价格区分。实际任务用量以成功查询响应中的 `usage.completion_tokens` 为准。

2.6 Flash 按输出分辨率和是否输入参考视频区分。720p 为 28/17、1080p 为 25/15 元/百万 Token，前者为不含输入视频，后者为含输入视频。实际任务用量以成功查询响应中的 `usage.completion_tokens` 为准。

- 需要 **1080p 或 4K** 时，选择 `doubao-seedance-2.0`、`doubao-seedance-2.5` 或 `doubao-seedance-2.6`。请求中的 4K 写作小写 `"4k"`。
- `doubao-seedance-2.6` 默认使用 720p，支持 720p、1080p 和 4K，不支持 480p。
- `doubao-seedance-2.6-flash` 支持 720p、1080p，不支持 480p 或 4K。
- 需要 **超过 15 秒** 时，可选择 2.6、2.6 Flash、2.5 或 2.5 Flash。需要仅凭音频生成视频或 MOV 输出时，选择已核实支持这些功能的 2.6、2.5 或 2.5 Flash。
- 需要 **先生成样片、确认后再生成高清成片** 时，选择 `doubao-seedance-2.5`，见第 6 节。

下文的「2.0 系列」包含 2.0、2.0 Mini 和 2.0 Fast。「2.5 系列」包含 2.5 和 2.5 Flash。

## 4. 创建任务参数

`POST /api/v3/contents/generations/tasks`

请求体为 JSON 对象。将生成参数直接放在顶层，提示词和素材放入 `content` 数组。建议在请求中明确填写分辨率、画幅和时长。

服务端可以统一设置部分扩展参数。同名参数以服务端生效的配置为准，客户端按下表提交即可。

### 4.1 请求体字段

| 字段 | 类型 | 必填 | 取值与作用 |
| --- | --- | --- | --- |
| `model` | string | 是 | 使用第 3 节的完整模型 ID |
| `content` | array | 是 | 至少一项。输入内容的结构和组合见第 4.2 节 |
| `resolution` | string | 否 | 默认 `720p`。可用档位见模型表，样片须填 `480p` |
| `ratio` | string | 否 | 默认 `adaptive`。可选 `16:9`、`4:3`、`1:1`、`3:4`、`9:16`、`21:9`。2.6 标准版和 2.5 系列部分模式仅允许 `adaptive` |
| `duration` | integer | 否 | 整数秒，范围见模型表。传数字 `-1` 由模型决定时长。2.6 标准版和 2.5 系列默认 `-1`，编辑视频时须使用 `-1`。2.6 Flash 已确认范围为 4–30 秒，其 `-1` 用法待 API 参数说明确认 |
| `generate_audio` | boolean | 否 | 默认 `true`，合成与画面同步的声音。传 `false` 输出静音视频 |
| `watermark` | boolean | 否 | 默认 `false`。传 `true` 在右下角添加可见的 AI 生成水印 |
| `return_last_frame` | boolean | 否 | 默认 `false`。传 `true` 后，可从 `content.last_frame_url` 获取成片最后一帧的 JPEG 图片 |
| `omni_reference_task_type` | string | 否 | 2.6 标准版和 2.5 系列的多素材任务类型。默认 `auto`，可选 `reference`、`edit`、`extend`，具体组合见第 4.3 节。2.6 Flash 是否支持该字段及其取值尚未确认 |
| `output_format` | string | 否 | 2.6 标准版和 2.5 系列可指定 `mp4` 或 `mov`，默认 `mp4`。MOV 适合后期处理。2.6 Flash 是否支持该字段尚未确认 |
| `draft` | boolean | 否 | 仅 `doubao-seedance-2.5` 支持。默认 `false`，传 `true` 创建 480p 样片 |
| `callback_url` | string | 否 | 接收任务状态通知的公网 HTTP 或 HTTPS 地址，详见第 8 节 |
| `execution_expires_after` | integer | 否 | 从任务创建起计算的超时阈值，单位秒。范围 3600–259200，默认 172800（48 小时），含排队时间 |
| `priority` | integer | 否 | 0–9，默认 0。数值越高，在同一队列中越优先，已运行的任务会继续执行 |
| `safety_identifier` | string | 否 | 最多 64 个字符的稳定用户标识。建议传入业务用户 ID 的哈希值 |
| `tools` | array | 否 | 传 `[{"type":"web_search"}]` 允许模型按需要联网检索。实际搜索次数见 `usage.tool_usage.web_search` |

### 4.2 输入内容 `content[]`

每一项都要填写 `type`。媒体项的 `role` 与 `type` 同级，实际链接放进对应媒体对象的 `url` 字段。

| 用途 | `type` | `role` | 内容字段 |
| --- | --- | --- | --- |
| 提示词 | `text` | 省略 | `text`，描述主体、动作、场景、镜头和声音 |
| 指定首帧 | `image_url` | `first_frame` | `image_url.url` |
| 指定尾帧 | `image_url` | `last_frame` | `image_url.url`，与首帧一起提交 |
| 普通参考图 | `image_url` | `reference_image` | `image_url.url`，参考外观、构图或风格 |
| 参考、编辑或延长视频 | `video_url` | `reference_video` | `video_url.url` |
| 参考音频 | `audio_url` | `reference_audio` | `audio_url.url` |
| 用样片生成正式视频 | `draft_task` | 省略 | `draft_task.id`，填写成功样片的任务 ID |

**如何组合输入**

- 文生视频至少提交一项非空文本。有素材时提示词可以省略。建议用一段文字说明每份素材的作用，如“保持 @图像1 中的商品外观，参考 @视频1 的镜头运动”。同类素材按提交顺序从 1 开始编号。
- 单张首帧图片可省略 `role`，建议显式填写。若希望图片只作为风格或外观参考，填写 `reference_image`。
- 首尾帧模式需要一张首帧和一张尾帧，二者均需标明角色。首尾帧画幅不同时，尾帧可能被裁剪。使用首帧或首尾帧时，请将普通参考图、视频和音频从请求中移除。
- 2.0 系列使用参考音频时，须同时提供参考图片或参考视频。2.6 标准版和 2.5 系列允许仅上传音频。2.6 Flash 的素材组合限制待 API 参数说明确认。
- `last_frame` 用于**指定输入的结束画面**，`return_last_frame` 用于**获取输出的最后一帧**。制作连续片段时，可将上一段的 `content.last_frame_url` 作为下一段的 `first_frame`。

### 4.3 画幅与时长组合

下表适用于 **Seedance 2.6 标准版、2.5 和 2.5 Flash**。2.6 Flash 的详细 API 参数限制尚未公布，暂不将下表的模式组合视为 Flash 的已验证规格。使用 `auto` 时，模型根据输入素材及提示词判定任务类型。明确指定类型可以提前检查部分参数，提示词也应与该类型一致。

| 场景 | `omni_reference_task_type` | `ratio` | `duration` | 输入条件 |
| --- | --- | --- | --- | --- |
| 文生视频 | 省略 | 预设画幅或 `adaptive` | 4–30 或 `-1` | 文本 |
| 首帧或首尾帧 | 省略 | 仅 `adaptive` | 4–30 或 `-1` | 画幅跟随首帧 |
| 根据素材生成新视频 | `reference` | 预设画幅或 `adaptive` | 4–30 或 `-1` | 至少一份参考素材 |
| 修改已有视频 | `edit` | 仅 `adaptive` | 仅 `-1` | 至少一段参考视频，待编辑片段须为 4–30 秒 |
| 向前或向后延长视频 | `extend` | 仅 `adaptive` | 4–30 或 `-1` | 至少一段参考视频，提示词写明延长方向 |

2.0 系列使用提示词描述参考、编辑或延长意图，省略 `omni_reference_task_type`。可指定预设画幅或使用 `adaptive`，时长可填 4–15 的整数或 `-1`。

### 4.4 素材规格

优先使用能直接读取的公网 HTTPS 地址。链接应在排队和处理期间保持有效，且无需 Cookie 或额外鉴权头。素材库已就绪的素材可将 `asset://<素材ID>` 填入对应的 `url`。涉及真人人脸时请使用支持的已授权素材或虚拟人像。

| 素材 | 文件要求 | 2.0 系列时长 | 2.6、2.5 标准版时长 | 2.5 Flash 时长 |
| --- | --- | --- | --- | --- |
| 图片 | JPEG、PNG、WebP、BMP、TIFF、GIF、HEIC、HEIF，单张小于 30 MB | — | — | — |
| 视频 | MP4 或 MOV，每段最多 200 MB，24–60 FPS | 每段 2–15 秒，合计最多 15 秒 | 每段 2–30 秒，合计最多 30 秒 | 每段 2–30 秒，合计最多 30 秒 |
| 音频 | WAV 或 MP3，每段最多 15 MB | 每段 2–15 秒，合计最多 15 秒 | 每段 2–30 秒，合计最多 30 秒 | 每段 2–30 秒，合计最多 30 秒 |

图片和视频的宽、高各为 300–6000 像素，宽高比为 0.4–2.5。视频总像素数（宽 × 高）在 2.0 系列为 407,696–8,295,044，在 2.6 标准版和 2.5 系列为 407,696–8,847,360。视频与音频的总时长分别计算。2.6 Flash 的素材尺寸及时长细则待 API 参数说明确认。

图片和音频还可用 Base64 数据 URI，例如 `data:image/png;base64,<编码数据>` 或 `data:audio/wav;base64,<编码数据>`。媒体类型使用小写，编码内容应完整、连续。请将整个 JSON 请求体控制在 64 MB 以内，大文件优先用链接。视频使用公网 URL 或素材 ID。

## 5. 按场景选择请求示例

以下 JSON 都提交到 `POST /api/v3/contents/generations/tasks`。在 Apifox 中选择 Body → JSON，粘贴一份请求体，将示例域名下的素材和回调地址换成自己的地址。纯文本示例见第 2 节。

### 5.1 首帧生视频 · 2.0 Mini

让照片中的物体开始运动，同时返回尾帧，供下一段视频使用。

```json
{
  "model": "doubao-seedance-2.0-mini",
  "content": [
    {"type": "text", "text": "保持照片中的构图，咖啡表面的热气缓慢升起，窗外的光影轻轻移动。"},
    {"type": "image_url", "role": "first_frame", "image_url": {"url": "https://media.example.com/coffee.jpg"}}
  ],
  "resolution": "720p",
  "ratio": "adaptive",
  "duration": 5,
  "generate_audio": false,
  "return_last_frame": true
}
```

### 5.2 首尾帧生视频 · 2.0 Fast

用两张图确定起止画面，通过提示词描述中间的变化。

```json
{
  "model": "doubao-seedance-2.0-fast",
  "content": [
    {"type": "text", "text": "固定机位延时摄影，从清晨过渡到夜晚。天空逐渐变暗，街灯从远到近依次点亮。"},
    {"type": "image_url", "role": "first_frame", "image_url": {"url": "https://media.example.com/dawn.jpg"}},
    {"type": "image_url", "role": "last_frame", "image_url": {"url": "https://media.example.com/night.jpg"}}
  ],
  "resolution": "720p",
  "ratio": "adaptive",
  "duration": 6,
  "generate_audio": true
}
```

### 5.3 多素材参考 · 2.5

参考图片中的商品、视频中的运镜和音频中的节奏，生成一条新的竖屏广告。

```json
{
  "model": "doubao-seedance-2.5",
  "content": [
    {"type": "text", "text": "创作一条新的气泡水广告。保持 @图像1 中的瓶身和标签，参考 @视频1 的环绕运镜，按 @音频1 的鼓点切换冰块、水珠和瓶身特写。最后两秒定格在产品全景。"},
    {"type": "image_url", "role": "reference_image", "image_url": {"url": "https://media.example.com/bottle.png"}},
    {"type": "video_url", "role": "reference_video", "video_url": {"url": "https://media.example.com/orbit.mp4"}},
    {"type": "audio_url", "role": "reference_audio", "audio_url": {"url": "https://media.example.com/beat.mp3"}}
  ],
  "omni_reference_task_type": "reference",
  "resolution": "1080p",
  "ratio": "9:16",
  "duration": 12,
  "generate_audio": true,
  "output_format": "mp4",
  "watermark": false
}
```

### 5.4 仅凭音频生成视频 · 2.5 Flash

这里仅传一段音频，由模型根据音乐生成画面。需要控制画面主题时，可再增加一项 `text`。

```json
{
  "model": "doubao-seedance-2.5-flash",
  "content": [
    {"type": "audio_url", "role": "reference_audio", "audio_url": {"url": "https://media.example.com/piano.wav"}}
  ],
  "omni_reference_task_type": "reference",
  "resolution": "720p",
  "ratio": "16:9",
  "duration": 10,
  "generate_audio": true
}
```

### 5.5 编辑已有视频 · 2.5

下例以 8 秒原片为例，保留镜头运动并改变背景。编辑模式下画幅跟随原片，输出时长与原片基本一致。

```json
{
  "model": "doubao-seedance-2.5",
  "content": [
    {"type": "text", "text": "编辑 @视频1，把远处的城市背景换成雪山。保持车身颜色、行驶路线、原有镜头运动和环境声。"},
    {"type": "video_url", "role": "reference_video", "video_url": {"url": "https://media.example.com/car.mov"}}
  ],
  "omni_reference_task_type": "edit",
  "ratio": "adaptive",
  "duration": -1,
  "resolution": "1080p",
  "output_format": "mov",
  "generate_audio": true
}
```

### 5.6 延长视频 · 2.5 Flash

用提示词明确指出要延长哪段视频、延长方向以及接下来应发生的动作。

```json
{
  "model": "doubao-seedance-2.5-flash",
  "content": [
    {"type": "text", "text": "从 @视频1 结尾向后延长。镜头继续跟随列车驶出隧道，窗外逐渐出现被晨光照亮的湖面，保持原来的运镜速度。"},
    {"type": "video_url", "role": "reference_video", "video_url": {"url": "https://media.example.com/train.mp4"}}
  ],
  "omni_reference_task_type": "extend",
  "ratio": "adaptive",
  "duration": 8,
  "resolution": "720p",
  "generate_audio": true
}
```

### 5.7 全模态参考生视频 · 2.6

使用一段参考音频和一张商品图生成一条新的竖屏视频。2.6 支持仅传音频，也支持图片、视频和音频组合。编辑或延长已有视频时，请按第 4.3 节使用 `omni_reference_task_type` 和 `adaptive` 画幅。

```json
{
  "model": "doubao-seedance-2.6",
  "content": [
    {"type": "text", "text": "根据 @音频1 的节奏生成一条新的产品展示视频，保持 @图像1 中的包装外观，镜头从特写逐步拉远。"},
    {"type": "image_url", "role": "reference_image", "image_url": {"url": "https://media.example.com/product.png"}},
    {"type": "audio_url", "role": "reference_audio", "audio_url": {"url": "https://media.example.com/beat.mp3"}}
  ],
  "omni_reference_task_type": "reference",
  "resolution": "720p",
  "ratio": "9:16",
  "duration": 8,
  "generate_audio": true,
  "return_last_frame": true
}
```

查询任务进入 `succeeded` 后，成片地址仍通过 `content.video_url` 返回。下面的 `usage` 数值仅为格式示例，真实用量以实际响应为准。

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "model": "doubao-seedance-2.6",
  "status": "succeeded",
  "content": {
    "video_url": "https://media.example.com/outputs/product.mp4?signature=EXAMPLE",
    "last_frame_url": "https://media.example.com/outputs/product.jpg?signature=EXAMPLE"
  },
  "resolution": "720p",
  "ratio": "9:16",
  "duration": 8,
  "framespersecond": 24,
  "generate_audio": true,
  "return_last_frame": true,
  "usage": {
    "completion_tokens": 123456,
    "total_tokens": 123456
  },
  "error": null
}
```

## 6. 样片与正式视频 · 仅限 Seedance 2.5

样片适合先检查构图和动作，再决定是否生成高分辨率视频。**样片和正式视频分别创建任务、分别计费**。两个步骤使用相同的创建接口。

### 第一步 · 生成 480p 样片

```json
{
  "model": "doubao-seedance-2.5",
  "content": [
    {"type": "text", "text": "俯拍工作台，一张蓝色纸片逐步折成纸船。镜头缓慢降低，最后与船身齐平。"}
  ],
  "draft": true,
  "resolution": "480p",
  "duration": 6,
  "ratio": "16:9",
  "generate_audio": false
}
```

保存创建返回的 `id`。查询到 `status: "succeeded"` 后，使用 `content.video_url` 预览样片。

### 第二步 · 使用样片 ID 生成正式视频

将 `draft_task.id` 替换为第一步创建返回的任务 ID。使用同一账户和工作区，`content` 仅保留样片引用，提示词、素材、画幅与时长沿用样片。新建样片的引用有效期为创建后 14 天，请在期限内提交正式视频。

```json
{
  "model": "doubao-seedance-2.5",
  "content": [
    {"type": "draft_task", "draft_task": {"id": "task_abcdefghijklmnopqrstuvwxyz012345"}}
  ],
  "resolution": "1080p"
}
```

第二步会返回**新的任务 ID**。用新 ID 查询和下载正式视频。若希望修改提示词、素材或镜头安排，先创建新的样片。

## 7. 查询进度与响应字段

`GET /api/v3/contents/generations/tasks/{id}`

HTTP 200 表示成功读取任务记录。请根据响应体的 `status` 判断是否可以下载视频。

| `status` | 含义 | 推荐操作 |
| --- | --- | --- |
| `queued`、`pending` | 等待执行 | 继续查询 |
| `running`、`processing` | 正在生成 | 继续查询 |
| `succeeded` | 生成成功 | 停止轮询，读取成片链接 |
| `failed` | 生成失败 | 停止轮询，查看 `error.code` 和 `error.message` |
| `cancelled` | 已取消 | 停止轮询 |
| `expired` | 任务超时 | 停止轮询，核对超时设置 |

### 排队中

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "model": "doubao-seedance-2.0",
  "status": "queued",
  "created_at": 1796227200,
  "updated_at": 1796227200
}
```

### 生成中

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "model": "doubao-seedance-2.0",
  "status": "running",
  "created_at": 1796227200,
  "updated_at": 1796227215
}
```

### 生成成功

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "model": "doubao-seedance-2.0",
  "status": "succeeded",
  "content": {
    "video_url": "https://media.example.com/outputs/rain.mp4?signature=EXAMPLE"
  },
  "resolution": "480p",
  "ratio": "16:9",
  "duration": 4,
  "framespersecond": 24,
  "generate_audio": false,
  "created_at": 1796227200,
  "updated_at": 1796227275,
  "usage": {
    "completion_tokens": 38430,
    "total_tokens": 38430
  },
  "error": null
}
```

### 生成失败

部分参数组合需要分析素材后才能判定。例如，自动识别为 2.5 编辑任务时，指定固定画幅或固定时长可能导致以下错误。消息文本以实际返回为准。

```json
{
  "id": "task_456789abcdefghijklmnopqrstuvwxyz",
  "model": "doubao-seedance-2.5",
  "status": "failed",
  "error": {
    "code": "InvalidParameter.TaskTypeConstraint",
    "message": "Video editing requires adaptive ratio and duration -1."
  },
  "created_at": 1796227300,
  "updated_at": 1796227335
}
```

### 返回字段说明

请求中的 `content` 是数组，成功响应中的 `content` 是对象。建议分别定义输入和输出数据结构。不同任务返回的可选字段可能不同，解析时请允许字段缺失或为空。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | string | 创建时返回的任务 ID，用于查询及关联回调 |
| `model` | string | 模型名称，可能包含版本信息 |
| `status` | string | 当前状态，按上表处理 |
| `content.video_url` | string | 成功后的完整视频下载地址 |
| `content.last_frame_url` | string | 请求返回尾帧时提供的图片地址 |
| `created_at`、`updated_at` | integer | 创建时间与最近更新时间，均为秒级 Unix 时间戳 |
| `resolution`、`ratio` | string | 实际输出分辨率和画幅 |
| `duration` | integer | 成片时长的整数秒近似值，可能略短于播放器显示的精确时长 |
| `framespersecond` | integer | 视频帧率，单位为帧/秒 |
| `generate_audio`、`draft` | boolean | 是否含音轨、是否为样片 |
| `output_format` | string | 实际输出文件格式，如 `mp4`、`mov` |
| `priority`、`execution_expires_after` | integer | 排队优先级和任务超时秒数 |
| `service_tier`、`safety_identifier` | string | 服务等级和创建时传入的用户标识 |
| `usage.completion_tokens` | integer | 本次视频生成的 Token 用量 |
| `usage.total_tokens` | integer | 本次任务的总 Token 用量 |
| `usage.tool_usage.web_search` | integer | 联网搜索次数，允许联网时可能返回 |
| `error.code`、`error.message` | string | 错误码和原因。成功时 `error` 可为空 |

## 8. 任务回调

如需主动接收通知，在创建请求顶层填写 `callback_url`。例如，在生成下列视频时开启尾帧返回并接收状态通知。

```json
{
  "model": "doubao-seedance-2.5",
  "content": [
    {"type": "text", "text": "一盏纸灯从湖面升起，镜头缓慢上摇，远处群山被暮色笼罩。"}
  ],
  "duration": 5,
  "ratio": "16:9",
  "resolution": "720p",
  "return_last_frame": true,
  "callback_url": "https://app.example.com/hooks/seedance"
}
```

接收端会收到 JSON 格式的 HTTP POST，主体结构与查询响应一致。下面展示一次成功通知。

```json
{
  "id": "task_89abcdefghijklmnopqrstuvwxyz0123",
  "model": "doubao-seedance-2.5",
  "status": "succeeded",
  "content": {
    "video_url": "https://media.example.com/outputs/lantern.mp4?signature=EXAMPLE",
    "last_frame_url": "https://media.example.com/outputs/lantern.jpg?signature=EXAMPLE"
  },
  "duration": 5,
  "resolution": "720p",
  "ratio": "16:9",
  "created_at": 1796227400,
  "updated_at": 1796227500,
  "usage": {"completion_tokens": 108000, "total_tokens": 108000}
}
```

- 使用公网可达的 HTTP 或 HTTPS 地址，建议使用 HTTPS。地址中应省略用户名、密码和 `#` 片段，接收端直接响应，避免重定向。
- 收到通知后，先保存事件或投递到自己的队列，在 **5 秒内返回 HTTP 2xx**。视频下载和后续处理可异步执行。
- 超时或返回非 2xx 时会重试。按 `id` 和 `status` 去重，避免重复转存。已处理终态后，忽略晚到的排队或运行中通知。
- 状态变化较快时，可能直接收到终态通知。收到未知任务 ID、状态有冲突或长时间未收到通知时，可用自己的 API Key 调用查询接口核实。

## 9. 用量与常见问题

按 Token 计费时，提交阶段根据请求参数估算用量并预扣。自动或未指定时长时，2.0 系列按最长 15 秒、2.6、2.6 Flash 和 2.5 系列按最长 30 秒估算。成功后按实际输出档位和有效用量结算，优先读取 `usage.completion_tokens`，缺少有效值时读取 `usage.total_tokens`。任务生成失败时退回预扣。

参考视频输入、分辨率及模型会影响计价。核对费用时请使用任务 ID 对照控制台账单。`usage` 中的数值以 Token 为单位。

| 现象 | 排查与处理 |
| --- | --- |
| 创建返回 HTTP 400 | 检查 `model`、`content` 数组、素材角色、画幅、时长及分辨率。整数和布尔值请使用 JSON 原生类型 |
| HTTP 401 或 403 | 核对 API Key、Bearer 请求头及模型访问权限 |
| 查询返回 HTTP 404 | 检查完整任务 ID、所属账户和工作区，确认使用创建响应里的 `id` |
| HTTP 429 | 降低并发和请求频率，延长轮询间隔 |
| 创建超时或返回 5xx | 先核对控制台任务记录，防止重复创建。若已获得任务 ID，继续查询原任务 |
| `InvalidParameter.TaskTypeConstraint` | 按第 4.3 节核对实际任务类型，重点检查 2.6 标准版和 2.5 系列的画幅和编辑时长。Flash 的对应约束待官方说明 |
| `InvalidParameter.TaskTypeMismatch` | 让提示词意图与指定类型一致。例如，编辑原片用 `edit`，借鉴运镜生成新片用 `reference` |
| `AuditSubmitIllegal` | 输入内容未通过审核。检查提示词和参考素材，调整后重新创建任务 |
| `error.message` 提示输出视频可能涉及版权限制 | 检查生成要求和参考素材的使用授权，调整后重新创建任务。请保留任务 ID 和错误信息中的 Request ID 以便核查 |
| 素材读取失败 | 检查链接是否过期、能否直接下载，核对素材格式、数量、时长和尺寸 |
| 成片已下载但播放器无法播放 | 2.5 的 1080p、4K 及 2.0 的 4K 视频可能使用 10-bit HEVC 编码。可用支持该编码的播放器打开，或转码后分发 |

如需协助，请提供任务 ID、模型 ID、提交时间、HTTP 状态码和错误信息。发送日志前请遮盖 API Key 和链接中的签名参数。
