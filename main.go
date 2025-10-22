package main

import (
	"evika_uts/config"
	"evika_uts/database"
	"evika_uts/route"
	"log"
	"os"
	"github.com/gofiber/fiber/v2/middleware/recover"

)

func main() {
	config.LoadEnv()
	db := database.ConnectDB()

	app := config.NewApp(db)
	app.Use(recover.New())

	// Daftarkan route alumni & pekerjaan
	route.SetupAlumniRoutes(app, db)
	route.SetupPekerjaanRoutes(app, db)
	route.SetupAuthRoutes(app, db)

	// read port from environment with a sensible default
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Fatal(app.Listen(":" + port))
}

