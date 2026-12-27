// Command example receives HiTechCloud Pay Connect webhooks with echo.
//
//	HITECHCLOUD_PAYCONNECT_WEBHOOK_SECRET=<secret from the portal> go run ./example
//
// Then point the webhook of your HiTechCloud Pay Connect account at https://<your host>/webhooks/payconnect.
package main

import (
	"log"
	"net/http"

	payconnectweb "github.com/hitechcloudvn/hitechcloud-payconnect-go-web"
	payconnectecho "github.com/hitechcloudvn/hitechcloud-payconnect-go-web/echo"
	"github.com/labstack/echo/v5"
)

func main() {
	client, err := payconnectweb.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	e := echo.New()
	e.Use(payconnectecho.Client(client))
	e.POST("/webhooks/payconnect", func(c *echo.Context) error {
		ev, _ := payconnectecho.Event(c)
		log.Printf("%s %v", ev.Type, ev.Data)
		return c.JSON(http.StatusOK, map[string]bool{"ok": true})
	}, payconnectecho.Webhook())
	log.Fatal(e.Start(":8080"))
}
