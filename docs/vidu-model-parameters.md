# Vidu 模型参数说明

本文整理 OmniRouters 当前 Vidu 插件公开的 AI MV、解说剧、短剧、视频复刻、通用成片、电商成片和剧集广告模型参数。字段校验和默认值以仓库中的插件实现为准，Vidu 资源字段的完整约束以对应官方文档为准。

## 调用方式

请求使用用户在 OmniRouters 创建的 API Key。Vidu 上游 API Key 配置在管理员的 Vidu 渠道中，由网关代为调用，不要把上游 Key 放进用户请求。

目前这些模型可通过以下创建接口调用：

- `POST /v1/video/generations`：JSON 请求体可以直接放模型参数。也支持插件实现的 multipart 输入。
- `POST /v1/responses`：使用 Responses API 请求体。MV 的文本和图片输入可放在 `input` 中，计费与任务参数仍放在顶层。

两个入口的参数示例：

```http
Authorization: Bearer YOUR_OMNIROUTERS_API_KEY
Content-Type: application/json
```

异步查询：

- `/v1/video/generations` 返回任务 ID 后，使用 `GET /v1/video/generations/{task_id}` 查询。
- `/v1/responses` 返回 Response ID 后，使用 `GET /v1/responses/{response_id}` 查询。
- 任务完成后，视频由网关的结果地址代理交付。具体地址见返回对象中的结果字段。

视频复刻、通用成片都通过 Vidu 插件创建异步任务。源媒体只传 Vidu 可访问的 HTTP(S) URL。网关不会接收或转存这两个模型的 Base64 视频素材。

## 电商成片

`agent-ecommerce-ad-1.0` 将商品图生成一条 1080p 广告视频。向 `POST /v1/videos` 提交 JSON，各参数放在请求体顶层。最小请求只需 `model` 和 `images`。下面的示例生成一条带中文旁白的 15 秒竖屏广告。使用时将示例素材地址换成 Vidu 可访问的实际地址。

```json
{
  "model": "agent-ecommerce-ad-1.0",
  "images": ["https://cdn.example.com/product-front.jpg"],
  "prompt": "先展示保温杯的外观，再给出杯盖和倒水的特写。",
  "duration": 15,
  "aspect_ratio": "9:16",
  "language": "zh",
  "creative": false
}
```

| 字段 | JSON 类型 | 必填 | 用途、取值与默认值 |
| --- | --- | --- | --- |
| `model` | 字符串 | 是 | 固定为 `agent-ecommerce-ad-1.0`。 |
| `images` | 字符串或字符串数组 | 是 | 1–7 张商品参考图，每张使用 HTTP(S) URL。只有一张时也可直接传 URL 字符串。 |
| `prompt` | 字符串 | 否 | 描述商品卖点、展示顺序或镜头要求，最多 2000 个 Unicode 字符。 |
| `duration` | 整数 | 否 | 目标时长，8–60 秒，默认 15。用于估算预扣。 |
| `seconds` | 整数 | 否 | `duration` 的别名，两个字段同时填写时数值必须相同。 |
| `aspect_ratio` | 字符串 | 否 | 画幅，可选 `16:9`、`9:16`、`1:1`，默认 `16:9`。 |
| `language` | 字符串 | 否 | 台词或旁白语言，`zh` 中文，`en` 英文，默认 `zh`。 |
| `creative` | 布尔值 | 否 | `true` 加入创意片段，`false` 使用真实商品展示风格。默认 `false`。 |
| `resolution` | 字符串 | 否 | 固定 1080p，可省略。显式填写时只接受 `1080p`，网关据此定价，上游创建请求省略该字段。 |
| `callback_url` | 字符串 | 否 | 接收 Vidu 任务状态通知的 HTTP(S) 地址。省略时可主动查询进度。 |

## 剧集广告

`agent-drama-ad-1.0` 根据剧情提示词生成广告。最小请求包含 `model`、`prompt` 和 `duration`。下面使用 720p 快速模式，参考一个视频的镜头节奏，加入背景音乐并关闭水印。

```json
{
  "model": "agent-drama-ad-1.0",
  "prompt": "客人带着空杯走进咖啡馆。店主倒入冰咖啡，镜头拉近杯身上的新品标识。",
  "duration": 15,
  "resolution": "720p",
  "mode": "fast",
  "aspect_ratio": "9:16",
  "video_urls": ["https://cdn.example.com/reference.mp4"],
  "bgm": true,
  "watermark": false
}
```

| 字段 | JSON 类型 | 必填 | 用途、取值与默认值 |
| --- | --- | --- | --- |
| `model` | 字符串 | 是 | 固定为 `agent-drama-ad-1.0`。 |
| `prompt` | 字符串 | 是 | 剧情、镜头或台词，须包含非空白文字，最多 2000 个 Unicode 字符。 |
| `duration` | 整数 | 是，可用 `seconds` 代替 | 目标时长，可选 4–15 之间的整数，或 20、25、30 秒。无默认值。 |
| `seconds` | 整数 | 否 | `duration` 的别名，两个字段同时填写时数值必须相同。 |
| `resolution` | 字符串 | 否 | `720p`（默认）或 `1080p`。1080p 仅支持标准模式。 |
| `mode` | 字符串 | 否 | `standard` 标准（默认），`fast` 快速。快速模式仅支持 720p。 |
| `template` | 字符串 | 否 | 网关按 `mode` 自动填写。显式填写时须与模式一致：标准为 `new_drama_ads`，快速为 `short_drama_ads_fast`。 |
| `images` | 字符串或字符串数组 | 否 | 商品或角色参考图的 HTTP(S) URL。提供数组时至少一张。 |
| `video_urls` | 字符串数组 | 否 | 参考视频的 HTTP(S) URL。提供时数组恰好一项，单个视频也要用数组包裹。 |
| `aspect_ratio` | 字符串 | 否 | 默认 `16:9`。可传 `auto` 或正整数宽高比，如 `9:16`、`1:1`、`4:3`。 |
| `bgm` | 布尔值 | 否 | 是否加入背景音乐，上游默认 `false`。 |
| `watermark` | 布尔值 | 否 | 是否添加水印，上游默认 `true`。传 `false` 关闭。 |
| `wm_position` | 整数 | 否 | 水印位置：1 左上，2 右上，3 右下（上游默认），4 左下。 |
| `wm_url` | 字符串 | 否 | 自定义水印图片的 HTTP(S) URL。启用水印且省略此字段时使用上游默认水印。 |
| `callback_url` | 字符串 | 否 | 接收 Vidu 任务状态通知的 HTTP(S) 地址。 |

### 提交、查询与取片

两个模型共用下列流程。将以上任一 JSON 请求体保存为 `ad.json`，将 `BASE_URL` 设为网关地址，`API_KEY` 设为用户的 OmniRouters API Key。

```bash
curl -X POST "$BASE_URL/v1/videos" \
  -H "Authorization: Bearer $API_KEY" \
  -H "Content-Type: application/json" \
  --data-binary @ad.json
```

把创建响应里的 `id` 作为 `TASK_ID`。用同一把 Key 查询，读取 `status` 和 `progress`。当 `status` 为 `completed` 时，从 `metadata.url` 取得成片地址。若为 `failed`，结束轮询。

```bash
curl "$BASE_URL/v1/videos/$TASK_ID" -H "Authorization: Bearer $API_KEY"
```

使用 Responses API 时，向 `POST /v1/responses` 提交相同的模型参数，并加入 `"background": true`，再用 `GET /v1/responses/{response_id}` 查询。完成后，视频地址位于 `output` 消息的 `output_text` 内容中，以 `<video src="…">` 的形式返回。

## 官方定价

### 电商成片与剧集广告

| 模型 | 分辨率和模式 | 积分/秒 | 默认每积分售价 0.05 时的参考视频价 |
| --- | --- | ---: | ---: |
| 电商成片 | 1080p | 40 | ¥2.00/秒 |
| 剧集广告 | 720p · 标准 | 34 | ¥1.70/秒 |
| 剧集广告 | 720p · 快速 | 21 | ¥1.05/秒 |
| 剧集广告 | 1080p · 标准 | 85 | ¥4.25/秒 |

当前后台按统一的计费积分单价配置任务模型，默认表达式为 `credits × 0.05`。管理员可在每个模型的任务用量定价表中直接修改每积分售价，不需要编写表达式或录入多个秒价。提交时按请求参数推算积分并预扣，任务成功后按最终查询的实际 `credits` 结算，任务失败退回预扣。缺少有效最终用量时保留预扣并标记待核账，明确返回 0 积分时按零结算。模型广场和详情页按各模型计费示例换算为每秒价格展示，不显示上游品牌或积分。已保存的每秒价格继续生效。部署新版后，进入「模型定价 → 任务插件定价」，选择模型和 Vidu 插件，点击「切换为积分定价」，填写「每积分售价」并保存。已提交的任务使用原定价快照。15 秒电商成片按 600 积分预扣 ¥30；最终回报 400 积分时结算 ¥20，退回 ¥10（每积分 ¥0.05、倍率 1）。

剧集广告创建接口使用 Bearer，查询生成物使用同一渠道 Key 的 Token 前缀。电商成片两个操作均使用 Token。来源为 [Vidu 电商成片](https://platform.vidu.cn/docs/api-reference/solutions/advertising/one-click-ad-film) 和 [Vidu 剧集广告](https://platform.vidu.cn/docs/api-reference/solutions/advertising/drama-ads)。

### 解说剧与短剧

Vidu 官方价格页截图列出了标准和高品质的积分/秒费率。按用户确认的分辨率映射，720p 对应标准，1080p 对应高品质。人民币成本按 1 credit = ¥0.03125 换算：

| 模型 | 720p（标准） | 1080p（高品质） |
|---|---:|---:|
| 解说剧成片 | 20 credits / 秒（约 ¥0.63） | 25 credits / 秒（约 ¥0.78） |
| 短剧成片 | 28 credits / 秒（约 ¥0.88） | 58 credits / 秒（约 ¥1.81） |

价格页还列出额外编辑项目。解说剧的编辑分镜为 ¥0.31，重新合成成片为 ¥0.03 / 次。短剧的编辑分镜为 ¥0.63，重新合成成片为 ¥0.03 / 次。编辑旁白和背景音乐显示为不收费。当前 OmniRouters 插件只实现一次性成片任务，没有接入这些单独的编辑操作，因此这些额外项目不会由当前网关模型触发。

后台现按统一的每积分售价对这八个成片模型结算。表中的上游积分/秒只用于解释默认配置下模型广场为何显示不同的每秒参考价格，客户实际扣费始终使用最终回报的积分数。

提交时尚无最终积分，预扣按请求时长或剧本字符估算用量，并使用请求档位对应的积分率。短剧请求指定 `duration` 时按请求值预扣，`duration: 0` 和解说剧按约 400 个剧本字符/分钟估算，最高预扣估算为 3600 秒。完成后用实际积分乘任务创建时保存的每积分售价结算，多退少补。缺少有效积分时保留预扣金额供后续对账。

## AI MV 1.0

模型名为 `agent-mv-1.0`。请求会转为 Vidu 的 one-click MV 接口。

| 字段 | 必填 | 取值或限制 | 说明 |
|---|---:|---|---|
| `model` | 是 | `agent-mv-1.0` | OmniRouters 模型名。 |
| `audio_url` | 是 | 可由 Vidu 访问的音频 URL | MV 使用的歌曲或音频。 |
| `quality` | 否 | `standard`、`high`，默认 `standard` | 720p、1080p 的高品质生成消耗更多积分，详见下方 MV 结算说明。 |
| `images` | 是 | 1–7 个图片 URL | MV 参考图。 |
| `resolution` | 否 | `540p`、`720p`、`1080p`，默认 `720p` | 输出分辨率。 |
| `lip_sync` | 否 | 布尔值，默认 `false` | 是否启用对口型。`540p` 不支持启用。 |

示例：

```json
{
  "model": "agent-mv-1.0",
  "audio_url": "https://cdn.example.com/song.mp3",
  "images": [
    "https://cdn.example.com/reference-1.jpg",
    "https://cdn.example.com/reference-2.jpg"
  ],
  "resolution": "720p",
  "lip_sync": true
}
```

## AI MV 2.0

模型名为 `agent-mv-2.0`。`mode` 会由插件转换为 Vidu 上游字段 `premium_mv_mode`。

| 字段 | 必填 | 取值或限制 | 说明 |
|---|---:|---|---|
| `model` | 是 | `agent-mv-2.0` | OmniRouters 模型名。 |
| `audio_url` | 是 | 可由 Vidu 访问的音频 URL | MV 使用的歌曲或音频。 |
| `resolution` | 否 | `720p`、`1080p`，默认 `720p` | 输出分辨率。 |
| `mode` | 否 | `perform`、`sing`、`sing_perform`、`dance`，默认 `perform` | 生成模式。分别表示演绎、演唱、演唱加演绎、舞蹈。 |
| `images` | 按模式 | 最多 6 个图片 URL | 演绎和舞蹈模式至少需要一张参考图。 |
| `lip_ref_urls` | 按模式 | 1–2 个图片 URL | `sing` 和 `sing_perform` 模式必填。演绎和舞蹈模式不可提供。 |

示例，演绎模式：

```json
{
  "model": "agent-mv-2.0",
  "audio_url": "https://cdn.example.com/song.mp3",
  "resolution": "1080p",
  "mode": "perform",
  "images": ["https://cdn.example.com/performer.jpg"]
}
```

示例，演唱并对口型：

```json
{
  "model": "agent-mv-2.0",
  "audio_url": "https://cdn.example.com/song.mp3",
  "resolution": "720p",
  "mode": "sing_perform",
  "lip_ref_urls": ["https://cdn.example.com/face.jpg"]
}
```

### MV 积分定价与预扣

后台任务插件定价表对这些模型只显示一个积分单价输入框。输入 0.05 表示每个计费积分收取 0.05 个站点基础货币单位。分辨率、质量和模式保留为请求及用量信息，不需要重复填写上游积分倍率。

提交时以 60 秒音频和所选档位估算预扣积分，成功后从查询结果读取实际消耗的整数 `credits`。最终费用为 **实际积分 × 后台每积分单价 × 生效分组倍率**。模型广场的参考秒价按各个请求档位的积分/秒示例乘以后台积分单价计算。缺少有效积分时保留预扣，任务失败退回预扣。

| 模型和档位 | 基准积分/秒 | 60 秒预扣如何计算 |
|---|---:|---|
| MV 1.0，540p / 720p / 1080p | 6 / 8 / 10 | 标准品质按 60 个计价秒。高品质 720p / 1080p 的预估积分率分别为 24 / 29。540p 价格表只列一档。 |
| MV 1.0，对口型 | 对应基准加 4 | 仅 720p、1080p 可用，按所选品质的预估积分率加 4。上游最终实际扣除多少积分就按多少结算。 |
| MV 2.0，720p | 演绎 21，其他模式 24 | 按所选模式预扣 60 个计价秒。 |
| MV 2.0，1080p | 平台既有基准为演绎 25，其他模式 28 | 按所选模式预扣 60 个计价秒。2026-12-10 核对的公开价格页仅列出 720p；1080p 沿用本站原有定价基准。 |

例如每积分售价 ¥0.05、倍率为 1 时，MV 1.0 的 720p 高品质关闭对口型按 60 × 24 = 1,440 积分预扣 ¥72。完成回报 1,920 积分时，最终收取 ¥96，补扣 ¥24。

## 一键生成解说剧

模型名为 `agent-explain-comic-1.0`。剧本和通用参数放在 JSON 顶层；这些字段也可放入 `/v1/video/generations` 的 `metadata` 对象，顶层字段优先。

| 字段 | 必填 | 取值或限制 | 说明 |
|---|---:|---|---|
| `model` | 是 | `agent-explain-comic-1.0` | OmniRouters 模型名。 |
| `script_name` | 是 | 最多 20 个 Unicode 字符 | 剧集名称。 |
| `script_content` | 是 | 非空，最多 20,000,000 个 Unicode 字符 | 解说剧脚本。 |
| `assets` | 否 | 数组，最多 14 项 | 角色、场景或道具素材。不提供时网关按空数组处理。提供时每项需包含 `id`、`type`、`name`，`type` 为 `character`、`scene` 或 `tool`，`name` 最多 30 个字符。 |
| `resolution` | 否 | `720p` 或 `1080p`，默认 `720p` | 输出清晰度。 |
| `aspect_ratio` | 否 | `16:9`、`9:16`、`4:3`、`3:4`，默认 `9:16` | 画面比例。 |
| `style` | 否 | 最多 30 个字符，默认 `真人写实` | 画面风格。 |
| `quality` | 否 | 720p 时为 `standard`，1080p 时为 `high` | 生成质量与分辨率绑定。 |
| `language` | 否 | `zh` 或 `en`，默认 `zh` | 解说语言。 |
| `tts_speed` | 否 | 1–1.5，默认 `1.1` | 配音语速。 |
| `enable_lipsync` | 否 | 布尔值，默认 `true` | 是否启用口型同步。 |
| `comic_bgm` | 否 | 字符串 | 背景音乐选项 |
| `add_subtitle` | 否 | 布尔值，默认 `false` | 是否添加字幕。 |
| `subtitle_type` | 否 | 字符串 | 字幕样式 |
| `callback_url` | 否 | URL 字符串 | 支持的任务回调地址。 |

示例：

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
  "style": "真人写实",
  "quality": "standard",
  "language": "zh",
  "tts_speed": 1.1,
  "enable_lipsync": true,
  "add_subtitle": true
}
```

## 一键生成短剧

模型名为 `agent-short-play-1.0`。剧本、素材和通用参数与解说剧相同，另外支持时长和场景布置参数。

| 字段 | 必填 | 取值或限制 | 说明 |
|---|---:|---|---|
| `model` | 是 | `agent-short-play-1.0` | OmniRouters 模型名。 |
| `script_name` | 是 | 最多 20 个 Unicode 字符 | 短剧名称。 |
| `script_content` | 是 | 非空，最多 20,000,000 个 Unicode 字符 | 短剧脚本。 |
| `assets` | 否 | 数组，最多 14 项 | 不提供时网关按空数组处理。提供时每项至少包含 `id`、`type`、`name`。支持的类型和其他素材字段见解说剧表格及 Vidu 官方资源定义。 |
| `resolution` | 否 | `720p` 或 `1080p`，默认 `720p` | 输出清晰度。 |
| `aspect_ratio` | 否 | `16:9`、`9:16`、`4:3`、`3:4`，默认 `9:16` | 画面比例。 |
| `style` | 否 | 最多 30 个字符，默认 `真人写实` | 画面风格。 |
| `quality` | 否 | 720p 时为 `standard`，1080p 时为 `high` | 生成质量与分辨率绑定。 |
| `duration` | 否 | `0` 或整数 2–30，默认 `0` | 秒数。`0` 表示由 Vidu 自动规划。 |
| `placement` | 否 | `upload`、`panorama`、`step`，默认 `upload` | 场景布置模式。 |
| `upload_image_url` | 按布置模式 | URL 字符串 | 上传场景模式使用的参考图地址。 |
| `callback_url` | 否 | URL 字符串 | Vidu 支持的任务回调地址。 |

示例：

```json
{
  "model": "agent-short-play-1.0",
  "script_name": "雨夜来客",
  "script_content": "第一幕：雨夜，敲门声突然响起。周然走到门边，透过猫眼看见一位浑身湿透的陌生人。",
  "assets": [
    {"id": "character-1", "type": "character", "name": "周然"},
    {"id": "scene-1", "type": "scene", "name": "公寓门厅"}
  ],
  "resolution": "1080p",
  "aspect_ratio": "9:16",
  "style": "电影感写实",
  "quality": "high",
  "duration": 0,
  "placement": "upload",
  "upload_image_url": "https://cdn.example.com/apartment-lobby.jpg"
}
```

## 一键视频复刻

模型名为 `agent-video-replicate-1.0`，对应 Vidu 的 `POST /ent/v2/trending-replicate`。源视频通过普通 URL 交给 Vidu 获取，不支持 `data:` URL 或 Base64 内容。Vidu 查询任务后返回的实际积分用于最终结算。

| 字段 | 必填 | 取值或限制 | 说明 |
|---|---:|---|---|
| `model` | 是 | `agent-video-replicate-1.0` | OmniRouters 模型名。 |
| `video_url` | 是 | HTTP(S) URL | Vidu 可访问的待复刻视频地址。只传 URL，不传视频二进制或 Base64。 |
| `resolution` | 否 | `540p`、`720p`、`1080p`，默认 `1080p` | 输出分辨率。 |
| `quality` | 否 | 由分辨率限制，默认 `standard` | 540p 支持 `fast`、`standard`；720p 支持 `fast`、`standard`、`plus`、`medium`、`high`；1080p 支持 `fast`、`standard`、`plus`、`high`。 |
| `aspect_ratio` | 否 | `1:1`、`16:9`、`9:16`、`4:3`、`3:4`，默认 `16:9` | 输出画面比例。 |
| `images` | 否 | 1–7 个 HTTP(S) 图片 URL | 可传一个 URL 字符串或 URL 数组，作为参考图片。 |
| `prompt` | 否 | 最多 2,000 个 Unicode 字符 | 对视频复刻结果的补充描述。 |
| `remove_audio` | 否 | 布尔值，默认 `false` | 是否移除源视频音频。 |
| `callback_url` | 否 | HTTP(S) URL | Vidu 支持的任务回调地址。 |

示例：

```json
{
  "model": "agent-video-replicate-1.0",
  "video_url": "https://cdn.example.com/source-video.mp4",
  "resolution": "720p",
  "quality": "standard",
  "aspect_ratio": "9:16",
  "images": ["https://cdn.example.com/reference.jpg"],
  "prompt": "保留主体动作，复刻镜头节奏"
}
```

网关以 60 秒及所选分辨率对应的积分率预扣。调用方只需提供视频 URL，无需测量时长。任务成功后按实际积分和已保存的每积分售价结算。成功但缺少有效积分时保留预扣，任务失败则退回预扣。

任务查询使用 `GET /ent/v2/tasks/{task_id}/creations`。

## 一键通用成片

模型名为 `agent-general-film-1.0`，对应 Vidu 的 `POST /ent/v2/one-click/general_one_click`。图片字段可以传单个 HTTP(S) URL 字符串或 1–7 项 URL 数组。图片素材由 Vidu 根据 URL 获取。

| 字段 | 必填 | 取值或限制 | 说明 |
|---|---:|---|---|
| `model` | 是 | `agent-general-film-1.0` | OmniRouters 模型名。 |
| `images` | 是 | 1–7 个 HTTP(S) URL | 参考图片，可传单个 URL 字符串或 URL 数组。 |
| `duration` | 是 | 整数 1–180 | 请求生成时长，单位秒。 |
| `aspect_ratio` | 否 | `1:1`、`16:9`、`9:16`、`4:3`、`3:4`，默认 `16:9` | 输出画面比例。 |
| `prompt` | 否 | 最多 3,000 个 Unicode 字符 | 对成片内容的补充描述。 |
| `payload` | 否 | 最多 1,048,576 个 Unicode 字符的字符串 | Vidu 通用成片接口的可选附加参数，按原值传给上游。 |
| `callback_url` | 否 | HTTP(S) URL | Vidu 支持的任务回调地址。 |

示例：

```json
{
  "model": "agent-general-film-1.0",
  "images": [
    "https://cdn.example.com/scene-1.jpg",
    "https://cdn.example.com/scene-2.jpg"
  ],
  "duration": 12,
  "aspect_ratio": "16:9",
  "prompt": "制作一段连贯的旅行短片"
}
```

当前用量估算按生成视频 40 credits/秒、成功合成成片额外 1 credit/次计算。管理员为该模型配置统一每积分售价。任务查询使用 `GET /ent/v2/one-click/general_one_click/{task_id}`。完成用量根据成功生成任务的实际时长及成功合成次数计算实际 credits，并按冻结的每积分售价结算。

## 参数转换与结算边界

- 两个模型均通过 `POST /v1/video/generations` 或 `POST /v1/responses` 创建。`/v1/responses` 请求中的模型专属字段放在请求体顶层。
- 旧版视频复刻请求可继续携带 `video_seconds`。网关忽略该字段，仍按 60 秒预扣，向 Vidu 提交的请求只包含复刻所需参数。
- 通用成片提交时按请求时长和 1 次合成估算预扣。任务完成后按 Vidu 成功任务记录中的分镜生成时长与合成任务结算。
- 成片资源 URL 有时效性。通用成片返回的签名 URL 有效期不足 3 分钟，网关通过任务 artifact 地址代理访问上游视频，但不会将视频另存到对象存储。需要长期保留时，应在链接有效期内下载。
- 若上游完成查询未提供可用的实际计费数据，插件保留提交时的预扣用量，避免把无法核实的上游结果当作零费用。

## Responses API 示例

MV 可把提示词和图片放入 `input`。MV 的 `audio_url`、`resolution`、`mode` 等放在顶层。

```json
{
  "model": "agent-mv-1.0",
  "input": [
    {"role": "user", "content": [
      {"type": "input_text", "text": "根据参考图制作一段与音乐节奏匹配的 MV"},
      {"type": "input_image", "image_url": "https://cdn.example.com/reference.jpg"}
    ]}
  ],
  "audio_url": "https://cdn.example.com/song.mp3",
  "resolution": "720p",
  "lip_sync": false
}
```

解说剧和短剧的请求字段同样放在 `/v1/responses` 顶层，例如将前面示例中的 JSON 请求体发到 `POST /v1/responses` 即可。Responses 的 `input` 不是剧本字段，剧本仍通过 `script_content` 提交。

## 字段和校验注意事项

- 这些模型名称必须与管理员渠道中映射到的上游模型名称一致。Vidu 渠道 API Key 由管理员在渠道配置中设置。
- MV 请求使用 `resolution`。不要用常规视频任务的 `size` 代替，MV 插件不会用 `size` 设置 MV 分辨率。
- MV 音频素材时长支持 10–300 秒。调用方无需填写 `audio_seconds`，旧请求中的这个字段会被忽略。
- 解说剧和短剧的参数可放入顶层或 `/v1/video/generations` 的 `metadata`。若同一字段同时存在于顶层和 `metadata`，使用顶层值。Responses API 的剧本字段应放在顶层。
- Vidu 侧还会检查资源 URL、素材内容及其他业务规则。网关通过的请求仍可能被 Vidu 拒绝。
- 这两个剧本类模型当前实现一次性提交、任务查询和最终成片交付，不包含单独重生成分镜或重新合成操作。
- 序列化后的 Vidu 剧本任务请求不能超过 20 MiB。

## 官方资料与实现

- [Vidu 一键生成 AI MV](https://platform.vidu.cn/docs/api-reference/solutions/entertainment/one-click-ai-mv)
- [Vidu 一键生成解说剧](https://platform.vidu.cn/docs/api-reference/solutions/narrated-drama/one-click-narrated-drama)
- [Vidu 一键生成短剧](https://platform.vidu.cn/docs/api-reference/solutions/narrated-drama/short-play)
- [Vidu 一键视频复刻](https://platform.vidu.cn/docs/api-reference/solutions/general/one-click-trending-replicate)
- [Vidu 官方价格页](https://platform.vidu.cn/pricing)
- [OmniRouters Vidu 插件](../plugins/tasks/vidu/plugin.js)
