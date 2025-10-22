package route

import (
	"database/sql"
	"evika_uts/middleware"
	"evika_uts/app/service"
	"github.com/gofiber/fiber/v2"
)

// SetupPekerjaanRoutes mengatur semua route untuk CRUD data pekerjaan alumni
func SetupPekerjaanRoutes(app *fiber.App, db *sql.DB) {
	// Semua endpoint di bawah wajib login
	pekerjaan := app.Group("/pekerjaan", middleware.AuthRequired())

	pekerjaan.Get("/trash", middleware.AuthRequired(), func(c *fiber.Ctx) error {
	return service.GetSoftDeletedPekerjaan(c, db)
})

	
	pekerjaan.Get("/", middleware.AdminOnly(), func(c *fiber.Ctx) error {
	return service.GetAllPekerjaanPaginatedService(c, db)
})



	pekerjaan.Get("/:id", func(c *fiber.Ctx) error {
		return service.GetPekerjaanByID(c, db)
	})


	pekerjaan.Get("/alumni/:alumni_id", func(c *fiber.Ctx) error {
		return service.GetPekerjaanByAlumniID(c, db)
	})


	pekerjaan.Post("/", middleware.AuthRequired(), func(c *fiber.Ctx) error {
		return service.CreatePekerjaan(c, db)
	})


	pekerjaan.Put("/:id", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		return service.UpdatePekerjaan(c, db)
	})

	
	pekerjaan.Delete("/:id", middleware.AuthRequired(), func(c *fiber.Ctx) error {
	return service.DeletePekerjaan(c, db)
})



	pekerjaan.Get("/alumni/:alumni_id/pekerjaan/:pekerjaan_id", func(c *fiber.Ctx) error {
		// Use existing service to fetch pekerjaan by its ID; if you need to validate alumni_id,
		// do so inside the service or add a new service function in the service package.
		return service.GetPekerjaanByID(c, db)
	})
	
	pekerjaan.Put("/restore/:id", middleware.AdminOnly(), func(c *fiber.Ctx) error {
	return service.RestorePekerjaanService(c, db)
})

pekerjaan.Delete("/hard-delete/:id", middleware.AdminOnly(), func(c *fiber.Ctx) error {
	return service.HardDeletePekerjaanService(c, db)
})

}
