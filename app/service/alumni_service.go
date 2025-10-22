package service

import (
	"database/sql"
	"evika_uts/app/model"
	"evika_uts/app/repository"
	"github.com/gofiber/fiber/v2"
	"strconv"
	"strings"
)

func GetAllAlumni(c *fiber.Ctx, db *sql.DB) error {
	data, err := repository.GetAllAlumni(db)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(data)
}

func GetAlumniByID(c *fiber.Ctx, db *sql.DB) error {
	id, _ := strconv.Atoi(c.Params("id"))
	data, err := repository.GetAlumniByID(db, id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"message": "Alumni tidak ditemukan"})
	}
	return c.JSON(data)
}

func CreateAlumni(c *fiber.Ctx, db *sql.DB) error {
	var a model.Alumni
	if err := c.BodyParser(&a); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": err.Error()})
	}
	if err := repository.CreateAlumni(db, a); err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "Alumni berhasil ditambahkan"})
}

func UpdateAlumni(c *fiber.Ctx, db *sql.DB) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var a model.Alumni
	if err := c.BodyParser(&a); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": err.Error()})
	}
	if err := repository.UpdateAlumni(db, id, a); err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "Alumni berhasil diperbarui"})
}

func DeleteAlumni(c *fiber.Ctx, db *sql.DB) error {
	id, _ := strconv.Atoi(c.Params("id"))
	if err := repository.DeleteAlumni(db, id); err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "Alumni berhasil dihapus"})
}
func GetAllAlumniPaginatedService(c *fiber.Ctx, db *sql.DB) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	sortBy := c.Query("sortBy", "id")
	order := c.Query("order", "asc")
	search := strings.TrimSpace(c.Query("search", ""))
	offset := (page - 1) * limit

	alumni, err := repository.GetAllAlumniPaginated(db, search, sortBy, order, limit, offset)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data"})
	}

	total, _ := repository.CountAlumni(db, search)

	response := model.GenericResponse[model.Alumni]{
		Data: alumni,
		Meta: model.MetaInfo{
			Page:   page,
			Limit:  limit,
			Total:  total,
			Pages:  (total + limit - 1) / limit,
			SortBy: sortBy,
			Order:  order,
			Search: search,
		},
	}
	return c.JSON(response)
}
