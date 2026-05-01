# xiaohongshuritter -> ai-mcp-gateway 导入说明

导入文件：

- [xiaohongshuritter-ai-mcp-gateway-openapi.json](./xiaohongshuritter-ai-mcp-gateway-openapi.json)

## 适配原则

这份 OpenAPI JSON 不是面向通用 Swagger 平台优化的，而是优先适配 `ai-mcp-gateway` 当前实现约束：

- `GET` 请求使用“单根对象”查询参数包装，避免网关在 `tools/call -> HTTP GET` 时只取第一层 value 导致参数丢失。
- `POST` 请求统一使用单个 `requestBody` 根对象，适配网关当前的单根对象转发逻辑。
- 仅保留当前网关能稳定转发的 `GET/POST` HTTP 接口。

## 可以直接导入并绑定为工具的接口

- `GET /health`
- `GET /api/v1/accounts`
- `GET /api/v1/login/status`
- `GET /api/v1/login/qrcode`
- `GET /api/v1/feeds/list`
- `GET /api/v1/user/me`
- `POST /api/v1/publish`
- `POST /api/v1/publish_async`
- `POST /api/v1/publish_video`
- `POST /api/v1/publish_video_async`
- `POST /api/v1/publish/verify`
- `POST /api/v1/notes/recent`
- `POST /api/v1/feeds/search`
- `POST /api/v1/feeds/detail`
- `POST /api/v1/user/profile`
- `POST /api/v1/feeds/comment`
- `POST /api/v1/feeds/comment/reply`

## 暂未放入导入文件的能力

- `DELETE /api/v1/login/cookies`
  当前网关的 `SessionPort` 只实现了 `GET/POST` 转发，没有实现 `DELETE`。

- `GET /api/v1/publish/jobs/{job_id}`
  当前网关 `GET` 转发逻辑要求 arguments 的第一层 value 必须是对象，不适合直接映射这个纯路径参数接口。

- MCP-only 工具：
  `like_feed`
  `favorite_feed`
  这两个能力当前只存在于 `/mcp`，没有对应 REST 路由，因此不能通过当前 HTTP 网关直接导入。

## 是否可以“直接接入”到网关

可以，但要分两步：

1. 先通过 `import_gateway_protocol` 或 `analysis_protocol + save_gateway_protocol` 导入这份 OpenAPI JSON。
2. 再通过 `save_gateway_tool_config` 把需要的 endpoint/protocol 绑定成工具。

说明：

- 导入 OpenAPI JSON 只会生成协议和字段映射，不会自动创建最终工具配置。
- 也就是说，“能导入”不等于“导入完立刻就能在 tools/list 看到全部工具”。

## 建议首批接入工具

- `checkLoginStatus`
- `getLoginQrcode`
- `publishContent`
- `publishWithVideo`
- `searchFeeds`
- `getFeedDetail`
- `userProfile`
- `postCommentToFeed`
- `replyCommentInFeed`
- `listRecentPublishedNotes`
- `verifyPublishedNote`

## 后续如果想做到更完整

建议补两类能力：

- 给 `xiaohongshuritter` 增加 REST 路由：
  `like_feed`
  `favorite_feed`

- 给 `ai-mcp-gateway` 增加更通用的 HTTP 转发能力：
  支持 `DELETE`
  支持纯 path 参数 GET
  支持非“单根对象” arguments 映射
