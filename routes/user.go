package routes

import (
	"spotifyAPI/controllers"
	"spotifyAPI/middleware"

	"github.com/gofiber/fiber/v2"
)

func UserRoutes(router fiber.Router) {
	user := router.Group("/user")

	router.Post("/login", controllers.Login)
	router.Post("/register", controllers.Register)

	user.Get("/", controllers.GetUser)
	user.Put("/", controllers.UpdateUser)
	user.Delete("/", controllers.DeleteUser)

	// User Song
	user.Get("/song/", controllers.GetAllSongs)
	user.Get("/song/:id", controllers.GetSong)

	// User Playlist
	user.Get("/playlist", controllers.GetMyPlaylists)
	user.Get("/playlist/:playlistID", controllers.GetMyPlaylistID)
	user.Post("/playlist", controllers.AddPlaylist)
	user.Delete("/playlist/:playlistID", controllers.DeletePlaylist)
	user.Post("/playlist/:playlistID/:songID", controllers.PlaylistAddSong)
	user.Get("/playlist/:userID", controllers.GetPlaylistUser)
	user.Get("/playlist/:userID/:songID", controllers.GetPlaylistSongUser)

	// Premium & Cupon
	router.Get("/user/cupon", controllers.GetCupon)
	router.Get("/user/start", controllers.StartPremium)
	router.Post("/user/premium", middleware.SessionAuth(), controllers.GetPremium)
}
