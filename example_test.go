package hashnut_test

import (
	"fmt"
	"log"

	hashnut "github.com/nuttybounty/hashnut-sdk-go/v4"
	"github.com/nuttybounty/hashnut-sdk-go/v4/model"
)

func Example_createAndQueryOrder() {
	// 1. 初始化客户端（testMode=true 使用测试网）
	client := hashnut.NewClient("your-secret-key", true)

	// 2. 创建支付订单
	order, err := client.CreateOrder(&model.CreateOrderRequest{
		AccessKeyID:     "your-access-key-id",
		MerchantOrderID: "order-001",
		ChainCode:       "trc20",
		CoinCode:        "usdt",
		Amount:          "10.00",
		SplitterAddress: "TAsXR6bKbNNQuCfvustbQfQi1mQbj2a5EV",
		ExpireDuration:  300,
		CallbackURL:     "https://example.com/callback",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("订单创建成功: %s\n", order.PayOrderID)
	fmt.Printf("收款地址: %s\n", order.ReceiptAddress)
	fmt.Printf("AccessSign: %s\n", order.AccessSign)

	// 3. 查询订单
	queried, err := client.QueryOrder(&model.QueryOrderRequest{
		PayOrderID:      order.PayOrderID,
		MerchantOrderID: "order-001",
		AccessSign:      order.AccessSign,
	})
	if err != nil {
		log.Fatal(err)
	}
	stateInt, _ := queried.State.Int64()
	fmt.Printf("订单状态: %s\n", model.OrderStateString(int(stateInt)))

	// 4. 确认支付（用户链上支付后）
	err = client.ConfirmPaid(&model.ConfirmPaidRequest{
		PayOrderID:      order.PayOrderID,
		MerchantOrderID: "order-001",
		AccessSign:      order.AccessSign,
		PayTxID:         "链上交易哈希",
		ChainCode:       "trc20",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("支付确认成功")

	// 5. 取消订单（未支付时）
	err = client.CancelOrder(&model.CancelOrderRequest{
		PayOrderID: order.PayOrderID,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("订单已取消")
}

func Example_queryConfig() {
	client := hashnut.NewClient("your-secret-key", true)

	// 查询支持的链
	chains, err := client.QueryChains()
	if err != nil {
		log.Fatal(err)
	}
	for _, c := range chains {
		fmt.Printf("链: %s (%s)\n", c.Chain, c.ChainDesc)
	}

	// 查询支持的币种
	coins, err := client.QueryCoins()
	if err != nil {
		log.Fatal(err)
	}
	for _, c := range coins {
		fmt.Printf("币种: %s/%s\n", c.ChainCode, c.CoinCode)
	}
}
