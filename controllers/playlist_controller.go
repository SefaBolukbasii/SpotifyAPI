package controllers

import (
	"spotifyAPI/models"
	"spotifyAPI/services"
	"spotifyAPI/session"
	"spotifyAPI/utils"

	"github.com/gofiber/fiber/v2"
)

func GetMyPlaylists(c *fiber.Ctx) error {
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	id := sess.Get("userId")
	playlists, err := services.GetMyPlaylists(id.(string))
	if err != nil {
		return err
	}
	utils.WriteJson(c, playlists)
	return nil
}
func GetMyPlaylistID(c *fiber.Ctx) error {
	id := c.Params("playlistID")
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	userId := sess.Get("userId")
	if userId == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "User not logged in")
	}
	playlist, err := services.GetMyPlaylistID(id, userId.(string))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Playlist not found")
	}
	utils.WriteJson(c, playlist)
	return nil
}
func AddPlaylist(c *fiber.Ctx) error {
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	userId := sess.Get("userId")
	if userId == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "User not logged in")
	}
	var playlist models.Playlist
	if err := c.BodyParser(&playlist); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}
	err = services.AddPlaylist(playlist, userId.(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to add playlist")
	}
	utils.WriteJson(c, "Başarı ile playlist eklendi")
	return nil
}
func DeletePlaylist(c *fiber.Ctx) error {
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	userId := sess.Get("userId")
	if userId == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "User not logged in")
	}
	id := c.Params("playlistID")
	err = services.DeletePlaylist(id, userId.(string))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Playlist not found")
	}
	utils.WriteJson(c, "Başarı ile playlist silindi")
	return nil
}
func PlaylistAddSong(c *fiber.Ctx) error {
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	userId := sess.Get("userId")
	account_type := sess.Get("accountType")
	if userId == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "User not logged in")
	}
	playlistID := c.Params("playlistID")
	songID := c.Params("songID")
	expired := sess.Get("premium_expire")
	expireStr, ok := expired.(string)
	if !ok {
		return fiber.NewError(fiber.StatusInternalServerError, "Session veri tipi hatalı")
	}
	err = services.PlaylistAddSong(playlistID, songID, userId.(string), account_type.(string), expireStr)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	utils.WriteJson(c, "Başarı ile şarkı eklendi")
	return nil

}
func GetPlaylistUser(c *fiber.Ctx) error {
	userID := c.Params("userID")
	playlists, err := services.GetPlaylistUser(userID)
	if err != nil {
		return err
	}
	utils.WriteJson(c, playlists)
	return nil
}
func GetPlaylistSongUser(c *fiber.Ctx) error {
	songID := c.Params("songID")
	song, err := services.GetPlaylistSongUser(songID)
	if err != nil {
		return err
	}
	utils.WriteJson(c, song)
	return nil
}
