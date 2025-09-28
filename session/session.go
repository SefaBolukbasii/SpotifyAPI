package session

import (
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/gofiber/storage/redis"
)

var Store *session.Store

func InitSessionStore() {
	redisStore := redis.New(redis.Config{
		Host:     "redis",
		Port:     6379,
		Password: "",
		Database: 0,
	})
	Store = session.New(session.Config{
		Storage: redisStore,
	})
}
