package route

import (
	"database/sql"

	"github.com/gofiber/fiber/v2"
)

// RegisterRoutes memanggil semua route lain (alumni, pekerjaan, dll)
func RegisterRoutes(app *fiber.App, db *sql.DB) {
	// Rute utama untuk cek koneksi / root
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Backend — Connected Successfully 🚀",
			"success": true,
		})
	})

	// Panggil semua route terpisah
	SetupAlumniRoutes(app, db)
	SetupPekerjaanRoutes(app, db)
}
