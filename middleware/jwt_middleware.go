package middleware

import (
	"basic-crud-golang-with-fiber-framework/config"

	jwtware "github.com/gofiber/jwt/v3"
	"github.com/gofiber/fiber/v2"
)

func Protected(cfg config.Config) fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey: []byte(cfg.JWTSecret),
		TokenLookup: "header:Authorization,cookie:token",
		AuthScheme:  "Bearer",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "unauthorized",
			})
		},
	})
}
