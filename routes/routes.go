package routes

import (
	"github.com/gofiber/fiber/v2"
)

func Routes() {
	app := fiber.New()
	api := app.Group("/api/v1")
	UserRoutes(api)
	AdminRoutes(api)
	AuthRoutes(api)
	app.Listen(":8080")
}
