# MCP 接口

## 连接服务

连接 `https://config.example.com/mcp` 时，可使用以下任一认证方式。

| 凭据               | HTTP 请求头                            | 权限来源                     |
| ------------------ | -------------------------------------- | ---------------------------- |
| API Key            | `Authorization: Bearer cc_…`           | Key 的项目 scope             |
| MCP OAuth 访问令牌 | `Authorization: Bearer <access_token>` | 授权账号当前的角色和项目归属 |

服务使用无状态 HTTP POST，直接返回 JSON。每次发送一个 JSON-RPC 2.0 对象，请求体最大 1 MiB。若传 `MCP-Protocol-Version`，值须为 `2025-06-18`；若传 `Origin`，须与部署地址的源一致。

### 用 curl 初始化

从密钥存储提供 `CC_KEY`，也可使用 MCP OAuth 访问令牌作为 Bearer 凭据。

```sh
CC_URL='https://config.example.com'
curl -fsS "$CC_URL/mcp" \
  -H "Authorization: Bearer $CC_KEY" \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  --data '{
    "jsonrpc":"2.0",
    "id":1,
    "method":"initialize",
    "params":{
      "protocolVersion":"2025-06-18",
      "capabilities":{},
      "clientInfo":{"name":"config-agent","version":"1.0.0"}
    }
  }'
```

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "protocolVersion": "2025-06-18",
    "capabilities": { "tools": { "listChanged": false } },
    "serverInfo": { "name": "configcenter", "version": "1.0.0" }
  }
}
```

初始化后发送 `{"jsonrpc":"2.0","method":"notifications/initialized"}`。合法通知没有 `id`，返回 202 和空正文。调用工具时必须带数字或字符串 `id`，用它匹配响应。

## 发现与调用工具

发送 `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`，即可获取当前凭据可用的工具和各自的 `inputSchema`。如果某工具要求多项权限，至少要有一个项目同时满足这些权限。执行时服务还会检查实际目标项目。

调用时把工具名放在 `params.name`，参数放在 `params.arguments`。`project` 和 `environment` 使用 slug（例如 `billing` 和 `production`），项目名称「账单服务」仅用于展示。配置键原样传入，含 `/` 的键也由服务编码。

| 常用工具                     | 必填参数                                                        | 可选参数                                                    |
| ---------------------------- | --------------------------------------------------------------- | ----------------------------------------------------------- |
| `list_config`、`list_values` | `project`、`environment`                                        | `prefix`、`keys`                                            |
| `get_config`                 | `project`、`environment`、`key`                                 | 无                                                          |
| `set_config`                 | `project`、`environment`、`key`、`value`                        | `description`、`new_key`、`secret`                          |
| `set_configs`                | `project`、`environment`、`items`                               | 无                                                          |
| `delete_config`              | `project`、`environment`、`key`                                 | 无                                                          |
| `list_proposals`             | `project`                                                       | `status`，默认返回所有状态                                  |
| `propose_config`             | `project`、`environment`、`key`、`action`；`set` 时须传 `value` | `reason`、`secret`                                          |
| `review_proposal`            | `project`、`id`（正整数）、`approve`（布尔值）                  | 无                                                          |
| `list_keys`                  | 无                                                              | `project`                                                   |
| `create_key`                 | `name`                                                          | `scopes`（默认 `[]`）、`expires_at`（RFC 3339，默认不过期） |
| `update_key`                 | `id`（正整数）、`name`、`scopes`                                | 无                                                          |
| `rotate_key`、`delete_key`   | `id`（正整数）                                                  | 无                                                          |

项目、环境、用户和系统设置工具也会在 `tools/list` 中列出。配置、提案和 Key 的权限与 [HTTP API](/docs/api) 相同。例如 `set_configs` 需要目标项目的 `config:write`。

### 批量读取

`keys` 是字符串数组，数组元素也可包含逗号分隔的键。服务会去掉键两端的空白，忽略空段并去重。处理后须有 1–500 个键。可传空 `prefix`；非空 `prefix` 与 `keys` 只能选一个。

```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "method": "tools/call",
  "params": {
    "name": "list_config",
    "arguments": {
      "project": "billing",
      "environment": "production",
      "keys": ["db.pool", "db.timeout", "db.pool"]
    }
  }
}
```

查看 `result.structuredContent.items` 获取配置，查看 `missing_keys` 获取未找到的键。比如只配置了连接池时，`items` 只有一个 `db.pool`，而 `missing_keys` 为 `["db.timeout"]`。

### 批量写入

以下请求一次写入两项，需要预先将 `webhook.token` 标记为密钥：

```json
{
  "jsonrpc": "2.0",
  "id": 4,
  "method": "tools/call",
  "params": {
    "name": "set_configs",
    "arguments": {
      "project": "billing",
      "environment": "production",
      "items": [
        { "key": "db.pool", "value": "20" },
        { "key": "webhook.token", "description": "账单回调凭据" }
      ]
    }
  }
}
```

每批 1–500 项，键名必填且不能重复。创建新项和更新普通项需要字符串 `value`，允许空字符串。更新已有密钥时可省略 `value`，只改描述并保留原值。省略 `description` 默认为空字符串。

成功后的响应如下。一般情况下，`structuredContent` 包含 API 响应字段和 `http_status`，`content[0].text` 是同一对象的 JSON 字符串。

```json
{
  "jsonrpc": "2.0",
  "id": 4,
  "result": {
    "content": [{ "type": "text", "text": "{\"http_status\":204,\"success\":true}" }],
    "structuredContent": { "http_status": 204, "success": true },
    "isError": false
  }
}
```

MCP 始终返回密钥掩码，可传 `secret: true` 增加保护。省略 `secret` 会保留已有标记，MCP 拒绝 `secret: false`。应用需要明文时，使用有权限的 [HTTP 明文接口](/docs/api)。

### 创建 Key 或提交提案

调用 `create_key` 时，`{"name":"billing-worker"}` 会创建一把 `scopes: []` 的 Key。授权时在 `scopes` 中传入项目 slug 和权限数组，例如：

```json
{
  "name": "billing-worker",
  "scopes": [{ "project": "billing", "permissions": ["config:read", "config:read"] }]
}
```

同一 scope 内的重复权限会合并。创建和轮换返回完整 `token`；`update_key` 必须显式传入 `scopes`，并保留原 token。

需要审批时调用 `propose_config`，传 `action: "set"` 或 `action: "delete"`。提案初始状态为 `pending`，`reason` 默认为空。审核者用 `review_proposal` 传入提案 `id`，`approve: true` 会应用变更，`false` 会拒绝。

## 使用 OAuth 登录

部署端配置 `CC_OAUTH_ISSUER`、`CC_OAUTH_CLIENT_ID` 和 `CC_OAUTH_CLIENT_SECRET` 后会启用 MCP OAuth。上游登录的默认回调地址是 `https://config.example.com/oauth/callback`，可通过 `CC_OAUTH_REDIRECT_URL` 覆盖。客户端在 `/mcp` 上选择 OAuth，用户登录后确认客户端、回调地址和权限。

| 端点                                            | 用途                                                      |
| ----------------------------------------------- | --------------------------------------------------------- |
| `GET /.well-known/oauth-protected-resource/mcp` | 从 401 的 `WWW-Authenticate` 发现资源元数据和 `mcp` scope |
| `GET /.well-known/oauth-authorization-server`   | 发现授权、注册、令牌和撤销端点                            |
| `POST /oauth/register`                          | 注册 public client，取得 `client_id`                      |
| `GET /oauth/authorize`                          | 发起授权码流程，要求用户确认及 S256 PKCE                  |
| `POST /oauth/token`                             | 用表单兑换授权码或刷新令牌                                |
| `POST /oauth/revoke`                            | 用表单提交 `client_id` 与 `token`，撤销整组授权           |

授权请求包含 `client_id`、已注册的 `redirect_uri`、`response_type=code`、`scope=mcp`、`resource=https://config.example.com/mcp` 和 PKCE 参数 `code_challenge`、`code_challenge_method=S256`。客户端应生成并检查 `state`。授权码兑换需发送同一回调地址、`code_verifier` 和 `resource`，无需客户端密钥。

访问令牌最长有效 1 小时，仅用于 `/mcp`。声明 `refresh_token` grant 的客户端可串行刷新并保存新令牌对；重复兑换授权码或重用旧刷新令牌会撤销该授权。需要限制到具体项目或操作时，请使用 API Key。

## 排查错误

依次检查 HTTP 状态、JSON-RPC 的顶层 `error` 和 `result.isError`。HTTP 200 也可能包含工具失败。

| 状态                    | 含义                                                                                           |
| ----------------------- | ---------------------------------------------------------------------------------------------- |
| HTTP 401                | 缺少凭据，或者凭据无效、过期、已撤销                                                           |
| HTTP 403                | Origin 或浏览器会话校验失败                                                                    |
| HTTP 405                | 未使用 POST                                                                                    |
| HTTP 400                | 协议请求头不支持，或 JSON 无法解析（错误码 `-32700`）                                          |
| `error.code = -32600`   | JSON-RPC 版本、方法字段或 ID 无效                                                              |
| `error.code = -32601`   | 未知 JSON-RPC 方法                                                                             |
| `error.code = -32602`   | 未知工具，或参数不符合 schema                                                                  |
| `error.code = -32603`   | 内部编码或响应解析失败                                                                         |
| `result.isError = true` | 工具已进入业务处理；查看 `structuredContent.error` 和 `http_status`，例如 400、403、404 或 409 |
