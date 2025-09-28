package routes

import (
	"spotifyAPI/controllers"
	"spotifyAPI/middleware"

	"github.com/gofiber/fiber/v2"
)

func AdminRoutes(router fiber.Router) {
	admin := router.Group("/admin")

	// Admin - User management
	admin.Get("/user", controllers.GetAllUsers)
	admin.Get("/user/:id", controllers.GetUserById)
	admin.Put("/user/:id", controllers.UpdateUserById)
	admin.Delete("/user/:id", controllers.DeleteUserById)

	// Admin - Songs
	admin.Post("/song/", controllers.AddSong)
	admin.Delete("/song/:id", controllers.DeleteSong)
	admin.Put("/song/:id", controllers.UpdateSong)

	// Admin - Cupons
	admin.Post("/cupon", middleware.AdminControl(), controllers.CreateCupon)
	admin.Post("/cupon/assign", middleware.AdminControl(), controllers.AssignCupon)
	admin.Get("/cupon", controllers.ListCupons)
}
