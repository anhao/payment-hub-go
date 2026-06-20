# Payment Hub Go SDK

Go module：`github.com/anhao/payment-hub-go`

开源仓库：`https://github.com/anhao/payment-hub-go`

许可证：MIT

## 安装

```bash
go get github.com/anhao/payment-hub-go
```

本仓库内开发测试：

```bash
go test ./...
```

## 创建收银台支付

```go
package main

import (
    "fmt"

    paymenthub "github.com/anhao/payment-hub-go"
)

func main() {
    client := paymenthub.NewClient(paymenthub.Config{
        BaseURL:   "https://payhub.alapi.cn",
        AppKey:    "your_app_key",
        AppSecret: "your_app_secret",
    })

    resp, err := client.CreatePayment(map[string]any{
        "out_order_no": "WPUSH202606180001",
        "title":        "WPUSH 年费会员",
        "amount":       9900,
        "mode":         "CASHIER",
        // 微信 JSAPI / 小程序收银台支付时传入；普通扫码支付可不传。
        "extra": paymenthub.WechatPayContext("wx-mini-appid", "openid-from-miniapp", "MINI"),
    })
    if err != nil {
        panic(err)
    }

    fmt.Println(resp.Data["payment_url"])
}
```

`paymenthub.WechatPayContext()` 会生成 `extra.pay_context.wechat`，Hub 会用其中的 `appid` 过滤支付账户，并在微信 JSAPI / 小程序下单时传递 `openid`。

## 查询和退款

```go
payment, err := client.GetPayment("PH20260618ABC123XYZ0")

refund, err := client.CreateRefund(map[string]any{
    "payment_no":    "PH20260618ABC123XYZ0",
    "out_refund_no": "WPUSH_REFUND_001",
    "amount":        9900,
    "reason":        "用户申请退款",
})
```

## Webhook 验签

```go
headers := paymenthub.WebhookHeaders{
    WebhookID: r.Header.Get("X-Hub-Webhook-Id"),
    Timestamp: r.Header.Get("X-Hub-Timestamp"),
    Nonce:     r.Header.Get("X-Hub-Nonce"),
    Signature: r.Header.Get("X-Hub-Signature"),
}

body, _ := io.ReadAll(r.Body)
if !paymenthub.VerifyWebhookSignature(headers, body, "your_app_secret", time.Now()) {
    http.Error(w, "invalid signature", http.StatusUnauthorized)
    return
}

_, _ = w.Write([]byte(`{"code":0}`))
```

## 支付完成跳转验签

```go
query := map[string]string{}
for key, values := range r.URL.Query() {
    if len(values) > 0 {
        query[key] = values[0]
    }
}

if !paymenthub.VerifyReturnURL(query, "your_app_secret") {
    http.Error(w, "invalid signature", http.StatusUnauthorized)
    return
}

// 仅用于页面展示或定位订单；最终发货仍以 Webhook / 主动查询为准。
paymentNo := query["payment_no"]
_ = paymentNo
```
