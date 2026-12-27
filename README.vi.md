# HiTechCloud Pay Connect cho các framework web Go

[English](README.md)

Gói tích hợp Go cho webhook [HiTechCloud Pay Connect](https://developers.hitechcloud.vn/sdk) và [SDK Go HiTechCloud Pay Connect](https://github.com/hitechcloudvn/hitechcloud-payconnect-sdk): middleware net/http ở module gốc, adapter Gin, Echo v5 và Fiber v3 ở các module con, xây trên [`hitechcloud-go-core`](https://github.com/hitechcloudvn/hitechcloud-go-core).

| Module | Đường dẫn import |
| --- | --- |
| net/http | `github.com/hitechcloudvn/hitechcloud-payconnect-go-web` (package `payconnectweb`) |
| Gin | `github.com/hitechcloudvn/hitechcloud-payconnect-go-web/gin` (package `payconnectgin`) |
| Echo v5 | `github.com/hitechcloudvn/hitechcloud-payconnect-go-web/echo` (package `payconnectecho`) |
| Fiber v3 | `github.com/hitechcloudvn/hitechcloud-payconnect-go-web/fiber` (package `payconnectfiber`) |

## Cài đặt

```bash
go get github.com/hitechcloudvn/hitechcloud-payconnect-go-web@v0.1.0
go get github.com/hitechcloudvn/hitechcloud-payconnect-go-web/gin@v0.1.0     # hoặc /echo, /fiber
```

## Cấu hình

| Biến | Công dụng |
| --- | --- |
| `HITECHCLOUD_PAYCONNECT_WEBHOOK_SECRET` | Secret ký webhook (bắt buộc để nhận webhook; không đặt: 500 `webhook_secret_not_configured`) |
| `HITECHCLOUD_PAYCONNECT_URL` | Địa chỉ API (mặc định `https://payconnect-api.hitechcloud.vn/v1`) |
| `HITECHCLOUD_PAYCONNECT_KEY`, `HITECHCLOUD_PAYCONNECT_SECRET` | Thông tin xác thực API cho client dùng chung |
| `HITECHCLOUD_PAYCONNECT_TIMEOUT`, `HITECHCLOUD_PAYCONNECT_MAX_RETRIES` | Thời gian chờ (giây) và số lần thử lại của client |

## net/http

```go
client, err := payconnectweb.NewClientFromEnv()
mux.Handle("/webhooks/payconnect", payconnectweb.Handler(func(w http.ResponseWriter, r *http.Request, e payconnectweb.Event) {
	switch e.Type {
	case "order.paid":
		// e.Data
	}
}))
handler := payconnectweb.ClientMiddleware(client)(mux) // payconnectweb.ClientFrom(r.Context())
```

## Gin, Echo, Fiber

```go
r.POST("/webhooks/payconnect", payconnectgin.Webhook(), func(c *gin.Context) {
	e, _ := payconnectgin.Event(c)
})

e.POST("/webhooks/payconnect", handler, payconnectecho.Webhook())        // payconnectecho.Event(c)

app.Post("/webhooks/payconnect", payconnectfiber.Webhook(), handler)      // payconnectfiber.Event(c)
```

`Client(client)` / `ClientFrom(c)` dùng chung client SDK trong mọi adapter.

## Xác minh webhook

Middleware đọc nguyên văn body, kiểm tra header `X-PayConnect-Signature` bằng `VerifyWebhook` của SDK (`hmac_ts_dot_body_hex`, header thời gian `X-PayConnect-Timestamp`, dung sai 300 giây) rồi mới gọi handler. Khi lỗi trả JSON `{"ok": false, "error": "...", "message": "..."}`:

| Mã | `error` | Khi nào |
| --- | --- | --- |
| 401 | `invalid_signature` | thiếu header, sai chữ ký, timestamp quá hạn hoặc JSON không hợp lệ |
| 500 | `webhook_secret_not_configured` | chưa đặt `HITECHCLOUD_PAYCONNECT_WEBHOOK_SECRET` |
| 413 | `invalid_body` | body lớn hơn 2 MiB (`hitechcloud.WithMaxBodyBytes`) |

Các sự kiện được tài liệu hoá: `order.paid`, `order.partial`, `order.overpaid`, `transaction.review`, `ping`.
Dùng `payconnectweb.NewVerifier(secret)` với `MiddlewareWith`, `HandlerWith` hoặc `WebhookWith` của adapter để tự truyền secret; đặt `Verifier.Tolerance` để đổi khoảng thời gian chấp nhận (giá trị âm sẽ tắt kiểm tra).

## Ví dụ

```bash
HITECHCLOUD_PAYCONNECT_WEBHOOK_SECRET=... go run ./examples/nethttp
cd gin && HITECHCLOUD_PAYCONNECT_WEBHOOK_SECRET=... go run ./example      # tương tự echo/, fiber/
```

## Phát triển

```bash
for m in . gin echo fiber; do (cd $m && gofmt -l . && go vet ./... && go test -race ./...); done
```

Mỗi bản phát hành gắn tag cho mọi module: `v0.1.0`, `gin/v0.1.0`, `echo/v0.1.0`, `fiber/v0.1.0`. Sinh tự động bởi hitechcloud-sdk-generator từ manifest HiTechCloud Pay Connect; không sửa tay.

## Giấy phép

MIT, xem [LICENSE](LICENSE).
