# HashNut Go SDK

用于对接 HashNut 支付 API（V4 版本）的 Go SDK。

## 安装

```bash
go get github.com/hashnut/hashnut-go-sdk
```

## 快速开始

```go
package main

import (
    "fmt"
    "log"

    hashnut "github.com/hashnut/hashnut-go-sdk"
    "github.com/hashnut/hashnut-go-sdk/model"
)

func main() {
    // 初始化客户端（testMode=true 使用测试网）
    client := hashnut.NewClient("你的密钥", true)

    // 创建支付订单
    order, err := client.CreateOrder(&model.CreateOrderRequest{
        AccessKeyID:     "你的AccessKeyId",
        MerchantOrderID: "order-001",
        ChainCode:       "trc20",
        CoinCode:        "usdt",
        Amount:          "10.00",
        SplitterAddress: "你的分账合约地址",
        ExpireDuration:  600,
        CallbackURL:     "https://example.com/callback",
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("支付订单 ID: %s\n", order.PayOrderID)
    fmt.Printf("收款地址: %s\n", order.ReceiptAddress)
    fmt.Printf("AccessSign: %s\n", order.AccessSign)
}
```

## 接口说明

### 客户端初始化

```go
// 基本用法
client := hashnut.NewClient(secretKey, testMode)

// 自定义选项
client := hashnut.NewClient(secretKey, testMode,
    hashnut.WithBaseURL("https://custom-url.com/api/v4.0.0"),
    hashnut.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}),
)
```

| 参数 | 类型 | 说明 |
|------|------|------|
| `secretKey` | `string` | HMAC-SHA256 签名密钥，从商户后台获取 |
| `testMode` | `bool` | `true` 测试网，`false` 正式环境 |

### 方法列表

#### CreateOrder - 创建支付订单

通过 API Key 创建支付订单，请求使用 HMAC-SHA256 签名。

```go
order, err := client.CreateOrder(&model.CreateOrderRequest{
    AccessKeyID:     "你的AccessKeyId",   // 必填
    MerchantOrderID: "order-001",         // 必填，每笔订单唯一
    ChainCode:       "trc20",             // 必填
    CoinCode:        "usdt",              // 必填
    Amount:          "10.00",             // 必填
    SplitterAddress: "T...",              // 必填，V4 分账合约地址
    Subject:         "商品名称",           // 可选
    ExpireDuration:  600,                 // 可选，过期时间（秒）
    CallbackURL:     "https://...",       // 可选，支付结果回调地址
})
```

#### QueryOrder - 查询订单

根据订单 ID 查询订单信息，需要 `CreateOrder` 返回的 `accessSign`。

```go
order, err := client.QueryOrder(&model.QueryOrderRequest{
    PayOrderID:      "01ABC...",
    MerchantOrderID: "order-001",
    AccessSign:      "3B08...",
})
```

#### ConfirmPaid - 确认支付

用户链上支付后，提交交易哈希。

```go
err := client.ConfirmPaid(&model.ConfirmPaidRequest{
    PayOrderID:      "01ABC...",
    MerchantOrderID: "order-001",
    AccessSign:      "3B08...",
    PayTxID:         "链上交易哈希",
    ChainCode:       "trc20",
})
```

#### CancelOrder - 取消订单

取消未支付的订单，请求使用 HMAC-SHA256 签名。

```go
err := client.CancelOrder(&model.CancelOrderRequest{
    PayOrderID: "01ABC...",
})
```

#### QueryChains - 查询支持的链

```go
chains, err := client.QueryChains()
for _, c := range chains {
    fmt.Printf("%s - %s\n", c.Chain, c.ChainDesc)
}
```

#### QueryCoins - 查询支持的币种

```go
coins, err := client.QueryCoins()
for _, c := range coins {
    fmt.Printf("%s/%s\n", c.ChainCode, c.CoinCode)
}
```

## 签名机制

需要签名的请求会自动添加以下 HTTP 头：

| 请求头 | 说明 |
|--------|------|
| `hashnut-request-uuid` | 唯一请求标识 |
| `hashnut-request-timestamp` | Unix 毫秒时间戳 |
| `hashnut-request-sign` | `Base64(HMAC-SHA256(密钥, uuid + timestamp + body))` |

仅 `CreateOrder` 和 `CancelOrder` 需要签名，其他方法通过 `accessSign` 验证。

## 订单状态

| 常量 | 值 | 说明 |
|------|------|------|
| `OrderStateInit` | 0 | 已创建，等待支付 |
| `OrderStatePaid` | 1 | 已支付，等待确认 |
| `OrderStateConfirming` | 2 | 区块链确认中 |
| `OrderStateSuccess` | 3 | 支付成功 |
| `OrderStateFinish` | 4 | 订单完成 |
| `OrderStateFailed` | -1 | 支付失败 |
| `OrderStateExpired` | -2 | 订单过期 |
| `OrderStateCanceled` | -3 | 订单已取消 |

## 环境地址

| 环境 | 地址 |
|------|------|
| 正式环境 | `https://defi.hashnut.io/api/v4.0.0` |
| 测试网 | `https://testnet.hashnut.io/api/v4.0.0` |

## 许可证

MIT
