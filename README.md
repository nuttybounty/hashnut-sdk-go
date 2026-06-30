# HashNut Go SDK

Go SDK for integrating with HashNut Payment API (V4).

## Installation

```bash
go get github.com/hashnut/hashnut-go-sdk
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"

    hashnut "github.com/hashnut/hashnut-go-sdk"
    "github.com/hashnut/hashnut-go-sdk/model"
)

func main() {
    // Initialize client (testMode=true for testnet)
    client := hashnut.NewClient("your-secret-key", true)

    // Create a payment order
    order, err := client.CreateOrder(&model.CreateOrderRequest{
        AccessKeyID:     "your-access-key-id",
        MerchantOrderID: "order-001",
        ChainCode:       "trc20",
        CoinCode:        "usdt",
        Amount:          "10.00",
        SplitterAddress: "your-splitter-address",
        ExpireDuration:  600,
        CallbackURL:     "https://example.com/callback",
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Pay Order ID: %s\n", order.PayOrderID)
    fmt.Printf("Receipt Address: %s\n", order.ReceiptAddress)
    fmt.Printf("Access Sign: %s\n", order.AccessSign)
}
```

## API Reference

### Client

```go
// Create a new client
client := hashnut.NewClient(secretKey, testMode)

// With custom options
client := hashnut.NewClient(secretKey, testMode,
    hashnut.WithBaseURL("https://custom-url.com/api/v4.0.0"),
    hashnut.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}),
)
```

| Parameter | Type | Description |
|-----------|------|-------------|
| `secretKey` | `string` | HMAC-SHA256 signing key from merchant dashboard |
| `testMode` | `bool` | `true` for testnet, `false` for production |

### Methods

#### CreateOrder

Creates a payment order via API key. Request is signed with HMAC-SHA256.

```go
order, err := client.CreateOrder(&model.CreateOrderRequest{
    AccessKeyID:     "your-access-key-id",  // Required
    MerchantOrderID: "order-001",           // Required, unique per order
    ChainCode:       "trc20",               // Required
    CoinCode:        "usdt",                // Required
    Amount:          "10.00",               // Required
    SplitterAddress: "T...",                // Required, V4 split wallet address
    Subject:         "Product Name",        // Optional
    ExpireDuration:  600,                   // Optional, seconds
    CallbackURL:     "https://...",         // Optional, payment result webhook
})
```

#### QueryOrder

Queries a payment order by ID. Requires `accessSign` returned from `CreateOrder`.

```go
order, err := client.QueryOrder(&model.QueryOrderRequest{
    PayOrderID:      "01ABC...",
    MerchantOrderID: "order-001",
    AccessSign:      "3B08...",
})
```

#### ConfirmPaid

Submits a payment transaction ID after the customer has paid on-chain.

```go
err := client.ConfirmPaid(&model.ConfirmPaidRequest{
    PayOrderID:      "01ABC...",
    MerchantOrderID: "order-001",
    AccessSign:      "3B08...",
    PayTxID:         "tx-hash-on-chain",
    ChainCode:       "trc20",
})
```

#### CancelOrder

Cancels an unpaid order. Request is signed with HMAC-SHA256.

```go
err := client.CancelOrder(&model.CancelOrderRequest{
    PayOrderID: "01ABC...",
})
```

#### QueryChains

Returns all supported blockchains.

```go
chains, err := client.QueryChains()
for _, c := range chains {
    fmt.Printf("%s - %s\n", c.Chain, c.ChainDesc)
}
```

#### QueryCoins

Returns all supported cryptocurrencies.

```go
coins, err := client.QueryCoins()
for _, c := range coins {
    fmt.Printf("%s/%s\n", c.ChainCode, c.CoinCode)
}
```

## Authentication

Signed requests include three HTTP headers:

| Header | Description |
|--------|-------------|
| `hashnut-request-uuid` | Unique request identifier |
| `hashnut-request-timestamp` | Unix millisecond timestamp |
| `hashnut-request-sign` | `Base64(HMAC-SHA256(secretKey, uuid + timestamp + body))` |

Only `CreateOrder` and `CancelOrder` require signing. Other methods use `accessSign` for verification.

## Order States

| Constant | Value | Description |
|----------|-------|-------------|
| `OrderStateInit` | 0 | Created, awaiting payment |
| `OrderStatePaid` | 1 | Payment received, pending confirmation |
| `OrderStateConfirming` | 2 | Blockchain confirming |
| `OrderStateSuccess` | 3 | Payment confirmed |
| `OrderStateFinish` | 4 | Order completed |
| `OrderStateFailed` | -1 | Payment failed |
| `OrderStateExpired` | -2 | Order expired |
| `OrderStateCanceled` | -3 | Order canceled |

## Environments

| Environment | Base URL |
|-------------|----------|
| Production | `https://defi.hashnut.io/api/v4.0.0` |
| Testnet | `https://testnet.hashnut.io/api/v4.0.0` |

## License

MIT
