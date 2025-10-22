package service

import (
	"database/sql"
	"evika_uts/app/model"
	"evika_uts/app/repository"
	"strconv"
	"strings"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func GetSoftDeletedPekerjaan(c *fiber.Ctx, db *sql.DB) error {
	// Ambil role dan user dari context
	roleID, ok := c.Locals("role_id").(int)
	if !ok {
		return c.Status(401).JSON(fiber.Map{
			"error": "Unauthorized: Role ID tidak ditemukan",
		})
	}

	userID, ok := c.Locals("user_id").(int)
	if !ok {
		return c.Status(401).JSON(fiber.Map{
			"error": "Unauthorized: User ID tidak ditemukan",
		})
	}

	var data []model.PekerjaanTrash
	var err error

	if roleID == 1 {
		// Admin lihat semua data yang dihapus
		// pass 0 to indicate "all users" (repository expects an int parameter)
		data, err = repository.GetSoftDeletedPekerjaan(db, 0)
	} else {
		// User biasa hanya lihat data yang dihapus miliknya sendiri
		data, err = repository.GetSoftDeletedPekerjaan(db, userID)
	}

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Gagal mengambil data pekerjaan yang dihapus: " + err.Error(),
		})
	}

	if len(data) == 0 {
		return c.JSON(fiber.Map{
			"message": "Tidak ada data pekerjaan yang dihapus",
			"data":    []model.PekerjaanTrash{},
		})
	}

	return c.JSON(fiber.Map{
		"message": "Data pekerjaan yang dihapus berhasil diambil",
		"data":    data,
	})
}


func GetAllPekerjaan(c *fiber.Ctx, db *sql.DB) error {
	data, err := repository.GetAllPekerjaan(db)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(data)
}

func GetPekerjaanByID(c *fiber.Ctx, db *sql.DB) error {
	id, _ := strconv.Atoi(c.Params("id"))
	data, err := repository.GetPekerjaanByID(db, id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"message": "Data tidak ditemukan"})
	}
	return c.JSON(data)
}

func GetPekerjaanByAlumniID(c *fiber.Ctx, db *sql.DB) error {
	alumniID, _ := strconv.Atoi(c.Params("alumni_id"))
	data, err := repository.GetPekerjaanByAlumniID(db, alumniID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(data)
}

func CreatePekerjaan(c *fiber.Ctx, db *sql.DB) error {
	var p model.Pekerjaan
	if err := c.BodyParser(&p); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": err.Error()})
	}
	if err := repository.CreatePekerjaan(db, p); err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "Data pekerjaan berhasil ditambahkan"})
}

func UpdatePekerjaan(c *fiber.Ctx, db *sql.DB) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var p model.Pekerjaan
	if err := c.BodyParser(&p); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": err.Error()})
	}
	if err := repository.UpdatePekerjaan(db, id, p); err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "Data pekerjaan berhasil diperbarui"})
}
func DeletePekerjaan(c *fiber.Ctx, db *sql.DB) error {
	// 1️⃣ Ambil ID pekerjaan dari parameter URL
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		fmt.Println("❌ ID tidak valid:", err)
		return c.Status(400).JSON(fiber.Map{"error": "ID tidak valid"})
	}

	// 2️⃣ Ambil data user dari JWT (disimpan di Fiber context oleh middleware)
	userRoleID, ok1 := c.Locals("role_id").(int)
	userID, ok2 := c.Locals("user_id").(int)
	fmt.Println("🧩 role_id:", userRoleID, "user_id:", userID)

	if !ok1 || !ok2 {
		return c.Status(401).JSON(fiber.Map{"error": "Token tidak valid atau user_id tidak ditemukan"})
	}

	// 3️⃣ Jika bukan admin (role_id != 1), pastikan dia hanya bisa hapus pekerjaannya sendiri
	if userRoleID != 1 {
		pekerjaan, err := repository.GetPekerjaanByID(db, id)
		if err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "Data pekerjaan tidak ditemukan"})
		}
		if pekerjaan.AlumniID != userID {
			return c.Status(403).JSON(fiber.Map{"error": "Anda tidak memiliki izin untuk menghapus data ini"})
		}
	}

	// 4️⃣ Lakukan soft delete (ubah is_deleted = TRUE)
	if err := repository.SoftDeletePekerjaan(db, id, userID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// 5️⃣ Response sukses
	return c.JSON(fiber.Map{"message": "Data pekerjaan berhasil dihapus (soft delete)"})
}

	// ... lanjutkan logika delete kamu

func GetAlumniAndPekerjaanService(c *fiber.Ctx, db *sql.DB) error {
	alumniID, err := strconv.Atoi(c.Params("alumni_id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "alumni_id tidak valid"})
	}

	pekerjaanID, err := strconv.Atoi(c.Params("pekerjaan_id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "pekerjaan_id tidak valid"})
	}

	result, err := repository.GetAlumniAndPekerjaanByID(db, alumniID, pekerjaanID)
	if err == sql.ErrNoRows {
		return c.Status(404).JSON(fiber.Map{"message": "Data tidak ditemukan"})
	} else if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "Berhasil mengambil data alumni dan pekerjaan",
		"data":    result,
	})
}
func GetAllPekerjaanPaginatedService(c *fiber.Ctx, db *sql.DB) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	sortBy := c.Query("sortBy", "id")
	order := c.Query("order", "asc")
	search := strings.TrimSpace(c.Query("search", ""))
	offset := (page - 1) * limit

	pekerjaan, err := repository.GetAllPekerjaanPaginated(db, search, sortBy, order, limit, offset)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data"})
	}

	total, _ := repository.CountPekerjaan(db, search)

	response := model.GenericResponse[model.Pekerjaan]{
		Data: pekerjaan,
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
// RestorePekerjaanService mengembalikan data pekerjaan yang dihapus
func RestorePekerjaanService(c *fiber.Ctx, db *sql.DB) error {
	roleID, ok := c.Locals("role_id").(int)
	if !ok || roleID != 1 {
		return c.Status(403).JSON(fiber.Map{"error": "Hanya admin yang dapat me-restore data"})
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID tidak valid"})
	}

	err = repository.RestoreSoftDeletedPekerjaan(db, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal me-restore data: " + err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Data pekerjaan berhasil dikembalikan"})
}

// HardDeletePekerjaanService menghapus data secara permanen
func HardDeletePekerjaanService(c *fiber.Ctx, db *sql.DB) error {
	roleID, ok := c.Locals("role_id").(int)
	if !ok || roleID != 1 {
		return c.Status(403).JSON(fiber.Map{"error": "Hanya admin yang dapat menghapus permanen data"})
	}

	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID tidak valid"})
	}

	err = repository.HardDeletePekerjaan(db, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menghapus permanen data: " + err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Data pekerjaan berhasil dihapus secara permanen"})
}
