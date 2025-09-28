package controllers

import (
	dto "spotifyAPI/DTO"
	"spotifyAPI/models"
	"spotifyAPI/services"
	"spotifyAPI/session"
	"spotifyAPI/utils"

	"github.com/gofiber/fiber/v2"
)

func CreateCupon(c *fiber.Ctx) error {

	var cupon models.Cupon
	if err := c.BodyParser(&cupon); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}
	err := services.CreateCupon(cupon)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	utils.WriteJson(c, "Başarı ile kupon oluşturuldu")
	return nil
}
func AssignCupon(c *fiber.Ctx) error {

	var data dto.CuponAssign
	if err := c.BodyParser(&data); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}
	err := services.AssignCupon(data)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to assign cupon")
	}
	utils.WriteJson(c, "Başarı ile kupon atandı")
	return nil

}
func GetCupon(c *fiber.Ctx) error {
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	userId := sess.Get("userId")
	if userId == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "User not logged in")
	}
	cupons, err := services.GetCupon(userId.(string))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Cupon not found")
	}
	utils.WriteJson(c, cupons)
	return nil
}
func ListCupons(c *fiber.Ctx) error {
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	role := sess.Get("roles")
	if role == "admin" {
		cupons, err := services.ListCupons()
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		utils.WriteJson(c, cupons)
		return nil
	} else {
		return fiber.NewError(fiber.StatusUnauthorized, "You are not authorized to access this resource")
	}
}
