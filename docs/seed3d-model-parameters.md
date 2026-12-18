# Seed3D 3.0 原生 API

Seed3D 3.0 可以根据同一物体的 1–6 张参考图生成三维模型，也可以给已有的 GLB 白模添加纹理。三种任务共用一个创建接口。创建成功后保存任务 `id`，用它查询进度，成功后从 `content.file_url` 下载 ZIP 压缩包。

## 1. 接口与鉴权

从「控制台 → API 信息」复制节点 URL，或使用分配给你的专属节点 URL，保存为环境变量 `BASE_URL`。将有模型调用权限的 API 密钥保存为 `API_KEY`。示例中的素材地址用于展示请求格式，调用前请换成可公开读取的实际地址。

| 方法 | 路径 | 用途 |
| --- | --- | --- |
| POST | `/api/v3/contents/generations/tasks` | 创建一个异步任务，返回任务 ID |
| GET | `/api/v3/contents/generations/tasks/{id}` | 查询单个任务的状态、生成结果和用量 |

两种请求都带上 `Authorization: Bearer $API_KEY` 请求头。创建时使用 `Content-Type: application/json`。查询时使用创建任务的节点、账号和工作区。

### 如何选择生成方式

| 目标 | 在 `content` 中提供 | 顶层参数 | 产物 |
| --- | --- | --- | --- |
| 图生白模 | 1–6 张参考图 | 必填 `geometry_quality`，指定 `texture: false` | 只有几何结构的模型，可用于检查造型或后续贴纹理 |
| 图生带纹理模型 | 1–6 张参考图 | 必填 `geometry_quality`，`texture` 设为 `true` 或省略 | 根据参考图生成几何结构和纹理 |
| 白模贴纹理 | 1 个 GLB 文件和 1–6 张参考图 | 文件项的 `role` 设为 `mesh_to_texture`，省略 `texture` 和几何参数 | 沿用输入模型的几何结构，根据参考图生成颜色和材质外观 |

## 2. 快速开始

### 2.1 创建带 4K 纹理的模型

下面用一张椅子图片生成 `high` 档模型，目标面数为 150 万，压缩包内的模型格式为 GLB。

```bash
curl -sS "${BASE_URL%/}/api/v3/contents/generations/tasks" \
  -H "Authorization: Bearer $API_KEY" \
  -H "Content-Type: application/json" \
  --data-binary @- <<'JSON'
{
  "model": "doubao-seed3d-3.0",
  "content": [
    {
      "type": "image_url",
      "role": "front_view",
      "image_url": {"url": "https://example.com/chair-front.png"}
    }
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

创建成功时，响应中的 `id` 是字符串。请把完整值与自己的业务订单一起保存。每次成功提交都会创建独立任务。

```json
{"id": "task_example3d"}
```

### 2.2 查询单个任务

将 `TASK_ID` 替换成创建返回的 `id`，把它作为必填路径参数传入。GET 请求无需请求体。建议在创建后 7 天内完成查询并保存结果。文件链接的有效期单独计算，见第 2.3 节。

```bash
TASK_ID='task_example3d'
curl -sS "${BASE_URL%/}/api/v3/contents/generations/tasks/$TASK_ID" \
  -H "Authorization: Bearer $API_KEY"
```

刚提交时可能只返回任务标识、模型名称和排队状态。

```json
{"id": "task_example3d", "model": "doubao-seed3d-3.0", "status": "queued"}
```

运行中可每隔几秒查询一次，批量任务请错开查询时间。任务可能在两次查询间直接完成，客户端应以本次响应的 `status` 判断下一步。

查询返回最近一次同步的任务状态。后台会优先刷新等待时间较长的任务，批量生成时连续查询可能得到相同进度。

创建和查询任务均不占用控制台的 IP 请求额度。查询没有单独的次数上限，也不消耗创建额度。创建时适用账号或分组已配置的模型请求限额。

```json
{
  "id": "task_example3d",
  "model": "doubao-seed3d-3.0",
  "status": "running",
  "created_at": 1797465600,
  "updated_at": 1797465610
}
```

成功时，读取 `content.file_url` 获取文件，读取 `usage.completion_tokens_details` 核对两项用量。

```json
{
  "id": "task_example3d",
  "model": "doubao-seed3d-3.0",
  "status": "succeeded",
  "created_at": 1797465600,
  "updated_at": 1797465700,
  "geometry_quality": "high",
  "texture_resolution": "4k",
  "file_format": "glb",
  "content": {"file_url": "https://example.com/chair.zip"},
  "usage": {
    "completion_tokens": 58000,
    "completion_tokens_details": {
      "geometry_tokens": 34000,
      "texture_tokens": 24000
    },
    "total_tokens": 58000
  }
}
```

### 2.3 下载并保存模型

将 `FILE_URL` 设置为成功响应中的完整链接，保留所有签名参数。链接有效期为 **24 小时**，最多下载 **100 次**。请及时下载并转存到自己的存储空间。

```bash
curl -fL "$FILE_URL" -o model.zip
```

下载得到 ZIP 压缩包，解压后可找到 `file_format` 指定的模型文件。若后续要为白模贴纹理，请在生成白模时选择 `glb`，解压后将其中的 GLB 文件上传到可公开读取的位置，再按第 4.2 节提交文件地址。

## 3. 创建请求参数

### 3.1 模型与输入对象

| 字段 | 类型 | 必填条件 | 取值与说明 |
| --- | --- | --- | --- |
| `model` | string | 必填 | 推荐 `doubao-seed3d-3.0`，也支持 `doubao-seed3d-3-0-261128`。使用账号已开通的模型名称 |
| `content` | object[] | 必填 | 每个元素代表一份素材，顺序任意。最多 6 张图，贴纹理时另加 1 个 GLB 文件 |
| `content[].type` | string | 每项必填 | 图片用 `image_url`，白模文件用 `file_url` |
| `content[].role` | string | 图片可选，文件必填 | 图片默认 `front_view`，其他视角见下表。文件固定填 `mesh_to_texture` |
| `content[].image_url` | object | 图片项必填 | 图片对象，其下必须提供 `url` |
| `content[].image_url.url` | string | 图片项必填 | 公网 HTTP 或 HTTPS 图片地址，或带 MIME 类型的完整 Base64 数据 URL |
| `content[].file_url` | object | 文件项必填 | 白模对象，其下必须提供 `url` |
| `content[].file_url.url` | string | 文件项必填 | 可直接下载 GLB 的公网 HTTP 或 HTTPS 地址。仅接受 URL，提交前先解压 ZIP |

### 3.2 六个视角如何标注

先选一张最希望准确还原的图片作为 `front_view`。可以选物体的斜侧面作为主视图。拍摄其他图片时保持物体固定，以下方向均以观察者拍摄主视图时的位置为基准。

| `role` | 是否必填 | 拍摄位置 |
| --- | --- | --- |
| `front_view` | 必须有一张 | 主视角，省略图片的 `role` 时采用此值 |
| `back_view` | 可选 | 从主视角绕物体移动 180°，拍摄对面 |
| `left_view` | 可选 | 观察者向左绕物体移动 90° |
| `right_view` | 可选 | 观察者向右绕物体移动 90° |
| `top_view` | 可选 | 从物体正上方向下拍摄 |
| `bottom_view` | 可选 | 从物体正下方向上拍摄 |

每张图单独放在一个图片对象中，所有图片展示同一件物体。每个视角最多一张，避免将多个视角拼成一张图。多张图片同时省略 `role` 会被识别为重复的主视图，建议多图请求逐张标注。

### 3.3 素材规格与大小

| 项目 | 要求 |
| --- | --- |
| 图片格式 | `jpeg`、`png`、`webp`、`bmp`、`tiff`、`gif`。多帧图片只取第一帧 |
| 图片尺寸 | 宽、高各为 300–6,000 像素，宽度除以高度须在 0.4–2.5 之间，含两端 |
| 图片与请求大小 | 单张图片小于 30 MB，整个 JSON 请求体最多 64 MB。Base64 编码会增加体积，大图或多图建议用 URL |
| Base64 格式 | `data:image/<格式>;base64,<编码内容>`。格式用小写，例如 PNG 的前缀为 `data:image/png;base64,`，后接完整编码 |
| 白模格式与大小 | 仅限单个 GLB 文件，小于 200 MB，最多包含 30 个网格（mesh）。输入文件自带的纹理会被忽略 |
| 白模面数 | 建议 300–2,000,000 面，上限 3,500,000 面。此处指上传文件已有的面数 |

使用 URL 时，确保文件在排队和生成期间均可直接读取。需要登录的分享页面、提前过期的签名地址都可能导致素材读取失败。

### 3.4 生成参数适用范围

以下参数和 `model`、`content` 同级。表中“省略”表示请求中应移除整个字段，包括值为 `false` 或 `null` 的情况。布尔值和整数使用 JSON 原生类型。

| 字段 | 类型 | 图生白模 | 图生带纹理模型 | 白模贴纹理 |
| --- | --- | --- | --- | --- |
| `texture` | boolean | 必填 `false` | 可选，默认 `true` | 省略 |
| `geometry_quality` | string | 必填 | 必填 | 省略 |
| `geometry_detail` | string | 仅 `high`、`xhigh`、`ultra` 可选，默认 `micro` | 仅 `high`、`xhigh`、`ultra` 可选，默认 `micro` | 省略 |
| `face` | integer | 可选，默认值随档位变化 | 可选，默认值随档位变化 | 省略 |
| `texture_resolution` | string | 省略 | 可选，默认 `4k` | 可选，默认 `4k` |
| `preserve_uv` | boolean | 省略 | 省略 | 可选，默认 `false` |
| `file_format` | string | 可选，默认 `glb` | 可选，默认 `glb` | 可选，默认 `glb` |

### 3.5 几何质量、目标面数和表面细节

`geometry_quality` 决定结构和细节的还原程度，也决定可以指定的目标面数区间。档位越高，通常生成耗时越长。`face` 是目标面数，取值须为对应区间内的整数，包含上下界。省略时使用该档默认值。

| `geometry_quality` | `face` 允许范围 | 默认面数 | 建议面数 | 适用场景 |
| --- | ---: | ---: | ---: | --- |
| `low` | 10,000–500,000 | 300,000 | 100,000–500,000 | 快速检查白模轮廓、移动端展示、简单道具 |
| `medium` | 30,000–1,000,000 | 500,000 | 300,000–1,000,000 | 广告素材、产品原型、XR 展示 |
| `high` | 30,000–2,000,000 | 1,500,000 | 1,000,000–2,000,000 | 复杂角色、影视原型、品牌产品展示 |
| `xhigh` | 1,500,000–2,500,000 | 2,000,000 | — | 3D 打印、数字雕刻、近景特写 |
| `ultra` | 2,000,000–3,500,000 | 2,500,000 | — | 精细服饰、建筑装饰、浮雕和细密纹样 |

较高的目标面数通常会增加文件体积。实际面数会随模型结构在目标值附近浮动。迁移旧请求时，用 `face` 指定整数面数，并移除旧字段 `subdivision_level`。

`geometry_detail` 仅在 `high`、`xhigh` 和 `ultra` 三档可用。`low` 和 `medium` 请求请省略此字段。

- `smooth` 更强调表面规整和平滑，适合外壳、家具等以整洁曲面为主的物体。
- `micro` 为默认值，更强调局部起伏和细微纹样，适合雕刻、织物等需要保留细节的物体。

### 3.6 纹理、UV 和输出格式

| 参数 | 可选值 | 用法 |
| --- | --- | --- |
| `texture_resolution` | `4k`、`8k` | `4k` 生成较快，适合常规展示。`8k` 可保留更多贴图细节，适合局部放大和近距离观察 |
| `preserve_uv` | `false`、`true` | UV 决定贴图与模型表面的对应关系。`false` 重新生成 UV。`true` 优先复用白模已有的 UV，便于衔接已有素材。输入缺少有效 UV 时会自动重新生成 |
| `file_format` | `glb`、`usdz`、`usd`、`fbx`、`obj`、`3mf`，纯白模额外支持 `stl` | 指定 ZIP 中模型文件的格式。选择 `stl` 时必须使用图生白模模式并明确传入 `texture: false` |

## 4. 分场景请求与成功响应

三种任务均按第 2 节的步骤创建、查询和下载。图生带纹理模型的完整示例见第 2 节。下面两组示例分别展示创建请求体和任务成功后的 GET 响应。

### 4.1 多视角图生白模

用正面、背面和左侧三张图补充椅子的结构信息。`texture: false` 关闭纹理生成，`low` 档目标面数为 30 万，导出 STL。

```json
{
  "model": "doubao-seed3d-3-0-261128",
  "content": [
    {"type": "image_url", "role": "front_view", "image_url": {"url": "https://example.com/chair-front.png"}},
    {"type": "image_url", "role": "back_view", "image_url": {"url": "https://example.com/chair-back.png"}},
    {"type": "image_url", "role": "left_view", "image_url": {"url": "https://example.com/chair-left.png"}}
  ],
  "texture": false,
  "geometry_quality": "low",
  "face": 300000,
  "file_format": "stl"
}
```

成功响应包含几何档位，`texture_tokens` 为 0。

```json
{
  "id": "task_example_mesh",
  "model": "doubao-seed3d-3-0-261128",
  "status": "succeeded",
  "created_at": 1797465600,
  "updated_at": 1797465690,
  "geometry_quality": "low",
  "file_format": "stl",
  "content": {"file_url": "https://example.com/chair-mesh.zip"},
  "usage": {
    "completion_tokens": 14000,
    "completion_tokens_details": {
      "geometry_tokens": 14000,
      "texture_tokens": 0
    },
    "total_tokens": 14000
  }
}
```

### 4.2 给已有 GLB 白模生成 8K 纹理

白模提供几何结构，图片提供外观参考。此例尝试复用已有 UV，导出 FBX。文件的 `role` 必须是 `mesh_to_texture`。请省略 `texture`、`geometry_quality`、`geometry_detail` 和 `face`。

```json
{
  "model": "doubao-seed3d-3.0",
  "content": [
    {
      "type": "file_url",
      "role": "mesh_to_texture",
      "file_url": {"url": "https://example.com/chair.glb"}
    },
    {
      "type": "image_url",
      "role": "front_view",
      "image_url": {"url": "https://example.com/chair-front.png"}
    }
  ],
  "texture_resolution": "8k",
  "preserve_uv": true,
  "file_format": "fbx"
}
```

成功响应包含纹理分辨率，`geometry_tokens` 为 0。

```json
{
  "id": "task_example_texture",
  "model": "doubao-seed3d-3.0",
  "status": "succeeded",
  "created_at": 1797465600,
  "updated_at": 1797465720,
  "texture_resolution": "8k",
  "file_format": "fbx",
  "content": {"file_url": "https://example.com/chair-textured.zip"},
  "usage": {
    "completion_tokens": 36000,
    "completion_tokens_details": {
      "geometry_tokens": 0,
      "texture_tokens": 36000
    },
    "total_tokens": 36000
  }
}
```

## 5. 查询响应与轮询处理

### 5.1 任务状态

查询请求成功后，读取响应中的 `status` 判断生成进度。前两种状态继续轮询，后四种状态均为终态。

| `status` | 含义 | 客户端处理 |
| --- | --- | --- |
| `queued` | 排队中 | 保存任务 ID，稍后查询 |
| `running` | 生成中 | 继续查询，等待终态 |
| `succeeded` | 生成成功 | 停止轮询，下载 ZIP 并记录用量 |
| `failed` | 生成失败 | 停止轮询，记录任务 ID 和错误详情，排查后再决定是否重新提交 |
| `expired` | 排队或执行超过任务时限 | 停止轮询，如仍需生成可创建新任务 |
| `cancelled` | 已取消 | 停止轮询，结束本次处理 |

### 5.2 响应字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | string | 与创建返回的任务 ID 一致，用于关联订单和查询结果 |
| `model` | string | 创建时使用的模型名称。使用短名提交时，查询也显示短名 |
| `status` | string | 当前任务状态，见上表 |
| `created_at` | integer | 任务创建时间，Unix 秒级时间戳 |
| `updated_at` | integer | 最近一次任务更新时间，Unix 秒级时间戳 |
| `content` | object | 成功时的产物对象。创建请求中的同名字段为素材数组 |
| `content.file_url` | string | ZIP 文件下载链接，按第 2.3 节保存 |
| `geometry_quality` | string | 图生白模、图生带纹理模型的实际几何档位 |
| `texture_resolution` | string | 图生带纹理模型、白模贴纹理成功时的实际纹理分辨率 |
| `file_format` | string | ZIP 内模型文件的实际格式 |
| `usage` | object | 本次生成的计量信息，成功后读取 |
| `usage.completion_tokens` | integer | 生成 Token 合计，等于几何和纹理两项之和 |
| `usage.completion_tokens_details` | object | 几何和纹理的分项明细。正常回报包含两项，未使用的一项数值为 0 |
| `usage.completion_tokens_details.geometry_tokens` | integer | 几何生成 Token 数，白模贴纹理时为 0 |
| `usage.completion_tokens_details.texture_tokens` | integer | 纹理生成 Token 数，图生白模时为 0 |
| `usage.total_tokens` | integer | 任务总 Token 数。当前仅计生成用量，等于 `usage.completion_tokens` |
| `error` | object | 任务异常时的错误详情，按实际响应提供 |
| `error.code` | string | 错误码，存在时可用于区分错误类型 |
| `error.message` | string | 可读的错误原因，用于定位素材、参数等问题 |

解析时允许可选字段缺失。排队阶段可能尚无时间戳，生成期间也可能尚无产物和用量。请保留原始请求，以便核对 `face`、`geometry_detail` 和 `preserve_uv` 等设置。

### 5.3 失败响应示例

以下示例表示任务已创建，但生成时无法读取参考图。实际错误码和消息以响应为准。

```json
{
  "id": "task_example_failed",
  "model": "doubao-seed3d-3.0",
  "status": "failed",
  "error": {
    "code": "InvalidImage",
    "message": "Failed to read the reference image."
  }
}
```

## 6. 用量与计费

几何生成和纹理生成分开计量。每个生效档位对应固定的 Token 数。创建时按所选档位预扣，成功后按 `usage.completion_tokens_details` 中的两项实际用量、提交时的单价和生效倍率结算。

| 计费项 | 档位 | Token 数 |
| --- | --- | ---: |
| 几何生成 | `low` | 14,000 |
| 几何生成 | `medium` | 18,000 |
| 几何生成 | `high` | 34,000 |
| 几何生成 | `xhigh` | 42,000 |
| 几何生成 | `ultra` | 182,000 |
| 纹理生成 | `4k` | 24,000 |
| 纹理生成 | `8k` | 36,000 |

按每千 Token 单价计算时，任务费用为 **（几何 Token 数 ÷ 1,000 × 几何单价 + 纹理 Token 数 ÷ 1,000 × 纹理单价）× 生效倍率**。具体单价以账号对应的模型定价为准。

| 示例 | 几何 Token | 纹理 Token | 费用计算 |
| --- | ---: | ---: | --- |
| 第 2 节，`high` 档带 `4k` 纹理 | 34,000 | 24,000 | （34 × 几何单价 + 24 × 纹理单价）× 生效倍率 |
| 第 4.1 节，`low` 档白模 | 14,000 | 0 | 14 × 几何单价 × 生效倍率 |
| 第 4.2 节，已有白模贴 `8k` 纹理 | 0 | 36,000 | 36 × 纹理单价 × 生效倍率 |

两项单价可以不同，核算费用时分别读取分项。`completion_tokens` 和 `total_tokens` 用于核对总量，避免重复计费。明确返回的 0 按零用量结算。成功但明细缺失或异常时，保留预扣待核账。任务失败、过期或取消时退回预扣。

## 7. 常见问题与排查

| 现象 | 处理方法 |
| --- | --- |
| 创建返回 HTTP 400 | 对照第 3.4 节检查必填和互斥参数。检查 `face` 取值范围、布尔值类型和 `file_format` |
| 多图请求报视角重复 | 逐张设置 `role`，确保有且只有一个 `front_view`，补充视角各出现一次 |
| 输入 GLB 后创建失败 | 文件项使用 `file_url` 并指定 `mesh_to_texture`，至少提供一张主参考图，移除 `texture` 和几何控制字段 |
| 只需要白模却产生了纹理用量 | 图生任务默认开启纹理。创建时明确传 `texture: false` 并省略 `texture_resolution` |
| 任务已受理，随后提示素材读取失败 | 检查 URL 能否直接下载、签名是否有效、文件格式与大小是否符合第 3.3 节 |
| HTTP 401 或 403 | 核对 API 密钥、Bearer 请求头和模型访问权限 |
| 查询返回 HTTP 404 | 核对创建响应中的完整 `id`、节点、账号和工作区 |
| HTTP 429 | 降低并发和请求频率，适当延长轮询间隔 |
| 创建请求遇到网络超时或 HTTP 5xx | 先查控制台任务记录。已有任务 ID 时继续查询原任务，避免重复提交和计费 |
| 文件解压后找不到 GLB | 查看查询响应的 `file_format`。需要 GLB 时，创建请求将 `file_format` 设为 `glb` |
