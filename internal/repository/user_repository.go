package repository

import (
	"context"
	"bus-tracker/internal/db"
	"bus-tracker/internal/models"
)

func GetUserByUsername(username string) (*models.User, error) {
	query := `
		SELECT id, username, password_hash, role, created_at 
		FROM users 
		WHERE username = $1
	`

	var user models.User
	err := db.DB.QueryRow(context.Background(), query, username).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func CreateUser(username, passwordHash, role string) error {
	query := `
		INSERT INTO users (username, password_hash, role) 
		VALUES ($1, $2, $3)
		ON CONFLICT (username) DO UPDATE SET password_hash = EXCLUDED.password_hash, role = EXCLUDED.role
	`
	_, err := db.DB.Exec(context.Background(), query, username, passwordHash, role)
	return err
}
