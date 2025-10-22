package model

type Alumni struct {
	ID          int    `json:"id"`
	NIM         string `json:"nim"`
	Nama        string `json:"nama"`
	Jurusan     string `json:"jurusan"`
	Angkatan    int    `json:"angkatan"`
	TahunLulus  int    `json:"tahun_lulus"`
	Email       string `json:"email"`
	NoTelepon   string `json:"no_telepon"`
	Alamat      string `json:"alamat"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}
