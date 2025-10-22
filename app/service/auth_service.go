package service

import (
	"database/sql"
	"evika_uts/app/model"
	"evika_uts/app/repository"
	"evika_uts/app/utils"
	"github.com/gofiber/fiber/v2"
)

func LoginService(c *fiber.Ctx, db *sql.DB) error {
	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Format JSON salah"})
	}

	// Ambil user berdasarkan email
	user, hash, err := repository.GetUserByEmail(db, req.Email)
	if err == sql.ErrNoRows {
		return c.Status(401).JSON(fiber.Map{"error": "Email tidak ditemukan"})
	} else if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Kesalahan database: " + err.Error()})
	}

	// Cek password
	if !utils.CheckPassword(req.Password, hash) {
		return c.Status(401).JSON(fiber.Map{"error": "Password salah"})
	}

	// Buat token JWT
	token, err := utils.GenerateToken(*user)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal membuat token"})
	}

	// Return response sukses
	return c.Status(200).JSON(model.LoginResponse{
		Message: "Login berhasil",
		User:    user,
		Token:   token,
	})
}
