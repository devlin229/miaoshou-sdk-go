# 妙手 Go SDK

当前为基础框架，尚未对接具体业务接口。使用 Go 1.22+，仅依赖标准库。
模块路径暂定为 `github.com/devlin229/miaoshou-sdk-go`，发布前需与实际仓库地址核对。

## 初始化

```go
import (
    "os"

    "github.com/devlin229/miaoshou-sdk-go/miaoshou"
)

client, err := miaoshou.NewClient(
    os.Getenv("MIAOSHOU_APP_KEY"),
    os.Getenv("MIAOSHOU_APP_SECRET"),
)
if err != nil {
    // 由调用方处理配置错误。
    return
}
_ = client // 后续业务方法将基于该 Client 扩展。
```

Client 创建时不发送网络请求。每个 Client 使用独立凭证，由调用方管理生命周期和并发复用。

默认超时为 30 秒，可通过 `WithHTTPClient(&http.Client{Timeout: ...})` 自定义。
传入客户端会被浅拷贝，其 Transport 仍共享，SDK 不修改原客户端。
`WithBaseURL("http://localhost:8080")` 可用于本地调试，只接受域名根地址。

## 框架能力

- `Sign`：按现有文档计算 HMAC-SHA256 签名。
- `Client.Do(ctx, path, body, &data)`：公共 POST JSON 请求，自动携带鉴权头并解码 `data`。
- `Response`：公共响应结构；`APIError` 和 `HTTPError` 可通过 `errors.As` 判断。
- 支持 context 取消，网络错误保留错误链，可通过 `errors.Is` 判断。

`Do` 的 path 是实际 API 路径，可带 query；签名不含 query。
body 仅序列化一次，签名和发送使用完全相同的字节；nil body 发送空正文，nil out 忽略数据。
HTTP 2xx 仍会校验公共响应的 `result`，业务失败返回 `APIError`。
非 2xx 返回 `HTTPError`，原始正文保存在其 `Body` 字段。
默认不重试、不跟随重定向，也不管理限流或凭证存储。
自定义 HTTP 客户端的超时按其原值保留；设置为 0 时需由调用方通过 context 控制超时。

## 文件结构

```text
miaoshou-sdk-go/
├── go.mod
├── miaoshou/
│   ├── client.go       客户端、配置和通用请求
│   ├── signature.go    公共签名
│   ├── response.go     公共响应和错误
│   └── client_test.go  本地协议测试
├── docs/
│   ├── miaoshou-api/   现有平台文档
│   └── sdk-framework.md 框架结构说明
├── README.md
└── AGENTS.md
```

后续业务接口在 `miaoshou/` 中按领域增加服务入口（例如 `miaoshou/shops.go`），请求与响应类型放在对应领域子目录（例如 `miaoshou/shops/`），复用 `Do`。当前不创建空业务目录。
当前文档只有公共协议和业务索引，不能把文档链接当作 API 路径；待补齐接口详情后再实现业务方法。
签名与协议依据 [本地快速接入文档](docs/miaoshou-api/quick-start.md)，尚未进行真实平台联调。

## 检查

```sh
go test ./...
go test -race ./...
go vet ./...
```
