package paymenthub

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
)

func OpenAPIStringToSign(method string, uri string, timestamp int64, nonce string, body string) string {
	return strings.Join([]string{
		strings.ToUpper(method),
		uri,
		fmt.Sprintf("%d", timestamp),
		nonce,
		md5Hex(body),
	}, "\n")
}

func SignOpenAPI(secret string, method string, uri string, timestamp int64, nonce string, body string) string {
	return hmacSHA256(secret, OpenAPIStringToSign(method, uri, timestamp, nonce, body))
}

func VerifyOpenAPI(signature string, secret string, method string, uri string, timestamp int64, nonce string, body string) bool {
	expected := SignOpenAPI(secret, method, uri, timestamp, nonce, body)
	return hmac.Equal([]byte(expected), []byte(strings.ToLower(signature)))
}

func WebhookStringToSign(webhookID string, timestamp int64, nonce string, body string) string {
	hash := sha256.Sum256([]byte(body))
	return strings.Join([]string{
		webhookID,
		fmt.Sprintf("%d", timestamp),
		nonce,
		hex.EncodeToString(hash[:]),
	}, "\n")
}

func SignWebhook(secret string, webhookID string, timestamp int64, nonce string, body string) string {
	return hmacSHA256(secret, WebhookStringToSign(webhookID, timestamp, nonce, body))
}

func ReturnURLStringToSign(query map[string]string) string {
	keys := make([]string, 0, len(query))
	for key := range query {
		if key != "sign" {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, rfc3986Escape(key)+"="+rfc3986Escape(query[key]))
	}

	return strings.Join(parts, "&")
}

func SignReturnURL(secret string, query map[string]string) string {
	return hmacSHA256(secret, ReturnURLStringToSign(query))
}

func VerifyReturnURL(query map[string]string, secret string) bool {
	signature, ok := query["sign"]
	if !ok || signature == "" {
		return false
	}

	expected := SignReturnURL(secret, query)
	return hmac.Equal([]byte(expected), []byte(strings.ToLower(signature)))
}

type WebhookHeaders struct {
	WebhookID string
	Timestamp string
	Nonce     string
	Signature string
}

func VerifyWebhookSignature(headers WebhookHeaders, body []byte, secret string, now time.Time) bool {
	if headers.WebhookID == "" || headers.Timestamp == "" || headers.Nonce == "" || headers.Signature == "" {
		return false
	}

	var timestamp int64
	if _, err := fmt.Sscanf(headers.Timestamp, "%d", &timestamp); err != nil {
		return false
	}

	if delta := now.Unix() - timestamp; delta > 300 || delta < -300 {
		return false
	}

	expected := SignWebhook(secret, headers.WebhookID, timestamp, headers.Nonce, string(body))
	return hmac.Equal([]byte(expected), []byte(strings.ToLower(headers.Signature)))
}

func md5Hex(body string) string {
	hash := md5.Sum([]byte(body))
	return hex.EncodeToString(hash[:])
}

func hmacSHA256(secret string, message string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(message))
	return hex.EncodeToString(mac.Sum(nil))
}

func rfc3986Escape(value string) string {
	return strings.ReplaceAll(url.QueryEscape(value), "+", "%20")
}
