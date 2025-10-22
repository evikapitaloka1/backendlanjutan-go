package utils

import "golang.org/x/crypto/bcrypt"

// HashPassword digunakan untuk mengenkripsi password saat registrasi
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword digunakan untuk memverifikasi password saat login
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
