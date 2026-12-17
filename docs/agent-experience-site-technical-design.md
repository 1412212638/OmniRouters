# Agent 模型外部体验站技术方案

## 1. 文档目的

本文定义一个独立部署的 Agent 模型体验站，第一期只开放当前已经接入 OmniRouters 的八个视频 Agent 模型。

体验站用于让用户快速试用模型、查看生成进度和预览结果。模型调用、鉴权、限流、计费、任务轮询、供应商适配和视频交付继续由主 API 站点处理。

本期不建设独立的供应商调用层，也不在体验站暴露 Vidu 或其他上游供应商名称。

## 2. 第一期开放模型

| 模型名称 | 模型 ID | 主要输入 | 输出 |
| --- | --- | --- | --- |
| AI MV 1.0 | `agent-mv-1.0` | 音频 URL、参考图片 URL | 视频 |
| AI MV 2.0 | `agent-mv-2.0` | 音频 URL、参考图片或人脸参考图 URL | 视频 |
| 解说剧 | `agent-explain-comic-1.0` | 剧本、角色/场景素材 | 视频 |
| 短剧 | `agent-short-play-1.0` | 剧本、角色/场景素材，可选场景图 | 视频 |
| 视频复刻 | `agent-video-replicate-1.0` | 源视频 URL、参考图片 URL、文字提示词 | 视频 |
| 通用成片 | `agent-general-film-1.0` | 参考图片 URL、文字提示词 | 视频 |
| 电商成片 | `agent-ecommerce-ad-1.0` | 商品参考图片 URL、广告提示词 | 视频 |
| 剧集广告 | `agent-drama-ad-1.0` | 剧情提示词、参考图片或视频 URL | 视频 |

这些模型统一通过主 API 的视频任务接口调用。

```text
POST /v1/videos
GET  /v1/videos/{video_id}
GET  /v1/videos/{video_id}/content
```

## 3. 产品边界

### 3.1 体验站负责的内容

- 展示八个 Agent 模型及其能力说明
- 根据模型参数生成体验表单
- 检查参数格式和必填项
- 接收用户输入的 API Key
- 提交视频任务
- 轮询任务状态
- 播放和下载生成结果
- 展示请求 ID、任务状态和本次消耗
- 保存当前浏览器会话内的请求记录

### 3.2 主 API 站点负责的内容

- API Key 鉴权
- 用户、账户和组织权限
- 模型可用性判断
- 请求参数最终校验
- 预扣、结算和退款
- 任务创建和轮询
- 供应商渠道选择
- 供应商错误转换
- 结果 URL 代理
- 频率限制和风险控制
- 管理员日志和用量审计

### 3.3 第一阶段不包含的内容

- 图片模型体验
- 音频模型体验
- 通用聊天模型体验
- 体验站自己的用户体系
- 体验站自己的钱包和计费系统
- 体验站保存长期 API Key
- 体验站直接调用供应商接口
- 体验站展示供应商名称、供应商 Key 或上游原始响应

## 4. 总体架构

```text
用户浏览器
    │
    │ HTTPS
    ▼
Agent 体验站前端
    │
    │ 使用用户填写的主站 API Key
    ▼
OmniRouters 主 API 站点
    │
    ├── API 鉴权和额度检查
    ├── /v1/videos 创建接口
    ├── /v1/videos/{id} 任务查询接口
    ├── /v1/videos/{id}/content 成片代理接口
    ├── 任务插件和渠道适配器
    └── 计费、日志和供应商管理
```

体验站不复制主 API 的模型调用逻辑。模型参数表单可以由体验站内置，也可以由主 API 返回的公开模型元数据生成。第一版建议先内置一份前端模型配置，同时保留后续切换为远程配置的接口。

## 5. 用户认证与 API Key 方案

### 5.1 第一版方案

用户先在主 API 站点注册账号并创建 API Key，然后在体验站输入 API Key。

体验站处理规则如下：

1. 输入框默认使用密码类型，内容以掩码显示。
2. 点击“验证 Key”后调用主 API 的轻量验证接口。
3. 验证成功后只显示脱敏后的 Key，例如 `sk-...8f2a`。
4. API Key 只保存在当前浏览器的 `sessionStorage`。
5. 页面关闭或用户点击“清除 Key”后删除本地会话值。
6. 体验站日志、埋点、错误上报和 URL 查询参数都不得记录 API Key。
7. 体验站不把 API Key 写入自己的数据库。

体验站可以直接从浏览器向主 API 发起 HTTPS 请求。主 API 需要为体验站域名配置 CORS，并允许 `Authorization` 请求头。

### 5.2 后续登录授权方案

后续可以增加“使用主站账户登录”。用户登录主站后，主站签发一个有效期较短的体验 Token，体验站使用体验 Token 调用主 API。长期 API Key 不再经过体验站页面。

推荐的授权数据包括：

```text
experience_token
expires_at
user_id
allowed_models
rate_limit_profile
```

体验 Token 只用于体验站，不应具备管理 Key、修改账户或读取敏感信息的权限。

## 6. 页面和路由

### 6.1 页面路由

| 路由 | 页面用途 |
| --- | --- |
| `/` | 首页和模型分类入口 |
| `/models` | 八个 Agent 模型列表 |
| `/models/:modelId` | 单个模型体验页 |
| `/history` | 当前会话的任务记录 |
| `/settings` | API Key、主站地址和界面设置 |

### 6.2 首页

首页只展示 Agent 模型，不展示上游品牌。每个模型卡片包含：

- 模型名称
- 一句话能力描述
- 支持的输入类型
- 输出类型
- 推荐使用场景
- 预计生成时间说明
- “立即体验”按钮

### 6.3 模型体验页

体验页采用左侧参数区、右侧结果区的布局。

左侧参数区包含：

- 模型名称和模型 ID
- 文本输入
- URL 输入
- 图片或视频素材列表
- 下拉选项
- 数值输入
- 布尔开关
- 参数校验提示
- 预估消耗
- 提交按钮

右侧结果区包含：

- 任务状态
- 进度百分比
- 当前状态说明
- 视频播放器
- 下载按钮
- 请求 ID
- 实际消耗
- 错误信息
- 重新提交按钮

## 7. 统一调用流程

### 7.1 提交任务

体验站将表单转换为主 API 的 `/v1/videos` 请求。

```http
POST https://api.example.com/v1/videos
Authorization: Bearer <用户 API Key>
Content-Type: application/json
```

请求体中的 `model` 使用完整模型 ID。体验站不得将中文名称作为 API 模型值发送。

```json
{
  "model": "agent-ecommerce-ad-1.0",
  "images": ["https://media.example.com/product.jpg"],
  "prompt": "展示商品外观、细节和使用场景，突出便携与耐用。",
  "duration": 15,
  "aspect_ratio": "9:16",
  "language": "zh",
  "creative": false
}
```

成功响应只读取网关返回的任务 ID、模型、状态和时间信息。

### 7.2 轮询任务

创建成功后，体验站按照退避间隔查询任务状态。

建议间隔：

```text
第一次查询：2 秒后
第二次查询：3 秒后
后续查询：5 秒一次
最大轮询时间：30 分钟
```

```http
GET https://api.example.com/v1/videos/{video_id}
Authorization: Bearer <用户 API Key>
```

体验站只需要处理统一状态：

| 状态 | 页面显示 | 是否继续轮询 |
| --- | --- | --- |
| `QUEUED` | 排队中 | 是 |
| `PROCESSING` | 生成中 | 是 |
| `SUCCESS` | 已完成 | 否 |
| `FAILURE` | 生成失败 | 否 |
| `UNKNOWN` | 状态未知 | 按错误策略处理 |

### 7.3 获取成片

任务状态为 `SUCCESS` 后，使用网关代理地址播放或下载视频。

```http
GET https://api.example.com/v1/videos/{video_id}/content
Authorization: Bearer <用户 API Key>
```

体验站不直接使用供应商返回的签名 URL。这样可以隐藏供应商域名，并让主 API 统一处理签名过期、权限校验和内容代理。

## 8. 八个模型的体验表单

### 8.1 AI MV 1.0

必填字段：

- `audio_url`
- `images`，1–7 张图片 URL

可选字段：

- `resolution`，`540p`、`720p`、`1080p`
- `quality`，`standard`、`high`
- `lip_sync`

页面交互规则：

- 上传或填写音频 URL 后显示音频预览
- 图片列表支持添加、删除和排序
- 选择 `540p` 时禁用对口型
- 图片数量不足时不允许提交

### 8.2 AI MV 2.0

必填字段：

- `audio_url`
- 根据模式提供 `images` 或 `lip_ref_urls`

可选字段：

- `resolution`，`720p`、`1080p`
- `mode`，`perform`、`sing`、`sing_perform`、`dance`
- `images`，最多 6 张
- `lip_ref_urls`，1–2 张人脸参考图

页面交互规则：

- `perform` 和 `dance` 模式显示参考图片输入
- `sing` 和 `sing_perform` 模式显示人脸参考图输入
- 不允许同时提交与当前模式冲突的字段

### 8.3 解说剧

必填字段：

- `script_name`
- `script_content`

可选字段：

- `assets`
- `resolution`
- `aspect_ratio`
- `style`
- `quality`
- `language`
- `tts_speed`
- `enable_lipsync`
- `comic_bgm`
- `add_subtitle`
- `subtitle_type`

素材编辑器支持角色、场景和道具三种类型。每项素材包含 `id`、`type` 和 `name`。

### 8.4 短剧

必填字段：

- `script_name`
- `script_content`

可选字段：

- `assets`
- `resolution`
- `aspect_ratio`
- `style`
- `quality`
- `duration`
- `placement`
- `upload_image_url`

页面交互规则：

- `duration = 0` 表示自动规划
- 选择 `upload` 布置方式时显示场景图片 URL
- 选择其他布置方式时隐藏场景图片输入
- 空素材数组需要给用户明确提示，避免提交上游无法处理的请求

### 8.5 视频复刻

必填字段：

- `video_url`

可选字段：

- `resolution`
- `quality`
- `aspect_ratio`
- `images`
- `prompt`
- `remove_audio`

页面交互规则：

- 源视频必须是主 API 和上游服务可访问的 HTTP(S) URL
- 根据分辨率过滤可选质量
- 显示源视频时长和文件格式检查结果

### 8.6 通用成片

必填字段：

- `images`，1–7 张图片 URL
- `duration`，10–180 秒整数

可选字段：

- `aspect_ratio`
- `prompt`
- `payload`

页面交互规则：

- 时长输入只允许整数
- 小于 10 秒时在表单内直接提示
- 参考图片支持排序
- `payload` 放入高级参数折叠区，不作为普通用户的默认字段

### 8.7 电商成片

必填字段：

- `images`，1–7 张商品图

可选字段：

- `prompt`
- `duration`，8–60 秒整数，默认 15 秒
- `aspect_ratio`
- `language`，`zh` 或 `en`
- `creative`

页面交互规则：

- 分辨率固定显示为 1080p，不提供可编辑下拉框
- 商品图支持拖拽排序
- `creative` 使用“加入创意片段”开关

### 8.8 剧集广告

必填字段：

- `prompt`
- `duration`

可选字段：

- `resolution`
- `mode`
- `images`
- `video_urls`，最多 1 个
- `aspect_ratio`
- `bgm`
- `watermark`
- `wm_position`
- `wm_url`

页面交互规则：

- 时长允许 4–15 秒整数，或 20、25、30 秒
- `1080p` 只允许 `standard`
- `fast` 只允许 720p
- 视频参考素材最多 1 个
- 开启水印后显示位置和自定义水印 URL

## 9. 前端模型配置

第一版建议使用 TypeScript 配置文件维护模型信息。

```ts
type ExperienceModel = {
  id: string
  name: string
  description: string
  category: 'mv' | 'drama' | 'replicate' | 'advertising'
  inputTypes: Array<'text' | 'image_url' | 'video_url' | 'audio_url'>
  outputType: 'video'
  endpoint: '/v1/videos'
  fields: FieldDefinition[]
  estimatedDuration?: string
  enabled: boolean
}
```

模型 ID 是唯一标识。中文名称、描述、标签和推荐场景都属于展示字段，不能参与接口路由判断。

后续可以将同样的配置放到主 API 的公开模型元数据接口，由体验站动态读取。

## 10. 请求记录数据结构

第一版只保存在浏览器会话中。

```ts
type ExperienceTask = {
  id: string
  model: string
  title: string
  status: 'QUEUED' | 'PROCESSING' | 'SUCCESS' | 'FAILURE' | 'UNKNOWN'
  progress?: number
  createdAt: string
  updatedAt: string
  resultUrl?: string
  errorCode?: string
  errorMessage?: string
  usage?: {
    amount?: number
    currency?: string
  }
}
```

请求记录不得保存原始 API Key、供应商响应、供应商 URL 或上游错误中的凭据内容。

## 11. 错误处理

体验站将错误分为四类：

### 参数错误

例如缺少图片、时长超出范围、模式与参考素材不匹配。此类错误在表单提交前拦截，并定位到具体字段。

### 鉴权错误

包括 API Key 无效、已禁用或无权访问模型。页面提示用户重新验证 Key 或到主站检查账户权限。

### 额度错误

包括余额不足、组织额度不足或超过模型限制。页面显示主 API 返回的公开错误信息，不展示内部计费字段。

### 任务错误

包括上游生成失败、媒体不可访问和结果代理失败。页面保留请求 ID，允许用户复制错误信息提交给主站客服。

统一错误展示格式：

```text
错误类型
错误说明
请求 ID
重试按钮
```

## 12. 安全要求

- 全站必须使用 HTTPS。
- API Key 不得出现在 URL、日志、埋点、错误上报和浏览器标题中。
- 体验站只允许请求主 API 配置的域名。
- 上传文件或远程 URL 必须经过主 API 的大小、格式和可访问性校验。
- 体验站前端不保存供应商凭据。
- 主 API 继续执行所有最终参数校验，前端校验不能替代后端校验。
- 任务结果必须通过主 API 权限校验后才能播放或下载。
- 对体验站域名配置独立的 CORS、CSP 和速率限制策略。

## 13. 体验限制

体验站可以先复用主 API 的账户额度和限流规则。为了降低误操作成本，前端可以增加体验层限制：

- 单次只提交一个任务
- 禁止批量任务
- 默认使用较低分辨率或较短时长
- 大文件只显示明确的上传限制
- 任务运行期间禁用重复提交
- 失败任务允许重新提交原参数

这些限制只用于改善体验，不改变主 API 的真实计费规则。

## 14. 观测和运营

体验站需要记录不包含凭据的前端事件：

- 模型详情打开次数
- 表单提交次数
- 提交成功率
- 任务成功率
- 平均生成时长
- 结果播放次数
- 下载次数
- 参数校验失败次数

主 API 侧继续使用现有请求日志和任务日志作为计费、故障和供应商分析的事实来源。体验站统计只用于产品分析，不能作为账单依据。

## 15. 开发阶段

### 阶段一：基础框架

- 创建独立前端项目
- 配置主 API 地址
- API Key 输入、验证和清除
- 模型列表和模型详情页
- 八个模型配置文件

### 阶段二：任务链路

- 接入 `/v1/videos`
- 实现任务轮询
- 实现成功、失败、超时状态
- 实现视频代理播放和下载
- 实现会话内历史记录

### 阶段三：表单完善

- 图片、视频和音频 URL 输入
- 素材列表编辑器
- 条件字段联动
- 参数范围校验
- 预估消耗展示

### 阶段四：体验优化

- 示例参数
- 示例素材
- 任务进度动画
- 错误引导
- 移动端适配
- 主站登录授权

## 16. 验收标准

第一版完成后应满足以下条件：

1. 用户可以输入主站 API Key 并验证成功。
2. 八个 Agent 模型都能从模型列表进入体验页。
3. 每个模型的表单只展示适用字段。
4. 前端能拦截明显的必填项和范围错误。
5. 请求统一发送到主 API 的 `/v1/videos`。
6. 创建成功后能正确轮询 `QUEUED`、`PROCESSING`、`SUCCESS` 和 `FAILURE`。
7. 成功任务可以通过 `/content` 播放和下载。
8. 页面不显示 Vidu 或其他供应商名称。
9. 页面不保存或输出 API Key。
10. 失败时能显示请求 ID和可操作的错误信息。
11. 用户能够在当前会话内查看最近提交的任务。
12. 计费和最终扣款仍以主 API 返回结果为准。

## 17. 需要后续确认的事项

- 体验站域名和主 API 域名
- 是否允许体验站直接调用主 API，还是统一经过体验站后端代理
- 是否第一版就加入主站登录授权
- 是否开放下载，还是只允许在线预览
- 模型示例素材由管理员配置还是先使用固定公共素材
- 体验站是否显示实际消耗金额
- 是否允许未登录用户查看模型介绍
