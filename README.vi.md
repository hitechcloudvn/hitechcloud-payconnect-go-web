<p align="center"><img src="docs/presentation/images/banner-vi.png" alt="HiTechCloud Pay Connect cho Go web: Webhook HiTechCloud Pay Connect đã kiểm chữ ký cho net/http, Gin, Echo và Fiber"></p>

# HiTechCloud Pay Connect cho Go web

[English](README.md) · **Tiếng Việt**

Middleware Go nhận webhook từ HiTechCloud Pay Connect. Middleware kiểm chữ ký, đọc sự kiện rồi mới gọi handler của bạn, nhờ đó bạn đánh dấu đơn đã trả mà biết chắc ai gửi. Gói còn chia sẻ một client SDK giữa các handler. Dành cho dịch vụ Go dùng net/http, Gin, Echo v5 hoặc Fiber v3; module gốc cần Go 1.21 trở lên.

**Showcase**: [tính năng, luồng xử lý, thành phần](docs/presentation/SHOWCASE.vi.md) · **Bài giới thiệu**: [PowerPoint](docs/presentation/hitechcloud-payconnect-go-web-vi.pptx), [PDF](docs/presentation/hitechcloud-payconnect-go-web-vi.pdf)

<p align="center"><img src="docs/presentation/images/features-vi.png" alt="Webhook thanh toán trong Go: Kiểm chữ ký; Sự kiện đã đọc; Bốn framework; Client dùng chung; Lỗi rõ ràng; Cấu hình từ biến môi trường"></p>

## Cách hoạt động

<p align="center"><img src="docs/presentation/images/flow-vi.png" alt="Có sự kiện → Middleware kiểm tra → Handler chạy → Yêu cầu sai bị chặn"></p>

## Các module

[![CI](https://github.com/hitechcloudvn/hitechcloud-payconnect-go-web/actions/workflows/ci.yml/badge.svg)](https://github.com/hitechcloudvn/hitechcloud-payconnect-go-web/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

| Module | Đường dẫn import |
| --- | --- |
| net/http | `github.com/hitechcloudvn/hitechcloud-payconnect-go-web` (package `payconnectweb`) |
| Gin | `github.com/hitechcloudvn/hitechcloud-payconnect-go-web/gin` (package `payconnectgin`) |
| Echo v5 | `github.com/hitechcloudvn/hitechcloud-payconnect-go-web/echo` (package `payconnectecho`) |
| Fiber v3 | `github.com/hitechcloudvn/hitechcloud-payconnect-go-web/fiber` (package `payconnectfiber`) |

Xây trên [`hitechcloud-go-core`](https://github.com/hitechcloudvn/hitechcloud-go-core) và client Go trong [SDK HiTechCloud Pay Connect](https://github.com/hitechcloudvn/hitechcloud-payconnect-sdk). Mỗi adapter là một module riêng nên dịch vụ net/http không phải tải framework khác.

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

## Tài liệu dự án

[Giấy phép](LICENSE) · [Chính sách bảo mật](SECURITY.md) · [Đóng góp](CONTRIBUTING.md) · [Quy tắc ứng xử](CODE_OF_CONDUCT.md) · [Hỗ trợ](SUPPORT.md) · [Nhật ký thay đổi](CHANGELOG.md)
