package routes

import (
	"spotifyAPI/controllers"

	"github.com/gofiber/fiber/v2"
)

func AuthRoutes(router fiber.Router) {

	router.Post("/login", controllers.Login)
	router.Post("/register", controllers.Register)

}
