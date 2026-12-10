# Vidu 视频模型 API 参数说明

本文面向 OmniRouters API 使用方，说明当前开放的八个 Vidu 视频模型如何通过统一的 OpenAI Video 接口调用。本文中的参数、请求与响应均以 OmniRouters 网关当前实现为准。

## 接口概览

所有模型使用相同的异步任务流程：

1. 使用 OmniRouters API Key 调用创建接口。
2. 保存响应中的任务 ID。
3. 使用任务 ID 轮询状态，直到任务完成或失败。
4. 任务成功后使用网关代理地址获取 MP4 成片。

创建接口：

    POST /v1/videos

查询接口：

    GET /v1/videos/{video_id}

获取成片：

    GET /v1/videos/{video_id}/content

请求使用 JSON：

    Authorization: Bearer YOUR_OMNIROUTERS_API_KEY
    Content-Type: application/json

请求体中的 model 填写下表中的 OmniRouters 模型 ID。本文示例中的参考图片、音频、参考视频和回调地址均使用网关及生成服务能够访问的 HTTP(S) URL。其他素材传输形式不在本文说明范围内。

| 模型名称 | model |
| --- | --- |
| AI MV 1.0 | agent-mv-1.0 |
| AI MV 2.0 | agent-mv-2.0 |
| 解说剧 | agent-explain-comic-1.0 |
| 短剧 | agent-short-play-1.0 |
| 视频复刻 | agent-video-replicate-1.0 |
| 通用成片 | agent-general-film-1.0 |
| 电商成片 | agent-ecommerce-ad-1.0 |
| 剧集广告 | agent-drama-ad-1.0 |

## 通用创建、轮询和下载

### 创建任务

以下是创建任务的通用调用形式。将 JSON 请求体替换为对应模型章节中的示例。

    curl https://YOUR_GATEWAY_HOST/v1/videos \
      -H "Authorization: Bearer YOUR_OMNIROUTERS_API_KEY" \
      -H "Content-Type: application/json" \
      -d '{
        "model": "agent-mv-1.0",
        "audio_url": "https://media.example.com/song.mp3",
        "images": ["https://media.example.com/reference.jpg"]
      }'

创建成功后返回视频任务对象。初始状态通常为 queued，也可能短暂显示 unknown。

    {
      "id": "video_task_01",
      "object": "video",
      "model": "agent-mv-1.0",
      "status": "queued",
      "progress": 0,
      "created_at": 1796918400
    }

id 是本接口返回的任务 ID，后续查询时使用该值。创建成功表示任务已被网关接受，不代表视频已经生成。

### 查询任务

    curl https://YOUR_GATEWAY_HOST/v1/videos/video_task_01 \
      -H "Authorization: Bearer YOUR_OMNIROUTERS_API_KEY"

处理中响应示例：

    {
      "id": "video_task_01",
      "object": "video",
      "model": "agent-mv-1.0",
      "status": "in_progress",
      "progress": 35,
      "created_at": 1796918400
    }

status 的取值如下：

| status | 含义 |
| --- | --- |
| unknown | 网关暂时无法将当前任务状态映射为已知状态。可继续查询。 |
| queued | 任务已排队，等待处理。 |
| in_progress | 任务正在生成。 |
| completed | 视频已生成。 |
| failed | 任务失败。 |

progress 为 0–100 的整数百分比。排队期间进度可能保持不变。completed_at 字段的当前实际语义见下方响应字段说明。

### 成功响应与下载

任务完成后，响应包含 metadata.proxy_url。建议使用这个网关代理地址下载成片。

    {
      "id": "video_task_01",
      "object": "video",
      "model": "agent-mv-1.0",
      "status": "completed",
      "progress": 100,
      "created_at": 1796918400,
      "completed_at": 1796918520,
      "metadata": {
        "url": "https://temporary-media.example.com/result.mp4",
        "proxy_url": "https://YOUR_GATEWAY_HOST/v1/videos/video_task_01/content"
      }
    }

    curl "https://YOUR_GATEWAY_HOST/v1/videos/video_task_01/content" \
      -H "Authorization: Bearer YOUR_OMNIROUTERS_API_KEY" \
      --output result.mp4

metadata.url 是生成服务提供的原始媒体地址，可能带有时效限制。metadata.proxy_url 是网关代理下载地址。集成方应优先使用 proxy_url。任务未成功时不会提供可用成片地址。

### 失败响应

    {
      "id": "video_task_01",
      "object": "video",
      "model": "agent-mv-1.0",
      "status": "failed",
      "progress": 30,
      "created_at": 1796918400,
      "completed_at": 1796918460,
      "error": {
        "code": "video_generation_failed",
        "message": "Video generation failed. Please retry or contact support with the task ID."
      }
    }

失败响应中的 error.code 和 error.message 是网关提供的公开错误信息。常见错误码包括 invalid_request、content_policy_violation、invalid_media_billing 和 video_generation_failed。具体错误以实际响应为准。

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

请求示例：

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

请求示例，演绎模式：

    {
      "model": "agent-mv-2.0",
      "audio_url": "https://media.example.com/song.mp3",
      "resolution": "1080p",
      "mode": "perform",
      "images": ["https://media.example.com/performer.jpg"]
    }

请求示例，演唱并演绎模式：

    {
      "model": "agent-mv-2.0",
      "audio_url": "https://media.example.com/song.mp3",
      "resolution": "720p",
      "mode": "sing_perform",
      "lip_ref_urls": ["https://media.example.com/face.jpg"]
    }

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

请求示例：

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

请求示例：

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

请求示例：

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

请求示例：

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

请求示例：

    {
      "model": "agent-ecommerce-ad-1.0",
      "images": ["https://media.example.com/product-front.jpg"],
      "prompt": "展示保温杯外观、杯盖细节和倒水效果，突出便携与保温。",
      "duration": 15,
      "aspect_ratio": "9:16",
      "language": "zh",
      "creative": false
    }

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

请求示例：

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
- 任务查询响应不会返回供应商侧计费明细。任务成功后可通过 metadata.proxy_url 下载成片。

## 实测记录

2026-12-11 在本地网关使用该接口完成了八个模型的真实任务验证。任务状态均到达 completed。七个模型的代理地址检查返回 200 video/mp4。短剧任务查询成功，但延迟检查其代理地址时收到 403，未能确认该次视频内容可通过代理下载。该记录用于说明实测范围，不代表所有请求的结果保证。
