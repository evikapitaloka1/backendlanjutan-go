package middleware

import (
	"strings"
	"evika_uts/app/utils"
	"github.com/gofiber/fiber/v2"
)

// Middleware untuk verifikasi JWT token
func AuthRequired() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(401).JSON(fiber.Map{"error": "Token diperlukan"})
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.Status(401).JSON(fiber.Map{"error": "Format token salah"})
		}

		claims, err := utils.ValidateToken(parts[1])
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "Token tidak valid"})
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("role_id", claims.RoleID)
		return c.Next()
	}
}

// Middleware untuk membatasi akses hanya admin
func AdminOnly() fiber.Handler {
	return func(c *fiber.Ctx) error {
		roleID := c.Locals("role_id").(int)
		if roleID != 1 {
			return c.Status(403).JSON(fiber.Map{"error": "Hanya admin yang dapat mengakses endpoint ini"})
		}
		return c.Next()
	}
}
