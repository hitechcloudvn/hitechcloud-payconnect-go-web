// Command nethttp receives HiTechCloud Pay Connect webhooks with net/http.
//
//	HITECHCLOUD_PAYCONNECT_WEBHOOK_SECRET=<secret from the portal> go run ./examples/nethttp
//
// Then point the webhook of your HiTechCloud Pay Connect account at https://<your host>/webhooks/payconnect.
package main

import (
	"log"
	"net/http"
	"time"

	payconnectweb "github.com/hitechcloudvn/hitechcloud-payconnect-go-web"
)

func main() {
	client, err := payconnectweb.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/webhooks/payconnect", payconnectweb.Handler(func(w http.ResponseWriter, r *http.Request, e payconnectweb.Event) {
		// The shared client is available to call the API about the event.
		_, _ = payconnectweb.ClientFrom(r.Context())
		log.Printf("%s %v", e.Type, e.Data)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	server := &http.Server{Addr: ":8080", Handler: payconnectweb.ClientMiddleware(client)(mux), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}
