package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	paymenthub "github.com/anhao/payment-hub-go"
)

type pageData struct {
	Title      string
	BaseURL    string
	AppKey     string
	WebhookURL string
	Result     any
	Error      string
}

var page = template.Must(template.New("page").Parse(`<!doctype html>
<html>
<head>
  <meta charset="utf-8">
  <title>{{.Title}}</title>
  <style>
    body{font-family:system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;max-width:760px;margin:40px auto;padding:0 20px;line-height:1.5}
    form{display:grid;gap:12px;max-width:360px}
    input{display:block;width:100%;box-sizing:border-box;padding:8px;margin-top:4px}
    button{padding:10px 14px}
    pre{background:#f6f8fa;padding:16px;overflow:auto}
  </style>
</head>
<body>
  <h1>{{.Title}}</h1>
  <p>Base URL: <code>{{.BaseURL}}</code></p>
  <p>App Key: <code>{{.AppKey}}</code></p>
  <form method="post" action="/pay">
    <label>Title <input name="title" value="Go SDK Demo"></label>
    <label>Amount cents <input name="amount" type="number" min="1" value="1"></label>
    <button type="submit">Create Cashier Payment</button>
  </form>
  <p>Webhook URL for this demo: <code>{{.WebhookURL}}</code></p>
  {{if .Error}}<pre>{{.Error}}</pre>{{end}}
  {{if .Result}}<pre>{{printf "%+v" .Result}}</pre>{{end}}
</body>
</html>`))

func main() {
	baseURL := env("PAYMENT_HUB_BASE_URL", "https://payhub.alapi.cn")
	appKey := env("PAYMENT_HUB_APP_KEY", "")
	appSecret := env("PAYMENT_HUB_APP_SECRET", "")
	port := env("PORT", "8082")

	client := paymenthub.NewClient(paymenthub.Config{
		BaseURL:   baseURL,
		AppKey:    appKey,
		AppSecret: appSecret,
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, pageData{
			Title:      "Payment Hub Go Demo",
			BaseURL:    baseURL,
			AppKey:     display(appKey),
			WebhookURL: absoluteURL(r, "/webhook"),
		})
	})

	http.HandleFunc("/pay", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		amount, _ := strconv.Atoi(r.FormValue("amount"))
		if amount < 1 {
			amount = 1
		}

		response, err := client.CreatePayment(map[string]any{
			"out_order_no": "GO_DEMO_" + time.Now().Format("20060102150405"),
			"title":        defaultString(r.FormValue("title"), "Go SDK Demo"),
			"amount":       amount,
			"mode":         "CASHIER",
			"return_url":   absoluteURL(r, "/"),
		})

		data := pageData{
			Title:      "Payment Created",
			BaseURL:    baseURL,
			AppKey:     display(appKey),
			WebhookURL: absoluteURL(r, "/webhook"),
		}
		if err != nil {
			data.Error = err.Error()
		} else {
			data.Result = response
		}
		render(w, r, data)
	})

	http.HandleFunc("/webhook", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, _ := io.ReadAll(r.Body)
		ok := paymenthub.VerifyWebhookSignature(paymenthub.WebhookHeaders{
			WebhookID: r.Header.Get("X-Hub-Webhook-Id"),
			Timestamp: r.Header.Get("X-Hub-Timestamp"),
			Nonce:     r.Header.Get("X-Hub-Nonce"),
			Signature: r.Header.Get("X-Hub-Signature"),
		}, body, appSecret, time.Now())
		if !ok {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]int{"code": 0})
	})

	log.Printf("Go demo listening on http://127.0.0.1:%s", port)
	log.Fatal(http.ListenAndServe("127.0.0.1:"+port, nil))
}

func render(w http.ResponseWriter, r *http.Request, data pageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := page.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func absoluteURL(r *http.Request, path string) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s%s", scheme, r.Host, path)
}

func env(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func display(value string) string {
	if value == "" {
		return "not set"
	}
	return value
}

func defaultString(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
