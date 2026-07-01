package model

// CreateOrderRequest is the request for creating a payment order via API key.
type CreateOrderRequest struct {
	AccessKeyID     string `json:"accessKeyId"`
	MerchantOrderID string `json:"merchantOrderId"`
	MerchantChannel string `json:"merchantChannel,omitempty"`
	BlockChain      string `json:"blockChain"`
	TokenSymbol     string `json:"tokenSymbol"`
	Amount          string `json:"amount"`
	SplitterAddress string `json:"splitterAddress"`
	Subject         string `json:"subject,omitempty"`
	Remark          string `json:"remark,omitempty"`
	Param1          string `json:"param1,omitempty"`
	Param2          string `json:"param2,omitempty"`
	CallbackURL     string `json:"callbackUrl,omitempty"`
	Extra           string `json:"extra,omitempty"`
	ExpireDuration  int64  `json:"expireDuration,omitempty"` // seconds
	PayWebType      int    `json:"payWebType,omitempty"`
}

// QueryOrderRequest is the request for querying a payment order.
type QueryOrderRequest struct {
	PayOrderID      string `json:"payOrderId"`
	MerchantOrderID string `json:"merchantOrderId"`
	AccessSign      string `json:"accessSign"`
}

// ConfirmPaidRequest is the request for confirming a payment transaction.
type ConfirmPaidRequest struct {
	PayOrderID      string `json:"payOrderId"`
	MerchantOrderID string `json:"merchantOrderId"`
	AccessSign      string `json:"accessSign"`
	PayTxID         string `json:"payTxId"`
}

// CancelOrderRequest is the request for canceling a payment order via API key.
type CancelOrderRequest struct {
	PayOrderID string `json:"payOrderId"`
}
