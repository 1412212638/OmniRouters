# 记忆变更记录

## 2026-12-17

- 按用户确认重新开放 Seedance 2.6 Flash，沿用 2.5 Flash 参数规则，保留 720p/1080p 和分辨率、参考视频档位计价；补齐客户指南与版本 ID、参数边界和计费回归覆盖。火山公开教程仍标注 API 即将开放，真实上游任务待验，见[维护决策](decisions/maintenance.md#seedance-原生视频客户文档)。

- 按用户决定将 Seedance 2.6 Flash 延后上线，在官方技术文档发布前从活动插件和客户指南撤下；记录火山技术支持转述及用户对照现有参数表得出的限制推测为待核实信息，见[维护决策](decisions/maintenance.md#seedance-原生视频客户文档)。

## 2026-12-15

- 记录 [Seedance 2.6 Flash 接入](decisions/maintenance.md#seedance-原生视频客户文档)的模型 ID、分辨率、时长、参考视频计费档位，以及官方详细 API 参数未发布的限制。

- 记录 [Seedance 2.6 接入](decisions/maintenance.md#seedance-原生视频客户文档)的别名、版本模型 ID、画幅和时长、Token 用量倍率、预扣估算、客户指南与本地验证限制。

- 补充[上游请求 ID 的管理员追踪与客户脱敏](decisions/maintenance.md#上游请求-id-的管理员追踪与客户脱敏)，覆盖普通响应和异步视频任务的请求 ID 提取、保存、管理员展示及客户侧清理。

## 2026-12-17

- 补充 [Seed3D 单图白模实测](decisions/maintenance.md#seed3d-30-原生任务与计费)的用量、扣费与 GLB 校验结果。

- 按用户提供的提前接入说明补充 [Seed3D 客户指南](../docs/seed3d-model-parameters.md)的参数组合、素材规格、分场景响应和用量核对，记录[客户文档范围](decisions/maintenance.md#seed3d-30-原生任务与计费)。

- 记录 [Seed3D 3.0 原生任务与计费](decisions/maintenance.md#seed3d-30-原生任务与计费)的双名称、三种生成方式、两项 Token 定价和本地验证范围。

- 建立 [OmniRouters API 文档源文件](decisions/maintenance.md#omnirouters-api-文档源文件)的 Git 维护规则、插件对照索引和本地示例检查。

- 补充 [Q4 原生协议](decisions/maintenance.md#vidu-q4-preview-积分结算)的鉴权、任务 ID、积分字段、客户文档和本地验证范围。

- 记录 [Vidu Q4 Preview 积分结算](decisions/maintenance.md#vidu-q4-preview-积分结算)、四种输入方式和可选节点示例。按用户截图校正五档预估费率，单独保留实际用量校验上限。

- 记录 [MiniMax H3、HappyWan 和 Gemini Omni 的原生接口客户文档](decisions/maintenance.md#三种视频原生接口的客户文档)及结果读取方式。

- 记录 [Seedance 和 MAGI-2 客户文档的 API 节点](decisions/maintenance.md#客户文档的-api-节点)填写方式和下载链接处理规则。

- 新增 [Seedance 原生视频客户文档](decisions/maintenance.md#seedance-原生视频客户文档)及模型适用范围。

- 记录[任务日志结果和详情](decisions/maintenance.md#任务日志结果和详情)分列展示与旧视频记录兼容处理。

- 记录 [MAGI-2 同组渠道优先级与客户文档](decisions/maintenance.md#magi-2-双渠道任务插件)的约定。

- 扩展 [MAGI-2 官方渠道](decisions/maintenance.md#magi-2-双渠道任务插件)，增加 Ark 文生和多参、官方参数筛选、自动时长预扣与结算规则。

## 2026-12-16

- 新增 [MAGI-2 双渠道任务插件](decisions/maintenance.md#magi-2-双渠道任务插件)，记录 DMC 两套原生接口、官方和 DMC 渠道配置、幂等处理、按秒计费与下载方式。
- 记录异步任务轮询遇到 HTTP 404 时的宽限期、连续次数、退款条件和管理员诊断范围。见[异步任务轮询容错](decisions/maintenance.md#异步任务轮询容错)。

## 2026-12-15

- 记录[渠道级并发与公平轮询](decisions/maintenance.md#原生任务批量轮询)的设置、兼容行为和 12,000 条任务模拟结果。

- 记录 [Seedance 与 Seed3D 原生任务批量轮询](decisions/maintenance.md#原生任务批量轮询)的适用路径和限流范围。

- 更新[渠道经营分析](decisions/maintenance.md#渠道月度用量)的已核算收入、部分估算、明细筛选和旧日汇总拆分规则。

- 记录[采购价生效时段](decisions/maintenance.md#渠道月度用量)、北京时间补录、跨日结算与历史成本重算边界。

- 记录[历史任务成本修复](decisions/maintenance.md#渠道月度用量)的回填范围、倍率依据与差额结算处理。

- 核对 [MAGI-2 成片秒价](decisions/maintenance.md#magi-2-双渠道任务插件)及默认广场任务插件的价格来源。

- 记录[渠道采购成本及供应商月账](decisions/maintenance.md#渠道月度用量)的独立定价、异步终态、历史回填、利润维度和验证范围。

- 记录 [Vidu 模型广场说明](decisions/maintenance.md#vidu-任务模型统一按积分定价)的展示规则及 Q4 公开价格接口回归验证。

- 核对中继重试的客户与管理员日志可见性、错误筛选和请求统计。见[重试日志](decisions/maintenance.md#重试日志)。

## 2026-12-14

- 核对并修复普通用户聊天预设缺失、历史侧栏偏好和顶部工作室开关不同步的问题。见[控制台侧边栏](decisions/maintenance.md#控制台侧边栏)。

## 2026-12-11

- 新增 Agent 模型外部体验站技术方案，第一期范围限定为当前八个视频 Agent 模型，统一通过主 API 的 `/v1/videos` 创建、轮询和成片接口，体验站不暴露上游供应商，也不重复实现计费和任务插件。见[技术方案](../docs/agent-experience-site-technical-design.md)。
- 修复 GHCR 工作流 #827 的后续插件预检错误：通用成片定价示例缺少 schema 必需的 `compose_recorded` 字段，已在预扣示例中补为 `false`。该字段仅用于合成记录审计，不参与计费。GHCR 工作流 #829 已通过。详见[改动日志](../../docs/upstream-sync-log.md)。
- 修复 Vidu 插件元数据预检失败，将通用成片数值型合成计数审计字段改为布尔型 `compose_recorded`，并调整完成用量及回归断言。根因是 usageSchema 的 audit 展示仅支持布尔字段。见[维护决策](decisions/maintenance.md#vidu-通用成片实际积分结算)。
- 将 Vidu 客户参数文档统一整理为 `/v1/videos` JSON 接口，补充八个模型的字段表、限制、请求示例及通用创建/轮询/下载响应说明，并记录实测边界。见[参数说明](../docs/vidu-model-parameters.md)。
- 根据真实调用链确认通用成片只提交并轮询一键生成任务，没有调用片段编辑或独立重新合成接口。预扣改为仅按请求时长 × 40 credits/秒，不再加 1 credit 合成费；记录的合成任务仍仅作审计。实测回包 290 credits 与 40/秒估算间仍有 110 credits 差异，需更多上游样本核验。见[维护决策](decisions/maintenance.md#vidu-通用成片实际积分结算)及[参数文档](../docs/vidu-model-parameters.md#实际请求与返回记录)。
- 用最低预估费用实测其余五个 Vidu 模型，并在过程中按官方文档修正短剧创建和查询的 Bearer 鉴权。记录实测积分、状态与媒体代理结果；短剧代理 403 和解说剧单字样本预扣偏低的事实留作后续核查。见[维护决策](decisions/maintenance.md#vidu-其余五个模型真实调用)及[参数文档](../docs/vidu-model-parameters.md#其他-vidu-模型真实调用记录)。
- 扩充 Vidu 参数文档，补充视频创建与轮询响应体、两套视频 API 的状态映射、失败结构、代理取片方式及 MV 真实调用记录；后续实测响应按脱敏方式继续记录。见[维护决策](decisions/maintenance.md#vidu-实际响应文档记录)。
- 通用成片真实调用发现上游回报 290 credits，而旧实现按时长估算为 401。现按有效上游积分结算，将请求时长最低值修正为 10 秒，并补充待核账和零积分回归覆盖。见[维护决策](decisions/maintenance.md#vidu-通用成片实际积分结算)。

## 2026-12-10

- 八个任务视频模型改为后台统一配置每积分售价，模型广场按模型示例换算并展示每秒价格，不展示上游品牌和积分字段，见[维护决策](decisions/maintenance.md#vidu-任务模型统一按积分定价)。
- 修正视频任务模型的供应商展示，模型广场与详情保留后台配置的供应商名称、图标及数量，只隐藏上游插件品牌，见[维护决策](decisions/maintenance.md#vidu-任务模型统一按积分定价)。
- 统一八个视频任务模型在模型广场的标题，按通用规则显示配置供应商前缀和模型 ID，见[维护决策](decisions/maintenance.md#vidu-任务模型统一按积分定价)。
- 增加电商成片与剧集广告的渠道鉴权、秒价档位及最终积分核账规则，见[维护决策](decisions/maintenance.md#vidu-广告成片)。

- 记录 Vidu 解说剧与短剧的一次性模型接入、共享凭据、轮询和鉴权文档差异，见[维护决策](decisions/maintenance.md#vidu-一次性解说剧与短剧)。
- 整理 Vidu MV、解说剧和短剧的参数、默认值、限制、请求示例与公开 API 入口，见[参数说明](../docs/vidu-model-parameters.md)。
- 补录 Vidu 官方页面展示的解说剧与短剧按秒价格，并注明当前插件缺少按实际成片时长结算的字段，见[参数说明](../docs/vidu-model-parameters.md#官方定价)。
- 将两个剧本模型改为按实际 Vidu 积分折算计价秒数结算，后台及模型广场按站点货币/秒配置与展示，并记录预扣估算规则，见[维护决策](decisions/maintenance.md#vidu-一次性解说剧与短剧)。
- 客户使用日志隐藏 Vidu 原始积分和实报标记，管理员日志保留核账明细，见[维护决策](decisions/maintenance.md#vidu-一次性解说剧与短剧)。
- 记录 Vidu 视频复刻和通用成片新增模型的一次性任务、URL 输入、实际用量结算和签名结果 URL 时效，见[维护决策](decisions/maintenance.md#vidu-视频复刻与通用成片)。

## 2026-12-09

- 记录默认前端统一自定义下拉菜单及装饰色使用偏好，见[维护决策](decisions/maintenance.md#前端下拉与装饰色)。

## 2026-12-01

- 记录易支付充值主动查单、24 小时本地过期判定、迟到付款、重复入账防护及开票凭证重试。见[支付回调与异步结算](decisions/maintenance.md#支付回调与异步结算)。
- 记录个人充值历史取消 30 天限制，列表、总数和订单号搜索均含组织字段为空的旧个人订单。见[支付回调与异步结算](decisions/maintenance.md#支付回调与异步结算)。
- 补充易支付待确认充值的处理、管理员补单的入账效果及订单查询范围。见[支付回调与异步结算](decisions/maintenance.md#支付回调与异步结算)。
- 根据用户确认，记录国内站和海外业务分别部署在独立集群，以及本地集群运维记录的范围。见[部署范围](state.md#部署范围)。
- 记录国内站累计开票的实付口径、占用与退款处理、独立开票入口、实名认证和绑定邮箱、邮件投递及集群开关。见[国内站累计充值开票](decisions/maintenance.md#国内站累计充值开票)。补充本地浏览器、模拟支付和 SMTP 的核对结果。
- 补充开票经办人与代办身份、用户可见进度及充值单与申请的双向核对口径。见[国内站累计充值开票](decisions/maintenance.md#国内站累计充值开票)。

## 2026-11-30

- 记录 Token 订阅模型授权及渠道可用性的 403、404、503 边界，见[模型路由的权限与可用性](decisions/maintenance.md#模型路由的权限与可用性)。
- 记录 Chat 和 Responses 转 Gemini 时缓存命中作为输入子集的用量口径，以及流式最终用量帧，见[OpenAI 转 Gemini 的缓存用量](decisions/maintenance.md#openai-转-gemini-的缓存用量)。
- 记录 Claude 实报思考 token 作为输出子集的转换、流式合并和结算明细，见[Claude 思考 token 的输出明细](decisions/maintenance.md#claude-思考-token-的输出明细)。
- 记录 Claude 工具参数的顶层组合、引用和严格转换边界，以及内置渠道的协议入口，见[Claude 函数工具的参数结构](decisions/maintenance.md#claude-函数工具的参数结构)。
- 记录 Gemini 缺少实报用量时的 PCM 估算、分片计数和结算明细，见[维护决策](decisions/maintenance.md)。
- 记录邮箱精确匹配、一次性密码重置，以及请求错误与真实渠道故障的自动停用边界，见[维护决策](decisions/maintenance.md)。

- 记录易支付 RSA 回调的商户校验，以及异步任务在进度已达 100% 后的轮询、超时与结算，见[维护决策](decisions/maintenance.md)。

## 2026-11-28

- 记录管理员在用户管理中查看、创建并完整编辑用户 API 密钥配置的访问控制、掩码展示和验证限制，见[维护决策](decisions/maintenance.md)。
- 记录管理员一键登录用户账户的共享登录切换、会话有效期、审计和本地验证，见[维护决策](decisions/maintenance.md)。
- 记录分组定价模型规则的折叠、跨组搜索、独立分页及完整保存行为，见[维护决策](decisions/maintenance.md)。
- 记录管理员资金入账弹窗的实付金额来源、历史币种限制及分页和权限验证结果，见[维护决策](decisions/maintenance.md)。
- 记录单渠道已使用量清零的权限、审计、批量版本边界及本地验证结果，见[维护决策](decisions/maintenance.md)。
- 记录个人余额预警阈值的显示换算、保存语义和默认每 24 小时一次的限频，见[维护决策](decisions/maintenance.md)。

## 2026-11-26

- 记录 OpenAI Chat Completions 转 Anthropic Messages 的流式收尾要求及本地定向测试结果，GLM-5.3 实际上游路径仍待确认，见[维护决策](decisions/maintenance.md)。
- 记录 OpenAI 到 Anthropic Messages 响应的缓存 token 统计语义，以及流式首包 usage 尚未知时的处理方式，见[维护决策](decisions/maintenance.md)。
- 记录线上四个测试模型的 Anthropic 缓存字段复测结果，补充 Doubao Pro 的两种模式命中样本，并记录 GLM-5.3 流式用量异常和仍待验证的场景，见[维护决策](decisions/maintenance.md)。
- 记录 GLM-5.3 切换上游渠道后的复测，确认非流式和流式最终用量均有缓存命中样本，见[维护决策](decisions/maintenance.md)。
- 补记 GLM-5.3 再次切换渠道后的线上复测，确认非流式和流式最终用量的缓存拆分，见[维护决策](decisions/maintenance.md)。
- 记录用户确认的 GLM-5.3 渠道类型、普通火山适配路径的流式用量修复及本地验证结果，见[维护决策](decisions/maintenance.md)。

## 2026-11-25

- 更新新版控制台财务及组织导航名称，并统一对应页面主标题，见[维护决策](decisions/maintenance.md)。
- 记录管理员选择用户导出个人账单时的目标范围及异步任务授权规则，见[维护决策](decisions/maintenance.md)。
- 记录 L3 模型和计费单位口径，以及用量日志分批读取后的导出上限。

- 记录新版侧边栏的财务分组和现有可见性配置，见[维护决策](decisions/maintenance.md)。
- 增加账单导出中心的 L0–L3 文件范围、权限边界、留存和验证状态，见[维护决策](decisions/maintenance.md)。
- 补记账单语言、结算明细和本地 Go／SQLite 验证结果，见[维护决策](decisions/maintenance.md)。
- 记录账单显示模式快照、不同单位的对账口径和新版汇总与明细，见[维护决策](decisions/maintenance.md)。

## 2026-11-24

- 记录模型详情和使用日志共用的阶梯条件文案与原始档位 ID 的用途，见[维护决策](decisions/maintenance.md)。
- 记录异步任务提交和差额结算日志的金额语义，见[维护决策](decisions/maintenance.md)。
- 记录请求轨迹合并输入输出 JSON 的布局和请求元数据来源，见[维护决策](decisions/maintenance.md)。
- 记录新版通用使用日志的抽屉入口、同页切换和标签页权限，来源见[维护决策](decisions/maintenance.md)。
- 记录使用日志输入输出 JSON 的字段白名单、脱敏边界和用户偏好，来源见[维护决策](decisions/maintenance.md)。
- 记录使用日志总 Token 按上游语义去重统计的口径，来源见[维护决策](decisions/maintenance.md)。

## 2026-11-22

- 根据用户确认，记录新版前端和新版模型广场的维护范围及实际组件入口，更新 AI 项目规则。
- 将项目记忆的读取、核实和维护写入 AI 项目规则，并同步 Claude 项目入口。来源：[AGENTS.md](../AGENTS.md)、[CLAUDE.md](../CLAUDE.md)。
- 建立项目记忆入口、项目状态、维护决策和来源采用记录。
- 对照仓库规则和相关源码记录来源，区分仓库默认值与实际部署状态。生产配置及历史决策背景待核实。
