# Responses API 多渠道使用说明

普通生成使用 `POST /v1/responses`。需要稍后查询时，在创建请求中显式传 `"store": true`。长任务可传 `"background": true`，使用返回的 `id` 查询进度。请求和后续操作使用同一把平台 API 密钥。

| 用户操作 | 接口或参数 | 渠道能力 |
| --- | --- | --- |
| 创建后查询 | `GET /v1/responses/{id}` | `retrieve` |
| 基于上次响应继续生成 | 创建时传 `previous_response_id` | `retrieve`，沿用原上游账号 |
| 后台创建 | 创建时传 `background: true` | `background`、`retrieve` |
| 恢复流式事件 | `GET /v1/responses/{id}?stream=true&starting_after=42` | `resume`、`retrieve` |
| 查看输入项 | `GET /v1/responses/{id}/input_items` | `input_items`、`retrieve` |
| 取消后台响应 | `POST /v1/responses/{id}/cancel` | `cancel`、`retrieve` |
| 删除已存储响应 | `DELETE /v1/responses/{id}` | `delete`、`retrieve` |
| 计算输入 token | `POST /v1/responses/input_tokens` | `input_tokens` |
| 压缩上下文 | `POST /v1/responses/compact` | `compact` |

工具调用和输出项随响应的 `output` 或 SSE 事件返回。查询、续流和输入计数不会发起新一轮生成或重复收取生成费。`previous_response_id` 创建的是新一轮生成，按新响应的用量结算。后台任务结算期间删除会返回 `409`，稍后可重试。

## 响应头与请求追踪

网关会在客户端响应中返回自己的 `X-Oneapi-Request-Id`，它是客户联系平台支持和查询网关日志时使用的请求 ID。上游服务商的构建号、上游 `X-Oneapi-Request-Id` 以及 `X-Upstream-Request-Id` 不会转发给客户。管理员后台仍可使用上游请求 ID 进行供应商侧核对。

## 渠道配置

在 OpenAI 或 Azure 类型的渠道编辑页打开「自定义 Responses API 能力」，勾选上游实际支持的操作。手动模式留空表示该渠道只参与普通生成。关闭自定义后，网关按上游地址应用内置配置。自建域名、反向代理和不同版本的 Azure 部署可以单独覆盖。ModelVerse 的默认设置包含文档列出的操作，`input_items` 需核实后手动启用。各部署的模型权限和数据保留策略仍由上游决定。

原生响应按用户、组织、平台密钥和创建渠道关联。在网关登记的响应才能使用后续操作。更换原上游账号、禁用渠道或移除原凭据后，网关会返回不可用。正常归属记录保留约 30 天，上游可能更早过期。任务插件此前生成的响应仍可通过原查询入口获取。

## 后台对账

待处理记录写在 `response_origins`。后台创建返回 ID 前已保存计费快照，节点独立轮询并用数据库条件更新领取结算。集群各节点应使用同一个稳定的 `CRYPTO_SECRET`，未设置时沿用现有 `SESSION_SECRET`。已结算的快照会清除。

24 小时未获得可验证的终态用量时，网关尝试释放预扣，写入消费日志，并把记录标为 `review`。管理员可用 `response_id`、`channel_id` 和 `review_reason` 对照上游账单。若进程在财务更新期间中断，或释放预扣失败，记录也会进入 `review`，需先核验余额再处理。
