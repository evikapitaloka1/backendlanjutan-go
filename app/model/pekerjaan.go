package model

type Pekerjaan struct {
	ID                 int    `json:"id"`
	AlumniID           int    `json:"alumni_id"`
	NamaPerusahaan     string `json:"nama_perusahaan"`
	PosisiJabatan      string `json:"posisi_jabatan"`
	BidangIndustri     string `json:"bidang_industri"`
	LokasiKerja        string `json:"lokasi_kerja"`
	GajiRange          string `json:"gaji_range"`
	TanggalMulaiKerja  string `json:"tanggal_mulai_kerja"`
	TanggalSelesaiKerja  *string `json:"tanggal_selesai_kerja,omitempty"` // ← pointer
	StatusPekerjaan    string `json:"status_pekerjaan"`
	DeskripsiPekerjaan   *string `json:"deskripsi_pekerjaan,omitempty"`  // ← pointer
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
	IsDeleted		  bool   `json:"is_deleted"` // ✅ tambahkan field ini
}

type PekerjaanTrash struct {
	ID                   int      `json:"id"`
	AlumniID             int      `json:"alumni_id"`
	NamaPerusahaan       string   `json:"nama_perusahaan"`
	PosisiJabatan        string   `json:"posisi_jabatan"`
	BidangIndustri       string   `json:"bidang_industri"`
	LokasiKerja          string   `json:"lokasi_kerja"`
	GajiRange            string   `json:"gaji_range"`
	TanggalMulaiKerja    string   `json:"tanggal_mulai_kerja"`
	TanggalSelesaiKerja  *string  `json:"tanggal_selesai_kerja,omitempty"`
	StatusPekerjaan      string   `json:"status_pekerjaan"`
	DeskripsiPekerjaan   *string  `json:"deskripsi_pekerjaan,omitempty"`
	CreatedAt            string   `json:"created_at"`
	UpdatedAt            string   `json:"updated_at"`
	DeletedAt            string   `json:"deleted_at"`   // waktu data dipindahkan ke trash
	DeletedBy            string   `json:"deleted_by"`   // siapa yang menghapus
	IsDeleted		  bool   `json:"is_deleted"`
}