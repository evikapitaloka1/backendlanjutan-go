package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func ConnectDB() *sql.DB {
	dsn := os.Getenv("DB_DSN")
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Gagal konek ke database:", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Database tidak bisa diakses:", err)
	}

	log.Println("✅ Berhasil konek ke database PostgreSQL")
	return db
}
