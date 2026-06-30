package model

import "encoding/json"

// Order represents a HashNut payment order.
type Order struct {
	PayOrderID      string      `json:"payOrderId"`
	Chain           string      `json:"chain"`
	MerchantAddress string      `json:"merchantAddress"`
	MerchantOrderID string      `json:"merchantOrderId"`
	MerchantChannel string      `json:"merchantChannel"`
	ChainCode       string      `json:"chainCode"`
	CoinCode        string      `json:"coinCode"`
	Amount          json.Number `json:"amount"`
	ObtainAmount    json.Number `json:"obtainAmount"`
	PlatformFee     json.Number `json:"platformFee"`
	PayTxID         string `json:"payTxId"`
	Subject         string `json:"subject"`
	Remark          string `json:"remarkInfo"`
	Extra           string `json:"extra"`
	Param1          string `json:"param1"`
	Param2          string `json:"param2"`
	AccessKeyID     string `json:"accessKeyId"`
	AccessSign      string `json:"accessSign"`
	PayAddress      string `json:"payAddress"`
	ReceiptAddress  string `json:"receiptAddress"`
	State           json.Number `json:"state"`
	ErrorCode       string      `json:"errorCode"`
	ErrorMsg        string      `json:"errorMsg"`
	Rate            json.Number `json:"rate"`
	ConfirmCount    json.Number `json:"confirmCount"`
	PayTxHeight     json.Number `json:"payTxHeight"`
	ExpireTime      json.Number `json:"expireTime"`
	ConfirmPayTime  json.Number `json:"confirmPayTime"`
	PaySuccessTime  json.Number `json:"paySuccessTime"`
	FinishTime      json.Number `json:"finishTime"`
	CreateTime      json.Number `json:"createTime"`
	UpdateTime      json.Number `json:"updateTime"`

	// V4 extended fields
	PayURL          string `json:"payUrl,omitempty"`
	CallbackURL     string `json:"customCallBackUrl,omitempty"`
}

// OrderState constants
const (
	OrderStateInit       = 0
	OrderStatePaid       = 1
	OrderStateConfirming = 2
	OrderStateSuccess    = 3
	OrderStateFinish     = 4
	OrderStateFailed     = -1
	OrderStateExpired    = -2
	OrderStateCanceled   = -3
)

// OrderStateString returns a human-readable state name.
func OrderStateString(state int) string {
	switch state {
	case OrderStateInit:
		return "INIT"
	case OrderStatePaid:
		return "PAID"
	case OrderStateConfirming:
		return "CONFIRMING"
	case OrderStateSuccess:
		return "SUCCESS"
	case OrderStateFinish:
		return "FINISH"
	case OrderStateFailed:
		return "FAILED"
	case OrderStateExpired:
		return "EXPIRED"
	case OrderStateCanceled:
		return "CANCELED"
	default:
		return "UNKNOWN"
	}
}
