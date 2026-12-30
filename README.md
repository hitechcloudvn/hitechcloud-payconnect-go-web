<p align="center"><img src="docs/presentation/images/banner-en.png" alt="HiTechCloud Pay Connect for Go web: Verified HiTechCloud Pay Connect webhooks for net/http, Gin, Echo and Fiber"></p>

# HiTechCloud Pay Connect for Go web

**English** · [Tiếng Việt](README.vi.md)

Go middleware that receives webhooks from HiTechCloud Pay Connect. It checks the signature, parses the event and only then calls your handler, so you can mark the order as paid with confidence in the sender. It also shares one SDK client between handlers. For Go services built with net/http, Gin, Echo v5 or Fiber v3; the root module needs Go 1.21 or newer.

**Showcase**: [features, flow, components](docs/presentation/SHOWCASE.md) · **Overview deck**: [PowerPoint](docs/presentation/hitechcloud-payconnect-go-web-en.pptx), [PDF](docs/presentation/hitechcloud-payconnect-go-web-en.pdf)

<p align="center"><img src="docs/presentation/images/features-en.png" alt="Payment webhooks in Go: Signature check; Parsed events; Four frameworks; Shared client; Clear failures; Settings from the environment"></p>

## How it works

<p align="center"><img src="docs/presentation/images/flow-en.png" alt="Event happens → The middleware checks it → Handler runs → Bad requests stop"></p>

## Modules

[![CI](https://github.com/hitechcloudvn/hitechcloud-payconnect-go-web/actions/workflows/ci.yml/badge.svg)](https://github.com/hitechcloudvn/hitechcloud-payconnect-go-web/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

| Module | Import path |
| --- | --- |
| net/http | `github.com/hitechcloudvn/hitechcloud-payconnect-go-web` (package `payconnectweb`) |
| Gin | `github.com/hitechcloudvn/hitechcloud-payconnect-go-web/gin` (package `payconnectgin`) |
| Echo v5 | `github.com/hitechcloudvn/hitechcloud-payconnect-go-web/echo` (package `payconnectecho`) |
| Fiber v3 | `github.com/hitechcloudvn/hitechcloud-payconnect-go-web/fiber` (package `payconnectfiber`) |

Built on [`hitechcloud-go-core`](https://github.com/hitechcloudvn/hitechcloud-go-core) and the Go client of the [HiTechCloud Pay Connect SDK](https://github.com/hitechcloudvn/hitechcloud-payconnect-sdk). Each adapter is a separate module, so a net/http service does not download the other frameworks.

## Installation

```bash
go get github.com/hitechcloudvn/hitechcloud-payconnect-go-web@v0.1.0
go get github.com/hitechcloudvn/hitechcloud-payconnect-go-web/gin@v0.1.0     # or /echo, /fiber
```

## Configuration

| Variable | Purpose |
| --- | --- |
| `HITECHCLOUD_PAYCONNECT_WEBHOOK_SECRET` | Webhook signing secret (required to receive webhooks; unset: 500 `webhook_secret_not_configured`) |
| `HITECHCLOUD_PAYCONNECT_URL` | API base URL (default `https://payconnect-api.hitechcloud.vn/v1`) |
| `HITECHCLOUD_PAYCONNECT_KEY`, `HITECHCLOUD_PAYCONNECT_SECRET` | API credentials for the shared client |
| `HITECHCLOUD_PAYCONNECT_TIMEOUT`, `HITECHCLOUD_PAYCONNECT_MAX_RETRIES` | Client timeout (seconds) and retries |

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

`Client(client)` / `ClientFrom(c)` share the SDK client in every adapter.

## Webhook verification

The middleware reads the raw body, checks the `X-PayConnect-Signature` header with the SDK's `VerifyWebhook` (`hmac_ts_dot_body_hex`, timestamp header `X-PayConnect-Timestamp`, tolerance 300 s) and only then calls the handler. Failures answer JSON `{"ok": false, "error": "...", "message": "..."}`:

| Status | `error` | When |
| --- | --- | --- |
| 401 | `invalid_signature` | missing header, bad signature, stale timestamp or invalid JSON |
| 500 | `webhook_secret_not_configured` | `HITECHCLOUD_PAYCONNECT_WEBHOOK_SECRET` is not set |
| 413 | `invalid_body` | body larger than 2 MiB (`hitechcloud.WithMaxBodyBytes`) |

Documented events: `order.paid`, `order.partial`, `order.overpaid`, `transaction.review`, `ping`.
Use `payconnectweb.NewVerifier(secret)` with `MiddlewareWith`, `HandlerWith` or the adapters' `WebhookWith` to pass the secret yourself; set `Verifier.Tolerance` to change the timestamp window (negative disables it).

## Examples

```bash
HITECHCLOUD_PAYCONNECT_WEBHOOK_SECRET=... go run ./examples/nethttp
cd gin && HITECHCLOUD_PAYCONNECT_WEBHOOK_SECRET=... go run ./example      # also echo/, fiber/
```

## Development

```bash
for m in . gin echo fiber; do (cd $m && gofmt -l . && go vet ./... && go test -race ./...); done
```

Releases tag every module: `v0.1.0`, `gin/v0.1.0`, `echo/v0.1.0`, `fiber/v0.1.0`. Generated by hitechcloud-sdk-generator from the HiTechCloud Pay Connect manifest; do not edit by hand.

## License

MIT, see [LICENSE](LICENSE).

## Project documents

[License](LICENSE) · [Security policy](SECURITY.md) · [Contributing](CONTRIBUTING.md) · [Code of conduct](CODE_OF_CONDUCT.md) · [Support](SUPPORT.md) · [Changelog](CHANGELOG.md)
