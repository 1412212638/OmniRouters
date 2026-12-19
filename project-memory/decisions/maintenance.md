# 维护决策与约束

## 上游请求 ID 的管理员追踪与客户脱敏

2026-12-15 根据 ModelVerse 与 Liangrekui 的响应核对，供应商可能把请求追踪标识放在 `X-Oneapi-Request-Id`、`X-Modelverse-Request-Id`、`X-Trace-Id`、`X-Request-Id` 或 JSON 的 `u_trace_id`/`trace_id` 中。[共享 HTTP 处理](../../service/http.go)按固定优先级捕获其中一个上游 ID，异步任务提交时写入[任务执行快照](../../model/task.go)，管理员普通使用日志和视频任务详情显示该值，客户响应、客户日志和客户任务 DTO 继续隐藏供应商身份信息。上游请求 ID 与网关 `X-Oneapi-Request-Id` 分开保存，供应商私有构建号和私有追踪头不透传。此次只做本地源代码和前端类型检查，Go 工具链不可用，线上节点和真实供应商响应仍需部署后核验。

## 客户响应头与日志中的上游身份信息

2026-12-15 根据客户反馈核对 GPT 成功响应。上游可能返回服务商构建号和 `X-Oneapi-Request-Id`，共享响应复制逻辑、上传代理和视频内容代理均不得把这些身份信息转发给客户。网关保留自己的 `X-Oneapi-Request-Id`，并在内部消费日志保留上游请求 ID 供管理员核账。客户日志、账单明细和默认前端详情仅显示网关请求 ID，管理员继续可查询和查看上游请求 ID。回归覆盖原生 Responses、普通与流式 OpenAI 响应、上传代理、视频代理过滤和重试日志脱敏。来源：[响应头过滤](../../service/http.go)、[日志格式化](../../model/log.go)、[客户日志控制器](../../controller/log.go)、[回归测试](../../router/native_responses_test.go)。

## 任务插件渠道参数覆盖

2026-12-15 根据 Seedance 经 DoubaoVideo 渠道接入的需求，在[任务适配器](../../relay/channel/task/jsplugin/adaptor.go)按当前渠道对插件生成的 JSON 对象执行一次[参数覆盖](../../relay/channel/task/jsplugin/param_override.go)。使用[已有规则](../../relay/common/override.go)的普通键值或条件操作，条件中的 `model` 可匹配最终上游模型。规则在回调地址转换及预扣前运行。multipart、原始文本、查询及下载走各自的处理流程。模型、回调、文件占位符、规范数量与时长字段以及插件声明的用量字段受保护。新增影响计价的参数应在插件中同步维护用量提取与验证。

[原生路由测试](../../router/doubao_native_test.go)通过本地 HTTP 模拟验证 `/ent/api/v3/contents/generations/tasks` 收到渠道设置的 `moderation`，包括客户省略或显式传不同值的情况。实际审核范围取决于服务商对账户和模型的支持，尚无线上验收结果。

## 原生任务批量轮询

2026-12-15 验证[异步轮询](../../service/task_polling.go)和[任务队列](../../model/task.go)。后台每次默认最多选取 1,000 条未完成任务，按上次轮询批次结束时间（首次取创建时间）、本地 ID 升序。自动迁移增加可空的 `tasks.last_polled_at` 毫秒字段，由调度器独立批量更新，避免进度不变的任务反复占用前排。已取消的轮次不推进未完成平台的队列。实际间隔还包含[任务调度](../../service/system_task.go)和[每批结束后的 15 秒间隔](../../controller/system_task_handlers.go)。

[默认渠道编辑页](../../web/default/src/features/channels/components/drawers/channel-mutate-drawer.tsx)在高级设置的渠道额外设置中提供 `task_polling_concurrency`（1–32，默认 1），仅用于逐任务查询。每个工作协程默认在两次查询之间等待 1 秒，沿用渠道的跳过延迟设置。每个协程持有独立适配器，内部按本地任务主键查找任务。单渠道、32 并发、跳过延迟、本地 Doubao HTTP 模拟每次等待 200 毫秒，12,000 条持续运行的任务连续两次全覆盖各用约 77 秒（跳过批次调度等待）。实际部署的上游限额、延迟及数据库吞吐待核实。

2026-12-15 根据批量生成反馈核实，[API 路由](../../router/api-router.go)在全局 IP 限流 `GA` 前注册 Seedance 和 Seed3D 共用的 `POST /api/v3/contents/generations/tasks` 和 `GET /api/v3/contents/generations/tasks/:task_id`。[任务处理链](../../router/task-plugin-protocol-router.go)对两者执行令牌鉴权和系统负载检查，创建时执行已启用的模型请求限额。[单任务查询](../../middleware/task_plugin.go)按用户、组织和插件读取本地记录，沿用独立的后台进度同步。管理 API、音频和通知回调继续使用原有限流。[路由测试](../../router/doubao_native_test.go)验证限流隔离。线上并发容量及上游限额待实测。

## Seed3D 3.0 原生任务与计费

2026-12-17 在用户指定节点用 `doubao-seed3d-3.0` 和文档正面示例图实测一次。原生创建、单任务查询均返回 HTTP 200，`low`、`texture=false`、`file_format=glb` 用时 17 秒。成功响应的几何和纹理用量分别为 14,000 和 0。按该次几何单价 ¥0.08/千 Token、倍率 1，令牌用量差与该任务消费日志均为 560,000 额度，按节点配置折合 ¥1.12。下载 ZIP 通过 CRC 校验，内含 30 万三角面的 GLB 2.0。核实来源为本次请求响应、令牌用量、消费日志、节点配置及下载文件。带纹理任务、版本名直调和下载有效期仍待实测。

2026-12-17 对照用户提供的提前接入说明、[豆包插件](../../plugins/tasks/doubao/plugin.js)和[单任务查询](../../middleware/task_plugin.go)复核[客户指南](../../docs/seed3d-model-parameters.md)。按用户指定范围，指南聚焦三类生成任务、单任务查询、ZIP 交付与分项计费，省略任务列表、取消与删除接口，以及回调地址、超时时间、优先级、服务等级和终端用户标识五项通用设置。7 天为参考查询窗口，网关按本地任务记录查询。真实素材限制和文件有效期仍以服务实际表现为准。

2026-12-17 根据用户要求和[字节跳动接口说明](https://bytedance.larkoffice.com/wiki/I2TGwtVv4iILRPkq0XBcS0Mgnue)核实。[豆包插件](../../plugins/tasks/doubao/plugin.js) 1.8.0 在原生 `/api/v3/contents/generations/tasks` 路径支持创建和单任务查询，范围为图生白模、图生带纹理模型和 GLB 白模贴纹理。渠道按需要启用 `doubao-seed3d-3.0` 与 `doubao-seed3d-3-0-261128`，短名默认转发到版本名，查询展示请求名。成功结果通过 `content.file_url` 获取 ZIP。[客户指南](../../docs/seed3d-model-parameters.md)与[文档检查](../../tests/api-docs.mjs)同步维护。

文档参考价为几何和纹理各 ¥0.08/千 Token。[后台](../../web/default/src/features/system-settings/models/task-usage-pricing-editor.tsx)分别配置两项站点币种的千 Token 售价，内部沿用美元每百万 Token 表达式。插件档位预估同时用于预扣和广场展示。成功按 `usage.completion_tokens_details` 中的 `geometry_tokens` 与 `texture_tokens` 和提交快照结算，明确零值有效。缺项、越界或与返回总量不符时[保留预扣待核账](../../service/task_polling.go)，失败退款。[路由模拟](../../router/seed3d_test.go)和[插件测试](../../plugins/seed3d_test.go)覆盖三种模式、两种名称、差额结算与 ZIP 下载，真实任务的用量回报、文件有效期及渠道价格待实测。

## OmniRouters API 文档源文件

2026-12-17 按用户要求，将[文档索引](../../docs/api-index.md)列出的七份 Markdown 作为客户 API 文档的 Git 维护源。[AGENTS.md 第 3.4 条](../../AGENTS.md#rule-34-maintain-omnirouters-customer-api-documentation-with-model-plugins)规定新增或修改模型插件时同步维护对应协议的客户文档，并验证请求和响应示例。新增指南要补充索引和[本地检查程序](../../tests/api-docs.mjs)。运行 `bun tests/api-docs.mjs`，按改动补充路由或插件验证，在[变更日志](../../docs/upstream-sync-log.md)记录结果。示例检查使用本地模拟数据，Apifox 发布状态、真实计费和各节点版本需单独核实。

## Vidu Q4 Preview 积分结算

2026-12-17 核实。[原生接入文档](../../docs/vidu-q4-native-api.md)使用 `/ent/v2` 下的 text2video、img2video、start-end2video、reference2video 和 GET tasks/{task_id}/creations。[路由](../../router/task-plugin-protocol-router.go)在这些路径兼容 Token 和 Bearer 网关密钥。[Vidu 插件](../../plugins/tasks/vidu/plugin.js)按路径确定生成方式，共用积分预扣和结算。原生创建返回公开 task_id，查询返回同值 id、state、creations 及有效的可选 credits。callback_url 直接透传，建议使用 payload 关联业务单。统一 API 的客户展示继续隐藏积分。[本地模拟](../../router/vidu_q4_test.go)已覆盖四个入口、账号与模型隔离、状态和余额。真实生成、回调与线上发布待验。协议来源见下方四种模式的官方说明。

2026-12-17 按用户决定，[Vidu 插件](../../plugins/tasks/vidu/plugin.js) 1.3.0 的 `viduq4-preview` 与八款 Agent 共用积分定价方式。[默认单价](../../setting/billing_setting/builtin_billing.go)为每积分 0.05，按提交快照和成功查询中的有效 `credits` 结算，零值有效，缺失或异常保留预扣待核账。按用户提供的 Q4 Preview 图生／参考生成计价截图，540p、720p、1080p、2K、4K 预扣与广场估价分别采用每秒 9、16、16、32、64 积分。实际用量校验沿用原上限 1248 积分，超过预估的有效积分正常结算。文生和首尾帧暂用相同估值。参考[图生](https://platform.vidu.cn/docs/api-reference/video-models/vidu-q4-preview/image-to-video)、[文生](https://platform.vidu.cn/docs/api-reference/video-models/vidu-q4-preview/text-to-video)、[首尾帧](https://platform.vidu.cn/docs/api-reference/video-models/vidu-q4-preview/start-end-to-video)及[参考生成](https://platform.vidu.cn/docs/api-reference/video-models/vidu-q4-preview/reference-to-video)。[视频参考编辑](https://platform.vidu.cn/docs/api-reference/video-models/vidu-q4-preview/reference-to-vi)仅列图、音频参考字段，源视频编辑待确认。[客户文档](../../docs/vidu-model-parameters.md)统一以可选节点和 `/v1/videos` 为准。[插件测试](../../plugins/vidu_q4_test.go)为本地模拟，实际 Q4 扣费与生成待实测。

## 三种视频原生接口的客户文档

2026-12-17 按用户指定，Google 视频客户文档使用 [Gemini Omni](../../docs/gemini-omni-model-parameters.md) 的交互接口，按 [插件](../../plugins/tasks/astraflow/plugin.js) 从模型输出步骤提取 Base64 视频。[MiniMax H3](../../docs/minimax-h3-model-parameters.md) 和 [HappyWan](../../docs/happywan-model-parameters.md) 分别读取 `task.content.url` 和 `output.video_url`。沿用控制台节点或专属节点。核对 [H3 创建](https://platform.minimax.io/docs/api-reference/video-generation-v2-create.md)、[查询](https://platform.minimax.io/docs/api-reference/video-generation-v2-query.md)、[H3 插件](../../plugins/tasks/hailuo/plugin.js)、[HappyWan 参数](https://help.aliyun.com/zh/model-studio/happywan-video-generation-api-reference)、[插件](../../plugins/tasks/alibaba/plugin.js)及[路由](../../router/alibaba-native-router.go)。本地模拟通过，H3 Fast 和 Mini 的实际档位及各模型线上生成待核实。

## 客户文档的 API 节点

2026-12-17 按用户要求，[Q4 原生文档](../../docs/vidu-q4-native-api.md)沿用 [MiniMax H3](../../docs/minimax-h3-model-parameters.md) 和 [HappyWan](../../docs/happywan-model-parameters.md) 的格式。先列接口与鉴权，快速开始集中展示创建、查询、下载，再说明参数、分场景示例、响应与用量、可选回调和常见问题。示例统一使用 Bearer，Q4 另注明兼容 Token。示例已按本地插件核对，在线请求和回调待实测。

2026-12-17 按用户要求，[Seedance](../../docs/seedance-model-parameters.md) 和 [MAGI-2](../../docs/magi-model-parameters.md) 的客户示例用 `BASE_URL` 表示「控制台 → API 信息」中的节点 URL 或分配给客户的专属节点 URL。已核对[面板](../../web/default/src/features/dashboard/components/overview/api-info-panel.tsx)和[复制操作](../../web/default/src/features/dashboard/components/overview/api-info-item.tsx)。仅对相对路径拼接节点地址，完整签名链接原样使用。已模拟验证 URL 拼接，实际节点以客户控制台或专属配置为准。

## Seedance 原生视频客户文档

2026-12-17 用户确认重新开放 Seedance 2.6 Flash。按火山技术支持提供的“参数沿用 2.5”口径复用 2.5 Flash 的时长、画幅、任务类型及参考素材规则，模型表和渠道价格保留 2.6 Flash 的专属设置：720p/1080p，按分辨率及是否含参考视频配置 Token 价格。短名 `doubao-seedance-2.6-flash` 转发至 `doubao-seedance-2-6-flash-261215`，沿用原生异步任务接口。火山公开教程当前仍显示 2.6 Flash 的 API 调用即将开放，因此本次按用户授权完成网关接入和文档，未发起真实上游任务；正式渠道可用性和参数兼容仍需实测。来源：用户提供的方舟模型和价格截图、用户转述的技术支持答复、[方舟模型教程](https://docs.volcengine.com/docs/ark/seedance-2-5-and-2-6?lang=zh&redirect=1)、[插件](../../plugins/tasks/doubao/plugin.js)、[客户指南](../../docs/seedance-model-parameters.md)。

2026-12-17 用户决定现阶段只上线标准版 Seedance 2.6，暂停 2.6 Flash 的客户文档和插件模型暴露。用户转述火山技术支持称 Flash 参数沿用 2.5，并根据现有参数表推测其时长、画幅、全模态任务类型和素材限制与 2.5 Flash 相同，已知分辨率差异为 2.6 Flash 支持 720p/1080p、2.5 Flash 支持 480p/720p。该推测尚无官方详细技术文档佐证，保持待核实。Flash 从当前活动插件模型列表、价格映射及客户指南移除。来源：用户本轮决定、用户转述的火山技术支持答复及此前提供的模型广场、定价截图；当前公开的 2.5/2.6 参数表仅能支持对比，不能替代 Flash 官方 API 文档。

2026-12-15 根据用户提供的火山方舟控制台截图，Doubao 任务插件加入 `doubao-seedance-2.6-flash` 与版本 ID `doubao-seedance-2-6-flash-261215`，支持 720p/1080p、4–30 秒，并复用 Seedance 原生任务和 Token 结算流程。截图确认每种分辨率均按是否包含参考视频分档：720p 含视频输入为 17、不含为 28，1080p 含视频输入为 15、不含为 25，单位均为元/百万 Token。用户指出详细 API 参数文档尚未开放，因此客户指南只把这些分辨率、时长、模型概览输入能力和价格写为已确认信息；素材限制、参数组合、画幅规则及可选参数明确标为待核实。文档检查通过 12 个请求、7 个响应和 3 条命令示例；Bun fixture 验证版本 ID 重写、1080p 含视频倍率及拒绝 4K。Go 工具链不可用，Go 回归未运行；无真实生成。来源：[Doubao 插件](../../plugins/tasks/doubao/plugin.js)、[客户指南](../../docs/seedance-model-parameters.md)、用户提供的火山方舟模型详情和两档价格截图。

2026-12-15 按用户提供的 Ark 创建接口说明接入 Seedance 2.6。[Doubao 任务插件](../../plugins/tasks/doubao/plugin.js)接受 `doubao-seedance-2.6` 与版本 ID `doubao-seedance-2-6-261215`，使用现有原生创建、查询、回调和视频交付流程。支持 720p、1080p、4K，时长 4–30 秒或 `-1` 自动，沿用 2.5 的多模态输入数量限制。定价按官方价格分辨率及参考视频档位对 Token 价格应用倍率，成功后使用上游 `usage.completion_tokens`/`total_tokens` 结算。预扣对自动或省略时长按 30 秒估算，和同类插件一致，参考视频输入时长的预估仍省略，上游成功回报后按实际用量结算。客户指南同步更新并纳入 API 文档校验。Bun 插件调用与文档示例检查通过，Go 工具链在本地不可用，因此 Go 回归未运行；无真实生成和线上配置验收。来源：[Ark 创建接口](https://ark.volcengine.com/region:cn-beijing/docs/create-video-generation-task-api)、[Seedance 2.6 价格](https://www.volcengine.com/docs/82379/1880790)、[插件](../../plugins/tasks/doubao/plugin.js)、[客户指南](../../docs/seedance-model-parameters.md)。

2026-12-17 核对。[接入文档](../../docs/seedance-model-parameters.md)使用 `/api/v3/contents/generations/tasks` 创建和按 ID 查询，覆盖 2.0、2.0 Mini、2.0 Fast、2.5 和 2.5 Flash。核对[创建参数](https://www.volcengine.com/docs/82379/1520757)、[查询响应](https://www.volcengine.com/docs/82379/1521309)、[网关路由](../../router/api-router.go)、[插件](../../plugins/tasks/doubao/plugin.js)及[回调](../../service/doubao_callback.go)。2.5 系列的首帧、首尾帧、编辑和延长使用 adaptive，编辑时长为 -1。样片仅限 2.5 标准版 480p。示例通过本地插件检查，生产可用性和真实生成待核验。

## 任务日志结果和详情

2026-12-17 本地核对。默认前端任务日志的[桌面表格](../../web/default/src/features/usage-logs/components/columns/task-logs-columns.tsx)与[手机卡片](../../web/default/src/features/usage-logs/components/usage-logs-mobile-card.tsx)独立展示结果和详情。所有状态允许查看详情，轮询 404 记录仅管理员可见。[历史视频数据](../../web/default/src/features/usage-logs/lib/task-media.ts)可能用 fail_reason 保存成功视频链接，详情只对未成功任务显示错误信息。模拟数据验证通过，线上显示待核实。

## MAGI-2 双渠道任务插件

2026-12-15 核对[插件](../../plugins/tasks/magi/plugin.js)和公开 `/api/pricing` 的 MAGI-2 定价。仅 `seconds` 参与计价，参考素材无独立费用。[默认广场](../../web/default/src/features/pricing/index.tsx)按[任务单价](../../web/default/src/features/pricing/lib/catalog-task-price.ts)显示一项本地化的成片秒价，卡片、表格和详情共用[插件价格选择](../../web/default/src/features/pricing/lib/plugin-pricing.ts)。单价取后台配置，明确声明参考视频计费的模型保留独立展示。已用公开数据验证本地渲染，线上版本待更新。

2026-12-17 用户选定同组优先使用 DMC，官方扩展请求在选路前排除 DMC。用户要求对客[接入文档](../../docs/magi-model-parameters.md)统一使用无前缀的原生和 Ark 路径，只说明客户可见的协议及参数，供应商、分组和选路逻辑限内部维护记录。已核对[路由](../../router/task-plugin-protocol-router.go)、[参数校验与响应](../../plugins/tasks/magi/plugin.js)及[选路过滤](../../model/channel_constraint.go)。实际分组、线上版本与 [Apifox 页面](https://apifox.omnirouters.com.cn/9828218m0)更新状态待确认。

2026-12-17 本地核验。1.1.0 扩展官方原生和 Ark 创建、查询。扩展参数和 Ark 文生、多参等模式通过渠道筛选限定到非 /miga 的 MAGI 任务插件渠道，通用请求按已有分组和优先级选路，分组由管理员决定。按秒定价时自动时长 -1 预扣 30 秒，用任务状态区分自动与固定时长。成功时只接受 4–30 整数秒，异常用量保留预扣。素材入口支持 HTTPS 和 Ark 图片、音频数据 URI，未实现跨账户素材 ID 映射。下列官方文档和源码已复核，真实付费调用及线上部署待验证。

2026-12-16 本地核验。按用户决定，`magi-2` 共用 `magi` 任务插件。客户可按 DMC 文档使用 `/miga/v2/generations` 的 parts 或 `/miga/compatible/ark/api/v3/contents/generations/tasks` 的 content，并按原协议查询。另支持省略 /miga 的路径和统一 /v1/videos。后台选择任务插件 MAGI-2 Video，官方渠道填 `https://api.sandai.cn`，DMC 填服务根地址加 `/miga`。插件按该后缀判别，查询和下载沿用提交身份。DMC 取片回到服务根地址并携带鉴权，官方签名地址按需刷新。首版限 1080p、4–30 整数秒，以请求时长作为 seconds 用量，售价由后台定价决定。

提交带 Idempotency-Key 时由 magi_submissions 表按用户和组织范围存储幂等键摘要、请求摘要及公开 ID。上游创建结果不明时保留记录，同键重放返回 409。官方错误返回 details.generation_id 时进入正常持久化和轮询。上游成功但暂缺链接时继续按既有轮询异常策略处理。仅验证了模拟渠道与 SQLite，实际服务、参考视频时长校验和线上配置待核对。

来源：用户提供的 DMC《MAGI-2 API 说明》、Sand AI [创建](https://platform.sandai.cn/docs/create-generation/)、[查询](https://platform.sandai.cn/docs/get-generation/)、[Ark](https://platform.sandai.cn/docs/ark-generations/)、[限制](https://platform.sandai.cn/docs/limits/)、[插件](../../plugins/tasks/magi/plugin.js)、[网关处理](../../controller/magi.go)、[路由回归](../../router/magi_test.go)、[客户文档](../../docs/magi-model-parameters.md)。

## 工作室使用现有 API 密钥

2026-12-09 按运营方决定，聊天和图片工作室从当前个人或组织工作区已创建的 API 密钥中选择，不另建工作室专用密钥。密钥列表只在浏览器端显示名称和分组，请求传密钥 ID；服务端按当前用户、工作区重新查询并校验状态、额度、分组和 IP 限制，再应用原密钥的计费上下文。密钥选择器位于输入框左下角工具栏首位，仅显示钥匙图标；浮层复用参数控件的 Popover 外观与定位，以分组信息显示密钥选项。无可用密钥时聊天和图片均显示禁用图标，图片输入框也禁用。模拟预览对个人和组织分别保留密钥数据，支持常见密钥管理操作，重启模拟 API 后恢复演示数据。类型检查、定向 lint 和本地交互验证已通过，Go 工具链在实现环境缺失，后端测试及真实计费请求待验证。

来源：[工作室密钥选择器](../../web/default/src/features/studio-key/studio-key-selector.tsx)、[密钥鉴权](../../middleware/playground_token_auth.go)、[路由](../../router/relay-router.go)。

## 前端下拉与装饰色

2026-12-09 按用户反馈，默认前端的 `NativeSelect` 共享包装改用 Base UI Select 弹层，供组织、工单、审计、个人会话、支付设置和公众号菜单等已有调用点统一使用。界面装饰优先采用中性色与主题变量，绿色等强调色保留给明确的语义状态或用户可见的品牌主题。组织工作区与管理员组织页移除了头部绿色渐变、装饰图标底色和非语义绿色标签。此约定来自用户截图及反馈，未扩展到未检查的所有产品页面。

来源：[共享下拉](../../web/default/src/components/ui/native-select.tsx)、[组织目录](../../web/default/src/features/organizations/platform-directory.tsx)、[公众号菜单编辑器](../../web/default/src/features/system-settings/auth/wechat-official-menu-editor.tsx)。

## 登录与注册页的品牌媒体

2026-12-08 核对。默认前端登录页和注册页共用站点级配置 `AuthHeroMediaURL`，由「站点与品牌 → 系统信息」维护。匿名状态接口公开该展示地址，访客浏览器直接加载媒体。留空或媒体无法解码时使用原图。已在本地 Chrome 验证；生产 CDN 的可访问性和编码兼容性取决于最终使用的文件。

来源：[设置表单](../../web/default/src/features/system-settings/general/system-info-section.tsx)、[公开状态](../../controller/misc.go)、[媒体展示](../../web/default/src/features/auth/components/auth-hero-media.tsx)。

## 国内站短信账号

2026-12-02 核对。国内站在系统设置的「身份验证 → 腾讯云短信」独立启用中国大陆手机号账号。注册、登录、重置密码、绑定新号、验证原号分别配置审核通过的模板 ID，每个模板仅传一个验证码参数。所有提供服务的节点需要相同的站点加密密钥及有效的腾讯云凭据。验证码有效期五分钟，换绑要同时验证原号与新号。当前默认站点日上限 500 条，按北京时间零点重置。SQLite 与模拟投递已验证，真实运营商收件和生产集群仍待验证。

来源：[验证码与限额](../../model/phone_auth.go)、[账号流程](../../controller/phone_auth.go)、[腾讯云发送器](../../service/tencent_sms.go)、[后台配置](../../web/default/src/features/system-settings/auth/sms-section.tsx)。

2026-12-02 补充。腾讯云 SecretId 和 SecretKey 可直接在后台保存，使用站点密钥或共享凭据种子加密后写入共享选项，各节点通过现有选项同步读取。后台只返回是否已配置，空白凭据字段保留原值。环境变量仍可作为旧部署兼容回退。

来源：[凭据保存](../../model/sms_settings.go)、[加密与解析](../../common/sms_credentials.go)、[系统设置接口](../../controller/option.go)。

最后核对日期：2026-11-22。下列条目概括现有项目约定，详细要求和例外以来源为准。历史决策理由待核实。

## 镜像构建

默认采用源码级本地工作，由 GitHub Actions 在推送后构建镜像。工作流也支持标签和手动触发。这样安排已写入项目约定，原始决策背景待核实。来源：[AGENTS.md](../../AGENTS.md)、[工作流](../../.github/workflows/docker-image-ghcr.yml)。

## 前端入口

用户于 2026-11-22 确认，日常维护范围是新版前端 `web/default/` 和新版模型广场 catalog。修改前追踪路由及实际渲染组件，并在新版界面验证。catalog 卡片使用 `CatalogModelCard`，`components/model-card.tsx` 属于经典广场的独立定价组合。经典前端和经典广场只在用户明确要求或共享代码依赖确有需要时涉及。来源：[AGENTS.md](../../AGENTS.md)、[pricing/index.tsx](../../web/default/src/features/pricing/index.tsx)、[web-router.go](../../router/web-router.go)。

新版前端的 `bun run typecheck` 检查应用及构建配置。`bun run test:ui` 使用 Vitest、Testing Library 与 Happy DOM 运行界面用例。现有 `node:test` 用例可按文件使用 Bun 单独运行。2026-12-02 已在本地验证全站类型检查、界面测试和生产构建。来源：[前端脚本](../../web/default/package.json)、[界面测试配置](../../web/default/vitest.config.ts)。

## 控制台侧边栏

2026-12-14 核实。普通用户的个人侧栏设置保持隐藏，菜单按站点配置展示，历史偏好保留在原数据中。仅可编辑个人设置的管理员可以进一步隐藏菜单。顶部工作室同时受顶部总开关和侧栏聊天、图片开关控制，两项都关闭时隐藏下拉菜单。侧栏聊天应用还要求存在可展示的预设。状态接口为已登录用户提供预设和网关地址，前端按账号缓存状态，解析带密钥的预设前等待当前账号的响应。已通过本地构建、导航回归与定向接口测试，线上发布及第三方嵌入登录待核验。

来源：[状态接口](../../controller/misc.go)、[侧栏权限](../../controller/user.go)、[侧栏过滤](../../web/default/src/hooks/use-sidebar-config.ts)、[顶部菜单](../../web/default/src/hooks/use-top-nav-links.ts)、[导航回归](../../web/default/src/hooks/__tests__/studio-navigation.test.tsx)。

2026-11-25 已在本地模拟预览核对个人与组织工作区。新版控制台将个人充值和订阅套餐归入财务，个人入口集中在账户与支持，组织空间的管理入口归入组织管理。账单导出入口显示为对账中心。菜单按 URL 读取原有管理员模块开关和个人可见性设置，展示分组使用独立标识。线上设置尚未核对。来源：[侧边栏分组](../../web/default/src/hooks/use-sidebar-data.ts)、[可见性配置](../../web/default/src/hooks/use-sidebar-config.ts)。

## 数据库和计费

数据库变更需要兼容 SQLite、MySQL 和 PostgreSQL。计费工作须遵循输入边界、额度饱和处理和审计等现有约束。表达式计费任务先阅读专门设计文档。来源：[AGENTS.md](../../AGENTS.md)、[表达式设计](../../pkg/billingexpr/expr.md)、[额度计算](../../common/quota_math.go)。

## 分组定价的模型规则

2026-11-30 核实，[模型广场](../../web/default/src/features/pricing/index.tsx)的折扣标、折扣筛选及详情页分组价格的绿色标记取当前展示价格所属分组的模型倍率，无模型规则时沿用该组倍率。

2026-11-29 核实，模型广场按目标分组的基础倍率乘以该模型命中的倍率展示价格，无模型规则按 1× 计算。客户专属规则和有效期由定价接口解析。动态档位表分列显示这两个因子，工具价格保留每千次调用单位。来源：[定价接口](../../controller/pricing.go)、[实际扣费倍率](../../relay/helper/price.go)、[模型详情](../../web/default/src/features/pricing/components/model-details.tsx)。线上页面待部署核验。

新版分组定价将模型规则按计费组折叠显示。按模型名称搜索时自动展开命中的组，各组独立分页，每页 15 条。编辑与页面保存使用完整规则集合，覆盖通用倍率、客户专属倍率和有效期。2026-11-28 已在本地用模拟配置验证分页、搜索和筛选状态下的完整保存，线上界面待部署验证。来源：[计费设置入口](../../web/default/src/features/system-settings/billing/section-registry.tsx)、[模型规则编辑器](../../web/default/src/features/system-settings/models/group-ratio-visual-editor.tsx)、[保存逻辑](../../web/default/src/features/system-settings/models/ratio-settings-card.tsx)。

## 邮箱登录与密码找回

2026-11-30 已在 SQLite 与模拟邮件投递中验证。邮箱登录和密码找回要求规范化后的地址唯一且完全匹配。用户名登录优先。找回邮件投递至账户保存的邮箱，验证码一次生效，投递失败仅撤销对应的验证码。成功改密沿用原有认证版本失效机制。MySQL、PostgreSQL 的实际排序规则和生产投递待验证。来源：[邮箱查询](../../model/user.go)、[重置入口](../../controller/misc.go)、[投递回归](../../controller/password_reset_test.go)。

## 渠道自动停用

2026-11-30 已通过定向回归。参数覆盖规则正确、请求值类型不符时返回 400 并停止重试。规则本身有误时仍按渠道配置故障处理。自动停用依据渠道配置、连接错误或真实上游响应判断，忽略本地请求转换中的状态码和关键词。线上渠道的停用规则取决于部署设置。来源：[参数覆盖](../../relay/common/override.go)、[渠道停用判断](../../service/channel.go)、[图片转发回归](../../controller/relay_channel_error_test.go)。

## 模型路由的权限与可用性

2026-12-06 已在本地验证。Auto 只有在后面还有候选分组时才重置重试预算。同步中继尝试过上游后，若剩余候选中没有可用渠道，会保留上一次尝试的错误供客户端响应和成功率排除规则使用。模型详情分组行与单分组顶部均使用后端按请求汇总的成功率，柱形保留逐时段比例。历史聚合不回算，生产部署待验证。见[选路](../../service/channel_select.go)、[中继](../../controller/relay.go)、[详情页](../../web/default/src/features/pricing/components/model-details-performance.tsx)。

2026-11-30 核对上游 `50a976702` 及本地实现。Token 订阅套餐按最终路由模型名精确校验白名单。插件请求使用解析后的模型名，指定固定渠道时也须通过校验。套餐外返回 HTTP 403 和 `access_denied`。thinking 通配和 `@effort` 基础模型回退只用于选渠。额度套餐沿用原有授权，独立 Search/Fetch 请求沿用钱包按次计费。见[分发入口](../../middleware/distributor.go)、[插件模型解析](../../middleware/task_plugin.go)、[订阅权限](../../service/subscription_access.go)。

Auto 按用户可用分组及额外授权选渠，并遵守密钥指定的候选分组顺序和套餐分组限制。普通和插件请求在最终选不到渠道时才查询能力表区分原因。当前可选分组都未配置该模型返回 404，已配置但渠道停用或条件筛选后无可用渠道返回 503。若某次查询出错，仍可使用后续分组或插件规范名选中的健康渠道。查询出错且最终未选到渠道时返回 503。普通固定渠道沿用原有错误处理，客户端错误中省略插件身份。数据库方言的本地回归覆盖 SQLite，MySQL、PostgreSQL 和线上路由仍待核验。见[可用性判断](../../service/channel_select.go)、[渠道能力表](../../model/ability.go)、[分发回归](../../middleware/distributor_availability_test.go)。

## 支付回调与异步结算

2026-12-01 核对，易支付钱包充值在下单时记为 `pending`，验签通过的成功通知触发事务，将订单改为成功并给钱包入账。重复通知只入账一次。管理员订单历史可查询全部时间，支持按订单号、用户名片段或用户 ID 查询。2026-12-08 起，账户充值历史、分页总数和订单号搜索覆盖该用户支付的个人及组织订单，显示各自收款钱包。旧订单的组织 ID 为空或为零都归入个人钱包。平台的待确认记录不足以判断收单方是否收到钱。管理员「补单」会直接增加钱包额度，需先核对收款流水。此结论来自本地代码，截图中具体订单的支付网关状态尚未核实。来源见[易支付通知](../../controller/topup.go)、[钱包结算与历史筛选](../../model/topup.go)、[充值记录接口回归](../../router/admin_topup_history_test.go)。

2026-12-01 实现易支付钱包充值定期查单。已配置商户的主节点通过系统任务租约每分钟分批扫描，新订单下单满 2 分钟可进入队列。查单按实付金额、商户和订单号匹配，RSA 验平台签名，传统接口使用指定 HTTPS 商户网关。网关明确返回订单不存在时，该笔待确认订单在当轮标为本地已过期；仍存在且明确未付的订单在下单满 24 小时后过期。缺单结论仅代表查单当时网关没有该记录。此状态保留接受匹配成功回调的能力。查单失败、金额不符及待人工核对状态继续重试；已过期订单每日复查，到下单满 7 天后的首次确认未付时结束例行复查。钱包入账、返利和通知与回调共用同一结算入口；查询所得开票凭证随钱包入账保存，单独重试凭证写入。开关为 `EPAY_ORDER_POLL_ENABLED`，默认开启。本地模拟 HTTPS 网关、SQLite 路由和并发入账已验证，真实商户网关及生产数据库仍待验证。见[查单任务](../../controller/epay_reconciliation.go)、[商户查询](../../controller/epay_order_query.go)、[回归](../../controller/epay_reconciliation_test.go)。

2026-11-30 已用本地回归核实，易支付 RSA 充值通知、订阅通知和订阅浏览器返回在验签后核对回调中的商户号，再处理订单。异步任务按上游的成功或失败状态结束轮询。任务进度先到 100% 时仍可接收最终结果，超时走既有超时与退款路径。生产支付平台和历史任务数据待部署侧验证。来源：[个人充值回调](../../controller/topup.go)、[订阅回调](../../controller/subscription_payment_epay.go)、[任务查询](../../model/task.go)、[轮询回归](../../service/task_polling_full_progress_test.go)。

2026-11-30 源码复核发现，Gemini/Vertex 视频的实时查询可能先于后台轮询写入终态，令后台错过差额结算或退款。轮询遇到缺少上游任务 ID 或读取渠道失败时，有分支批量标为失败并跳过退款。退款资金写入失败后，当前轮询也没有调用待退任务查询来补退。线上是否存在受影响的订单待对账。来源：[实时视频查询](../../relay/relay_task.go)、[后台轮询](../../service/task_polling.go)、[资金退款](../../service/task_billing.go)。

## Gemini 音频用量估算

2026-11-30 本地回归核实，Gemini 输出用量缺失且文本没有可计输出时，按有效的 16 位 PCM 总时长估算，每秒 25 token，整段向上取整。分片方式不影响结果，有实报输出时优先使用实报。补估保留上游缓存、工具输入明细，并把音频明细送入计费。无法确定音频时长时不套用图片估算。线上上游回包待核验。来源：[Gemini 转发](../../relay/channel/gemini/relay-gemini.go)、[计量回归](../../relay/channel/gemini/relay_gemini_usage_test.go)。

## OpenAI 转 Gemini 的缓存用量

2026-11-30 核对上游 `c53dcf335` 及本地实现。Gemini 的 `cachedContentTokenCount` 是 `promptTokenCount` 的子集。转换时优先保留原始 Gemini 用量快照。没有快照时，缓存读取数优先取 Chat 的 `prompt_tokens_details.cached_tokens`，再取 Responses 的 `input_tokens_details.cached_tokens`。输入 1,000、其中缓存命中 800、输出 5 时，总量为 1,005。非流式响应和流式最终用量按同一口径转换。若上游将用量放在 Chat 的流末独立帧或 Responses 的 `response.completed` 事件中，客户端在内容结束后仍会收到 Gemini 用量帧。真实上游是否提供缓存明细取决于渠道。见[Gemini 响应转换](../../relaykit/relayconvert/internal/oai_chat/to_gemini_chat_resp.go)、[流式转换注册表](../../relaykit/relayconvert/response_registry.go)、[渠道流式回归](../../relay/channel/openai/chat_via_responses_test.go)。

## Claude 思考 token 的输出明细

2026-11-30 核对上游 `5f8525d83` 及本地实现。Claude 实报的 `output_tokens_details.thinking_tokens` 是 `output_tokens` 的子集，作为 OpenAI 的 `completion_tokens_details.reasoning_tokens` 和结算明细传递。输出 120、其中思考 40 时，输出仍计 120。流式合并沿用 `message_start` 的输入和缓存，按 `message_delta` 的累计输出更新思考明细。后续帧省略思考明细时保留先前实报值，显式 0 生效，供统计使用的思考量限定在 0 至累计输出之间。各线上渠道是否实报该字段仍待核验。见[Claude 用量定义](../../relaykit/dto/claude.go)、[Claude 转 Chat](../../relaykit/relayconvert/internal/claude_messages/to_oai_chat_resp.go)、[结算用量](../../relaykit/dto/billing_usage.go)、[渠道回归](../../relay/channel/claude/relay_claude_test.go)。

## Claude 函数工具的参数结构

2026-11-30 核对上游 `5ff8157dd` 及本地实现。OpenAI Chat 和 Responses 请求转换为 Claude 函数工具时，将 `input_schema` 顶层的 `oneOf`、`anyOf`、`allOf` 对象分支合并到参数字段。前两者取各分支共同必填项，`allOf` 合并各分支的必填项及同一字段的约束。参数属性内部的组合保持原样。顶层展平可能丢失互斥条件或跨字段关系，统一转换器会给出诊断，严格转换策略会拒绝此类请求。无法安全迁移的分支约束、定义或引用在转发前返回带字段路径的错误。工具自己的 `strict` 在统一转换器中按原值传递，含显式 `false`。内置 Claude 渠道出站使用 `/v1/messages`，其适配器尚未实现直接接收 OpenAI Responses 请求的入口。见[参数合并与引用检查](../../relaykit/relayconvert/internal/shared/claude/schema.go)、[工具编码](../../relaykit/relayconvert/internal/toolconv/encode.go)、[转换回归](../../relaykit/relayconvert/claude_tool_schema_test.go)、[Claude 渠道适配器](../../relay/channel/claude/adaptor.go)。

## 管理员资金入账记录

管理员详情在同一行显示入账额度和实付金额。实付金额按当前页的在线充值流水匹配同一付款人、同一收款钱包的成功充值订单，易支付采用下单时的两位小数金额。历史订单缺少币种快照，显示订单记录的数值。赠送、调账以及缺少可靠实付数据的渠道订单显示 `—`。累计付费入账仍按入账额度计算。2026-11-28 已在本地 SQLite 核对折扣订单、分页及访问边界，并用模拟订单验证桌面和窄屏弹窗。线上待部署验证。来源：[充值下单](../../controller/topup.go)、[资金入账查询](../../model/wallet_funding.go)、[管理端弹窗](../../web/default/src/features/wallet/components/funding-ledger-dialog.tsx)。

2026-12-08 已用本地 SQLite 和 Chrome 核对组织直接充值。个人使用日志展示付款人自己的组织充值事件，组织消费仍按工作区隔离。管理员按付款人查看个人资金流水及组织钱包的 `topup` 流水，个人钱包累计入账仍只统计个人流水。历史记录直接读取已有订单、日志与流水。生产历史完整性未经核验。来源：[充值日志](../../model/log.go)、[组织入账](../../model/organization_topup.go)、[资金入账查询](../../model/wallet_funding.go)。

## 国内站累计充值开票

2026-12-01 用户确认按已核实的充值实付累计开票。新版用户入口为「财务 → 发票开具」(`/account-invoices`)，同页查看可开票、处理中和已开票金额，提交申请及下载 PDF。单次申请可使用多笔实付的一部分。待审核、待补资料及开票中的申请占用金额，撤回或驳回释放占用。已开票净额和退款均影响可开票金额。首次申请和补交资料均校验个人或企业实名认证及已绑定邮箱，并保存申请使用的认证抬头。组织空间中的开票链接支持切换至个人空间。来源：[新版开票页](../../web/default/src/features/account-invoices/invoice-issuance.tsx)、[可开票额与分配](../../model/account_invoice_balance.go)、[申请资格与状态](../../model/account_invoice_application.go)。

管理员在「发票管理」核验历史实付、登记历史发票和退款、处理申请、上传正式 PDF 及记录红冲。正式开具时与 PDF 同事务登记通知，后台向账号当前绑定邮箱发送站内下载链接，链接使用明确配置的站点地址。历史发票补录只登记凭证。明确失败的通知允许管理员重试，结果未知时保留待核查状态。邮件状态「已受理」代表邮件服务商接收了投递请求。来源：[管理接口](../../controller/account_invoice_admin.go)、[邮件状态](../../model/account_invoice_email_delivery.go)、[邮件任务](../../service/account_invoice_email.go)。

国内外集群共用源码，各集群的超级管理员可在「系统设置 → 计费与支付 → 支付网关 → 通用设置 → 充值开票」保存 `AccountInvoicingMode`。保存后通过既有数据库配置同步生效。尚未保存时沿用 `ACCOUNT_INVOICING_MODE`，未配置时为 `disabled`。2026-12-01 已在本地 SQLite 核对模式切换、接口权限和邮件工作线程启用。生产多节点同步尚未实测。来源见[支付网关设置](../../web/default/src/features/system-settings/integrations/payment-settings-section.tsx)、[配置读写](../../model/option.go)。`prepare` 可核对及补录实付和历史发票。`enabled` 开放用户入口、申请和下载，以及管理员正式开具、发信及重试。初始范围为人民币易支付的个人钱包充值。新订单的实付凭证取已验签回调和下单金额的匹配结果。钱包入账先提交，凭证暂时写入失败时请求支付平台重试，重放不会重复入账。金额或交易号冲突进入人工核对。有下单金额快照时，管理员核验金额必须与快照一致，金额不符返回 `invoice_payment_mismatch`（HTTP 409）。缺少快照的历史订单可凭支付流水核验。来源：[集群开关](../../setting/operation_setting/account_invoicing.go)、[易支付回调](../../controller/topup.go)、[已核验实付写入](../../model/account_invoice_funding.go)。

2026-12-01 使用本地 SQLite、模拟支付和本地 SMTP 核对跨订单分配、折扣实付、申请资格、回调重试、管理员处理、文件权限、邮件链接和失败重试。实际支付平台、生产历史数据、生产邮件投递、MySQL 和 PostgreSQL 待部署侧复核。浏览器核对了三种演示身份、退回后的补充说明，以及侧栏关闭时从邮件链接登录并下载 PDF。

同日的模型和易支付控制器定向回归在本地 SQLite 通过，使用临时 Go overlay 绕过仓库既有的无关测试编译问题。入账 ¥1,000、实付 ¥950 的订单误填 ¥9,500 后，可开票金额和实付核验审计记录均未增加。正确回调及重放只计入 ¥950 可开票金额，钱包仅入账一次。按正确金额人工核验后，同一交易凭证的回调复用原凭证。见[易支付回归](../../controller/epay_account_invoice_test.go)、[实付核验回归](../../model/account_invoice_test.go)。

开票操作同时区分申请归属账号和实际经办人。新记录保留当时账号标识及角色，管理员代登录时归属仍是用户、经办人是原管理员。存量记录按已有动作和账号 ID 展示，旧用户会话无法追认本人与代办。用户进度只公开退回或驳回原因及补充说明，财务备注和第三方交易凭据留在管理端。正式开具的邮件链接按申请号定位，登录后校验归属。2026-12-01 核对[事件写入与用户可见字段](../../model/account_invoice_audit.go)、[邮件生成](../../service/account_invoice_email.go)及[用户申请详情](../../web/default/src/features/account-invoices/personal-invoice-details.tsx)。

同日核实，开票流水以每笔充值为单位。成功但实付待核验的人民币易支付订单可供财务核对，核实实付后才计入可开票金额。申请与充值通过分摊记录双向关联，撤回或驳回后仍能查询以往的分摊及释放金额。流水的本单剩余按每笔实付扣除退款、占用及已开票净额计算。已占用订单发生退款时，账户合计还受整体净实付限制，`adjustment_fen` 表示逐单剩余之和与账户实际可开额之间的差额。用户与财务可按所选日期和订单、核验状态导出 CSV，单次上限 10,000 笔，支付时间列为北京时间。来源见[流水查询](../../model/account_invoice_funding_ledger.go)、[用户申请详情](../../model/account_invoice_public.go)、[账户可开额](../../model/account_invoice_balance.go)及[流水与导出接口](../../controller/account_invoice_ledger.go)。

2026-12-01 本地预览已从模拟邮箱的真实通知链接验证密码和动态验证码登录后直达原申请。第三方登录回跳由供应商与 OAuth state 共同匹配，已通过模拟回调核对。真实第三方登录、生产邮件送达和生产库仍待部署后验证。来源见[登录目标处理](../../web/default/src/features/auth/lib/login-redirect.ts)与[回跳回归](../../web/default/src/features/auth/lib/__tests__/login-redirect.test.ts)。

## 渠道已使用量清零

新版渠道列表和卡片的「已使用」支持单渠道清零，使用 `channel.operate` 权限并记录管理审计。清零在数据库中同时归零计数并递增渠道用量版本。启用批量写入时，每个增量在入队时读取共享数据库版本，批次落库时只写入版本仍匹配的渠道。任一新版节点上的待写或已经取出的旧版本批次都会失效。直接写入按数据库更新顺序生效。渠道余额、用户结算及历史日志独立于该计数。2026-11-28 已在本地用两个 SQLite 连接和模拟浏览器页面验证；线上多节点和 MySQL、PostgreSQL 待核验。部署时需完成迁移并更新所有写入节点。来源：[渠道计数与版本](../../model/channel_used_quota.go)、[渠道权限路由](../../router/channel-router.go)、[新版渠道列表](../../web/default/src/features/channels/components/channels-columns.tsx)。

## 渠道月度用量

2026-12-15 核对[部分估算](../../model/channel_statement.go)、[核账明细](../../model/channel_finance_issues.go)、[经营分析界面](../../web/default/src/features/channels/components/dialogs/channel-finance.tsx)。客户净消费保留所有入账记录，预估利润和毛利率只使用已匹配的收入与采购成本。同月未结任务关联的补退差额一同排除。缺少可核算记录时金额留空。部分估算期间隐藏整月供应商对账差额，实际利润依据完整销售和供应商净账单。明细按原报表权限、月份和维度筛选，每页 50 组。旧日汇总混有异常时，只有留存日志与归档总额相符才拆分。缺失明细时按归档组排除，单条请求 ID 取决于日志留存。已通过 SQLite 和前端回归，生产历史覆盖率及大规模回放性能待验证。

2026-12-15 核对[渠道价格版本](../../model/channel_cost.go)、[保存事务](../../model/channel.go)、[价格历史界面](../../web/default/src/features/channels/components/drawers/channel-cost-editor.tsx)与[归档回归](../../model/channel_finance_test.go)。`cost_config` 顶层保留初始规则，`history` 追加完整汇率、折扣及模型规则，`revision` 配合数据库条件更新防止覆盖并发修改。整个配置上限 65,535 字节。首次启用默认覆盖可恢复历史。此后即时或预约调价从生效时刻持续到下一次调价，按北京时间零点补录或修改既有边界，同一时点最后一版有效。请求选渠时记录版本，异步任务按提交时段归集成本。归档按时段保留基价、次数、Token、积分及秒数，报表仅在对应时段被修订时重估已有快照。升级前缺少日志的已入账成本可能只能保留原值。回填已在 SQLite 验证，生产留存和跨库规模待验证。

2026-12-15 核对[历史任务成本](../../model/channel_finance.go)与[经营报表](../../model/channel_statement.go)。归档进度 3 修复旧任务分类，按留存日志恢复已归档快照的重估依据，既有销售额沿用原入账时间。可匹配的成功任务按最终额度除以当时销售倍率还原基价，再应用提交时段的采购汇率和折扣。补扣和退款只影响销售额，失败任务预估采购成本为零。缺少提交日志、任务或有效计价依据时，历史成本可能仍需核账。已用[独立 SQLite 日志库回归](../../model/channel_finance_test.go)，生产留存覆盖率待核实。

2026-12-15 新增[渠道采购配置](../../model/channel_cost.go)、[经营归档](../../model/channel_finance.go)和[月度对账](../../model/channel_statement.go)。[渠道选路](../../middleware/distributor.go)按渠道和请求模型 ID 取得成本快照。倍率采购使用分组前基价 × 采购汇率 × 独立或默认折扣。按次、秒、积分及四项每百万 Token 采购单价使用结算币种，已经包含折扣和汇率。销售金额按原客户净扣费折算。成本仅用于管理员经营报表。客户退款和供应商退款独立入账。异步任务提交和终态通过任务 ID 合并，终态结算与预扣相同时也归档实际用量。留存明细通过独立历史进度回填，新归档和既有月报共用事务。缺少快照的可恢复基价或 Token 明细按对应时段的采购规则估算。成本不完整时标注部分估算。供应商净账单按退款前金额减退款，全渠道实际毛利要求相关渠道均已录入。

入口为默认前端的[渠道编辑](../../web/default/src/features/channels/components/drawers/channel-cost-editor.tsx)、[经营分析与对账](../../web/default/src/features/channels/components/dialogs/channel-finance.tsx)和渠道页全渠道利润。核实依据为[本地 SQLite 回归](../../model/channel_finance_test.go)和[前端模拟测试](../../web/default/src/features/channels/__tests__/channel-finance.test.tsx)。存量数据完整性取决于保留日志，生产规模回填、真实供应商对账和其他数据库待实测。

管理员在渠道列表点击「已使用」可按北京时间自然月查看净消耗和模型 Token 明细。退款冲减入账月份。输入包含缓存，缓存命中和创建供单独查看。渠道测试不计入，Token 订阅的原始 Token 也不折算成金额。重置渠道累计值独立于月报。主节点按时间归档留存用量日志，保存汇总时一并持久化进度。关闭消费日志后的新请求直接写汇总。旧月份优先使用逐笔记录，同一渠道、模型及小时缺少消费明细时可用历史看板补充缓存统计。由应用发起的日志清理先归档再删除，数据库外部清理及 ClickHouse TTL 仍取决于归档进度。2026-12-08 已用独立 SQLite 日志库及本地界面测试核实，生产历史留存覆盖范围待实际部署核对。来源：[月度汇总](../../model/channel_monthly_usage.go)、[日志记录与清理](../../model/log.go)、[渠道月报弹窗](../../web/default/src/features/channels/components/dialogs/channel-monthly-usage-dialog.tsx)。

## 个人余额预警

新版个人资料按站点当前余额单位显示和编辑预警阈值，保存时转换回 `quota_warning_threshold` 内部配额。用户只修改其他偏好时保留已有阈值精度。结算后低于预警阈值的请求可以再次触发提醒。个人钱包和订阅预警使用同一通知事件限频，余额与订阅额度预警默认按用户在首次发送尝试起 24 小时内允许 1 次。其他通知类型默认 10 分钟内允许 2 次。`NOTIFY_LIMIT_COUNT` 和 `NOTIFICATION_LIMIT_DURATION_MINUTE` 仍可覆盖默认值。Redis 跨节点共享限频，内存模式按进程计数。2026-11-28 已核对模拟前端、并发限频、窗口到期和启动默认配置，线上配置待核验。来源：[个人预警设置](../../web/default/src/features/profile/components/tabs/notification-tab.tsx)、[结算预警](../../service/quota.go)、[限频实现](../../service/notify-limit.go)、[默认配置](../../common/init.go)。

## 管理员一键登录用户账户

新版用户管理在已启用的普通用户操作菜单提供「一键登录用户账户」。新标签页打开该用户的完整控制台，同一浏览器内已有站点标签页同步切换。管理员需重新登录才能恢复管理权限，独立浏览器或设备的会话继续有效。后端在同一个数据库事务内创建 15 分钟的用户会话、撤销发起切换的管理员会话并写入安全审计；后续控制台请求记录代登管理员 ID。现有 UserSession 自动迁移新增 `impersonator_id` 列。目标用户状态及角色须保持可代登才可继续使用该会话。2026-11-28 已通过本地 SQLite 路由测试、模拟 Chrome 流程和前端刷新回归测试；MySQL、PostgreSQL 和线上待部署验证。来源：[切换接口](../../controller/user_impersonation.go)、[事务和角色校验](../../model/user_impersonation.go)、[用户管理入口](../../web/default/src/features/users/components/data-table-row-actions.tsx)、[路由测试](../../router/user_impersonation_test.go)。

## 管理员管理用户 API 密钥

新版用户管理操作菜单允许管理员查看目标用户的密钥、创建普通 API 密钥，以及像普通密钥编辑页一样修改名称、分组、Auto 路由、有效期、额度、模型限制、IP 白名单和查询用户额度权限，并启用或停用密钥。列表只显示掩码，前端按每页 100 条读取，覆盖系统允许的完整用户密钥上限。创建成功后完整密钥只返回一次且响应禁止缓存。订阅和活动密钥可查看，不允许通过此界面修改。创建时继承目标用户当前分组并沿用普通密钥的无限额度语义。创建和修改使用高危操作限频，所有写操作记录管理员审计，密钥值不写入审计。编辑校验目标用户当前可用分组和额度边界，非 Auto 分组会清除 Auto 专属配置。更新仍通过 Token.Update 使密钥缓存失效。2026-11-28 已添加 SQLite 控制器回归用例，覆盖完整配置、显式 false、Auto 分组、无效分组、密钥脱敏和跨用户访问。当前环境缺少 Go 工具链，Go 测试未运行；新版前端生产构建及定向 Oxlint 已通过，完整类型检查被既有其他文件错误阻断。格式检查报告仓库中多处既有格式问题，其中包括本功能文件。MySQL、PostgreSQL 和线上验证待完成。来源：[管理员密钥控制器](../../controller/admin_user_token.go)、[用户路由](../../router/api-router.go)、[前端管理弹窗](../../web/default/src/features/users/components/dialogs/user-api-keys-dialog.tsx)、[回归测试](../../controller/admin_user_token_test.go)。

## 变更记录

源码级变更推送前需记录原因、范围、保留行为、验证、限制及提交和推送状态。来源：[AGENTS.md](../../AGENTS.md)、[上游同步日志](../../docs/upstream-sync-log.md)。

## 重试日志

2026-12-15 本地 SQLite 验证。普通中继、传统和插件任务提交在下一次尝试开始时将上一次可记录的失败写为内部类型 8。选路耗尽时保留最后一次渠道错误。个人、组织和 API Key 日志在分页前排除中间尝试，客户请求统计采用同一口径。平台管理员仍可按错误类型 5 查到全部渠道失败。历史类型 5 照常显示。线上日志开关、混合版本部署及其他数据库待核验。来源见[中继](../../controller/relay.go)、[日志模型](../../model/log.go)、[组织日志](../../model/organization_logs.go)及[回归测试](../../model/retry_log_test.go)。

## 使用日志的输入输出 JSON

使用日志记录经过白名单筛选的输入参数和输出元数据。新增参数时按字段和值类型选择性记录，保留用户关闭记录的能力。请求提示词、媒体地址、密钥和生成内容不进入该摘要。管理员和用户视图使用同一份脱敏摘要。2026-11-24 已核对[后端实现](../../model/call_io_log.go)和[回归测试](../../model/call_io_log_test.go)。线上版本尚未独立核对。

新版通用使用日志的详情使用右侧抽屉。请求轨迹标签集中展示可独立展开的输入、输出 JSON，以及基于现有日志字段生成的请求元数据。管理员保留请求审计和原始数据标签。上下条切换以打开详情时的同页结果为准。2026-11-24 已核对[通用日志列表](../../web/default/src/features/usage-logs/components/usage-logs-table.tsx)、[详情组件](../../web/default/src/features/usage-logs/components/dialogs/details-dialog.tsx)及[请求轨迹](../../web/default/src/features/usage-logs/components/dialogs/request-trace-panel.tsx)，并在本地模拟数据中验证。线上版本尚未核对。

Token 明细的总量按不重叠的上游用量口径计算。Anthropic 的输入、输出与独立缓存读写相加，OpenAI 风格的缓存属于输入子集时只算输入加输出。缓存写入 TTL 子项不重复累加。OpenAI Chat Completions 转 Anthropic Messages 时，`input_tokens` 扣除缓存读写后再分别填入 Anthropic 缓存字段。流式首包若尚无上游 usage，则 `message_start.input_tokens` 为 0，避免把含缓存的本地估算报成未缓存输入。最终 usage 在 `message_delta` 中提供。成功结束的流要调用幂等 finalizer，以便在上游未发送 `finish_reason` 时结束仍打开的内容块并补发 `message_delta`、`message_stop`。失败流不合成成功终止事件。2026-11-26 已核对[响应转换](../../relaykit/relayconvert/internal/oai_chat/to_claude_messages_resp.go)、[回归测试](../../relaykit/relayconvert/internal/oai_chat/to_claude_messages_resp_test.go)和[转换黄金样例](../../relaykit/relayconvert/testdata/golden/stream/openai_to_claude.golden.json)。流尾收束由 [OpenAI relay handler](../../relay/channel/openai/helper.go) 调用。2026-11-26 使用本机缓存的 Go 1.26.10 离线通过了 11 个定向转换用例和 [Claude 流收尾用例](../../relay/channel/openai/claude_stream_test.go)。整包测试遇到 Responses 请求测试的编译错误及 OpenAI Responses 流生命周期测试的断言失败。

2026-11-26 对线上 `/v1/messages` 使用 `cache_control.type=ephemeral` 和稳定长前缀重复发起请求。`deepseek-v4.1-flash` 与 `doubao-seed-2-1-pro` 在非流式响应及流式 `message_delta` 均观察到 `cache_read_input_tokens > 0`。`glm-5.3` 的非流式响应也观察到缓存读取。命中样本中的 `input_tokens`、`cache_read_input_tokens` 与 `cache_creation_input_tokens` 之和等于响应内的 `billing_usage.openai_usage.prompt_tokens`。

`glm-5.3` 的流式样本生成了文本，但 `message_delta` 中的 `cache_read_input_tokens` 和 `output_tokens` 均为 0，需核对实际渠道和上游原始 SSE 才能定位原因。`doubao-seed-2-1-lite` 的两种模式本轮均为 `cache_read_input_tokens=0`。四个模型的线上样本均为 `cache_creation_input_tokens=0`，非零写入仍待覆盖。

2026-11-26 用户切换 `glm-5.3` 上游渠道后，使用同一稳定长前缀复测线上 `/v1/messages`。非流式重复请求和两次流式 `message_delta` 均命中缓存，典型样本为 `input_tokens=19`、`cache_read_input_tokens=10816`、`cache_creation_input_tokens=0`、`output_tokens=3`，输入字段合计与 `billing_usage.openai_usage.prompt_tokens=10835` 一致。流式两次都有文本、`message_delta` 和 `message_stop`，`message_start` 的用量仍为 0。另一组流式样本有一次缓存读取为 0，仍正常返回非零输出用量。测试表明渠道切换后旧的流式用量异常未复现。公开响应无渠道标识，管理员日志查询未授权，旧渠道原始 SSE 和两次实际路由仍待核对。

2026-11-26 用户再次切换 `glm-5.3` 渠道后，沿用上一轮测试前缀请求线上 `/v1/messages`，两次非流式与两次流式均返回 HTTP 200。首次非流式 `input_tokens=595`、`cache_read_input_tokens=10240`，重复非流式和两次流式 `message_delta` 都为 `input_tokens=0`、`cache_read_input_tokens=10835`。每条最终用量的输入三项之和都与 `billing_usage.openai_usage.prompt_tokens=10835` 一致。两次流式分别返回 `output_tokens=2` 和 `15`，均有文本、`message_delta` 和 `message_stop`。`message_start` 用量仍全部为 0，本轮也未观察到非零缓存写入。该结果来自网关响应，实际路由渠道和上游原始 SSE 仍需日志确认。

2026-11-26 用户确认，`glm-5.3` 渠道 1 配置为火山类型，渠道 3 是从渠道 1 切换为 OpenAI 类型后复测的配置。渠道 1 非流式样本有缓存读取，流式样本的最终缓存读取和输出用量为 0。渠道 2、3 的非流式和流式复测均有正确拆分缓存的样本。渠道 1 的 Base URL、出站请求和原始上游 SSE 仍待核对。

2026-11-26 核对[火山方舟 Chat API](https://docs.volcengine.com/docs/ark/chat-api?lang=zh)与[火山适配器](../../relay/channel/volcengine/adaptor.go)。普通火山路径将 `/v1/messages` 转发为 Chat Completions，现在会保留 `stream_options.include_usage=true` 来请求上游在流尾提供用量。特殊 Base URL 按原生 Messages 处理。共享 OpenAI 流处理器在上游省略 usage 时，从实际收到的文本和工具调用估算输出，工具调用估算计入总量。缓存读取和写入的准确值依赖上游实报。[请求](../../relay/channel/volcengine/adaptor_test.go)和[流响应](../../relay/channel/openai/claude_stream_test.go)定向回归已通过。渠道 1 使用的具体分支、可能存在的空或部分 usage 对象、以及修复后的线上表现仍待复测。

对账中心按北京时间（UTC+8）的自然月核对个人或组织账务，单次最多 12 个月。按日、按模型的明细沿用同一账户和入账时间范围，可进入使用日志。组织成员月度额度在每月 1 日 UTC 00:00（北京时间 08:00）重置。管理员可查看自己的账单，或按用户名、邮箱和精确用户 ID 代查个人账单。组织账单仅限成员状态有效的组织所有者或管理员。2026-12-01 核对[账单接口](../../controller/billing_reconciliation.go)、[日志范围](../../model/billing_export_usage_logs.go)、[默认对账页](../../web/default/src/features/billing-exports/index.tsx)和[组织额度月份](../../model/organization.go)。

个人人民币充值实付读取归属该用户及订单的已核实付款记录，以付款时间入账。钱包到账取资金流水，可按商户订单号在同一行核对实付与到账。支付退款按每次登记的时间、金额单列。余额购买订阅读取订单生成时保存的实扣额度。缺少凭证的旧订单仅列待核实笔数。钱包展示金额按账单的额度基数和汇率换算，其他币种、订阅 Tokens 和原始额度分别汇总。2026-12-01 已以 SQLite 回归核对活动充值、跨月退款及余额购买订阅。见[账单取数](../../model/billing_export_data.go)、[资金回归](../../service/billing_export_funds_test.go)和[总览与流水](../../pkg/billexport/overview.go)。

预览、翻页和从预览生成文件共用账户、账期、截止时间、显示单位及汇率。异步任务记录发起人，执行时复核权限。导出支持简体中文和英文，旧任务默认英文。L0 PDF、L1 Excel、L2 资源 CSV 和 L3 模型用量 CSV 文件保留七天，过期后保留任务和账期记录，用户可按原条件重新生成。升级前已清理的记录无法恢复；重生成以届时仍保有的账务和用量记录为准。用量按批次读取，25,000 条上限针对聚合组，财务流水及压缩归档另有上限。2026-12-01 核对[预览快照](../../service/billing_export_preview.go)、[归档与历史](../../model/billing_export.go)及[路由回归](../../router/billing_reconciliation_test.go)。生产数据库及大规模账期的耗时仍待验证。

异步任务按任务 ID 关联提交日志与结算日志。后端在差额记录中保存 `pre_consumed_quota` 和 `actual_quota`，日志自身的额度是差额。无差额时既有通用结算仍只写服务日志。新版抽屉按记录类型显示这些金额。2026-11-24 已核对[后端任务计费](../../service/task_billing.go)和[详情组件](../../web/default/src/features/usage-logs/components/dialogs/details-dialog.tsx)。

新版模型详情和通用使用日志共用阶梯文案，优先展示可解析的计费条件。日志匹配继续读取原始档位名，复杂条件只展示能可靠从现有详情推导出的信息。2026-11-24 已核对[展示逻辑](../../web/default/src/features/pricing/lib/tier-display-label.ts)，并用本地模拟数据验证两个入口。线上版本尚未核对。

## 组织管理、转入重试与操作记录

2026-12-08 核实。默认控制台的「管理员 → 组织总览」限超级管理员跨组织查询与封禁、解封。平台视图仅提供组织密钥元数据。组织级状态和审计在同一事务内更新。组织密钥鉴权与新预扣执行时读取组织状态；已有预扣的结算、退款和先前订单的到账保留。解封沿用密钥本身的状态。历史使用日志优先采用已记录的组织 ID，旧记录可用留存的密钥归属补充，无法定位的归属显示未知。来源：[组织鉴权](../../middleware/auth.go)、[组织状态和额度](../../model/organization.go)、[平台管理接口](../../controller/platform_organization.go)、[路由回归](../../router/platform_organization_test.go)。本地 SQLite 和默认前端已验证，生产数据库与集群部署尚未验证。

2026-12-02 核对默认前端、组织接口与 SQLite 回归。组织成员月限额按 UTC 月重置，组织对账按北京时间（UTC+8）的自然月切分。组织管理员和所有者可查组织操作记录，普通成员的密钥与使用日志仅限本人。管理操作与操作记录在同一事务提交，操作记录从上线起产生。资金转入以组织、转出用户及请求标识去重，同标识同金额可安全重试，金额冲突会拒绝；旧客户端可省略请求标识。钱包和密钥列表显式传分页时返回带总数的页，保留旧客户端的数组响应。默认控制台按当前标签加载明细。生产集群和外部数据库本次未实测。

来源：[组织钱包与密钥](../../model/organization_token.go)、[管理操作记录](../../model/organization_activity.go)、[组织接口](../../controller/organization.go)、[组织管理页面](../../web/default/src/features/organizations/index.tsx)。

2026-12-08 本地验证。组织创建时仍继承创建人的主分组。超级管理员可在组织总览维护默认分组、额外分组和组织专属模型倍率。修改默认分组会在事务内迁移原默认组的密钥，撤销额外分组后该组的密钥需重新选组。组织模型倍率优先于分组通用模型倍率，允许显式的零倍率；成员的个人倍率不参与组织扣费。模型广场按当前工作区取价，异步任务按提交时的计费快照重算。已核对本地 SQLite、浏览器及回归用例，未核对线上部署与外部数据库。来源：[组织授权](../../model/organization_routing.go)、[价格解析](../../service/organization_pricing.go)、[成员价格](../../controller/organization_routing.go)、[路由回归](../../router/platform_organization_test.go)。

## 工单已读、自动关闭与回复提醒

2026-12-02 核对。工单详情查询只读。默认控制台在当前标签页显示指定工单消息后，按用户或管理员视角确认已读；新到的消息保留未读。回复可带请求标识以便网络失败时重试。自动关单写入前复核用户最近回复和截止条件。管理员公开回复在消息事务内登记邮件任务，后台使用站点邮件配置通知用户当前绑定邮箱。内部备注和已有历史消息不会产生通知。邮件含工单号和登录查看链接，正文留在站内。SQLite 和模拟邮件发送器已验证，生产邮箱收件尚未验证。

来源：[工单服务](../../service/ticket.go)、[超时关闭](../../model/ticket.go)、[回复邮件](../../service/ticket_reply_email.go)、[工单页面](../../web/default/src/features/tickets/index.tsx)。

## 豆包 SeedAudio 原生接口与时长结算

2026-12-03 核对。豆包任务插件 1.7.0 为 `doubao-seed-audio-1.5` 和方舟版本 `doubao-seed-audio-1-5-261128` 提供同步音频生成。`POST /api/v3/contents/generations` 和加 `/doubao` 前缀的地址共用同一处理流程。方舟返回的 `usage.duration_ms` 除以 1000 得到任务定价字段 `audio_seconds`，保留小数；`audio_task` 可区分生成、参考生成、分轨和翻配。无指定输出时长时按任务上限预扣，普通任务 360 秒、分轨合计 2160 秒，收到有效用量后结算。实际销售单价由站点配置。已验证模拟上游和本地路由，线上权限、价格和真实生成仍待部署验证。

来源：[方舟音频 API](https://docs.volcengine.com/docs/zh/ark/generate-audio-api.md)、[方舟模型清单](https://docs.volcengine.com/docs/zh/ark/model-list.md)、[豆包插件](../../plugins/tasks/doubao/plugin.js)、[计费回归](../../plugins/seed_audio_test.go)。

2026-12-03 按[方舟模型定价](https://docs.volcengine.com/docs/zh/ark/model-pricing.md)核对 SeedAudio。1.7.1 从已校验的参考视频素材派生布尔字段 `has_reference_video`，保持既有 `audio_task` 取值。参考生音频含视频为 6 元/分钟，无视频及文生音频为 1 元/分钟，视频翻配为 4 元/分钟，分轨为 0.35 元/分钟。最终时长结算沿用预扣时的素材分类。汇率和销售倍率由各站点确定。见[四档表达式回归](../../plugins/seed_audio_test.go)，未修改生产价格。

2026-12-03 国内站按运营方确认的 1 美元 = 1 元定价，上述人民币分钟单价可直接用作该站任务表达式的基础价格。默认模型广场在卡片展示当前分组的分钟价区间，在详情按分组列出五种任务场景。价格取自后台表达式和有效倍率。见[分钟价格解析](../../web/default/src/features/pricing/lib/seed-audio-pricing.ts)及[场景回归](../../web/default/src/features/pricing/lib/seed-audio-pricing.test.ts)。已用模拟定价完成浏览器核验，生产配置和部署未核验。

2026-12-03 后台 SeedAudio 任务定价与广场共用五种任务场景。参考生音频按是否含参考视频分两行，管理员填写每分钟单价及可选固定费。旧四行的参考价在两个新场景初始相同，已有分档表达式则分别回显。来源：[后台编辑器](../../web/default/src/features/system-settings/models/seed-audio-pricing-editor.tsx)、[编辑与重开回归](../../web/default/src/features/system-settings/models/task-usage-pricing-editor.test.tsx)。已在本地以表格生成的表达式核验 Go 引擎计算，生产部署尚未核验。


## 渠道级响应模型名

2026-12-04 核对。默认前端的渠道额外设置可单独启用「响应模型名使用请求名」。每次重试采用当次渠道的配置。模型映射继续决定发给上游的请求名，回包只在客户端输出位置替换 Chat、Responses 和 Messages 协议的模型字段。已观察到的上游回显与对外名称在管理员诊断中分开记录。流式按分片处理，Responses 文本增量保持直通。已完成本地协议回归和内存写出基准，线上端到端延迟尚未测量。

来源：[输出策略](../../relay/common/client_response_model.go)、[写出与诊断回归](../../relay/channel/openai/client_response_model_test.go)、[渠道设置](../../web/default/src/features/channels/lib/channel-form.ts)。

## 异步任务轮询容错

2026-12-16 核对。单任务与批量轮询按任务分别处理 HTTP 404。提交后前 60 秒按原周期查询原上游 ID，满 60 秒后连续 3 次 404 才判失败并走既有退款流程。其他响应或网络错误打断连续计数。HTTP 410 和上游明确失败仍直接进入终态。管理员可在任务日志中查看累计 404 次数、最近时间及脱敏摘要，任务恢复后仍可查看。使用本地模拟中转、Doubao 插件和 SQLite 验证了恢复路径，真实中转的 404 原因和持续时间待线上核验。见[轮询入口](../../service/task_polling.go)、[计数与脱敏](../../service/task_polling_404.go)、[退款与恢复回归](../../service/task_polling_404_test.go)、[任务日志权限](../../controller/task.go)。

## 异步任务退款回归范围

2026-12-04 核对。[任务轮询](../../service/task_polling.go)在首次进入失败终态后按结算结果处理退款，过时的重复批量轮询由状态条件更新拦截。[退款实现](../../service/task_billing.go)在资金来源退还失败时保留额度，后续可以显式重试。轮询入口没有调用已失败退款的定期补偿扫描。SQLite 下已验证候选过滤、重复轮询只退款一次、资金恢复后显式重试，见[回归用例](../../service/task_polling_test.go)。生产环境是否存在待处理记录未核验。

2026-12-04 核对个人 API 密钥的 Auto 分组权限。密钥编辑器保存自定义顺序时按密钥所属账号的主分组和额外授权校验；即使分组没有向全站开放，也可以授权给单个用户加入自定义顺序。继承全局 Auto 时仍只取全局顺序中有权限的分组。请求时按当前授权再次过滤，撤权后旧密钥也会排除该组。组织密钥使用组织自身分组。来源：[个人密钥](../../controller/token.go)、[请求路由分组](../../service/group.go)、[授权与撤权验证](../../controller/token_auto_groups_test.go)。已验证本地 SQLite，线上未核验。

## Responses 断连结算

2026-12-04 本地核验。原生 Responses 流先采集上游终帧用量，再写给下游。客户端取消或写入失败时，在配置的断连等待窗口内继续读取上游；收到真实用量后沿原结算入口处理一次。计量请求缺少实报时，消费日志注明待对账，并记录管理员字段 `admin_info.usage_reconciliation_required`。Token 套餐释放估算预扣，按次钱包规则和独立计价的工具费沿用原规则。线上渠道实际返回率及历史金额待上线后按上游请求 ID 核验。来源：[Responses 流处理](../../relay/channel/openai/relay_responses.go)、[等待窗口](../../relay/helper/stream_scanner.go)、[结算](../../service/text_quota.go)、[回归用例](../../relay/channel/openai/relay_responses_billing_test.go)。

## Responses 多渠道归属与后台结算

2026-12-04 核对。需要持久化的原生响应按用户、组织、平台 Key、渠道和上游凭据定位。后台响应返回前登记预扣快照，集群轮询与用户 GET 分离。无法确认已执行多少财务更新时进入人工核对，避免重复扣款。其他类型的上游继续承担普通生成；兼容网关的管理端可显式配置原生能力。已用模拟服务和 SQLite 检验，生产供应商的版本和留存期仍需按实际部署确认。见[接口和维护说明](../../docs/responses-api.md)、[路由回归](../../router/native_responses_test.go)、[轮询和余额回归](../../controller/response_polling_test.go)。

## 百炼 HappyWan 视频计费

2026-12-08 核实。内置 Alibaba Bailian 1.4.3 为 `happywan` 和 `happywan-prime` 提供分辨率分档的输入、输出视频秒价。百炼的 `usage.duration` 是总时长；任务定价字段 `seconds` 只记录生成视频秒数，`input_video_seconds` 单独记录参考视频秒数。自动生成时长和未知参考视频时长分别按 45 秒预扣。百炼回传有效分项后更新对应预估。旧 Wan3 仍用合计秒数。渠道使用与业务空间、地域匹配的 Base URL 和密钥。文档对延长任务的素材组合有两种描述，目前按参数表限定仅参考视频，混合素材延长尚未实测。已验证本地模拟响应，线上生成和站点销售单价待部署确认。

来源：[百炼 API](https://docs.bailian.console.aliyun.com/zh/model-studio/happywan-video-generation-api-reference)、[官方定价](https://help.aliyun.com/zh/model-studio/model-pricing)、[插件](../../plugins/tasks/alibaba/plugin.js)、[回归测试](../../plugins/alibaba_happywan_test.go)。

## 2026-12-08 - Personal sessions, scoped dashboard access and audit

The platform and personal audit pages default to all recorded events and share the localized event summary. The API logs allowlisted numeric object IDs and selected business commands. Older events are rendered from their stored action, route and metadata. Missing historical targets and field changes cannot be reconstructed. Sources: [event formatter](../../web/default/src/features/audit-logs/event.ts) and [request audit](../../middleware/audit_requests.go). Verified 2026-12-08 on the local SQLite preview.

The personal workspace exposes Audit Logs under Account & Support alongside Profile. Both links follow the same sidebar visibility setting. Verified in the local desktop and mobile preview on 2026-12-08. Sources: [navigation](../../web/default/src/hooks/use-sidebar-data.ts), [sidebar visibility](../../web/default/src/hooks/use-sidebar-config.ts).

The profile security area lists active login devices and permits revoking one session or every other session. Named dashboard access tokens expire and receive one or more of four independent grants: personal usage read, personal API-key list, personal API-key management, and full API-key reveal. They never grant organization or administrator routes, and supplying an organization workspace is rejected. The existing single access token remains separately revocable for compatibility. Personal audit logs are restricted on the server to the signed-in user's events and may be filtered by token fingerprint. Historical requests made before bearer normalization remain discoverable with that token. Full key values are shown once when the scoped token is created.

Sources: [dashboard session handling](../../controller/auth_session.go), [scoped credential model](../../model/user_access_token.go), [scope map](../../service/panel_token.go), [authentication](../../middleware/auth.go), [personal audit filtering](../../controller/audit_log.go), [profile security UI](../../web/default/src/features/profile/components/session-access.tsx). Verified 2026-12-08 with SQLite local HTTP acceptance, frontend typecheck/build, targeted lint and three existing audit UI tests. Historical User-Agent values cannot be reconstructed. Production DBs and live deployment remain unverified.

## Waffo Pancake 钱包充值查单

海外充值凭证（2026-12-09）：已付款的 Waffo Pancake 订单按下单店铺、商户单号和唯一的成功付款关联，用商户身份即时读取单笔付款的 `invoiceToken`，只返回官方发票页，用户在页内下载 PDF。旧单没有店铺快照时使用当前配置的店铺。Stripe 凭已保存的 Invoice ID 优先取 PDF，没有 PDF 时打开托管发票页。此入口不产生国内累计开票额度。来源为 [Waffo 单笔发票文档](https://docs.waffo.ai/guides/invoices)、[上游查询](../../service/waffo_pancake_invoice.go)和[充值凭证接口](../../controller/topup_invoice.go)。已用模拟渠道核实，真实历史订单匹配情况待部署验证。

2026-12-09 核实。Waffo 的收银台有效期与付款终态是两个独立事实。主节点分批用下单人、店铺和商户订单号核验生产环境的一次性订单及付款，历史订单没有会话 ID 时也参与。成功付款必须匹配金额和币种，且没有退款或相互矛盾的记录。取消订单须同时排除成功和在途付款。带本地会话 ID 的新订单还处理已验签、明确没有生成订单的会话过期通知。只有由此确认过期的订单可以接收迟到的有效付款通知，复用个人或组织钱包原有的幂等事务。生产钱包查单不采用测试环境付款。收银台超时但证据不足时显示「付款待核验」并重查。

来源为[官方商户查询](https://docs.waffo.ai/api-reference/endpoints/graphql/orders-and-payments)、[客户身份作用域](https://docs.waffo.ai/api-reference/endpoints/auth/customer-endpoints)、[回调](https://docs.waffo.ai/guides/webhooks)、[查单](../../service/waffo_pancake_reconciliation.go)和[调度](../../controller/waffo_pancake_reconciliation.go)。历史订单缺少店铺快照时只能使用当前配置的店铺，查询不到无法推定未付款。真实商户权限和历史数据需部署后验证。

## Vidu MV 成功任务按积分对账

2026-12-10 核实，旧实现将调用方的 `audio_seconds` 用于预扣，完成钩子只返回 `credits`，使用秒价表达式的任务会沿用初始时长。现以 60 秒音频估算预扣，按最终积分折算回原表达式的 `audio_seconds` 结算。MV 1.0 的标准/高品质以及对口型消耗按 [Vidu 价格页](https://platform.vidu.cn/pricing) 与 [MV 文档](https://platform.vidu.cn/docs/api-reference/solutions/entertainment/one-click-ai-mv) 核对。MV 2.0 的 1080p 基准沿用本站原模拟定价 25/28 积分每秒，公开价格表本次仅查到 720p 的 21/24。已有秒价表达式继续生效，积分核账信息供管理员查看。仅本地模拟验证，尚未核对真实付费订单。来源见[插件](../../plugins/tasks/vidu/plugin.js)、[现有价格示例](../../web/default/mock/server.mjs)及[详细计算示例](../../docs/vidu-model-parameters.md#mv-按秒结算与后台配置)。

2026-12-10 根据线上后台截图修正[任务定价表](../../web/default/src/features/system-settings/models/task-usage-pricing-editor.tsx)。[插件元数据](../../plugins/tasks/vidu/plugin.js)按分辨率限定可选条件；MV 1.0 可直接设置五档，MV 2.0 可设置八档。仅核账的布尔字段不参与表格展开。表达式仍为保存格式，已有分辨率价格与模型继承价在打开表格时按适用档位回显。已在本地组件验证读写、重开及计价结果，生产配置由运营方维护。

## Vidu 一次性解说剧与短剧

2026-12-10 按 Vidu 官方接口文档扩展既有 Vidu 插件，新增 `agent-explain-comic-1.0` 与 `agent-short-play-1.0`。两者复用同一渠道 API Key，提交后由网关按任务 ID 轮询并代理最终视频。短剧只实现一次性创建、查询和成片交付，不包含分镜重生成或重新合成。请求支持清晰度、比例和质量，短剧额外提供请求时长，剧本字符上限 20,000,000；上游提交 JSON 限制为 20 MiB。2026-12-11 的最低成本真实任务确认短剧创建和查询均需 `Bearer`，已修正插件及回归断言；解说剧仍使用 `Token`。2026-12-10 按用户确认加入基于实际积分的每秒结算。来源：[解说剧 API](https://platform.vidu.cn/docs/api-reference/solutions/narrated-drama/one-click-narrated-drama)、[短剧 API](https://platform.vidu.cn/docs/api-reference/solutions/narrated-drama/short-play)、[插件实现](../../plugins/tasks/vidu/plugin.js)及[回归测试](../../plugins/vidu_narrative_test.go)。

2026-12-10 按运营方确认的分辨率定价映射，两个剧本模型改为记录 `billable_seconds` 并按实际完成 `credits` 结算。分辨率 720p/1080p 对应解说剧 20/25 credits/秒、短剧 28/58 credits/秒。后台输入和模型广场展示站点货币/秒价格，定价表达式按分辨率分档；客户使用日志仅显示计价秒数等必要事实，Vidu 积分和实报标记保留在管理员审计明细。提交时按短剧请求时长预扣，自动时长及解说剧按约 400 字/分钟估算，成功后实际积分覆盖估算秒数并走任务差额结算。请求中的质量字段被约束为与分辨率匹配。该规则不作用于原 Vidu 模型。400 字/分钟仅作为预扣估算，尤其用于解说剧时并非独立核实的官方承诺；最终结算以有效实际积分为准。来源：[Vidu 官方短剧 API](https://platform.vidu.cn/docs/api-reference/solutions/narrated-drama/short-play)、[用户提供的定价截图](../../docs/vidu-model-parameters.md#官方定价)、[插件](../../plugins/tasks/vidu/plugin.js)、[任务日志可见性](../../service/task_billing.go)、[后台定价编辑器](../../web/default/src/features/system-settings/models/task-usage-pricing-editor.tsx)。

2026-12-10 增补 [Vidu 模型参数说明](../../docs/vidu-model-parameters.md)，记录 `agent-mv-1.0`、`agent-mv-2.0`、`agent-explain-comic-1.0` 和 `agent-short-play-1.0` 的公开请求字段、网关校验与默认值、请求示例、计价专用的 `audio_seconds`、`/v1/video/generations` 与 `/v1/responses` 入口差异，以及任务查询路径。文档参数以当前插件实现复核，未做真实 Vidu 上游请求。

2026-12-10 根据用户提供的 Vidu 价格页截图记录积分费率和编辑项目。当前实现的具体积分换算、货币/秒定价、预扣估算及差额结算见本节前述补充。独立编辑接口仍未接入。来源：[Vidu 价格页](https://platform.vidu.cn/pricing)、[插件实现](../../plugins/tasks/vidu/plugin.js)及[参数文档](../../docs/vidu-model-parameters.md)。

## Vidu 广告成片

2026-12-10 核对。电商成片按 1080p 定价，剧集广告按 720p 标准、720p 快速、1080p 标准定价。采用用户确认的 40、34、21、85 积分/秒，按提交时的积分率、客户价格表达式和倍率结算最终查询的积分。成功回报缺少有效用量则保留预扣并在任务私有插件状态标记待核账。剧集广告使用同一渠道 Key，创建使用 Bearer、查询使用 Token。Go 运行时、模拟用量与广场详情已验证，真实付费任务及线上配置仍待验收。来源为[参数文档与官方接口链接](../../docs/vidu-model-parameters.md#电商成片与剧集广告)、[插件](../../plugins/tasks/vidu/plugin.js)和[测试](../../plugins/vidu_ad_test.go)。

## Vidu 视频复刻与通用成片

2026-12-10 在既有 Vidu 插件中增加 `agent-video-replicate-1.0` 和 `agent-general-film-1.0`。复刻请求直接传 Vidu 可访问的 HTTP(S) 视频 URL，网关不接收 Base64 源视频；按秒定价时固定按 60 秒预扣，旧调用方传入的 `video_seconds` 被忽略。成功后按有效的上游 credits 多退少补，缺少有效积分则保留预扣，任务失败退回预扣。复刻预估积分率按 540p/720p/1080p 为 12/16/20 credits/秒。通用成片通过一键生成接口创建并轮询，不调用片段编辑或独立重新合成接口；预扣按 40 credits/秒估算，不另计合成费，成功后按有效上游 credits 结算。两个模型复用 Vidu 渠道凭据、任务轮询和 artifact 交付。通用成片签名视频 URL 有效期不足 3 分钟，当前网关代理交付但不持久化视频副本。参数、URL-only 输入、货币/秒配置和预扣/结算口径见[参数说明](../../docs/vidu-model-parameters.md)。来源：[Vidu 复刻 API](https://platform.vidu.cn/docs/api-reference/solutions/general/one-click-trending-replicate)、[Vidu 价格页](https://platform.vidu.cn/pricing)、[插件](../../plugins/tasks/vidu/plugin.js)和[插件回归测试](../../plugins/vidu_narrative_test.go)。该实现截至 2026-12-10 未对真实 Vidu 渠道发起付费任务，官方返回体的实际字段差异及生产端签名 URL 可用性仍需部署后验证。

## Vidu 任务模型统一按积分定价

2026-12-15 按用户反馈核对 [公开价格接口](../../controller/pricing.go) 和 [广场卡片](../../web/default/src/features/pricing/index.tsx)。管理员填写的模型说明属于公开文案，即使含 Vidu 或“生数”也完整返回。插件标识、图标和标签沿用原过滤规则。修复前线上 `viduq4-preview` 的描述为空，[定向测试](../../controller/solution_pricing_test.go)已复现并验证修复，部署后的线上展示待核实。

2026-12-10 按用户确认的方式，将八个 Vidu 解决方案任务模型的默认表达式统一为 `credits × 0.05`。任务插件定价表对每个模型只提供一个每积分售价输入；分辨率、品质和模式仅保留为用量及请求事实。提交时按请求档位估算积分预扣，成功后使用任务快照里的客户积分单价和倍率按实际 `credits` 结算。原有秒价表达式仍可由运行时处理，已保存的线上价格需要运营方在模型定价页逐模型改为积分单价。模型广场和详情按任务示例积分/秒折算客户货币/秒显示，不展示上游插件品牌和积分字段，同时保留管理员在模型基本信息中配置的供应商名称、图标及可用供应商数量。八个模型的标题沿用模型广场通用命名规则，使用配置的开发者/供应商名称加模型 ID。2026-12-10 核对插件 schema、默认表达式、前端定价渲染、公开用量过滤及模拟 catalog；前端定向测试与 typecheck 通过。已用缓存的 Go 1.26.10 验证 Vidu 插件、服务、公开价格投影和控制器构建。未执行线上配置、真实付费调用或部署。来源：[插件](../../plugins/tasks/vidu/plugin.js)、[内置表达式](../../setting/billing_setting/builtin_billing.go)、[定价编辑器](../../web/default/src/features/system-settings/models/task-usage-pricing-editor.tsx)、[价格展示](../../web/default/src/features/pricing/lib/dynamic-price.ts)和[参数说明](../../docs/vidu-model-parameters.md)。

## Vidu 实际响应文档记录

2026-12-11 在本地网关通过同一段 15 秒 MP3 对 MV 1.0 与 MV 2.0 各完成一次真实上游任务。实测 MV 1.0 540p 标准关闭对口型返回 114 credits，MV 2.0 720p 演绎返回 399 credits；两者都折算为 19 计价秒，网关代理取片均为 `200 video/mp4`。用户侧任务查询不暴露 credits；管理员账单审计在 `admin_info.vidu_usage_facts` 保留实际用量。`docs/vidu-model-parameters.md` 增加了脱敏响应示例、两种视频 API 的状态映射、错误结构、代理取片说明和实测结算记录。之后有新的真实任务响应时，按日期补记字段和状态，签名 URL 与凭据不得写入文档。来源：[参数文档](../../docs/vidu-model-parameters.md)、[公开任务投影](../../relay/public_video_task.go)、[任务响应 DTO](../../dto/task.go)、[视频任务转换](../../relay/channel/task/jsplugin/adaptor.go)及[插件状态转换](../../plugins/tasks/vidu/plugin.js)。本次实测结果限于这两条成功任务，其他模型和失败任务的上游计费仍需独立核验。

2026-12-11 按用户要求将交付客户的 [Vidu 参数文档](../../docs/vidu-model-parameters.md)统一为 `/v1/videos` JSON 工作流，仅描述 OmniRouters 暴露的创建、轮询和代理取片接口。八个模型分别列出参数、限制和请求示例，另附统一响应结构、状态说明和错误示例。文档内容对照当前 `/v1/videos` 插件适配、任务响应 DTO 与公开视频错误过滤逻辑核验。没有在客户文档中列出其他创建接口、请求格式、上游接口或内部计费实现。短剧空素材被上游拒绝以及短剧代理样本 403 等实测限制如实记录。

## Vidu 通用成片实际积分结算

2026-12-11 的一条真实 `agent-general-film-1.0` 任务以 10 秒、1080p 默认值成功完成。上游任务记录回报 `credits: 290`，视频片段合计 10 秒并带有一条成功合成记录。实际调用只创建并轮询一键生成任务，没有调用编辑或独立重新合成接口。旧实现按 40 credits/秒加 1 credit 合成费计算为 401，并已将该条测试任务按 ¥20.05 结算。修正后预扣估算只按请求时长 × 40 credits/秒计算，不再加入 1 credit 合成费；成功任务仍优先按有效上游 `credits` 结算，折为 `credits / 40` 个兼容计价秒。缺少或无效积分时保留预扣并标记待核账，明确返回零时按零结算。网关时长下限同步从 1 秒调整为上游实际要求的 10 秒，实测代理 HEAD 为 `200 video/mp4`。原任务按实收 401 与实报 290 相差 111 credits，其中 1 credit 是不适用的独立合成费假设，另 110 credits 的差异仍无法由单条样本解释。历史扣费未调整，是否返还需另行处理。来源：[参数文档与实测记录](../../docs/vidu-model-parameters.md#实际请求与返回记录)、[Vidu 插件](../../plugins/tasks/vidu/plugin.js)、[回归用例](../../plugins/vidu_narrative_test.go)。该结果仅代表一条 10 秒任务，其他档位的 credits 规则仍待真实样本核对。

2026-12-11 GHCR 工作流的插件元数据预检发现，usageSchema 的 `pricingDisplay: "audit"` 只接受布尔值，而通用成片把数值型 `compose_count` 标记为 audit，导致插件注册失败。审计事实调整为布尔字段 `compose_recorded`，表示上游是否回报成功合成记录，不参与计费。来源：[字段校验](../../pkg/jsplugin/registry.go)、[Vidu 插件](../../plugins/tasks/vidu/plugin.js)及[回归用例](../../plugins/vidu_narrative_test.go)。

## Vidu 其余五个模型真实调用

2026-12-11 通过本地 Vidu 网关分别成功运行剧集广告、电商成片、短剧成片、视频复刻和解说剧，各一次。调用档位按最低预估费用选择。成功回报分别为 68、232、56、35、360 credits；广告、短剧和复刻的计价秒数分别为 3.238、5.8、2、2.917 秒，解说剧一汉字样本实际生成 18 秒。四条任务代理成片检查返回 `200 video/mp4`；短剧查询返回结果 URL，但完成后延迟检查内容代理为 403，需保留为交付链路待核实项。剧本通用任务要求顶层 `prompt`、参数位于 `metadata`，短剧上游拒绝空 `assets`。对照短剧官方文档，修复创建和查询请求均用 `Bearer` 鉴权，解说剧保持 `Token`。解说剧 1200 字请求因本地额度不足在上游提交前被拒；文档的 1200 字是拆分阈值，不是最低长度，故成功低成本验收使用单汉字。短剧查询延迟内容代理的 403 及解说剧单字请求的预扣 20、实际 360 credits 都提示需要结合真实任务继续观察预扣与交付。完整脱敏输入、状态、用量和限制见[参数文档](../../docs/vidu-model-parameters.md#其他-vidu-模型真实调用记录)。这些结果仅覆盖每模型一次，不代表所有档位或内容的计费规律。
