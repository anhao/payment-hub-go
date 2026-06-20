package paymenthub

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestOpenAPISignature(t *testing.T) {
	body := `{"amount":9900}`
	got := OpenAPIStringToSign("post", "/api/payments", 1781690400, "nonce-001", body)
	want := "POST\n/api/payments\n1781690400\nnonce-001\n" + md5Hex(body)
	if got != want {
		t.Fatalf("string_to_sign mismatch\nwant: %s\ngot: %s", want, got)
	}

	signature := SignOpenAPI("app-secret", "POST", "/api/payments", 1781690400, "nonce-001", body)
	if signature != hmacSHA256Hex("app-secret", want) {
		t.Fatalf("signature mismatch")
	}
}

func TestWebhookSignature(t *testing.T) {
	body := `{"event":"payment.success"}`
	signature := SignWebhook("app-secret", "WH01HZTEST", 1781690400, "nonce-wh-001", body)

	ok := VerifyWebhookSignature(WebhookHeaders{
		WebhookID: "WH01HZTEST",
		Timestamp: "1781690400",
		Nonce:     "nonce-wh-001",
		Signature: signature,
	}, []byte(body), "app-secret", time.Unix(1781690400, 0))
	if !ok {
		t.Fatalf("webhook signature should verify")
	}
}

func TestReturnURLSignature(t *testing.T) {
	query := map[string]string{
		"payment_no":   "PH001",
		"out_order_no": "OUT001",
		"status":       "PAID",
		"amount":       "9900",
		"paid_at":      "1781690400",
		"timestamp":    "1781690401",
		"nonce":        "nonce-return-001",
	}

	got := ReturnURLStringToSign(query)
	want := "amount=9900&nonce=nonce-return-001&out_order_no=OUT001&paid_at=1781690400&payment_no=PH001&status=PAID&timestamp=1781690401"
	if got != want {
		t.Fatalf("return URL string_to_sign mismatch\nwant: %s\ngot: %s", want, got)
	}

	query["sign"] = SignReturnURL("app-secret", query)
	if !VerifyReturnURL(query, "app-secret") {
		t.Fatalf("return URL signature should verify")
	}
}

func TestPaymentContextHelpers(t *testing.T) {
	wechat := WechatPayContext("wx-mini-appid", "openid-from-miniapp", "")
	payContext := wechat["pay_context"].(map[string]any)
	wechatContext := payContext["wechat"].(map[string]any)

	if wechatContext["appid"] != "wx-mini-appid" || wechatContext["openid"] != "openid-from-miniapp" || wechatContext["scene"] != "MINI" {
		t.Fatalf("unexpected wechat pay context: %#v", wechat)
	}

	alipay := PayContext("alipay", map[string]any{"app_id": "2021000000000001"})
	alipayContext := alipay["pay_context"].(map[string]any)["alipay"].(map[string]any)
	if alipayContext["app_id"] != "2021000000000001" {
		t.Fatalf("unexpected alipay pay context: %#v", alipay)
	}
}

func TestClientCreatePayment(t *testing.T) {
	var gotMethod, gotPath, gotSign string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.RequestURI()
		gotSign = r.Header.Get("X-Sign")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"success","data":{"payment_no":"PH001"},"request_id":"REQ001"}`))
	}))
	defer server.Close()

	client := NewClient(Config{
		BaseURL:   server.URL,
		AppKey:    "app-key",
		AppSecret: "app-secret",
		Now:       func() time.Time { return time.Unix(1781690400, 0) },
		Nonce:     func() string { return "nonce-001" },
	})

	resp, err := client.CreatePayment(map[string]any{
		"out_order_no": "OUT001",
		"title":        "测试订单",
		"amount":       9900,
		"mode":         "CASHIER",
	})
	if err != nil {
		t.Fatalf("CreatePayment returned error: %v", err)
	}
	if resp.Data["payment_no"] != "PH001" {
		t.Fatalf("unexpected payment_no: %#v", resp.Data["payment_no"])
	}
	if gotMethod != "POST" || gotPath != "/api/payments" || gotSign == "" {
		t.Fatalf("request was not signed correctly")
	}
}

func hmacSHA256Hex(secret string, message string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(message))
	return hex.EncodeToString(mac.Sum(nil))
}
