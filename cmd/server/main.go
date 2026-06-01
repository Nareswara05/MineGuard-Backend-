package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"mainguard-go/config"
	"mainguard-go/internal/auth"
	"mainguard-go/internal/gateway"
	"mainguard-go/internal/middleware"
	"mainguard-go/internal/smartband"
)

func main() {
	config.InitDB()

	smartband.StartPoller()

	app := fiber.New()
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	api := app.Group("/api")
	api.Post("/login", auth.Login)

	adminGroup := app.Group("/api/admin", middleware.Protected())

	adminGroup.Get("/dashboard-data", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Ini adalah data rahasia tambang.",
			"status":  "Aman",
		})
	})

	adminGroup.Get("/smartbands", smartband.ListHandler)
	adminGroup.Get("/smartbands/:id", smartband.DetailHandler)
	adminGroup.Put("/smartbands/:id/name", smartband.EditNameHandler)
	adminGroup.Post("/smartbands/:id/led", smartband.SetLEDHandler)

	adminGroup.Get("/gateway", gateway.GetDataHandler)
	adminGroup.Post("/gateway/led/on", gateway.TurnOnLEDHandler)
	adminGroup.Post("/gateway/led/off", gateway.TurnOffLEDHandler)
	adminGroup.Get("/gateway/sos", smartband.GetSOSHandler)

	log.Fatal(app.Listen(":8080"))
}
