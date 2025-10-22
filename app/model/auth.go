package model

import (
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// Request login dari user
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Representasi data user setelah login
type AuthUser struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	RoleID    int       `json:"role_id"`
	AlumniID  int       `json:"alumni_id"`
	CreatedAt time.Time `json:"created_at"`
}

// Response setelah login sukses
type LoginResponse struct {
	Message string    `json:"message"`
	User    *AuthUser `json:"user"`
	Token   string    `json:"token"`
}
type UserClaims struct {
	UserID   int    `json:"user_id"`
	Email    string `json:"email"`
	RoleID   int    `json:"role_id"`
	AlumniID int    `json:"alumni_id"`
	jwt.RegisteredClaims
}