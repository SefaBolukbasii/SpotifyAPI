package middleware

import (
	"spotifyAPI/session"

	"github.com/gofiber/fiber/v2"
)

func SessionAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		sess, err := session.Store.Get(c)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Session alınamadı",
			})
		}
		userId := sess.Get("userId")
		if userId == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Giriş yapmanız gerekiyor",
			})
		}

		// Geçerli user, context'e ekle (opsiyonel)

		return c.Next()
	}
}
func AdminControl() fiber.Handler {

	return func(c *fiber.Ctx) error {
		sess, err := session.Store.Get(c)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Session alınamadı",
			})
		}
		role := sess.Get("role")
		if role != "admin" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Bunu yapmaya yetkiniz yok",
			})
		}
		return c.Next()
	}
}
