package route

import (
	"database/sql"
	"evika_uts/app/service"
	"github.com/gofiber/fiber/v2"
)

func SetupAuthRoutes(app *fiber.App, db *sql.DB) {
	auth := app.Group("/auth")

	auth.Post("/login", func(c *fiber.Ctx) error {
		return service.LoginService(c, db)
	})
}
