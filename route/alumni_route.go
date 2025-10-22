package route

import (
	"database/sql"
	"evika_uts/middleware"
	"evika_uts/app/service"
	"github.com/gofiber/fiber/v2"
)

// SetupAlumniRoutes mengatur semua route untuk CRUD data alumni dengan proteksi middleware
func SetupAlumniRoutes(app *fiber.App, db *sql.DB) {
	// Semua endpoint alumni wajib login
	alumni := app.Group("/alumni", middleware.AuthRequired())

	// Hanya admin yang boleh akses endpoint ini
	alumni.Get("/", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		return service.GetAllAlumni(c, db)
	})

	alumni.Get("/:id", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		return service.GetAlumniByID(c, db)
	})

	alumni.Post("/", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		return service.CreateAlumni(c, db)
	})

	alumni.Put("/:id", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		return service.UpdateAlumni(c, db)
	})

	alumni.Delete("/:id", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		return service.DeleteAlumni(c, db)
	})
}
