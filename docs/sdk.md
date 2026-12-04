# Go SDK

## 安装与首次读取

SDK 是独立模块，需要 Go 1.26 或更高版本。在应用的 Go 模块目录运行：

```sh
go get github.com/OXeu/configcenter/sdk/configcenter
```

创建一把仅绑定一个具体项目的 API Key，为它授予 `config:read`。SDK 从 Key 推断项目，并发送 `Authorization: Bearer <token>`。使用多项目或 `*` Key 时，可改用 [HTTP API](/docs/api) 显式指定项目 slug。

调用 `LoadPool` 时传入服务根地址 `https://config.example.com` 和完整 token。

```go
package integration

import (
	"context"
	"fmt"

	"github.com/OXeu/configcenter/sdk/configcenter"
)

func LoadPool(ctx context.Context, baseURL, apiKey string) (int, error) {
	client, err := configcenter.New(configcenter.Config{
		BaseURL:     baseURL,
		APIKey:      apiKey,
		Environment: "production",
		Defaults:    map[string]string{"db.pool": "10"},
	})
	if err != nil {
		return 0, fmt.Errorf("create config client: %w", err)
	}
	if err := client.Load(ctx); err != nil {
		return 0, fmt.Errorf("load config: %w", err)
	}
	return client.Int("db.pool", 10), nil
}
```

如果服务器上的 `db.pool` 是 `"20"`，首次成功加载后函数返回 `20`。如果远程不可用且没有缓存或 dotenv 值，则使用这里的默认值 `10`。

### 客户端选项

| 字段                    | 用法与默认值                                                                |
| ----------------------- | --------------------------------------------------------------------------- |
| `BaseURL`、`APIKey`     | 远程模式两项都必填。传服务根地址与完整 `cc_…` token；两项都留空进入本地模式 |
| `Environment`           | 环境 slug，默认 `production`                                                |
| `Timeout`、`HTTPClient` | 默认请求超时 30 秒；传入自定义 `HTTPClient` 时由它控制超时                  |
| `CacheTTL`              | 内存缓存默认有效 30 秒，可传正的时间间隔                                    |
| `CacheFile`             | 可选的本地快照文件路径，默认为空                                            |
| `DotenvFiles`           | `nil` 时尝试当前目录的 `.env`；空切片禁用，显式列出的文件必须存在           |
| `Defaults`              | 可选的 `map[string]string`，用于补齐配置                                    |
| `RevealSecrets`         | 默认 `false`。设为 `true` 后使用明文 API，要求 `config:read-secrets`        |
| `OnError`               | 可选的远程错误回调；缺省时用 `slog` 输出告警                                |

`New` 校验选项并尝试读取本地快照，网络读取从 `Load` 等方法开始。普通读取中的密钥值是掩码；用 `Item.Secret` 和 `Item.Masked` 区分密钥和返回形式。明文读取失败时沿用相同的错误处理，也不会改用普通读取接口。

## 加载、缓存与默认值

`Load` 加载整个环境，`LoadPrefix(ctx, "db.")` 将快照替换为指定前缀的配置。每个键按以下顺序取值：

1. 未过期的缓存。
2. Configcenter 当前返回的配置。
3. dotenv 文件（文件列表靠前者优先）。
4. `Config.Defaults`。

空字符串也是有效值。配置载入后，`Get`、`GetDefault`、`Int`、`Bool` 和 `All` 都可以直接读取，无需发请求。整数或布尔值解析失败时使用传给该方法的默认值。

| 方法                                        | 返回                                    |
| ------------------------------------------- | --------------------------------------- |
| `Get(key)`                                  | 值和是否存在                            |
| `GetDefault(key, fallback)`                 | 缺项时返回 `fallback`                   |
| `Int(key, fallback)`、`Bool(key, fallback)` | 解析值，缺项或格式错误时返回 `fallback` |
| `All()`                                     | 按键名排序的配置项副本                  |
| `Environment()`                             | 当前环境 slug                           |

缓存有效且覆盖所需范围时，加载可以跳过远程读取。缓存到期后，下一次加载用 ETag 查询变更；收到 304 会续期，收到新内容会更新缓存。过期值无法用于远程失败时的回退。dotenv 每次加载时重新解析，文件中的键保留原名，进程环境变量保持原样。

设置 `CacheFile` 可以跨重启使用上次成功读取的快照。SDK 会原子更新文件，并尝试用 ETag 验证已过期的快照。环境或文件格式版本不匹配的快照会被忽略。文件可能包含配置明文，请存放在应用的受限目录，并为每个项目和环境使用独立文件。

本地模式下，`Put`、`PutMany` 和 `EnsureDefaults` 的值可立即读取，且不受远程缓存 TTL 限制。设置 `CacheFile` 可持久化这些值；省略时仅保存在当前客户端的内存中。

## 批量读写与初始化

| 方法                            | 行为                                                                    | 远程权限                                             |
| ------------------------------- | ----------------------------------------------------------------------- | ---------------------------------------------------- |
| `ReadMany(ctx, keys)`           | 直接读取后端并返回 `map[string]string`，缺项略过；接受 1–500 个不同的键 | `config:read`，或明文模式下的 `config:read-secrets`  |
| `Put(ctx, key, value)`          | 写一项并更新缓存，值为字符串                                            | `projects:read`、`environments:read`、`config:write` |
| `PutMany(ctx, values)`          | 用 `map[string]string` 一次写入 1–500 项，整批成功后更新缓存            | 同 `Put`                                             |
| `EnsureDefaults(ctx, defaults)` | 读取后端，批量补齐缺失键，再刷新快照                                    | 读取与写入权限                                       |

`ReadMany` 不使用回退值，也不替换快照。SDK 参数仍使用独立键字符串和字符串值。要只改已有密钥的描述并保留原值，请直接使用 [HTTP 批量写入接口](/docs/api)。

`EnsureDefaults` 保留读到的现有值。本地 dotenv 或 `Defaults` 中已有同名键，也可以补齐远程缺项。读取和写入是两个请求，首次远程初始化应由一个实例执行。

## 定时刷新

在应用运行期间保留传给 `Watch` 的 context，退出时取消：

```go
watchCtx, cancel := context.WithCancel(ctx)
defer cancel()
if err := client.Watch(watchCtx, configcenter.WatchOptions{
	Interval: 30 * time.Second,
	OnChange: func(items []configcenter.Item) {
		logger.Info("configuration changed", "keys", len(items))
	},
}); err != nil {
	return fmt.Errorf("start configuration watcher: %w", err)
}
```

`Watch` 先同步加载一次完整快照，再启动后台轮询。间隔为零或负数时使用 30 秒。轮询仍遵守 `CacheTTL`，只有配置内容变化才会调用 `OnChange`。

## 错误处理

| 操作                                           | 失败时的行为                                     |
| ---------------------------------------------- | ------------------------------------------------ |
| `Load`、`LoadPrefix`、`Watch`                  | 远程失败时使用可用来源，并调用错误回调或输出告警 |
| 本地来源失败、调用方取消 context               | 返回错误；`Watch` 启动后的刷新错误通过回调报告   |
| `ReadMany`、`Put`、`PutMany`、`EnsureDefaults` | 后端错误直接返回，远程写入失败时不会改写本地文件 |

`WatchOptions.OnError` 优先于 `Config.OnError`。直接访问后端时，可用 `errors.Is(err, configcenter.ErrNotFound)` 判断映射为该错误的 404，例如读取不存在的环境。

自定义配置来源可实现 `DataSource.Read(ctx, prefix)`。使用 `Sources` 或 `LoadSnapshot` 可按顺序合并多个来源，例如 `DotenvSource` 和 `MapSource`。它们会返回来源错误；`Snapshot` 提供 `Get`、`GetDefault` 和 `All`。
