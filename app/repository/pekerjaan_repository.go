package repository

import (
	"database/sql"
	"evika_uts/app/model"
	"fmt"
	"strings"
)
func GetSoftDeletedPekerjaan(db *sql.DB, userID int) ([]model.PekerjaanTrash, error) {
	query := `
		SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri,
		       lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja,
		       status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at,
		       is_deleted, deleted_at, deleted_by
		FROM pekerjaan_alumni
		WHERE is_deleted = TRUE
	`
	args := []interface{}{}
	if userID != 0 {
		query += " AND alumni_id = $1"
		args = append(args, userID)
	}
	query += " ORDER BY updated_at DESC"

	var rows *sql.Rows
	var err error
	if len(args) > 0 {
		rows, err = db.Query(query, args...)
	} else {
		rows, err = db.Query(query)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trashList []model.PekerjaanTrash
	for rows.Next() {
		var p model.PekerjaanTrash
		if err := rows.Scan(
			&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan,
			&p.BidangIndustri, &p.LokasiKerja, &p.GajiRange,
			&p.TanggalMulaiKerja, &p.TanggalSelesaiKerja,
			&p.StatusPekerjaan, &p.DeskripsiPekerjaan,
			&p.CreatedAt, &p.UpdatedAt, &p.IsDeleted, &p.DeletedAt, &p.DeletedBy,
		); err != nil {
			return nil, err
		}
		trashList = append(trashList, p)
	}
	return trashList, nil
}

func GetAllPekerjaan(db *sql.DB) ([]model.Pekerjaan, error) {
	rows, err := db.Query(`
		SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri,
		       lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja,
		       status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at, is_deleted
		FROM pekerjaan_alumni
		WHERE is_deleted = FALSE
		ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Pekerjaan
	for rows.Next() {
		var p model.Pekerjaan
		err := rows.Scan(
			&p.ID,
			&p.AlumniID,
			&p.NamaPerusahaan,
			&p.PosisiJabatan,
			&p.BidangIndustri,
			&p.LokasiKerja,
			&p.GajiRange,
			&p.TanggalMulaiKerja,
			&p.TanggalSelesaiKerja,
			&p.StatusPekerjaan,
			&p.DeskripsiPekerjaan,
			&p.CreatedAt,
			&p.UpdatedAt,
			&p.IsDeleted, // ✅ tambahkan ini ke struct model.Pekerjaan
		)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}


func GetPekerjaanByID(db *sql.DB, id int) (model.Pekerjaan, error) {
    var p model.Pekerjaan
    err := db.QueryRow(`
        SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri,
               lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja,
               status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at, is_deleted
        FROM pekerjaan_alumni
        WHERE id = $1`, id). // ❌ hapus "AND is_deleted = FALSE"
        Scan(
            &p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan, &p.BidangIndustri,
            &p.LokasiKerja, &p.GajiRange, &p.TanggalMulaiKerja, &p.TanggalSelesaiKerja,
            &p.StatusPekerjaan, &p.DeskripsiPekerjaan, &p.CreatedAt, &p.UpdatedAt,
            &p.IsDeleted,
        )
    return p, err
}



func GetPekerjaanByAlumniID(db *sql.DB, alumniID int) ([]model.Pekerjaan, error) {
	rows, err := db.Query(`SELECT * FROM pekerjaan_alumni WHERE alumni_id=$1`, alumniID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Pekerjaan
	for rows.Next() {
		var p model.Pekerjaan
		rows.Scan(&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan, &p.BidangIndustri,
			&p.LokasiKerja, &p.GajiRange, &p.TanggalMulaiKerja, &p.TanggalSelesaiKerja,
			&p.StatusPekerjaan, &p.DeskripsiPekerjaan, &p.CreatedAt, &p.UpdatedAt)
		list = append(list, p)
	}
	return list, nil
}

func CreatePekerjaan(db *sql.DB, p model.Pekerjaan) error {
	_, err := db.Exec(`INSERT INTO pekerjaan_alumni 
	(alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja, gaji_range, 
	tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan, deskripsi_pekerjaan)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		p.AlumniID, p.NamaPerusahaan, p.PosisiJabatan, p.BidangIndustri, p.LokasiKerja,
		p.GajiRange, p.TanggalMulaiKerja, p.TanggalSelesaiKerja, p.StatusPekerjaan, p.DeskripsiPekerjaan)
	return err
}

func UpdatePekerjaan(db *sql.DB, id int, p model.Pekerjaan) error {
	_, err := db.Exec(`UPDATE pekerjaan_alumni SET nama_perusahaan=$1, posisi_jabatan=$2, bidang_industri=$3,
		lokasi_kerja=$4, gaji_range=$5, tanggal_mulai_kerja=$6, tanggal_selesai_kerja=$7, status_pekerjaan=$8,
		deskripsi_pekerjaan=$9, updated_at=NOW() WHERE id=$10`,
		p.NamaPerusahaan, p.PosisiJabatan, p.BidangIndustri, p.LokasiKerja, p.GajiRange,
		p.TanggalMulaiKerja, p.TanggalSelesaiKerja, p.StatusPekerjaan, p.DeskripsiPekerjaan, id)
	return err
}

func DeletePekerjaan(db *sql.DB, id int) error {
	_, err := db.Exec(`DELETE FROM pekerjaan_alumni WHERE id=$1`, id)
	return err
}
// GetAlumniAndPekerjaanByID mengambil data alumni dan pekerjaan berdasarkan id alumni dan id pekerjaan
func GetAlumniAndPekerjaanByID(db *sql.DB, alumniID, pekerjaanID int) (map[string]interface{}, error) {
	query := `
	SELECT 
		a.id AS alumni_id,
		a.nama AS nama_alumni,
		a.email,
		a.jurusan,
		a.tahun_lulus,
		p.id AS pekerjaan_id,
		p.nama_perusahaan,
		p.posisi_jabatan,
		p.bidang_industri,
		p.lokasi_kerja,
		p.status_pekerjaan,
		p.tanggal_mulai_kerja,
		p.tanggal_selesai_kerja
	FROM 
		alumni a
	JOIN 
		pekerjaan_alumni p ON a.id = p.alumni_id
	WHERE 
		a.id = $1 AND p.id = $2
	LIMIT 1
	`

	row := db.QueryRow(query, alumniID, pekerjaanID)
	var result = make(map[string]interface{})
	var (
		alumniIDOut, pekerjaanIDOut int
		nama, email, jurusan, perusahaan, posisi, bidang, lokasi, status string
		tahunLulus                                                       int
		tanggalMulai, tanggalSelesai                                     sql.NullString
	)

	err := row.Scan(&alumniIDOut, &nama, &email, &jurusan, &tahunLulus, &pekerjaanIDOut,
		&perusahaan, &posisi, &bidang, &lokasi, &status, &tanggalMulai, &tanggalSelesai)
	if err != nil {
		return nil, err
	}

	result["alumni"] = map[string]interface{}{
		"id":          alumniIDOut,
		"nama":        nama,
		"email":       email,
		"jurusan":     jurusan,
		"tahun_lulus": tahunLulus,
	}

	result["pekerjaan"] = map[string]interface{}{
		"id":                    pekerjaanIDOut,
		"nama_perusahaan":       perusahaan,
		"posisi_jabatan":        posisi,
		"bidang_industri":       bidang,
		"lokasi_kerja":          lokasi,
		"status_pekerjaan":      status,
		"tanggal_mulai_kerja":   tanggalMulai.String,
		"tanggal_selesai_kerja": tanggalSelesai.String,
	}

	return result, nil
}
func GetAllPekerjaanPaginated(db *sql.DB, search, sortBy, order string, limit, offset int) ([]model.Pekerjaan, error) {
	sortByWhitelist := map[string]bool{"id": true, "nama_perusahaan": true, "posisi_jabatan": true, "lokasi_kerja": true}
	if !sortByWhitelist[sortBy] {
		sortBy = "id"
	}
	if strings.ToLower(order) != "desc" {
		order = "asc"
	}

	query := fmt.Sprintf(`
		SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja,
		       gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at
		FROM pekerjaan_alumni
		WHERE nama_perusahaan ILIKE $1 OR posisi_jabatan ILIKE $1 OR bidang_industri ILIKE $1
		ORDER BY %s %s
		LIMIT $2 OFFSET $3
	`, sortBy, order)

	rows, err := db.Query(query, "%"+search+"%", limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Pekerjaan
	for rows.Next() {
		var p model.Pekerjaan
		rows.Scan(&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan, &p.BidangIndustri,
			&p.LokasiKerja, &p.GajiRange, &p.TanggalMulaiKerja, &p.TanggalSelesaiKerja,
			&p.StatusPekerjaan, &p.DeskripsiPekerjaan, &p.CreatedAt, &p.UpdatedAt)
		list = append(list, p)
	}
	return list, nil
}

func CountPekerjaan(db *sql.DB, search string) (int, error) {
	var total int
	err := db.QueryRow(`SELECT COUNT(*) FROM pekerjaan_alumni WHERE nama_perusahaan ILIKE $1 OR posisi_jabatan ILIKE $1 OR bidang_industri ILIKE $1`, "%"+search+"%").Scan(&total)
	return total, err
}
func SoftDeletePekerjaan(db *sql.DB, id int, deletedBy int) error {
	_, err := db.Exec(`
		UPDATE pekerjaan_alumni
		SET is_deleted = TRUE,
		    deleted_at = NOW(),
		    deleted_by = $1,
		    updated_at = NOW()
		WHERE id = $2
	`, deletedBy, id)
	return err
}


// RestoreSoftDeletedPekerjaan mengembalikan data yang dihapus (is_deleted = false)
func RestoreSoftDeletedPekerjaan(db *sql.DB, id int) error {
	_, err := db.Exec(`UPDATE pekerjaan_alumni SET is_deleted = FALSE, updated_at = NOW() WHERE id = $1`, id)
	return err
}

// HardDeletePekerjaan menghapus data secara permanen dari database
func HardDeletePekerjaan(db *sql.DB, id int) error {
	_, err := db.Exec(`DELETE FROM pekerjaan_alumni WHERE id = $1`, id)
	return err
}
