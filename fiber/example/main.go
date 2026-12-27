// Command example receives HiTechCloud Pay Connect webhooks with fiber.
//
//	HITECHCLOUD_PAYCONNECT_WEBHOOK_SECRET=<secret from the portal> go run ./example
//
// Then point the webhook of your HiTechCloud Pay Connect account at https://<your host>/webhooks/payconnect.
package main

import (
	"log"
	"net/http"

	"github.com/gofiber/fiber/v3"
	payconnectweb "github.com/hitechcloudvn/hitechcloud-payconnect-go-web"
	payconnectfiber "github.com/hitechcloudvn/hitechcloud-payconnect-go-web/fiber"
)

func main() {
	client, err := payconnectweb.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	app := fiber.New()
	app.Use(payconnectfiber.Client(client))
	app.Post("/webhooks/payconnect", payconnectfiber.Webhook(), func(c fiber.Ctx) error {
		e, _ := payconnectfiber.Event(c)
		log.Printf("%s %v", e.Type, e.Data)
		return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
	})
	log.Fatal(app.Listen(":8080"))
}
