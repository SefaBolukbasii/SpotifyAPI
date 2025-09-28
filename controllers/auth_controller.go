package controllers

import (
	"spotifyAPI/models"
	"spotifyAPI/services"
	"spotifyAPI/session"

	"github.com/gofiber/fiber/v2"
)

func Login(c *fiber.Ctx) error {
	var user models.User
	if err := c.BodyParser(&user); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}
	LoginUser, err := services.Login(user.Username, user.Password)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, err.Error())
	}

	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to create session")
	}
	sess.Set("userId", LoginUser.Id)
	sess.Set("username", LoginUser.Username)
	sess.Set("accountType", LoginUser.AccountType)
	sess.Set("cash", LoginUser.Cash)
	sess.Set("roles", LoginUser.Roles)
	sess.Save()
	return c.SendString("Login successful")
}
func Register(c *fiber.Ctx) error {
	var user models.User
	if err := c.BodyParser(&user); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	err := services.Register(user)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.SendString("User registered successfully")
}
