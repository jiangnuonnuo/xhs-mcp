# xiaohongshuritter MCP / HTTP 能力清单

生成日期：2026-04-30

源码依据：
- [mcp_server.go](/F:/java/code/MCP/xiaohongshuritter/mcp_server.go)
- [routes.go](/F:/java/code/MCP/xiaohongshuritter/routes.go)
- [handlers_api.go](/F:/java/code/MCP/xiaohongshuritter/handlers_api.go)
- [service.go](/F:/java/code/MCP/xiaohongshuritter/service.go)
- [types.go](/F:/java/code/MCP/xiaohongshuritter/types.go)
- [publish_models.go](/F:/java/code/MCP/xiaohongshuritter/publish_models.go)
- [account_resolution.go](/F:/java/code/MCP/xiaohongshuritter/account_resolution.go)
- [xiaohongshu/search.go](/F:/java/code/MCP/xiaohongshuritter/xiaohongshu/search.go)

## 1. 连接方式

### MCP

- 传输协议：`streamable_http`
- URL：`http://127.0.0.1:18060/mcp`
- 当前 MCP 共暴露 `19` 个工具

### HTTP

- Base URL：`http://127.0.0.1:18060`
- 当前 HTTP 共暴露 `22` 个业务操作（按 method + path 计）

## 2. HTTP 账号作用域规则

除系统级接口外，HTTP 接口都可以带账号作用域。优先级如下：

1. JSON Body 中的 `tenant_id` / `account_id`
2. Header：`X-XHS-Tenant` / `X-XHS-Account`
3. Query：`tenant_id` / `account_id`
4. Query 别名：`tenant` / `account`

默认账号由 `configs/accounts.json` 决定，但接入 Agent / 网关时建议始终显式传 `tenant_id` 和 `account_id`。

## 3. MCP 工具清单

| 工具名 | 作用 | 必填参数 | 可选参数 | 对应 HTTP 接口 | 备注 |
| --- | --- | --- | --- | --- | --- |
| `check_login_status` | 检查登录状态 | 无 | `tenant_id`, `account_id` | `GET /api/v1/login/status` | 只读 |
| `get_login_qrcode` | 获取登录二维码 | 无 | `tenant_id`, `account_id` | `GET /api/v1/login/qrcode` | 只读，返回二维码图片 |
| `delete_cookies` | 删除账号 cookies | 无 | `tenant_id`, `account_id` | `DELETE /api/v1/login/cookies` | 写操作 |
| `list_accounts` | 列出租户/账号/并发状态 | 无 | 无 | `GET /api/v1/accounts` | 系统级，只读 |
| `submit_publish_content_async` | 提交异步图文发布任务 | `title`, `content`, `images` | `tenant_id`, `account_id`, `tags`, `schedule_at`, `is_original`, `visibility`, `products`, `task_id`, `batch_id` | `POST /api/v1/publish_async` | 强制异步 |
| `submit_publish_video_async` | 提交异步视频发布任务 | `title`, `content`, `video` | `tenant_id`, `account_id`, `tags`, `schedule_at`, `visibility`, `products`, `task_id`, `batch_id` | `POST /api/v1/publish_video_async` | 强制异步 |
| `get_publish_job_status` | 查询异步发布任务状态 | `job_id` | 无 | `GET /api/v1/publish/jobs/{job_id}` | 系统级，只读 |
| `list_recent_published_notes` | 列出最近发布的笔记 | 无 | `tenant_id`, `account_id`, `since_time`, `title_keyword`, `limit` | `GET /api/v1/notes/recent`, `POST /api/v1/notes/recent` | 只读 |
| `verify_published_note` | 验证发布结果 | 无 | `tenant_id`, `account_id`, `job_id`, `note_id`, `feed_id`, `xsec_token` | `GET /api/v1/publish/verify`, `POST /api/v1/publish/verify` | 推荐至少传 `job_id`、`note_id` 或 `feed_id+xsec_token` |
| `publish_content` | 发布图文 | `title`, `content`, `images` | `tenant_id`, `account_id`, `tags`, `schedule_at`, `is_original`, `visibility`, `products`, `task_id`, `batch_id`, `mode` | `POST /api/v1/publish` | `mode=async` 时会走异步提交流程 |
| `list_feeds` | 获取推荐流 | 无 | `tenant_id`, `account_id` | `GET /api/v1/feeds/list` | 只读 |
| `search_feeds` | 搜索笔记 | `keyword` | `tenant_id`, `account_id`, `filters.sort_by`, `filters.note_type`, `filters.publish_time`, `filters.search_scope`, `filters.location` | `GET /api/v1/feeds/search`, `POST /api/v1/feeds/search` | `GET` 只支持 `keyword`，`POST` 支持完整 `filters` |
| `get_feed_detail` | 获取笔记详情和评论 | `feed_id`, `xsec_token` | `tenant_id`, `account_id`, `load_all_comments`, `limit`, `click_more_replies`, `reply_limit`, `scroll_speed` | `POST /api/v1/feeds/detail` | `scroll_speed` 支持 `slow` / `normal` / `fast` |
| `user_profile` | 根据用户 ID 获取主页 | `user_id`, `xsec_token` | `tenant_id`, `account_id` | `POST /api/v1/user/profile` | 只读 |
| `post_comment_to_feed` | 发表评论 | `feed_id`, `xsec_token`, `content` | `tenant_id`, `account_id` | `POST /api/v1/feeds/comment` | 写操作 |
| `reply_comment_in_feed` | 回复评论 | `feed_id`, `xsec_token`, `content` | `tenant_id`, `account_id`, `comment_id`, `user_id` | `POST /api/v1/feeds/comment/reply` | `comment_id` / `user_id` 至少提供一个 |
| `publish_with_video` | 发布视频 | `title`, `content`, `video` | `tenant_id`, `account_id`, `tags`, `schedule_at`, `visibility`, `products`, `task_id`, `batch_id`, `mode` | `POST /api/v1/publish_video` | `mode=async` 时会走异步提交流程 |
| `like_feed` | 点赞或取消点赞 | `feed_id`, `xsec_token` | `tenant_id`, `account_id`, `unlike` | 无 | 仅 MCP 暴露 |
| `favorite_feed` | 收藏或取消收藏 | `feed_id`, `xsec_token` | `tenant_id`, `account_id`, `unfavorite` | 无 | 仅 MCP 暴露 |

## 4. HTTP 接口清单

| Method | Path | 作用 | 必填参数 | 可选参数 | 账号作用域 |
| --- | --- | --- | --- | --- | --- |
| `GET` | `/health` | 健康检查 | 无 | 无 | 不需要 |
| `GET` | `/api/v1/login/status` | 检查登录状态 | 无 | `tenant_id`, `account_id` | Header / Query |
| `GET` | `/api/v1/login/qrcode` | 获取登录二维码 | 无 | `tenant_id`, `account_id` | Header / Query |
| `DELETE` | `/api/v1/login/cookies` | 删除 cookies | 无 | `tenant_id`, `account_id` | Header / Query |
| `GET` | `/api/v1/accounts` | 获取账号列表 | 无 | 无 | 不需要 |
| `POST` | `/api/v1/publish_async` | 异步图文发布 | `title`, `content`, `images` | `tenant_id`, `account_id`, `tags`, `schedule_at`, `is_original`, `visibility`, `products`, `task_id`, `batch_id` | Body / Header / Query |
| `POST` | `/api/v1/publish_video_async` | 异步视频发布 | `title`, `content`, `video` | `tenant_id`, `account_id`, `tags`, `schedule_at`, `visibility`, `products`, `task_id`, `batch_id` | Body / Header / Query |
| `GET` | `/api/v1/publish/jobs/:job_id` | 查询任务状态 | `job_id` | 无 | 不需要 |
| `GET` | `/api/v1/publish/verify` | 验证发布结果 | 无 | `tenant_id`, `account_id`, `job_id`, `note_id`, `feed_id`, `xsec_token` | Header / Query |
| `POST` | `/api/v1/publish/verify` | 验证发布结果 | 无 | `tenant_id`, `account_id`, `job_id`, `note_id`, `feed_id`, `xsec_token` | Body / Header / Query |
| `POST` | `/api/v1/publish` | 图文发布 | `title`, `content`, `images` | `tenant_id`, `account_id`, `tags`, `schedule_at`, `is_original`, `visibility`, `products`, `task_id`, `batch_id`, `mode` | Body / Header / Query |
| `POST` | `/api/v1/publish_video` | 视频发布 | `title`, `content`, `video` | `tenant_id`, `account_id`, `tags`, `schedule_at`, `visibility`, `products`, `task_id`, `batch_id`, `mode` | Body / Header / Query |
| `GET` | `/api/v1/notes/recent` | 最近发布笔记 | 无 | `tenant_id`, `account_id`, `since_time`, `title_keyword`, `limit` | Header / Query |
| `POST` | `/api/v1/notes/recent` | 最近发布笔记 | 无 | `tenant_id`, `account_id`, `since_time`, `title_keyword`, `limit` | Body / Header / Query |
| `GET` | `/api/v1/feeds/list` | 推荐流 | 无 | `tenant_id`, `account_id` | Header / Query |
| `GET` | `/api/v1/feeds/search` | 搜索笔记 | `keyword` | `tenant_id`, `account_id` | Header / Query |
| `POST` | `/api/v1/feeds/search` | 搜索笔记 | `keyword` | `tenant_id`, `account_id`, `filters.sort_by`, `filters.note_type`, `filters.publish_time`, `filters.search_scope`, `filters.location` | Body / Header / Query |
| `POST` | `/api/v1/feeds/detail` | 笔记详情 | `feed_id`, `xsec_token` | `tenant_id`, `account_id`, `load_all_comments`, `comment_config.click_more_replies`, `comment_config.max_replies_threshold`, `comment_config.max_comment_items`, `comment_config.scroll_speed` | Body / Header / Query |
| `POST` | `/api/v1/user/profile` | 指定用户主页 | `user_id`, `xsec_token` | `tenant_id`, `account_id` | Body / Header / Query |
| `POST` | `/api/v1/feeds/comment` | 发表评论 | `feed_id`, `xsec_token`, `content` | `tenant_id`, `account_id` | Body / Header / Query |
| `POST` | `/api/v1/feeds/comment/reply` | 回复评论 | `feed_id`, `xsec_token`, `content` | `tenant_id`, `account_id`, `comment_id`, `user_id` | Body / Header / Query |
| `GET` | `/api/v1/user/me` | 当前登录用户信息 | 无 | `tenant_id`, `account_id` | Header / Query |

## 5. 参数补充说明

### 发布类字段

- `schedule_at`：RFC3339 时间；图文/视频发布都要求至少晚于当前 1 小时，且不超过 14 天
- `visibility`：推荐使用中文值 `公开可见`、`仅自己可见`、`仅互关好友可见`
- `visibility` 兼容英文别名：`public`、`private`、`self-only`、`friends-only`、`mutual_follow`
- `products`：商品搜索关键词数组
- `images`：支持远程 URL 或本地绝对路径
- `video`：要求本地绝对路径

### 搜索过滤器 `filters`

- `sort_by`：`综合` / `最新` / `最多点赞` / `最多评论` / `最多收藏`
- `note_type`：`不限` / `视频` / `图文`
- `publish_time`：`不限` / `一天内` / `一周内` / `半年内`
- `search_scope`：`不限` / `已看过` / `未看过` / `已关注`
- `location`：`不限` / `同城` / `附近`

### 评论抓取配置 `comment_config`

- `click_more_replies`：是否展开更多回复
- `max_replies_threshold`：超过该阈值时不继续深挖回复
- `max_comment_items`：最多抓取的父评论数
- `scroll_speed`：`slow` / `normal` / `fast`

## 6. MCP-only / HTTP-only 差异

### 仅 MCP 暴露

- `like_feed`
- `favorite_feed`

### 仅 HTTP 暴露

- `GET /api/v1/user/me`

## 7. OpenAI 协议风格产物

同目录下已生成一份可机读 JSON：

- [xiaohongshuritter-mcp-http-capabilities.json](/F:/java/code/MCP/xiaohongshuritter/docs/inventory/xiaohongshuritter-mcp-http-capabilities.json)

这份 JSON 包含：

- `mcp_tools_catalog`：MCP 工具摘要清单
- `http_endpoints_catalog`：HTTP 接口摘要清单
- `openai_mcp_tools`：按 OpenAI `tools[].function` 风格整理的 MCP 工具定义
- `openai_http_tools`：按 OpenAI `tools[].function` 风格整理的 HTTP 接口定义
