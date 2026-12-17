# Vidu 视频生成 API · Q4 Preview 与八款 Agent

通过 OmniRouters 的 `POST /v1/videos` 创建异步任务，保存返回的 `id`，轮询 `status`。当状态为 `completed` 时下载 MP4 成片。

## 接口与鉴权

登录 OmniRouters，进入 **控制台 → API 信息**，选择节点并复制完整 URL。已开通专属节点的客户，请使用分配给您的专属节点 URL。在 Apifox 中将其设为当前环境的**前置 URL**，去掉末尾的 `/`。下表路径已包含 `/v1`。

| 操作 | 方法 | 路径 |
| --- | --- | --- |
| 创建视频 | POST | `/v1/videos` |
| 查询进度 | GET | `/v1/videos/{id}` |
| 下载成片 | GET | `/v1/videos/{id}/content` |

三种请求均携带 `Authorization: Bearer <API_KEY>`。使用 OmniRouters API Key 替换占位符。创建时还需设置 `Content-Type: application/json`，查询和下载时请求体留空。

## 选择模型

| 任务 | `model` | 主要输入 |
| --- | --- | --- |
| Q4 Preview | `viduq4-preview` | 文字、首帧、首尾帧，或多张参考图与可选音频 |
| AI MV 1.0 | `agent-mv-1.0` | 歌曲和参考图 |
| AI MV 2.0 | `agent-mv-2.0` | 歌曲，按模式提供参考图或人脸图 |
| 解说剧 | `agent-explain-comic-1.0` | 剧本及角色、场景素材 |
| 短剧 | `agent-short-play-1.0` | 剧本、素材和可选目标时长 |
| 视频复刻 | `agent-video-replicate-1.0` | 源视频，可附提示词和参考图 |
| 通用成片 | `agent-general-film-1.0` | 参考图和目标时长 |
| 电商成片 | `agent-ecommerce-ad-1.0` | 商品图片，可设置旁白语言和创意片段 |
| 剧集广告 | `agent-drama-ad-1.0` | 剧情、时长，可附图片和参考视频 |

## 快速开始 · 生成一段 3 秒视频

以下示例使用 Bash 和 cURL。在同一终端中设置环境变量 `OMNIROUTERS_API_KEY`，将 `<节点 URL>` 替换为完整节点地址（含 `https://`）。示例任务 ID、时间戳、媒体链接均为示意值。

### 创建任务

```bash
BASE_URL='<节点 URL>'
VIDEOS_URL="${BASE_URL%/}/v1/videos"
curl -sS "$VIDEOS_URL" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY" \
  -H 'Content-Type: application/json' \
  --data-binary @- <<'JSON'
{
  "model": "viduq4-preview",
  "prompt": "清晨，镜头缓慢推近，一颗露珠从竹叶尖落入水面，泛起一圈涟漪。",
  "duration": 3,
  "resolution": "540p",
  "aspect_ratio": "16:9",
  "audio": false
}
JSON
```

创建成功后，保存完整的 `id`。每次发送创建请求都会提交新任务。若创建请求超时，请先在控制台核对任务记录。

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "object": "video",
  "model": "viduq4-preview",
  "status": "queued",
  "progress": 0,
  "created_at": 1796918400
}
```

### 查询任务

把 `TASK_ID` 换成创建时返回的 `id`，建议每隔 10–15 秒查询一次。初次查询若返回 `unknown`，可稍后再查。

```bash
TASK_ID='task_0123456789abcdefghijklmnopqrstuv'
curl -sS "$VIDEOS_URL/$TASK_ID" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY"
```

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "object": "video",
  "model": "viduq4-preview",
  "status": "in_progress",
  "progress": 35,
  "created_at": 1796918400
}
```

| `status` | 含义 | 客户端处理 |
| --- | --- | --- |
| `unknown` | 状态暂时未确认 | 稍后再查，持续出现时核对任务日志 |
| `queued` | 排队中 | 继续查询 |
| `in_progress` | 生成中 | 继续查询 |
| `completed` | 已完成 | 停止查询并下载 |
| `failed` | 已失败 | 停止查询，查看 `error` |

请根据 `status` 判断是否完成。进度可能长时间停留在同一数值，处理中也可能返回 `completed_at`。

### 成功响应与下载

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "object": "video",
  "model": "viduq4-preview",
  "status": "completed",
  "progress": 100,
  "created_at": 1796918400,
  "completed_at": 1796918520,
  "metadata": {
    "url": "https://media.example.com/result.mp4?signature=EXAMPLE",
    "proxy_url": "https://node.example.com/v1/videos/task_0123456789abcdefghijklmnopqrstuv/content"
  }
}
```

可使用返回的完整 `metadata.proxy_url`，也可像下面这样在原节点按任务 ID 下载。`metadata.url` 为临时媒体直链，直接使用时保留签名参数，鉴权头仅发送给 OmniRouters 节点。任务完成后请及时保存文件，尤其是通用成片和短剧。

```bash
curl -fLsS "$VIDEOS_URL/$TASK_ID/content" \
  -H "Authorization: Bearer $OMNIROUTERS_API_KEY" \
  -o result.mp4
```

### 失败响应

```json
{
  "id": "task_0123456789abcdefghijklmnopqrstuv",
  "object": "video",
  "model": "viduq4-preview",
  "status": "failed",
  "progress": 30,
  "created_at": 1796918400,
  "completed_at": 1796918460,
  "error": {
    "code": "video_generation_failed",
    "message": "Video generation failed. Please retry or contact support with the task ID."
  }
}
```

记录 `error.code` 和 `error.message`。常见错误码包括 `invalid_request`、`content_policy_violation`、`invalid_media_billing` 和 `video_generation_failed`。如需协助，请提供任务 ID 和请求时间，并遮盖密钥与签名链接。

## Q4 Preview

模型 ID 为 `viduq4-preview`。支持生成带对白和音效的视频，也可以输出静音画面。所有模式均提交到 `POST /v1/videos`。以下示例可直接粘贴到 Apifox 的 Body → JSON，请将素材地址替换成真实直链。

模型广场展示各分辨率的预估秒价。提交任务时，系统根据请求时长和分辨率预扣费用。生成成功后按实际用量和提交时的价格结算，多退少补。生成失败会退回预扣费用。如果暂时无法确认实际用量，系统会保留预扣金额等待核账。最终金额请在控制台账单中查看。

### 选择生成方式

| `action` | `images` | `prompt` | 生成方式 |
| --- | --- | --- | --- |
| `text_to_video` | 省略 | 必填 | 根据文字生成，示例见快速开始 |
| `image_to_video` | 1 张 | 可选 | 使用图片作为第一帧，提示词控制画面运动 |
| `first_tail_to_video` | 2 张，依次为首帧、尾帧 | 必填 | 在两张指定画面间生成过渡 |
| `reference_to_video` | 1–15 张 | 必填 | 参考主体、场景和风格，另可提供 0–3 段音频 |

省略 `action` 时，网关按 0、1、2、3–15 张图片依次选择上表四种模式。传入非空 `sounds` 时自动使用参考模式。**只有一两张参考图时，请显式填写 `"action": "reference_to_video"`**，避免将参考图当作首帧或尾帧。

### 参数表

| 字段 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `model` | string | 必填 | `viduq4-preview` |
| `action` | string | 自动判断 | 按上表选择生成方式 |
| `prompt` | string | 按模式 | 最多 20,000 个字符。可写主体、动作、镜头、对白和环境声音 |
| `images` | string[] | 按模式 | 按顺序提交图片，类型和数量见上表 |
| `sounds` | string[] | 省略 | 仅参考模式，按顺序传入最多 3 段 MP3，每段 3–12 秒 |
| `duration` | integer | 5 | 3–16 秒，填整数。兼容 `seconds`，同时传入时数值须相同 |
| `resolution` | string | `720p` | `540p`、`720p`、`1080p`、`2K`、`4K`，注意大小写 |
| `aspect_ratio` | string | `16:9` | 文生和参考模式支持 `1:1`、`9:16`、`16:9`、`3:4`、`4:3`。单图和首尾帧模式请省略，画幅由图片决定 |
| `audio` | boolean | `true` | `true` 同步生成声音，`false` 静音 |
| `is_rec` | boolean | `true` | 仅单图模式，控制是否扩写提示词 |
| `seed` | integer | 0 | 省略或传 0 使用随机种子 |
| `watermark` | boolean | 可选 | 需要明确控制水印时显式填写 `true` 或 `false` |
| `wm_position` | integer | 3 | 水印位置，1 左上、2 右上、3 右下、4 左下 |
| `wm_url` | string | 可选 | 自定义水印图片 HTTP(S) 地址 |
| `payload` | string | 可选 | 自定义业务标记，最多 1,048,576 个字符 |
| `meta_data` | string | 可选 | JSON 编码的元数据字符串，例如 `"{\"Label\":\"demo\"}"` |
| `callback_url` | string | 可选 | 接收状态通知的公网 HTTP(S) 地址。以本次创建返回的 `id` 轮询确认结果 |

图片支持 PNG、JPEG、JPG、WebP，单个图片或音频文件最大 50 MB。推荐提供可匿名下载的 HTTPS 文件直链。小图片也可使用 `data:image/png;base64,<编码内容>`。整个请求体应小于 20 MiB，Base64 编码后体积会增加。

### 单张图片生成视频

```json
{
  "model": "viduq4-preview",
  "action": "image_to_video",
  "images": ["https://media.example.com/lantern.jpg"],
  "prompt": "让灯笼轻轻摇摆，远处的灯光慢慢亮起。保持镜头固定。",
  "duration": 5,
  "resolution": "720p",
  "audio": true,
  "is_rec": false,
  "watermark": false,
  "seed": 0
}
```

### 首尾帧过渡

```json
{
  "model": "viduq4-preview",
  "action": "first_tail_to_video",
  "images": ["https://media.example.com/dawn.jpg", "https://media.example.com/noon.jpg"],
  "prompt": "从清晨过渡到正午，云影从山坡缓慢移过，保持地平线稳定。",
  "duration": 6,
  "resolution": "1080p",
  "audio": false
}
```

### 多图与音频参考

```json
{
  "model": "viduq4-preview",
  "action": "reference_to_video",
  "images": ["https://media.example.com/studio.jpg", "https://media.example.com/guide.png"],
  "sounds": ["https://media.example.com/voice.mp3"],
  "prompt": "在参考图1的场景中，参考图2的讲解员使用参考音频1的音色说：“欢迎来到我们的陶艺工作室。”",
  "aspect_ratio": "9:16",
  "duration": 8,
  "resolution": "2K",
  "audio": true
}
```

### 用量与下载

提交时按请求时长和分辨率预估费用，成功后按实际用量结算，多退少补。失败时退还预扣，明细可在控制台账单中查看。Q4 成片直链通常有效 24 小时，请及时转存。

## AI MV 1.0

模型 ID 为 agent-mv-1.0。该模型根据音频和参考图片生成音乐视频。

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| model | string | 是 | — | 固定填写 agent-mv-1.0。 |
| audio_url | string | 是 | — | 音频文件的 HTTP(S) 地址。 |
| images | string[] | 是 | — | 1–7 张参考图片 URL。 |
| resolution | string | 否 | 720p | 输出分辨率，可选 540p、720p、1080p。 |
| quality | string | 否 | standard | 生成品质，可选 standard、high。 |
| lip_sync | boolean | 否 | false | 是否启用对口型。540p 不支持 true。 |

### 创建请求

```json
{
  "model": "agent-mv-1.0",
  "audio_url": "https://media.example.com/song.mp3",
  "images": [
    "https://media.example.com/performer.jpg",
    "https://media.example.com/stage.jpg"
  ],
  "resolution": "720p",
  "quality": "standard",
  "lip_sync": false
}
```

## AI MV 2.0

模型 ID 为 agent-mv-2.0。该模型根据音频和指定模式生成音乐视频。参考图片或人脸参考图需按模式提供。

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| model | string | 是 | — | 固定填写 agent-mv-2.0。 |
| audio_url | string | 是 | — | 音频文件的 HTTP(S) 地址。 |
| resolution | string | 否 | 720p | 输出分辨率，可选 720p、1080p。 |
| mode | string | 否 | perform | 生成模式，可选 perform、sing、sing_perform、dance。sing_perform 表示演唱与演绎结合。 |
| images | string[] | 按模式 | — | 最多 6 张参考图。perform 和 dance 模式至少提供 1 张。 |
| lip_ref_urls | string[] | 按模式 | — | sing 和 sing_perform 模式必填 1–2 张人脸参考图。perform 和 dance 模式不能提供此字段。 |

### 演绎模式

```json
{
  "model": "agent-mv-2.0",
  "audio_url": "https://media.example.com/song.mp3",
  "resolution": "1080p",
  "mode": "perform",
  "images": ["https://media.example.com/performer.jpg"]
}
```

### 演唱并演绎模式

```json
{
  "model": "agent-mv-2.0",
  "audio_url": "https://media.example.com/song.mp3",
  "resolution": "720p",
  "mode": "sing_perform",
  "lip_ref_urls": ["https://media.example.com/face.jpg"]
}
```

## 解说剧

模型 ID 为 agent-explain-comic-1.0。模型根据剧本、角色和场景素材生成带解说的剧情视频。

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| model | string | 是 | — | 固定填写 agent-explain-comic-1.0。 |
| script_name | string | 是 | — | 剧集名称，最多 20 个字符。 |
| script_content | string | 是 | — | 解说剧脚本，必填且不能全为空白，最多 20,000,000 个字符。 |
| assets | object[] | 否 | [] | 角色、场景或道具素材，最多 14 项。每项见下方素材对象说明。 |
| resolution | string | 否 | 720p | 可选 720p、1080p。 |
| aspect_ratio | string | 否 | 9:16 | 可选 16:9、9:16、4:3、3:4。 |
| style | string | 否 | 真人写实 | 画面风格描述，最多 30 个字符。 |
| quality | string | 否 | 随分辨率确定 | 720p 对应 standard，1080p 对应 high。只允许填写与分辨率匹配的值，也可省略。 |
| language | string | 否 | zh | 解说语言，可选 zh、en。 |
| tts_speed | number | 否 | 1.1 | 配音语速，范围 1–1.5。 |
| enable_lipsync | boolean | 否 | true | 是否启用口型同步。 |
| comic_bgm | string | 否 | — | 背景音乐选项。 |
| add_subtitle | boolean | 否 | false | 是否添加字幕。 |
| subtitle_type | string | 否 | — | 字幕样式。 |
| callback_url | string | 否 | — | 任务回调地址。 |

素材对象字段：

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| id | string | 是 | 素材标识。 |
| type | string | 是 | 素材类型，可选 character、scene、tool。 |
| name | string | 是 | 素材名称，最多 30 个字符。 |

### 创建请求

```json
{
  "model": "agent-explain-comic-1.0",
  "script_name": "星海来信",
  "script_content": "夜色降临，林间亮起一束微光。少女循着光芒走向森林深处。",
  "assets": [
    {"id": "character-1", "type": "character", "name": "少女"},
    {"id": "scene-1", "type": "scene", "name": "夜晚森林"}
  ],
  "resolution": "1080p",
  "aspect_ratio": "9:16",
  "style": "电影感写实",
  "quality": "high",
  "language": "zh",
  "tts_speed": 1.1,
  "enable_lipsync": true,
  "add_subtitle": true
}
```

## 短剧

模型 ID 为 agent-short-play-1.0。模型根据剧本和素材生成短剧视频，可指定场景布置方式和目标时长。

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| model | string | 是 | — | 固定填写 agent-short-play-1.0。 |
| script_name | string | 是 | — | 短剧名称，最多 20 个字符。 |
| script_content | string | 是 | — | 短剧脚本，必填且不能全为空白，最多 20,000,000 个字符。 |
| assets | object[] | 否 | [] | 角色、场景或道具素材，最多 14 项。每项结构见解说剧的素材对象说明。 |
| resolution | string | 否 | 720p | 可选 720p、1080p。 |
| aspect_ratio | string | 否 | 9:16 | 可选 16:9、9:16、4:3、3:4。 |
| style | string | 否 | 真人写实 | 画面风格描述，最多 30 个字符。 |
| quality | string | 否 | 随分辨率确定 | 720p 对应 standard，1080p 对应 high。只允许填写与分辨率匹配的值，也可省略。 |
| duration | integer | 否 | 0 | 0 表示自动规划；也可填写 2–30 的整数秒。 |
| placement | string | 否 | upload | 场景布置方式，可选 upload、panorama、step。 |
| upload_image_url | string | 否 | — | upload 布置模式使用的场景图片 HTTP(S) 地址。 |
| callback_url | string | 否 | — | 任务回调地址。 |

### 创建请求

```json
{
  "model": "agent-short-play-1.0",
  "script_name": "雨夜来客",
  "script_content": "第一幕：雨夜，敲门声突然响起。周然走到门边，透过猫眼看见一位浑身湿透的陌生人。",
  "assets": [
    {"id": "character-1", "type": "character", "name": "周然"},
    {"id": "scene-1", "type": "scene", "name": "公寓门厅"}
  ],
  "resolution": "720p",
  "aspect_ratio": "9:16",
  "style": "电影感写实",
  "quality": "standard",
  "duration": 0,
  "placement": "upload",
  "upload_image_url": "https://media.example.com/apartment-lobby.jpg"
}
```

## 视频复刻

模型 ID 为 agent-video-replicate-1.0。模型参考源视频的动作和镜头表达生成新视频，可附加参考图片和文字说明。

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| model | string | 是 | — | 固定填写 agent-video-replicate-1.0。 |
| video_url | string | 是 | — | 源视频 HTTP(S) 地址，生成服务必须能够访问。 |
| resolution | string | 否 | 1080p | 可选 540p、720p、1080p。 |
| quality | string | 否 | standard | 质量需符合分辨率对应选项，见下表。 |
| aspect_ratio | string | 否 | 16:9 | 可选 1:1、16:9、9:16、4:3、3:4。 |
| images | string 或 string[] | 否 | — | 1–7 张参考图片 URL。 |
| prompt | string | 否 | — | 补充生成要求，最多 2,000 个字符。 |
| remove_audio | boolean | 否 | false | 是否移除源视频音频。 |
| callback_url | string | 否 | — | 任务回调地址。 |

quality 允许值按分辨率区分：

| resolution | quality |
| --- | --- |
| 540p | fast、standard |
| 720p | fast、standard、plus、medium、high |
| 1080p | fast、standard、plus、high |

### 创建请求

```json
{
  "model": "agent-video-replicate-1.0",
  "video_url": "https://media.example.com/source-video.mp4",
  "resolution": "720p",
  "quality": "standard",
  "aspect_ratio": "9:16",
  "images": ["https://media.example.com/reference.jpg"],
  "prompt": "保留主体动作，参考原视频的镜头节奏。",
  "remove_audio": false
}
```

## 通用成片

模型 ID 为 agent-general-film-1.0。模型根据商品、人物或场景参考图生成连贯视频。

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| model | string | 是 | — | 固定填写 agent-general-film-1.0。 |
| images | string 或 string[] | 是 | — | 1–7 张参考图片 HTTP(S) URL。 |
| duration | integer | 是 | — | 生成时长，10–180 秒的整数。 |
| aspect_ratio | string | 否 | 16:9 | 可选 1:1、16:9、9:16、4:3、3:4。 |
| prompt | string | 否 | — | 补充内容或镜头要求，最多 3,000 个字符。 |
| payload | string | 否 | — | 传递给模型的附加参数字符串，最多 1,048,576 个字符。 |
| callback_url | string | 否 | — | 任务回调地址。 |

### 创建请求

```json
{
  "model": "agent-general-film-1.0",
  "images": [
    "https://media.example.com/scene-1.jpg",
    "https://media.example.com/scene-2.jpg"
  ],
  "duration": 10,
  "aspect_ratio": "16:9",
  "prompt": "制作一段连贯的城市旅行短片。"
}
```

## 电商成片

模型 ID 为 agent-ecommerce-ad-1.0。模型根据商品参考图生成商品广告视频，输出分辨率固定为 1080p。

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| model | string | 是 | — | 固定填写 agent-ecommerce-ad-1.0。 |
| images | string 或 string[] | 是 | — | 1–7 张商品参考图 HTTP(S) URL。 |
| prompt | string | 否 | — | 商品卖点、镜头或展示顺序描述，最多 2,000 个字符。 |
| duration | integer | 否 | 15 | 生成时长，8–60 秒整数。 |
| seconds | integer | 否 | — | duration 的别名。两者同时提供时必须相同。 |
| aspect_ratio | string | 否 | 16:9 | 可选 16:9、9:16、1:1。 |
| language | string | 否 | zh | 旁白语言，可选 zh、en。 |
| creative | boolean | 否 | false | 是否加入创意片段。 |
| resolution | string | 否 | 1080p | 输出固定为 1080p。显式提供时只接受 1080p。 |
| callback_url | string | 否 | — | 任务回调地址。 |

### 创建请求

```json
{
  "model": "agent-ecommerce-ad-1.0",
  "images": ["https://media.example.com/product-front.jpg"],
  "prompt": "展示保温杯外观、杯盖细节和倒水效果，突出便携与保温。",
  "duration": 15,
  "aspect_ratio": "9:16",
  "language": "zh",
  "creative": false
}
```

## 剧集广告

模型 ID 为 agent-drama-ad-1.0。模型根据剧情描述生成广告视频，可参考图片和视频并设置画面比例、水印和背景音乐。

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| model | string | 是 | — | 固定填写 agent-drama-ad-1.0。 |
| prompt | string | 是 | — | 非空剧情、镜头或台词描述，最多 2,000 个字符。 |
| duration | integer | 是 | — | 可填 4–15 的整数，或 20、25、30 秒。seconds 可作为别名。 |
| seconds | integer | 否 | — | duration 的别名。两者同时提供时必须相同。 |
| resolution | string | 否 | 720p | 可选 720p、1080p。 |
| mode | string | 否 | standard | 可选 standard、fast。1080p 仅支持 standard，fast 仅支持 720p。 |
| template | string | 否 | 根据 mode 自动设置 | standard 对应 new_drama_ads，fast 对应 short_drama_ads_fast。显式填写时须与 mode 匹配。 |
| images | string 或 string[] | 否 | — | 参考图片 HTTP(S) URL。提供数组时至少包含一项。 |
| video_urls | string[] | 否 | — | 最多提供 1 个参考视频 URL。必须使用数组。 |
| aspect_ratio | string | 否 | 16:9 | 可填 auto 或正整数宽高比，例如 9:16、1:1、4:3。 |
| bgm | boolean | 否 | 上游默认值 | 是否添加背景音乐。 |
| watermark | boolean | 否 | 上游默认值 | 是否添加水印。 |
| wm_position | integer | 否 | 上游默认值 | 水印位置：1 左上、2 右上、3 右下、4 左下。 |
| wm_url | string | 否 | — | 自定义水印图片 HTTP(S) URL。 |
| callback_url | string | 否 | — | 任务回调地址。 |

### 创建请求

```json
{
  "model": "agent-drama-ad-1.0",
  "prompt": "客人走进咖啡馆点了一杯冰咖啡，店主制作饮品并将新品递给客人，最后展示杯身标识。",
  "duration": 15,
  "resolution": "720p",
  "mode": "fast",
  "aspect_ratio": "9:16",
  "images": ["https://media.example.com/cafe.jpg"],
  "video_urls": ["https://media.example.com/reference.mp4"],
  "bgm": true,
  "watermark": false
}
```

## 响应字段说明

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | string | 网关任务 ID。 |
| object | string | 对象类型，固定为 video。 |
| model | string | 本次调用的模型 ID。 |
| status | string | 任务状态，取值见通用轮询章节。 |
| progress | integer | 网关任务进度，0–100。 |
| created_at | integer | 创建时间，Unix 时间戳，单位秒。 |
| completed_at | integer | 网关任务更新时间，Unix 时间戳，单位秒。当前兼容响应将任务更新时间放入此字段，处理中响应也可能出现。 |
| metadata.url | string | 生成服务的原始结果地址，可能具有时效性。 |
| metadata.proxy_url | string | 网关提供的代理下载地址。 |
| error.code | string | 失败时的公开错误代码。 |
| error.message | string | 失败时的错误说明。 |

## 参数校验与兼容说明

- JSON 参数名区分大小写，请按本文示例传递。
- duration 和 seconds 同时用于同一模型时，二者的数值必须相同。
- 质量或模式与分辨率不匹配、图片数量超出限制、必填字段缺失时，网关会拒绝创建任务。
- 每次请求最多可携带 20 MiB 序列化后的模型参数。超出限制时请求会被拒绝。
- 脚本及素材内容仍需符合生成服务的内容要求。通过网关参数校验不代表素材一定能被生成服务读取或接受。
- 解说剧和短剧的 assets 可以省略，网关会按空数组处理。为避免上游因没有素材而拒绝请求，建议至少提供一个角色或场景素材。短剧空素材曾在实测中被上游拒绝。
- 任务成功后可通过 `metadata.proxy_url` 下载成片。计费明细请查看控制台账单。

## 八款 Agent 的历史实测记录

2026-12-11 在本地网关使用该接口完成了八款 Agent 模型的真实任务验证。任务状态均到达 completed。七个模型的代理地址检查返回 200 video/mp4。短剧任务查询成功，但延迟检查其代理地址时收到 403，未能确认该次视频内容可通过代理下载。该记录用于说明实测范围，不代表所有请求的结果保证。
