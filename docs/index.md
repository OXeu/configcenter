# Configcenter 接入指南

Configcenter 按项目和环境集中管理应用配置。比如「账单服务」可以在 `production` 和 `staging` 中分别设置 `db.pool`。

## 从这里开始

1. 通过 OAuth 登录管理界面，创建项目。系统会同时创建 `production` 环境。
2. 在目标环境中添加配置，例如把 `db.pool` 设为字符串 `"20"`。
3. 在账户菜单的「密钥」页面创建 API Key，为目标项目授予 `config:read`。复制完整 token，放进调用方的密钥存储。
4. 选一种接入方式，传入服务根地址 `https://config.example.com`、token 和环境标识。指定项目时用项目的 slug，例如 `billing`，项目名称「账单服务」用于展示。

## 选择接入方式

| 你要做什么                                     | 从哪里开始            |
| ---------------------------------------------- | --------------------- |
| 用 curl 或任意语言读写配置、提交提案、管理 Key | [HTTP API](/docs/api) |
| 在 Go 应用中加载配置，使用本地默认值或定时刷新 | [Go SDK](/docs/sdk)   |
| 让 MCP 客户端发现工具、读写配置或提交变更提案  | [MCP 接口](/docs/mcp) |

普通读取会遮盖标记为密钥的配置值。应用确实需要明文时，为它单独授予 `config:read-secrets`，并使用 HTTP 明文接口或 Go SDK 的 `RevealSecrets` 选项。

需要纯文本时，可直接读取 [概览](/docs/index.md)、[HTTP API](/docs/api.md)、[Go SDK](/docs/sdk.md) 和 [MCP](/docs/mcp.md) 的 Markdown 版本。这些地址无需登录。
