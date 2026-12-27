// Command example receives HiTechCloud Pay Connect webhooks with gin.
//
//	HITECHCLOUD_PAYCONNECT_WEBHOOK_SECRET=<secret from the portal> go run ./example
//
// Then point the webhook of your HiTechCloud Pay Connect account at https://<your host>/webhooks/payconnect.
package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	payconnectweb "github.com/hitechcloudvn/hitechcloud-payconnect-go-web"
	payconnectgin "github.com/hitechcloudvn/hitechcloud-payconnect-go-web/gin"
)

func main() {
	client, err := payconnectweb.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	r := gin.Default()
	r.Use(payconnectgin.Client(client))
	r.POST("/webhooks/payconnect", payconnectgin.Webhook(), func(c *gin.Context) {
		e, _ := payconnectgin.Event(c)
		log.Printf("%s %v", e.Type, e.Data)
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	log.Fatal(r.Run(":8080"))
}
