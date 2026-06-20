package paymenthub

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Config struct {
	BaseURL    string
	AppKey     string
	AppSecret  string
	HTTPClient *http.Client
	Now        func() time.Time
	Nonce      func() string
}

type Client struct {
	baseURL    string
	appKey     string
	appSecret  string
	httpClient *http.Client
	now        func() time.Time
	nonce      func() string
}

type APIResponse struct {
	Code      int            `json:"code"`
	Message   string         `json:"message"`
	Data      map[string]any `json:"data"`
	RequestID string         `json:"request_id"`
}

func NewClient(config Config) *Client {
	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	now := config.Now
	if now == nil {
		now = time.Now
	}

	nonce := config.Nonce
	if nonce == nil {
		nonce = randomNonce
	}

	return &Client{
		baseURL:    strings.TrimRight(config.BaseURL, "/"),
		appKey:     config.AppKey,
		appSecret:  config.AppSecret,
		httpClient: httpClient,
		now:        now,
		nonce:      nonce,
	}
}

func (c *Client) CreatePayment(payload map[string]any) (*APIResponse, error) {
	return c.Request("POST", "/api/payments", payload)
}

func PayContext(provider string, context map[string]any) map[string]any {
	return map[string]any{
		"pay_context": map[string]any{
			provider: context,
		},
	}
}

func WechatPayContext(appid string, openid string, scene string) map[string]any {
	if scene == "" {
		scene = "MINI"
	}

	return PayContext("wechat", map[string]any{
		"appid":  appid,
		"openid": openid,
		"scene":  scene,
	})
}

func (c *Client) GetPayment(paymentNo string) (*APIResponse, error) {
	return c.Request("GET", "/api/payments/"+url.PathEscape(paymentNo), nil)
}

func (c *Client) GetPaymentByOutOrderNo(outOrderNo string) (*APIResponse, error) {
	return c.Request("GET", "/api/payments?out_order_no="+url.QueryEscape(outOrderNo), nil)
}

func (c *Client) ClosePayment(orderNo string, payload map[string]any) (*APIResponse, error) {
	return c.Request("POST", "/api/orders/"+url.PathEscape(orderNo)+"/close", payload)
}

func (c *Client) CreateRefund(payload map[string]any) (*APIResponse, error) {
	return c.Request("POST", "/api/refunds", payload)
}

func (c *Client) GetRefund(refundNo string) (*APIResponse, error) {
	return c.Request("GET", "/api/refunds/"+url.PathEscape(refundNo), nil)
}

func (c *Client) Request(method string, uri string, payload map[string]any) (*APIResponse, error) {
	method = strings.ToUpper(method)
	body := ""
	if payload != nil && method != "GET" {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		body = string(encoded)
	}

	timestamp := c.now().Unix()
	nonce := c.nonce()
	signature := SignOpenAPI(c.appSecret, method, uri, timestamp, nonce, body)

	var reader io.Reader
	if body != "" {
		reader = bytes.NewBufferString(body)
	}

	req, err := http.NewRequest(method, c.baseURL+uri, reader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-App-Key", c.appKey)
	req.Header.Set("X-Timestamp", fmt.Sprintf("%d", timestamp))
	req.Header.Set("X-Nonce", nonce)
	req.Header.Set("X-Sign", signature)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var apiResponse APIResponse
	if err := json.Unmarshal(responseBody, &apiResponse); err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || apiResponse.Code != 0 {
		return &apiResponse, fmt.Errorf("payment hub request failed: status=%d code=%d message=%s", resp.StatusCode, apiResponse.Code, apiResponse.Message)
	}

	return &apiResponse, nil
}

func randomNonce() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}

	return hex.EncodeToString(bytes)
}
