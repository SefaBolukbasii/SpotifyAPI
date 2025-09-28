package controllers

import (
	"spotifyAPI/models"
	"spotifyAPI/services"
	"spotifyAPI/session"
	"spotifyAPI/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func AddSong(c *fiber.Ctx) error {
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	role := sess.Get("roles")
	if role == "admin" {
		var song models.Song
		if err := c.BodyParser(&song); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
		}
		err := services.AddSong(song)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to add song")
		}
		utils.WriteJson(c, "Başarı ile şarkı eklendi")
		return nil
	} else {
		return fiber.NewError(fiber.StatusUnauthorized, "You are not authorized to access this resource")
	}
}
func DeleteSong(c *fiber.Ctx) error {
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	role := sess.Get("roles")
	if role == "admin" {
		id := c.Params("id")
		err := services.DeleteSong(id)
		if err != nil {
			return fiber.NewError(fiber.StatusNotFound, "Song not found")
		}
		utils.WriteJson(c, "Başarı ile şarkı silindi")
		return nil
	} else {
		return fiber.NewError(fiber.StatusUnauthorized, "You are not authorized to access this resource")
	}
}
func UpdateSong(c *fiber.Ctx) error {
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	role := sess.Get("roles")
	if role == "admin" {
		id := c.Params("id")
		var song models.Song
		if err := c.BodyParser(&song); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
		}
		err = services.UpdateSong(song, id)
		if err != nil {
			return err
		}
		utils.WriteJson(c, "Başarı ile şarkı güncellendi")
		return nil
	} else {
		return fiber.NewError(fiber.StatusUnauthorized, "You are not authorized to access this resource")
	}
}
func GetAllSongs(c *fiber.Ctx) error {
	pageParam := c.Query("page", "1") // default: "1"
	page, err := strconv.Atoi(pageParam)
	if err != nil || page < 0 {
		page = 0
	}
	songs, err := services.GetAllSongs(page)
	if err != nil {
		return err
	}
	utils.WriteJson(c, songs)
	return nil
}
func GetSong(c *fiber.Ctx) error {
	id := c.Params("id")
	song, err := services.GetSong(id)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Song not found")
	}
	utils.WriteJson(c, song)
	return nil
}
