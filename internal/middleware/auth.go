package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/kartik/taskflow/internal/utils"
)

func AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return utils.Error(c, fiber.StatusUnauthorized, "Missing authorization header")
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return utils.Error(c, fiber.StatusUnauthorized, "Invalid authorization header format. Use: Bearer <token>")
		}

		claims, err := utils.ValidateToken(parts[1])
		if err != nil {
			return utils.Error(c, fiber.StatusUnauthorized, "Invalid or expired token")
		}

		c.Locals("userID", claims.UserID)
		return c.Next()
	}
}
