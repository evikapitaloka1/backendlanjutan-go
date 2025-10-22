package utils

import (
	"errors"
	"time"

	"evika_uts/app/model"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("floralia-secret-key")

type UserClaims struct {
	UserID   int    `json:"user_id"`
	Email    string `json:"email"`
	RoleID   int    `json:"role_id"`
	AlumniID int    `json:"alumni_id"`
	jwt.RegisteredClaims
}

func GenerateToken(user model.AuthUser) (string, error) {
	claims := UserClaims{
		UserID:   user.ID,
		Email:    user.Email,
		RoleID:   user.RoleID,
		AlumniID: user.AlumniID,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func ValidateToken(tokenString string) (*UserClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*UserClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("token tidak valid")
}