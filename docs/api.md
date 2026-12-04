# HTTP API

## 快速开始

在项目「账单服务」（slug 为 `billing`）的 `production` 环境添加 `db.pool`。创建一把对此项目有 `config:read` 权限的 API Key，然后在终端执行：

```sh
CC_URL=https://config.example.com
# 先通过调用方的密钥存储设置 CC_KEY，值为完整的 cc_… token
curl -fsS -H "Authorization: Bearer $CC_KEY" \
  "$CC_URL/api/v1/projects/billing/environments/production/items/db.pool"
```

成功返回 HTTP 200：

```json
{
  "key": "db.pool",
  "value": "20",
  "secret": false,
  "masked": false,
  "description": "数据库连接池大小",
  "updated_at": "2026-01-01T00:00:00Z"
}
```

`CC_URL` 是部署地址，不带尾部斜杠。把示例中的域名、项目和环境换成你的实际值。

## 认证与权限

| 方式       | 请求头                                               | 适用范围                             |
| ---------- | ---------------------------------------------------- | ------------------------------------ |
| API Key    | `Authorization: Bearer cc_…`                         | 所有 REST 接口，按 Key 的 scope 授权 |
| 浏览器会话 | 会话 Cookie，写入和 POST 明文读取另带 `X-CSRF-Token` | 管理接口，按账号角色和项目归属授权   |

发送 JSON 请求体时带上 `Content-Type: application/json`。显式提供 `Authorization` 时，服务按该凭据认证。MCP OAuth 访问令牌只用于 `/mcp`。

路径里的 `:project` 和 `:env` 分别是项目和环境的 slug，如 `billing` 和 `production`；`name` 是界面上的展示名称。slug 长 1–63 字符，以小写字母或数字开头，后续可用小写字母、数字和连字符。

每个 scope 由一个 `project` 和一组 `permissions` 组成，覆盖该项目的所有环境。管理员可用 `"*"` 授权所有项目，包括未来创建的项目。不同操作分别授权，例如只授予 `config:write` 的 Key 可以写配置，但读取还需要 `config:read`。

| 权限                                                             | 能做什么                                                  |
| ---------------------------------------------------------------- | --------------------------------------------------------- |
| `projects:read`、`projects:write`、`projects:delete`             | 列出项目、更新项目、删除项目；创建项目需要 `*` 上的写权限 |
| `environments:read`、`environments:write`、`environments:delete` | 列出环境、创建或更新环境、删除环境                        |
| `config:read`、`config:read-secrets`                             | 普通读取、通过专用接口读明文                              |
| `config:write`、`config:delete`                                  | 新增或更新配置、删除配置                                  |
| `proposals:read`、`proposals:write`、`proposals:review`          | 列表、提交、审核提案                                      |
| `keys:read`、`keys:write`                                        | 列出 Key、创建或管理 Key                                  |
| `users:read`、`users:write`、`users:delete`                      | 列出用户、改角色、删除用户；仅限 `*`                      |
| `settings:read`、`settings:write`                                | 读取和修改系统设置；仅限 `*`                              |

## 读取配置

| 方法和路径                                                   | 所需权限                               | 用途                                                        |
| ------------------------------------------------------------ | -------------------------------------- | ----------------------------------------------------------- |
| `GET /api/v1/projects/:project/environments/:env/items/:key` | `config:read`                          | 读取单项；键名含 `/` 时将它编码为 `%2F`                     |
| `GET /api/v1/projects/:project/environments/:env/items`      | `config:read`                          | 读取项目环境中的配置                                        |
| `GET /api/v1/agent/environments/:env/values`                 | `config:read`                          | 用 API Key 读取配置，支持 `project` 查询参数                |
| `GET /api/v1/agent/project`                                  | `projects:read` 和 `environments:read` | 用 API Key 发现项目与环境，返回 `project` 和 `environments` |

Agent 接口的 `project` 传项目 slug。Key 只绑定一个具体项目时可以省略；绑定多个项目或带 `*` 时必须显式指定。

### 按前缀或按键读取

| 查询参数 | 示例                                                          | 行为                                               |
| -------- | ------------------------------------------------------------- | -------------------------------------------------- |
| 无       | `/items`                                                      | 返回该环境全部配置                                 |
| `prefix` | `?prefix=db.`                                                 | 返回键名以该字符串开头的配置；空前缀等同于不筛选   |
| `keys`   | `?keys=db.pool&keys=db.timeout` 或 `?keys=db.pool,db.timeout` | 返回指定的配置，并在 `missing_keys` 列出未找到的键 |

两种 `keys` 写法可以混用。服务按逗号拆分，去掉两端空白与空段，再按首次出现的顺序去重。去重后须有 1–500 个键；可以同时传空的 `prefix=`，给定非空前缀则返回 400。普通列表和 Agent 明文批量读取使用相同的筛选规则。

```sh
curl -fsS -G -H "Authorization: Bearer $CC_KEY" \
  --data-urlencode 'project=billing' \
  --data-urlencode 'keys=db.pool, db.timeout, db.pool' \
  "$CC_URL/api/v1/agent/environments/production/values"
```

如果只配置了 `db.pool`，响应如下：

```json
{
  "project": "billing",
  "environment": "production",
  "items": [
    {
      "key": "db.pool",
      "value": "20",
      "secret": false,
      "masked": false,
      "description": "数据库连接池大小",
      "updated_at": "2026-01-01T00:00:00Z"
    }
  ],
  "missing_keys": ["db.timeout"]
}
```

`items` 按键名排序，无匹配时为 `[]`。只有按键读取时才有 `missing_keys`，全部找到时为 `[]`。普通列表响应带 `ETag` 和 `Cache-Control: no-cache`；下次传入匹配的 `If-None-Match` 可收到无正文的 304。

## 写入配置与批量更新

下表中的 `/items` 指 `/api/v1/projects/:project/environments/:env/items`。项目和环境须已存在。

| 方法和路径           | 所需权限        | 成功响应                |
| -------------------- | --------------- | ----------------------- |
| `PUT /items/:key`    | `config:write`  | 200，返回更新后的配置项 |
| `PUT /items`         | `config:write`  | 204，无正文             |
| `DELETE /items/:key` | `config:delete` | 204，无正文             |

| 字段          | 要求和默认值                                                                  |
| ------------- | ----------------------------------------------------------------------------- |
| `key`         | 批量提交时每项必填；单项 PUT 在路径中给出原键，可在正文传 `key` 重命名        |
| `value`       | 字符串，允许 `""`；创建新项和更新普通项时必填，更新已有密钥时可省略以保留原值 |
| `description` | 可选字符串，省略时保存为空字符串                                              |
| `secret`      | 可选布尔值，已有项默认保留标记，新项默认 `false`                              |

键名长 1–191 字符，以字母或数字开头，可用英文字母、数字和 `._:/-`。数字、布尔值和 JSON 配置也要写成字符串，例如 `"20"`、`"false"` 或 `"{\"enabled\":true}"`。

下例将连接池改为 20，同时更新已有密钥 `webhook.token` 的描述：

```sh
curl -fsS -X PUT "$CC_URL/api/v1/projects/billing/environments/production/items" \
  -H "Authorization: Bearer $CC_KEY" \
  -H 'Content-Type: application/json' \
  --data '{
    "items": [
      {"key":"db.pool","value":"20","description":"数据库连接池大小"},
      {"key":"webhook.token","description":"账单回调凭据"}
    ]
  }'
```

`items` 必填，每批 1–500 项，键名不能重复，请求体最大 1 MiB。整批在一个事务中写入；例如 `webhook.token` 尚未创建且缺少 `value`，两项都不会写入。只改已有密钥的描述时，省略 `value` 即可，无需读取密钥明文。

### 项目与环境管理

下表路径均以 `/api/v1` 开头。

| 方法和路径                                          | 所需权限                | 参数                                               |
| --------------------------------------------------- | ----------------------- | -------------------------------------------------- |
| `GET /projects`                                     | `projects:read`         | 返回可读项目                                       |
| `POST /projects`                                    | `*` 的 `projects:write` | 必填 `slug`、`name`；可选 `description`，默认为空  |
| `PATCH /projects/:project`                          | `projects:write`        | 更新 `name` 和 `description`                       |
| `DELETE /projects/:project`                         | `projects:delete`       | 删除项目、环境、配置及提案，并清除该项目的范围授权 |
| `GET /projects/:project/environments`               | `environments:read`     | 环境的 `is_primary` 表示是否为主环境               |
| `POST /projects/:project/environments`              | `environments:write`    | 传入 `slug`、`name`                                |
| `PATCH /projects/:project/environments/:env`        | `environments:write`    | 必填新 `slug` 和 `name`                            |
| `POST /projects/:project/environments/:env/primary` | `environments:write`    | 设置主环境，无需正文                               |
| `DELETE /projects/:project/environments/:env`       | `environments:delete`   | 删除环境及其配置和提案                             |

创建项目时自动创建主环境 `production`。主环境决定管理页面默认打开哪个环境；API 和 SDK 使用显式指定的环境。修改环境 slug 后调用方要改用新地址；删除主环境前要先切换主环境。系统项目的 `production` 环境不能删除或改 slug。

## 密钥与明文读取

设置 `secret: true` 可保护配置值。普通读取、写入响应和提案响应会返回 `secret: true`、`masked: true`，以及类似 `sk-****x123` 的掩码。八个字符以内一律显示 `****`。通过 REST 传入 `secret: false` 需要额外的 `config:read-secrets`。

| 方法和路径                                                           | 所需权限                                  | 返回                                         |
| -------------------------------------------------------------------- | ----------------------------------------- | -------------------------------------------- |
| `POST /api/v1/projects/:project/environments/:env/items/:key/reveal` | `config:read-secrets`                     | 单个配置项，`value` 为明文                   |
| `GET /api/v1/agent/environments/:env/values/reveal`                  | `config:read-secrets`                     | 配置列表，接受 `project`、`prefix` 或 `keys` |
| `POST /api/v1/projects/:project/proposals/:id/reveal`                | `config:read-secrets` 和 `proposals:read` | `{"value":"…"}`；删除提案的值为 `null`       |

```sh
curl -fsS -X POST -H "Authorization: Bearer $CC_KEY" \
  "$CC_URL/api/v1/projects/billing/environments/production/items/webhook.token/reveal"
```

这些响应带 `Cache-Control: no-store`；配置项仍标记 `secret: true`，但 `masked` 为 `false`。明文接口仅通过 REST 提供，MCP 始终返回掩码。提交更新时请填写新值或省略 `value`，避免把掩码写进配置。

## 变更提案

需要审核再生效时，提交提案。下表的 `/proposals` 指 `/api/v1/projects/:project/proposals`。

| 方法和路径                   | 所需权限           | 请求与响应                                                       |
| ---------------------------- | ------------------ | ---------------------------------------------------------------- |
| `GET /proposals`             | `proposals:read`   | 可选 `status=pending`、`applied` 或 `rejected`；默认返回所有状态 |
| `POST /proposals`            | `proposals:write`  | 必填 `environment`、`key`、`action`；返回 201 和新提案           |
| `POST /proposals/:id/review` | `proposals:review` | 必填布尔值 `approve`；返回 200 和更新后的 `proposal`             |

提交示例为 `{"environment":"production","key":"db.pool","action":"set","value":"30","reason":"应对高峰流量"}`。`action` 为 `set` 时需要字符串 `value`，为 `delete` 时可省略。`reason` 默认空字符串，`secret` 可选且会继承已有配置的保护。

新提案状态为 `pending`。审核发送 `{"approve":true}` 立即应用变更，发送 `{"approve":false}` 则拒绝提案。

## API Key 管理

| 方法和路径                     | 所需权限     | 参数与结果                                                             |
| ------------------------------ | ------------ | ---------------------------------------------------------------------- |
| `POST /api/v1/keys`            | `keys:write` | 必填 `name`；可选 `scopes` 和 `expires_at`；返回 201 和 `key`、`token` |
| `GET /api/v1/keys`             | `keys:read`  | 可用 `?project=billing` 筛选；返回 `{"keys":[…]}`                      |
| `PATCH /api/v1/keys/:id`       | `keys:write` | 必填 `name` 和 `scopes`；返回 `key`，保留原 token                      |
| `POST /api/v1/keys/:id/rotate` | `keys:write` | 无需正文；返回新 `token`，旧 token 立即失效                            |
| `DELETE /api/v1/keys/:id`      | `keys:write` | 吊销，返回 204                                                         |
| `GET /api/v1/key-scopes`       | 已认证       | 返回可见项目、权限列表和是否可授权全部项目                             |

`name` 去掉首尾空白后须为 1–128 字节。`expires_at` 采用 RFC 3339，省略表示不过期。创建时省略 `scopes` 等同于 `[]`，该 Key 可查询自己的身份，但没有项目或管理权限。

`scopes` 最多 100 项，每个项目只能出现一次。每项需要项目 slug 或 `"*"`，以及至少一项有效权限；同一 scope 内重复的权限会合并。API Key 调用方必须具有目标范围的 `keys:write`，并且只能授予自己已有的权限。浏览器里的普通用户可管理自己创建的 Key，并为自己拥有的项目授权。

```sh
curl -fsS "$CC_URL/api/v1/keys" \
  -H "Authorization: Bearer $CC_KEY" \
  -H 'Content-Type: application/json' \
  --data '{"name":"billing-worker","scopes":[{"project":"billing","permissions":["config:read"]}]}'
```

```json
{
  "key": {
    "id": 42,
    "name": "billing-worker",
    "prefix": "cc_exampl…",
    "scopes": [{ "project": "billing", "permissions": ["config:read"] }],
    "created_at": "2026-01-01T00:00:00Z",
    "last_used_at": null,
    "expires_at": null
  },
  "token": "cc_REPLACE_WITH_ISSUED_TOKEN"
}
```

完整 token 只在创建和轮换时返回。应用应保存 `token` 字段的值；列表里的 `prefix` 仅供识别。若要先创建一把无权限的 Key，请发送 `{"name":"billing-worker"}`。

### 身份、用户与系统设置

下表路径均以 `/api/v1` 开头。

| 方法和路径          | 所需权限                | 请求与响应                                                                 |
| ------------------- | ----------------------- | -------------------------------------------------------------------------- |
| `GET /me`           | 已认证                  | Key 调用返回 `key`；会话调用返回用户信息和 `csrf`                          |
| `GET /users`        | `*` 的 `users:read`     | 列出用户                                                                   |
| `PATCH /users/:id`  | `*` 的 `users:write`    | 必填 `role`，取 `user` 或 `admin`                                          |
| `DELETE /users/:id` | `*` 的 `users:delete`   | 撤销该用户的会话和 Key，把项目转交调用者                                   |
| `GET /settings`     | `*` 的 `settings:read`  | 返回设置，例如 `{"settings":[{"key":"allow_registration","value":false}]}` |
| `PUT /settings`     | `*` 的 `settings:write` | 必填布尔值 `allow_registration`；返回 204                                  |

## 常见状态码

| 状态码 | 含义                                                         |
| ------ | ------------------------------------------------------------ |
| 200    | 读取或更新成功，有 JSON 正文                                 |
| 201    | 创建成功，有 JSON 正文                                       |
| 204    | 操作成功，无正文                                             |
| 304    | 条件读取命中 ETag，无正文                                    |
| 400    | 请求有误，例如 JSON 无效、必填字段缺失或筛选参数冲突         |
| 401    | 凭据缺失、无效、过期或已撤销                                 |
| 403    | 凭据有效，但权限、项目范围或 CSRF 校验不通过                 |
| 404    | 项目、环境或单项不存在；批量读取通过 `missing_keys` 报告缺项 |
| 409    | 资源冲突，例如标识重复或 Key 被并发修改                      |
| 422    | 触发保护规则，例如试图删除项目的主环境                       |
| 500    | 服务内部错误                                                 |

多数错误返回 JSON，例如 `{"error":"insufficient api key scope"}`。先检查状态码，再读取 `error` 定位原因。
