# OmniRouters API 文档源文件

本目录中的 Markdown 是 OmniRouters 客户 API 文档的维护源。对外发布或更新 Apifox 时，使用与目标网关版本对应的 Git 提交中的文件。客户在 **控制台 → API 信息** 获取节点 URL，也可使用分配的专属节点。

## 模型文档索引

| 模型与协议 | 客户文档 | 维护时核对的插件 |
| --- | --- | --- |
| Vidu Q4 Preview 与八款 Agent · 统一接口 | [视频生成 API](vidu-model-parameters.md) | [vidu](../plugins/tasks/vidu/plugin.js) |
| Q4 Preview · 原生格式 | [Q4 Preview](vidu-q4-native-api.md) | [vidu](../plugins/tasks/vidu/plugin.js) |
| Seedance · 原生格式 | [Seedance](seedance-model-parameters.md) | [doubao](../plugins/tasks/doubao/plugin.js) |
| Seed3D 3.0 · 原生格式 | [Seed3D 3.0](seed3d-model-parameters.md) | [doubao](../plugins/tasks/doubao/plugin.js) |
| MAGI-2 · 原生与 Ark 兼容格式 | [MAGI-2](magi-model-parameters.md) | [magi](../plugins/tasks/magi/plugin.js) |
| MiniMax H3 · 原生格式 | [MiniMax H3](minimax-h3-model-parameters.md) | [hailuo](../plugins/tasks/hailuo/plugin.js) |
| HappyWan · 原生格式 | [HappyWan](happywan-model-parameters.md) | [alibaba](../plugins/tasks/alibaba/plugin.js) |
| Google Gemini Omni · 原生格式 | [Gemini Omni](gemini-omni-model-parameters.md) | [astraflow](../plugins/tasks/astraflow/plugin.js) |

Seedance 和 Seed3D 3.0 共用 `/api/v3/contents/generations/tasks` 原生任务接口。调整创建或查询规则时，同步核对两份指南中的批量轮询、状态刷新和请求限额说明。

任务插件支持由服务端统一设置部分生成参数。请按各模型文档提交请求。Seedance 的输入审核和输出版权错误处理见[常见问题](seedance-model-parameters.md)。

## 同步维护规范

**新增或修改模型插件时，同步维护对应的客户 API 文档，并验证请求和响应示例。** 具体要求见 [AGENTS.md 第 3.4 条](../AGENTS.md#rule-34-maintain-omnirouters-customer-api-documentation-with-model-plugins)。

1. 对照公开路由、请求校验、响应转换和计费逻辑，检查所有受影响的协议。新增文档时在上表登记，并补充[示例检查](../tests/api-docs.mjs)。同一模型支持多种协议时，逐一核对各自的字段和状态。
2. 客户文档依次说明接口与鉴权、快速开始、模型与参数、分场景请求、响应与用量、常见问题。按能力补充轮询、回调、流式事件或文件保存方法。参数表写明类型、必填条件、默认值、范围及互斥关系。
3. 示例使用可替换的 `BASE_URL`、环境变量和脱敏素材。将请求和响应写入 `json` 代码块，cURL 示例使用 `bash` 代码块和 `<<'JSON'` 请求体。客户文档只描述对外协议和客户可见的计费方式。
4. 在仓库根目录运行下方命令。检查程序读取 Markdown，解析示例、调用本地插件并核对响应。使用 Bash 或 Git Bash 检查命令语法。再按改动运行对应的路由或插件测试，验证鉴权、异常输入、成功与失败响应、结果获取及相关扣费。

```bash
bun tests/api-docs.mjs
```

将文档、索引、示例检查和相关实现纳入同一次变更。在[变更日志](upstream-sync-log.md)记录验证范围、结果和待实测项，提交前核对新增 Markdown 已被 Git 跟踪。线上发布后如发现差异，先修订仓库源文件，再同步发布版本。
