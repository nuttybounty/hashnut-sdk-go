// Package hashnut provides a Go SDK for integrating with HashNut Payment API (V4).
package hashnut

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/nuttybounty/hashnut-sdk-go/v4/model"
)

const (
	ProductionURL = "https://defi.hashnut.io/api/v4.0.0"
	TestnetURL    = "https://testnet.hashnut.io/api/v4.0.0"
)

// Client is the HashNut API client.
type Client struct {
	baseURL    string
	payPageURL string // frontend payment page base URL (e.g. https://testnet.hashnut.io/pay)
	secretKey  string
	httpClient *http.Client
}

// Option configures the Client.
type Option func(*Client)

// WithHTTPClient sets a custom http.Client.
func WithHTTPClient(c *http.Client) Option {
	return func(client *Client) {
		client.httpClient = c
	}
}

// WithBaseURL overrides the default base URL.
func WithBaseURL(url string) Option {
	return func(client *Client) {
		client.baseURL = strings.TrimRight(url, "/")
	}
}

// WithPayPageURL sets the frontend payment page URL.
// If not set, it is derived from baseURL by replacing /api/v4.0.0 with /pay.
func WithPayPageURL(url string) Option {
	return func(client *Client) {
		client.payPageURL = strings.TrimRight(url, "/")
	}
}

// NewClient creates a new HashNut API client.
//
//	secretKey: HMAC-SHA256 signing key
//	testMode:  true for testnet, false for production
func NewClient(secretKey string, testMode bool, opts ...Option) *Client {
	baseURL := ProductionURL
	if testMode {
		baseURL = TestnetURL
	}
	c := &Client{
		baseURL:   baseURL,
		secretKey: secretKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// --- Pay Order APIs ---

// CreateOrder creates a payment order via API key.
func (c *Client) CreateOrder(req *model.CreateOrderRequest) (*model.Order, error) {
	var resp model.DataResponse[model.Order]
	if err := c.doSigned("/api/orders/create", req, &resp); err != nil {
		return nil, err
	}
	// Build payUrl if not returned by backend
	if resp.Data.PayURL == "" && resp.Data.PayOrderID != "" {
		resp.Data.PayURL = c.buildPayURL(&resp.Data)
	}
	return &resp.Data, nil
}

// buildPayURL constructs the frontend payment page URL from order fields.
func (c *Client) buildPayURL(order *model.Order) string {
	base := c.payPageURL
	if base == "" {
		// Derive from baseURL: remove /api/v4.0.0 suffix, append /pay
		base = strings.TrimSuffix(c.baseURL, "/api/v4.0.0") + "/pay"
	}
	return base +
		"?payOrderId=" + order.PayOrderID +
		"&merchantOrderId=" + order.MerchantOrderID +
		"&accessSign=" + order.AccessSign +
		"&blockChain=" + order.BlockChain +
		"&payApiVersion=4"
}

// QueryOrder queries a payment order by payOrderId + merchantOrderId + accessSign.
func (c *Client) QueryOrder(req *model.QueryOrderRequest) (*model.Order, error) {
	var resp model.DataResponse[model.Order]
	if err := c.doPost("/api/orders/query", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ConfirmPaid confirms a payment transaction.
func (c *Client) ConfirmPaid(req *model.ConfirmPaidRequest) error {
	var resp model.BaseResponse
	return c.doPost("/pay/orders/confirm", req, &resp)
}

// CancelOrder cancels a payment order via API key.
func (c *Client) CancelOrder(req *model.CancelOrderRequest) error {
	var resp model.BaseResponse
	return c.doSigned("/api/orders/cancel", req, &resp)
}

// --- Config APIs ---

// QueryChains returns all supported chain info.
func (c *Client) QueryChains() ([]model.ChainInfo, error) {
	var resp model.DataResponse[[]model.ChainInfo]
	if err := c.doPost("/config/chains", struct{}{}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// QueryCoins returns all supported coin info.
func (c *Client) QueryCoins() ([]model.CoinInfo, error) {
	var resp model.DataResponse[[]model.CoinInfo]
	if err := c.doPost("/config/coins", struct{}{}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// QueryFiats returns all supported fiat currencies.
func (c *Client) QueryFiats() ([]model.FiatInfo, error) {
	var resp model.DataResponse[[]model.FiatInfo]
	if err := c.doPost("/config/fiats", struct{}{}, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// --- Internal ---

// doPost sends a POST request without HMAC signing.
func (c *Client) doPost(path string, reqBody any, result any) error {
	return c.do(path, reqBody, result, false)
}

// doSigned sends a POST request with HMAC-SHA256 signing headers.
func (c *Client) doSigned(path string, reqBody any, result any) error {
	return c.do(path, reqBody, result, true)
}

func (c *Client) do(path string, reqBody any, result any, sign bool) error {
	body, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	url := c.baseURL + path
	httpReq, err := http.NewRequest("POST", url, strings.NewReader(string(body)))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	if sign {
		uuid := fmt.Sprintf("%d", time.Now().UnixNano())
		timestamp := fmt.Sprintf("%d", time.Now().UnixMilli())
		message := uuid + timestamp + string(body)
		signature := hmacSHA256Base64(c.secretKey, message)

		httpReq.Header.Set("hashnut-request-uuid", uuid)
		httpReq.Header.Set("hashnut-request-timestamp", timestamp)
		httpReq.Header.Set("hashnut-request-sign", signature)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("http %d: %s", resp.StatusCode, string(respBody))
	}

	// Check base response code first
	var base model.BaseResponse
	if err := json.Unmarshal(respBody, &base); err != nil {
		return fmt.Errorf("unmarshal base response: %w", err)
	}
	if base.Code != 0 {
		return fmt.Errorf("api error (code=%d): %s", base.Code, base.Msg)
	}

	if err := json.Unmarshal(respBody, result); err != nil {
		return fmt.Errorf("unmarshal response: %w", err)
	}
	return nil
}

func hmacSHA256Base64(key, message string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(message))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
