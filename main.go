package main

import (
	db "spotifyAPI/config"
	"spotifyAPI/routes"
	"spotifyAPI/session"
)

func main() {
	db.Conf()
	session.InitSessionStore()
	routes.Routes()

}
