package repository

import (
	"database/sql"
	"evika_uts/app/model"
)

func GetUserByEmail(db *sql.DB, email string) (*model.AuthUser, string, error) {
	var user model.AuthUser
	var passwordHash string

	query := `
		SELECT id, username, email, password_hash, role_id, alumni_id, created_at
		FROM users
		WHERE email = $1
	`
	err := db.QueryRow(query, email).
		Scan(&user.ID, &user.Username, &user.Email, &passwordHash, &user.RoleID, &user.AlumniID, &user.CreatedAt)
	if err != nil {
		return nil, "", err
	}

	return &user, passwordHash, nil
}
