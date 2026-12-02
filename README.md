# 妙手 Go SDK

妙手开放平台的 Go SDK，使用 Go 1.22+，仅依赖标准库。
当前包含本地 OpenAPI 导出中的 233 个接口，按 23 个服务领域组织；AI 公共服务与图片空间分别提供入口。
接口字段、类型及必填规则以 OpenAPI Schema 为准。

模块路径为 `github.com/devlin229/miaoshou-sdk-go`，SDK 主包为 `github.com/devlin229/miaoshou-sdk-go/miaoshou`。

## 安装

在发布版本标签后，调用方可在自己的 Go 项目中安装：

```sh
go get github.com/devlin229/miaoshou-sdk-go@latest
```

## 使用示例

通过环境变量向调用方程序提供 `MIAOSHOU_APP_KEY` 和 `MIAOSHOU_APP_SECRET`。
SDK 不自动读取环境变量，也不保存凭证。

```go
package main

import (
    "context"
    "encoding/json"
    "fmt"
    "os"
    "time"

    "github.com/devlin229/miaoshou-sdk-go/miaoshou"
    "github.com/devlin229/miaoshou-sdk-go/miaoshou/shops"
)

func main() {
    client, err := miaoshou.NewClient(
        os.Getenv("MIAOSHOU_APP_KEY"),
        os.Getenv("MIAOSHOU_APP_SECRET"),
    )
    if err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    data, err := client.Shops().GetShopList(ctx, &shops.GetShopListRequest{
        Platform: "tiktok",
        Site:     "US",
        PageNo:   1,
        PageSize: 20,
    })
    if err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }

    output, err := json.MarshalIndent(data, "", "  ")
    if err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
    fmt.Println(string(output))
}
```

`Client` 创建时不发送网络请求。每个实例使用独立凭证，由调用方管理生命周期并复用。
所有业务方法接受 `context.Context`；返回的响应类型对应接口公共信封中的 `data`。
文档未定义 `data` 的操作只返回 `error`。

## 服务入口

调用方式为 `client.领域入口().接口方法(ctx, req)`；无请求正文的方法只传 `ctx`。
请求与响应类型从对应的领域子包导入，例如 `miaoshou/shops`。

| 领域 | Client 入口 | 类型子包 |
|---|---|---|
| 店铺 | `Shops()` | `shops` |
| 公共采集箱 | `PublicCollection()` | `publiccollection` |
| TK 采集箱 | `TikTokCollection()` | `tiktokcollection` |
| TEMU 全托采集箱 | `TemuFullCollection()` | `temufullcollection` |
| TEMU 半托采集箱 | `TemuSemiCollection()` | `temusemicollection` |
| SHEIN 全托采集箱 | `SheinFullCollection()` | `sheinfullcollection` |
| SHEIN 半托采集箱 | `SheinSemiCollection()` | `sheinsemicollection` |
| OZON 采集箱 | `OzonCollection()` | `ozoncollection` |
| Shopee 采集箱 | `ShopeeCollection()` | `shopeecollection` |
| 美客多采集箱 | `MercadolibreCollection()` | `mercadolibrecollection` |
| 在线产品管理 | `OnlineProducts()` | `onlineproducts` |
| AI 公共服务 | `AI()` | `ai` |
| 图片空间 | `ImageSpace()` | `imagespace` |
| 履约与售后 | `Fulfillment()` | `fulfillment` |
| 包裹与采购记录 | `Packages()` | `packages` |
| 采购单 | `PurchaseOrders()` | `purchaseorders` |
| 供应商 | `Suppliers()` | `suppliers` |
| 仓储商品 | `WarehouseProducts()` | `warehouseproducts` |
| 数据统计 | `Analytics()` | `analytics` |
| 库存 | `Inventory()` | `inventory` |
| 仓库 | `Warehouses()` | `warehouses` |
| 出入库 | `StockMovements()` | `stockmovements` |
| 货源账号 | `SourcingAccounts()` | `sourcingaccounts` |

接口方法名由 API 路径最后一段转换而来，例如 `get_shop_list` 对应 `GetShopList`。

## 请求类型与配置

- 可选请求字段使用指针，`nil` 表示不传；非 nil 指针可显式传入 0、false、空数组或空对象。
- Schema 的 `integer` 使用 `int64`，`number` 使用 `json.Number`，例如 `json.Number("12.34")`。
- Schema 未定义内部字段的动态对象使用 `json.RawMessage`；字段约束写在类型注释中，由调用方按协议填写。
- 部分接口的 `TimerToken` 是可选查询参数，不写入 JSON 正文。

默认请求地址为 `https://openapi-erp.91miaoshou.com`，超时为 30 秒。
可通过 `WithHTTPClient` 配置自定义 HTTP 客户端：

```go
// 需导入 net/http 和 time。
client, err := miaoshou.NewClient(appKey, appSecret,
    miaoshou.WithHTTPClient(&http.Client{Timeout: 60 * time.Second}),
)
```

传入客户端会被浅拷贝，其 Transport 仍共享；SDK 不修改原客户端。
自定义客户端的 Timeout 按传入值保留，0 表示无客户端超时，可由调用方通过 context 限制。
`WithBaseURL("http://localhost:8080")` 可用于本地调试，只接受 HTTP(S) 域名根地址。
SDK 不自动重试、不跟随重定向，也不管理限流和凭证存储。

## 公共请求与错误

`Client.Do(ctx, path, body, &data)` 提供通用 POST JSON 请求，自动携带公共鉴权头并解码 `data`。
JSON 只序列化一次，签名与发送使用相同字节；签名路径不含域名和查询参数。
`nil` 正文发送空正文，`nil` 输出忽略 `data`，仍校验公共响应。

业务失败返回 `*miaoshou.APIError`，非 2xx HTTP 响应返回 `*miaoshou.HTTPError`。
两者的 `Error()` 都原样返回服务端响应正文，调用方也可通过 `errors.As` 读取错误类型和字段。
网络、编码和解码错误保留错误链，可通过 `errors.Is`、`errors.As` 判断。
只有 `FetchItem` 按文档兼容缺少 `result`、通过 `code` 判断成功的响应。

## 目录结构

```text
miaoshou-sdk-go/
├── go.mod
├── miaoshou/
│   ├── client.go       # Client、配置和公共 HTTP 请求
│   ├── signature.go    # 公共签名
│   ├── response.go     # 公共响应和错误
│   ├── shops.go        # 店铺服务入口
│   ├── shops/          # 每个店铺接口的请求、响应及嵌套类型
│   ├── packages.go     # 包裹服务入口
│   ├── packages/       # 包裹接口类型
│   └── ...             # 其他领域沿用相同结构
├── README.md
└── AGENTS.md
```

`docs/`、`scripts/` 和本地 `test/` 目录按仓库当前忽略规则不随源码提交；使用 SDK 不依赖这些目录。

## 构建

本项目是库，无独立应用启动入口。需要自行编译时，在模块根目录执行：

```sh
go build ./...
```
