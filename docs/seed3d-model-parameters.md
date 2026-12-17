# Seed3D 3.0 原生 API

上传同一物体的 1–6 张参考图，即可生成几何白模或带纹理的 3D 模型。已有 GLB 白模时，可以直接为它生成纹理。任务异步执行，创建成功后保存返回的 `id`，用它查询状态并下载 ZIP 文件。

## 1. 接口与鉴权

`BASE_URL` 使用「控制台 → API 信息」中的节点 URL，或分配给你的专属节点 URL。设置环境变量 `API_KEY` 为该节点可用的 API 密钥。使用同一节点和账号查询任务。

| 方法 | 路径 | 用途 |
| --- | --- | --- |
| POST | `/api/v3/contents/generations/tasks` | 创建一次生成任务 |
| GET | `/api/v3/contents/generations/tasks/{id}` | 查询单个任务 |

两种请求均使用 `Authorization: Bearer $API_KEY`。创建时指定 `Content-Type: application/json`。下文使用示例素材，调用前请换成可公开读取的实际文件地址。

## 2. 快速开始

### 2.1 创建带纹理模型

```bash
curl -sS "${BASE_URL%/}/api/v3/contents/generations/tasks" \
  -H "Authorization: Bearer $API_KEY" \
  -H "Content-Type: application/json" \
  --data-binary @- <<'JSON'
{
  "model": "doubao-seed3d-3.0",
  "content": [
    {"type":"image_url","role":"front_view","image_url":{"url":"https://example.com/chair-front.png"}}
  ],
  "geometry_quality": "high",
  "geometry_detail": "micro",
  "face": 1500000,
  "texture": true,
  "texture_resolution": "4k",
  "file_format": "glb"
}
JSON
```

创建响应示例

```json
{"id":"task_example3d"}
```

### 2.2 查询状态

将 `TASK_ID` 替换为创建响应中的 `id`。排队或运行中可每隔几秒查询一次。重复提交创建请求会生成新的独立任务。

```bash
TASK_ID='task_example3d'
curl -sS "${BASE_URL%/}/api/v3/contents/generations/tasks/$TASK_ID" \
  -H "Authorization: Bearer $API_KEY"
```

```json
{"id":"task_example3d","model":"doubao-seed3d-3.0","status":"queued"}
```

```json
{"id":"task_example3d","model":"doubao-seed3d-3.0","status":"running","created_at":1797465600,"updated_at":1797465610}
```

## 3. 模型与请求参数

| 字段 | 类型 | 必填条件与默认值 | 说明 |
| --- | --- | --- | --- |
| `model` | string | 必填 | 推荐 `doubao-seed3d-3.0`，也支持版本名 `doubao-seed3d-3-0-261128`。请使用账号已开通的名称 |
| `content` | object[] | 必填 | 包含 1–6 个图片对象。给白模贴纹理时另加 1 个文件对象，顺序任意 |
| `content[].type` | string | 必填 | 图片填 `image_url`，GLB 白模填 `file_url` |
| `content[].role` | string | 图片默认 `front_view`，文件必填 | 图片指定视角，白模固定为 `mesh_to_texture` |
| `content[].image_url.url` | string | 图片必填 | 公开图片 URL 或 `data:image/png;base64,...` 格式的完整数据 URL |
| `content[].file_url.url` | string | 文件必填 | 公开 GLB URL，文件小于 200 MB，最多 350 万面、30 个 mesh。输入模型原有纹理会被忽略 |
| `geometry_quality` | string | 两种图生任务必填 | 选择下表中的几何档位 |
| `geometry_detail` | string | 可选，默认 `micro` | 仅 `high`、`xhigh`、`ultra` 支持。`smooth` 用于平滑表面，`micro` 保留细节 |
| `face` | integer | 图生任务可选 | 目标面数随几何档位变化，实际面数可能浮动。3.0 使用此字段，传入旧字段 `subdivision_level` 会报错 |
| `texture` | boolean | 图生任务默认 `true` | 生成白模须明确传 `false`。输入 GLB 时省略本字段及上面三项几何参数 |
| `texture_resolution` | string | 生成纹理时默认 `4k` | 可填 `4k` 或 `8k`，纯白模任务须省略 |
| `preserve_uv` | boolean | 仅白模贴纹理可选，默认 `false` | `true` 尝试复用输入模型的 UV 布局，缺少有效 UV 时自动生成 |
| `file_format` | string | 默认 `glb` | 可选 `glb`、`usdz`、`usd`、`fbx`、`obj`、`3mf`。纯白模额外支持 `stl` |

### 视角与图片规格

必须提供一张主参考图 `front_view`。以主视角为基准，可补充 `back_view`、`left_view`、`right_view`、`top_view`、`bottom_view`。每个视角单独提交一张图片。多张图片都省略 `role` 会导致主视角重复。

支持 JPEG、PNG、WebP、BMP、TIFF、GIF，多帧图片取首帧。宽高各为 300–6,000 像素，宽高比 0.4–2.5，单张小于 30 MB，请求体总计最多 64 MB。使用 Base64 时注意编码后体积会增加，较大素材建议用 URL。

### 几何档位

| geometry_quality | face 允许范围 | 默认面数 | 预估几何 Token |
| --- | ---: | ---: | ---: |
| low | 10,000–500,000 | 300,000 | 14,000 |
| medium | 30,000–1,000,000 | 500,000 | 18,000 |
| high | 30,000–2,000,000 | 1,500,000 | 34,000 |
| xhigh | 1,500,000–2,500,000 | 2,000,000 | 42,000 |
| ultra | 2,000,000–3,500,000 | 2,500,000 | 182,000 |

## 4. 分场景请求

以下请求体均使用第 2 节的创建接口。单图带纹理示例见快速开始。

### 多视角图生白模

```json
{
  "model":"doubao-seed3d-3-0-261128",
  "content":[
    {"type":"image_url","role":"front_view","image_url":{"url":"https://example.com/chair-front.png"}},
    {"type":"image_url","role":"back_view","image_url":{"url":"https://example.com/chair-back.png"}}
  ],
  "texture":false,
  "geometry_quality":"low",
  "file_format":"stl"
}
```

### 给已有白模生成 8K 纹理

```json
{
  "model":"doubao-seed3d-3.0",
  "content":[
    {"type":"file_url","role":"mesh_to_texture","file_url":{"url":"https://example.com/chair.glb"}},
    {"type":"image_url","role":"front_view","image_url":{"url":"https://example.com/chair-front.png"}}
  ],
  "texture_resolution":"8k",
  "preserve_uv":true,
  "file_format":"fbx"
}
```

## 5. 查询结果与计费

`queued` 表示排队，`running` 表示运行中。`succeeded`、`failed`、`expired`、`cancelled` 分别表示成功、失败、超时、已取消，收到任一终态即可结束轮询。

### 成功响应示例

```json
{
  "id":"task_example3d",
  "model":"doubao-seed3d-3.0",
  "status":"succeeded",
  "created_at":1797465600,
  "updated_at":1797465700,
  "geometry_quality":"high",
  "texture_resolution":"4k",
  "file_format":"glb",
  "content":{"file_url":"https://example.com/result.zip"},
  "usage":{
    "completion_tokens":58000,
    "completion_tokens_details":{"geometry_tokens":34000,"texture_tokens":24000}
  }
}
```

| 字段 | 类型 | 含义 |
| --- | --- | --- |
| `id`、`model` | string | 任务 ID、模型名 |
| `status` | string | 当前状态 |
| `created_at`、`updated_at` | integer | 创建、更新时间，Unix 秒时间戳 |
| `content.file_url` | string | 成功后的 ZIP 下载链接，有效期 24 小时，最多下载 100 次 |
| `geometry_quality`、`texture_resolution`、`file_format` | string | 实际生效的几何质量、纹理分辨率与压缩包内文件格式。按任务类型返回适用字段 |
| `usage.completion_tokens` | integer | 生成总量，等于几何与纹理两项之和 |
| `usage.completion_tokens_details.geometry_tokens` | integer | 几何用量，已有白模贴纹理为 0 |
| `usage.completion_tokens_details.texture_tokens` | integer | 纹理用量，纯白模为 0。4K 预估 24,000，8K 预估 36,000 |
| `error.code`、`error.message` | string | 任务失败时的错误代码和原因，按实际响应提供 |

创建时按选定档位预扣，成功后按两项实际用量和提交时的价格结算。快速开始示例的费用为 `(34 × 几何千 Token 单价 + 24 × 纹理千 Token 单价) × 生效倍率`。总量仅用于核对。失败、超时、取消会退回预扣，成功但用量明细缺失时保留预扣待核账。

### 保存文件

把 `FILE_URL` 设置为响应中的完整 `content.file_url`，保留签名查询参数。直接下载并及时保存到自己的存储空间。

```bash
curl -fL "$FILE_URL" -o model.zip
```

### 失败响应示例

```json
{
  "id":"task_example_failed",
  "model":"doubao-seed3d-3.0",
  "status":"failed",
  "error":{"code":"InvalidImage","message":"Failed to read the reference image."}
}
```

## 6. 常见问题

- **只想要白模，为什么产生了纹理费用？** 图生任务默认生成纹理。请传入 JSON 布尔值 `false` 作为 `texture`，并省略 `texture_resolution`。
- **创建时出现 HTTP 400 怎么排查？** 检查主视角是否存在、视角有无重复、目标面数是否在对应档位内，以及白模贴纹理是否误传了几何参数。
- **如何避免素材读取失败？** 使用生成期间持续有效的文件链接，确保访问者无需登录即可直接下载。模型输入提供 GLB 文件地址，先解压生成结果再将其中的 GLB 用于下一次贴纹理。
