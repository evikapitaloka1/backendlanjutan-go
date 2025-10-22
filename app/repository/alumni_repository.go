package repository

import (
	"database/sql"
	"evika_uts/app/model"
	"fmt"
	"log"
	"strings"
)

func GetAllAlumni(db *sql.DB) ([]model.Alumni, error) {
	rows, err := db.Query(`
		SELECT id, nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, created_at, updated_at
		FROM alumni
		ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alumniList []model.Alumni
	for rows.Next() {
		var a model.Alumni
		err := rows.Scan(
			&a.ID, &a.NIM, &a.Nama, &a.Jurusan, &a.Angkatan, &a.TahunLulus,
			&a.Email, &a.NoTelepon, &a.Alamat, &a.CreatedAt, &a.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		alumniList = append(alumniList, a)
	}
	return alumniList, nil
}

func GetAlumniByID(db *sql.DB, id int) (model.Alumni, error) {
	var a model.Alumni
	err := db.QueryRow(`
		SELECT id, nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, created_at, updated_at
		FROM alumni
		WHERE id = $1`, id).Scan(
		&a.ID, &a.NIM, &a.Nama, &a.Jurusan, &a.Angkatan, &a.TahunLulus,
		&a.Email, &a.NoTelepon, &a.Alamat, &a.CreatedAt, &a.UpdatedAt,
	)
	return a, err
}


func CreateAlumni(db *sql.DB, a model.Alumni) error {
	_, err := db.Exec(`INSERT INTO alumni (nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat)
					   VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		a.NIM, a.Nama, a.Jurusan, a.Angkatan, a.TahunLulus, a.Email, a.NoTelepon, a.Alamat)
	return err
}

func UpdateAlumni(db *sql.DB, id int, a model.Alumni) error {
	_, err := db.Exec(`UPDATE alumni SET nama=$1, jurusan=$2, angkatan=$3, tahun_lulus=$4, 
		email=$5, no_telepon=$6, alamat=$7, updated_at=NOW() WHERE id=$8`,
		a.Nama, a.Jurusan, a.Angkatan, a.TahunLulus, a.Email, a.NoTelepon, a.Alamat, id)
	return err
}

func DeleteAlumni(db *sql.DB, id int) error {
	_, err := db.Exec(`DELETE FROM alumni WHERE id=$1`, id)
	return err
}
func GetAllAlumniPaginated(db *sql.DB, search, sortBy, order string, limit, offset int) ([]model.Alumni, error) {
	sortByWhitelist := map[string]bool{"id": true, "nama": true, "tahun_lulus": true}
	if !sortByWhitelist[sortBy] {
		sortBy = "id"
	}
	if strings.ToLower(order) != "desc" {
		order = "asc"
	}

	query := fmt.Sprintf(`
		SELECT id, nama, id_fakultas, id_prodi, tahun_lulus, sumber, id_sumber
		FROM alumni
		WHERE nama ILIKE $1 OR CAST(tahun_lulus AS TEXT) ILIKE $1
		ORDER BY %s %s
		LIMIT $2 OFFSET $3
	`, sortBy, order)

	rows, err := db.Query(query, "%"+search+"%", limit, offset)
	if err != nil {
		log.Println("Query error:", err)
		return nil, err
	}
	defer rows.Close()

	var result []model.Alumni
	for rows.Next() {
		var a model.Alumni
		if err := rows.Scan(&a.ID, &a.Nama, &a.Jurusan, &a.TahunLulus); err != nil {
			return nil, err
		}
		result = append(result, a)
	}
	return result, nil
}

func CountAlumni(db *sql.DB, search string) (int, error) {
	var total int
	err := db.QueryRow(`SELECT COUNT(*) FROM alumni WHERE nama ILIKE $1 OR CAST(tahun_lulus AS TEXT) ILIKE $1`, "%"+search+"%").Scan(&total)
	return total, err
}