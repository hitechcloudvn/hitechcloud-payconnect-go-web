<p align="center"><img src="images/banner-vi.png" alt="HiTechCloud Pay Connect cho Go web"></p>

# Showcase: HiTechCloud Pay Connect cho Go web

[English](SHOWCASE.md) · **Tiếng Việt** · [Về README](../../README.vi.md)

Webhook HiTechCloud Pay Connect đã kiểm chữ ký cho net/http, Gin, Echo và Fiber.

Tải về: [PowerPoint](hitechcloud-payconnect-go-web-vi.pptx) · [PDF](hitechcloud-payconnect-go-web-vi.pdf)

## Biết chắc ai gửi sự kiện

| Trước đây | Với dự án này |
| --- | --- |
| Đơn được đánh dấu đã trả mà không kiểm tra ai gửi yêu cầu | Handler chỉ nhận sự kiện thanh toán có chữ ký hợp lệ |
| Đoạn kiểm thân thô, header và thời gian bị chép vào từng dịch vụ | Một middleware làm việc đó như nhau trong bốn framework |
| Thêm gói webhook là kéo theo framework không dùng tới | Mỗi adapter là một module riêng, bản net/http vẫn gọn |

## Webhook thanh toán trong Go

<img src="images/features-vi.png" alt="Kiểm chữ ký; Sự kiện đã đọc; Bốn framework; Client dùng chung; Lỗi rõ ràng; Cấu hình từ biến môi trường">

## Đường đi của một webhook

<img src="images/flow-vi.png" alt="Có sự kiện → Middleware kiểm tra → Handler chạy → Yêu cầu sai bị chặn">

## Các module và nhiệm vụ

| Thành phần | Nhiệm vụ |
| --- | --- |
| payconnectweb | Handler, middleware, verifier và client cho net/http |
| payconnectgin | Adapter cho Gin |
| payconnectecho | Adapter cho Echo v5 |
| payconnectfiber | Adapter cho Fiber v3 |
| hitechcloud-go-core | Nền chung: cấu hình và middleware webhook |
| hitechcloud-payconnect-sdk/go | Client API và VerifyWebhook |
| examples/ | Máy chủ mẫu chạy được cho từng framework |

## Nhận sự kiện đầu tiên

1. Thêm module cho framework bạn dùng
2. Đặt HITECHCLOUD_PAYCONNECT_WEBHOOK_SECRET
3. Gắn handler vào đường dẫn webhook
4. Gửi thử một webhook từ cổng quản lý

```bash
# in your go.mod folder
MOD=github.com/hitechcloudvn/hitechcloud-payconnect-go-web
go get $MOD@v0.1.0
go get $MOD/gin@v0.1.0      # or /echo, /fiber

# run the example from a clone of this repository
export HITECHCLOUD_PAYCONNECT_WEBHOOK_SECRET=...
go run ./examples/nethttp
```

## Trước khi chạy thật

- **Chỉ giao hàng một lần.** Webhook có thể gửi lặp: hãy xem trạng thái đơn trước khi giao
- **Giới hạn thân 2 MiB.** Yêu cầu lớn hơn bị từ chối với mã 413; đổi bằng hitechcloud.WithMaxBodyBytes
- **Phiên bản 0.1.** API còn có thể thay đổi giữa các bản nhỏ: hãy ghim đúng tag đã thử

## Xem trước bài giới thiệu

[<img src="images/deck-vi.png" alt="Xem trước bài giới thiệu">](hitechcloud-payconnect-go-web-vi.pdf)
