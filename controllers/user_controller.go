package controllers

import (
	"spotifyAPI/models"
	"spotifyAPI/services"
	"spotifyAPI/session"
	"spotifyAPI/utils"
	"time"

	"github.com/gofiber/fiber/v2"
)

func GetUser(c *fiber.Ctx) error {

	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	userId := sess.Get("userId")
	if userId == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "User not logged in")
	}
	UserInfo, err := services.GetUser(userId.(string))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	utils.WriteJson(c, UserInfo)
	return nil
}
func UpdateUser(c *fiber.Ctx) error {
	var user models.User
	if err := c.BodyParser(&user); err != nil {
		fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
		return err
	}
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	userId := sess.Get("userId")
	if userId == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "User not logged in")
	}
	err = services.UpdateUser(userId.(string), user.Username, user.Password)
	if err != nil {
		fiber.NewError(fiber.StatusNotFound, "User not found")
		return err
	}
	utils.WriteJson(c, "Başarı ile güncellendi")
	return nil
}
func DeleteUser(c *fiber.Ctx) error {
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	userId := sess.Get("userId")
	if userId == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "User not logged in")
	}
	err = services.DeleteUser(userId.(string))
	if err != nil {
		fiber.NewError(fiber.StatusNotFound, "User not found")
		return err
	}
	utils.WriteJson(c, "Başarı ile silindi")
	return nil
}
func GetAllUsers(c *fiber.Ctx) error {
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	role := sess.Get("roles")
	if role == "admin" {
		users, err := services.GetAllUsers()
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to get users")
		}
		utils.WriteJson(c, users)
		return nil
	} else {
		return fiber.NewError(fiber.StatusUnauthorized, "You are not authorized to access this resource")
	}
}
func GetUserById(c *fiber.Ctx) error {
	id := c.Params("id")
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	role := sess.Get("roles")
	if role == "admin" {
		user, err := services.GetUser(id)
		if err != nil {
			return fiber.NewError(fiber.StatusNotFound, "User not found")
		}
		utils.WriteJson(c, user)
		return nil
	} else {
		return fiber.NewError(fiber.StatusUnauthorized, "You are not authorized to access this resource")
	}
}
func UpdateUserById(c *fiber.Ctx) error {
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	role := sess.Get("roles")
	if role == "admin" {
		id := c.Params("id")
		var user models.User
		if err := c.BodyParser(&user); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
		}
		err := services.UpdateUser(id, user.Username, user.Password)
		if err != nil {
			return fiber.NewError(fiber.StatusNotFound, "User not found")
		}
		utils.WriteJson(c, "Başarı ile güncellendi")
		return nil
	} else {
		return fiber.NewError(fiber.StatusUnauthorized, "You are not authorized to access this resource")
	}
}
func DeleteUserById(c *fiber.Ctx) error {
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get session")
	}
	role := sess.Get("roles")
	if role == "admin" {
		id := c.Params("id")
		err := services.DeleteUser(id)
		if err != nil {
			return fiber.NewError(fiber.StatusNotFound, "User not found")
		}
		utils.WriteJson(c, "Başarı ile silindi")
		return nil
	} else {
		return fiber.NewError(fiber.StatusUnauthorized, "You are not authorized to access this resource")
	}
}
func StartPremium(c *fiber.Ctx) error {
	sess, err := session.Store.Get(c)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to create session")
	}
	sess.Set("startTime", time.Now())
	sess.Save()
	return nil
}
func GetPremium(c *fiber.Ctx) error {
	sess, _ := session.Store.Get(c)
	// start için
	sess.Set("startTime", time.Now())

	// ödeme kontrolü için
	val := sess.Get("startTime")
	if val == nil {
		// sessionda hiç yok, kullanıcı start yapmamış
		return fiber.NewError(fiber.StatusBadRequest, "Başlatma zamanı bulunamadı")
	}

	startTime, ok := val.(time.Time)
	if !ok {
		return fiber.NewError(fiber.StatusInternalServerError, "Tip dönüşümü hatası")
	}

	elapsed := time.Since(startTime)
	if elapsed > 15*time.Minute {
		return fiber.NewError(fiber.StatusRequestTimeout, "Time out")
	}
	accountType := sess.Get("accountType")
	userId := sess.Get("userId")
	cash := sess.Get("cash")
	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}
	cuponId, ok := data["cuponId"].(string)

	if accountType == "free" && cash.(int) >= 50 {
		if !ok {
			err := services.GetPremium(userId.(string))
			if err != nil {
				return fiber.NewError(fiber.StatusNotFound, "User not found")
			}
		} else {
			err := services.GetPremiumCupon(userId.(string), cuponId)
			if err != nil {
				return fiber.NewError(fiber.StatusNotFound, "User not found")
			}
		}
		utils.WriteJson(c, "Başarı ile premium alındı")
		now := time.Now()
		expire := now.Add(30 * 24 * time.Hour)
		sess.Set("accountType", "premium")
		sess.Set("premium_start", now.Format(time.RFC3339))
		sess.Set("premium_expire", expire.Format(time.RFC3339))
		sess.Save()
		return nil
	} else {
		return fiber.NewError(fiber.StatusBadRequest, "You don't have enough cash or you are already premium")
	}

}
