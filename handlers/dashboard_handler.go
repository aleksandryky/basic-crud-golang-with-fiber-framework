package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
)

func Dashboard(c *fiber.Ctx) error {
	user := c.Locals("user").(*jwt.Token)
	claims, ok := user.Claims.(jwt.MapClaims)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "invalid token claims"})
	}

	return c.JSON(fiber.Map{
		"message":   "welcome to dashboard",
		"user_id":   claims["user_id"],
		"user_email": claims["email"],
	})
}
